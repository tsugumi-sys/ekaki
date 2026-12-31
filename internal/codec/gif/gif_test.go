package gif

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"reflect"
	"slices"
	"testing"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
)

func TestPartialFramesAndDisposal(t *testing.T) {
	red, green, blue := canvas.Pixel{R: 255, A: 255}, canvas.Pixel{G: 255, A: 255}, canvas.Pixel{B: 255, A: 255}
	p := color.Palette{color.Transparent, red, green, blue}
	part := func(x int, indices ...byte) *image.Paletted {
		img := image.NewPaletted(image.Rect(x, 0, x+len(indices), 1), p)
		copy(img.Pix, indices)
		return img
	}
	g := gif.GIF{
		Config:   image.Config{Width: 3, Height: 1},
		Image:    []*image.Paletted{part(0, 1, 1, 1), part(1, 2), part(1, 0, 3), part(0, 2)},
		Delay:    []int{0, 7, 8, 9},
		Disposal: []byte{gif.DisposalNone, gif.DisposalPrevious, gif.DisposalBackground, gif.DisposalNone},
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &g); err != nil {
		t.Fatal(err)
	}
	a, err := Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	want := [][]canvas.Pixel{{red, red, red}, {red, green, red}, {red, red, blue}, {green, {}, {}}}
	if len(a.Frames) != len(want) {
		t.Fatal("frame count", len(a.Frames))
	}
	for i, f := range a.Frames {
		if !slices.Equal(f.Canvas.Pixels, want[i]) {
			t.Errorf("frame %d = %+v, want %+v", i, f.Canvas.Pixels, want[i])
		}
	}
	if a.Frames[0].Duration != animation.DefaultDuration || a.Frames[1].Duration != 70*time.Millisecond {
		t.Fatal("incorrect delays")
	}
	buf.Reset()
	if err := Encode(&buf, a); err != nil {
		t.Fatal(err)
	}
	again, err := Decode(bytes.NewReader(buf.Bytes()))
	if err != nil || !reflect.DeepEqual(a, again) {
		t.Fatalf("round trip = %+v, %v", again, err)
	}
}

func TestQuantizationAndAlpha(t *testing.T) {
	c := canvas.New(32, 32)
	for i := range c.Pixels {
		c.Pixels[i] = canvas.Pixel{R: uint8(i % 32 * 8), G: uint8(i / 32 * 8), B: 32, A: 255}
	}
	c.Pixels[0].A = 127
	c.Pixels[1].A = 128
	img := paletted(c)
	if len(img.Palette) != 256 {
		t.Fatal("palette length", len(img.Palette))
	}
	for i, index := range img.Pix {
		p := color.NRGBAModel.Convert(img.Palette[index]).(canvas.Pixel)
		if (p.A == 0) != (i == 0) || (i > 0 && p.B != 32) {
			t.Fatalf("pixel %d = %+v", i, p)
		}
	}
	if !reflect.DeepEqual(img, paletted(c)) {
		t.Fatal("inconsistent palette")
	}
}

func TestSharedPalette(t *testing.T) {
	var a animation.Animation
	for n := range 2 {
		c := canvas.New(32, 32)
		for i := range c.Pixels {
			c.Pixels[i] = canvas.Pixel{R: uint8(i % 32 * 8), G: uint8(i / 32 * 8), B: uint8(n * 110), A: 255}
		}
		c.Pixels[0] = canvas.Pixel{}
		c.Pixels[1] = canvas.Pixel{R: 253, G: 193, B: 45, A: 255}
		a.Frames = append(a.Frames, animation.Frame{Canvas: c, Duration: 50 * time.Millisecond})
	}
	var buf bytes.Buffer
	if err := EncodeShared(&buf, a); err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.Image[0].Palette, g.Image[1].Palette) || g.Image[0].Pix[1] != g.Image[1].Pix[1] {
		t.Fatal("static pixel changed palette")
	}
	for _, img := range g.Image {
		if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
			t.Fatal("lost transparency")
		}
	}
}

func TestDelay(t *testing.T) {
	a := animation.Still(canvas.New(1, 1))
	a.Frames[0].Duration = 16 * time.Millisecond
	var buf bytes.Buffer
	if err := Encode(&buf, a); err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(&buf)
	if err != nil || g.Delay[0] != 2 {
		t.Fatalf("rounded GIF delay: %v, %v", g, err)
	}
	a.Frames[0].Duration = time.Hour
	if Encode(&buf, a) == nil {
		t.Error("accepted overflowing delay")
	}
}
