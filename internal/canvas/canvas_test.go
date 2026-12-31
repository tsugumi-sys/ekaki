package canvas

import (
	"image"
	"math"
	"testing"
)

func TestFromImageNRGBASubimage(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 7))
	p := Pixel{R: 221, G: 7, B: 15, A: 63}
	src.SetNRGBA(4, 5, p)
	c := FromImage(src.SubImage(image.Rect(3, 4, 5, 6)))
	src.SetNRGBA(4, 5, Pixel{})
	if c.Width != 2 || c.Height != 2 || c.Pixels[3] != p {
		t.Fatal("incorrect snapshot", c)
	}
}

func TestFit(t *testing.T) {
	red := Pixel{R: 255, A: 255}
	clearBlue := Pixel{B: 255}
	src := Canvas{3, 1, []Pixel{red, clearBlue, red}}
	got := src.Fit(2, 0)
	want := Pixel{R: 255, A: 170}
	if got.Width != 2 || got.Height != 1 || got.Pixels[0] != want || got.Pixels[1] != want {
		t.Fatalf("non-integral downscale should ignore transparent blue: %+v", got)
	}
	for _, tt := range [][4]int{{0, 0, 160, 90}, {80, 60, 80, 45}, {100, 45, 80, 45}, {320, 200, 160, 90}} {
		got := New(160, 90).Fit(tt[0], tt[1])
		if got.Width != tt[2] || got.Height != tt[3] {
			t.Errorf("Fit(%d,%d) = %dx%d", tt[0], tt[1], got.Width, got.Height)
		}
	}
}

func TestRender(t *testing.T) {
	c := Canvas{2, 1, []Pixel{{R: 255, A: 128}, {A: 255}}}
	blue := Pixel{B: 255, A: 255}
	got := c.Render(2, &blue)
	if got.Width != 4 || got.Height != 2 {
		t.Fatalf("size = %dx%d", got.Width, got.Height)
	}
	for i, p := range got.Pixels {
		want := Pixel{A: 255}
		if i%4 < 2 {
			want = Pixel{R: 128, B: 127, A: 255}
		}
		if p != want {
			t.Errorf("pixel %d = %+v, want %+v", i, p, want)
		}
	}
}

func TestCheckSize(t *testing.T) {
	for _, dims := range [][4]int{{0, 1, 1, 1}, {1, -1, 1, 1}, {1, 1, 0, 1}, {1, 1, 1, 0}, {math.MaxInt, 3, 1, 1}, {1, 1, 1, math.MaxInt}} {
		if CheckSize(dims[0], dims[1], dims[2], dims[3]) == nil {
			t.Errorf("accepted invalid dimensions %v", dims)
		}
	}
}
