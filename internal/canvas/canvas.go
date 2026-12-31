// Package canvas stores pixels with straight (non-premultiplied) alpha.
package canvas

import (
	"fmt"
	"image"
	"image/color"
)

type Pixel = color.NRGBA

type Canvas struct {
	Width, Height int
	Pixels        []Pixel
}

// CheckSize bounds in-memory pixel storage, including frames and scaling.
// Divide before multiplying to avoid integer overflow on malformed input.
func CheckSize(width, height, frames, scale int) error {
	const maxPixels = 64 << 20
	if width <= 0 || height <= 0 || frames <= 0 || scale <= 0 {
		return fmt.Errorf("width, height, frame count and scale must be positive")
	}
	if width > maxPixels/height/frames/scale/scale {
		return fmt.Errorf("animation exceeds %d pixels in memory", maxPixels)
	}
	return nil
}

func New(width, height int) Canvas {
	return Canvas{width, height, make([]Pixel, width*height)}
}

func FromImage(src image.Image) Canvas {
	b := src.Bounds()
	c := New(b.Dx(), b.Dy())
	// GIF playback snapshots an NRGBA screen for every frame. Avoid
	// converting millions of matching pixels through color.Color.
	if screen, ok := src.(*image.NRGBA); ok {
		for y := range c.Height {
			for x := range c.Width {
				c.Pixels[y*c.Width+x] = screen.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			}
		}
		return c
	}
	for i := range c.Pixels {
		p := src.At(b.Min.X+i%c.Width, b.Min.Y+i/c.Width)
		c.Pixels[i] = color.NRGBAModel.Convert(p).(Pixel)
	}
	return c
}

func (c Canvas) ColorModel() color.Model { return color.NRGBAModel }
func (c Canvas) Bounds() image.Rectangle { return image.Rect(0, 0, c.Width, c.Height) }
func (c Canvas) At(x, y int) color.Color {
	if !image.Pt(x, y).In(c.Bounds()) {
		return Pixel{}
	}
	return c.Pixels[y*c.Width+x]
}

// Over composites p over an opaque background.
func Over(p, bg Pixel) Pixel {
	if p.A == 255 {
		return p
	}
	a := int(p.A)
	mix := func(f, b uint8) uint8 {
		return uint8((int(f)*a + int(b)*(255-a) + 127) / 255)
	}
	return Pixel{R: mix(p.R, bg.R), G: mix(p.G, bg.G), B: mix(p.B, bg.B), A: 255}
}

// Render expands pixels into solid squares and optionally flattens alpha.
func (c Canvas) Render(scale int, bg *Pixel) Canvas {
	if scale == 1 && bg == nil {
		return c
	}
	dst := New(c.Width*scale, c.Height*scale)
	for y := range dst.Height {
		for x := range dst.Width {
			p := c.Pixels[y/scale*c.Width+x/scale]
			if bg != nil {
				p = Over(p, *bg)
			}
			dst.Pixels[y*dst.Width+x] = p
		}
	}
	return dst
}
