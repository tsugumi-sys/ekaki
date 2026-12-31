package main

import (
	"math"

	"ekaki/internal/canvas"
)

func clamp(t float64) float64      { return max(0, min(1, t)) }
func square(t float64) float64     { return t * t }
func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func smooth(lo, hi, t float64) float64 {
	f := clamp((t - lo) / (hi - lo))
	return f * f * (3 - 2*f)
}
func glow(t float64) float64 { return 1 / (1 + t*t) }

type rgb struct{ r, g, b float64 }

func (c rgb) add(d rgb) rgb            { return rgb{c.r + d.r, c.g + d.g, c.b + d.b} }
func (c rgb) mul(f float64) rgb        { return rgb{c.r * f, c.g * f, c.b * f} }
func (c rgb) mix(d rgb, f float64) rgb { return c.mul(1 - f).add(d.mul(f)) }
func (c rgb) pixel() canvas.Pixel {
	channel := func(x float64) uint8 { return uint8(max(0, min(255, x+.5))) }
	return canvas.Pixel{R: channel(c.r), G: channel(c.g), B: channel(c.b), A: 255}
}
func sample(img canvas.Canvas, x, y float64) rgb {
	if x < 0 || y < 0 || x >= float64(img.Width-1) || y >= float64(img.Height-1) {
		return rgb{}
	}
	a, b := int(x), int(y)
	get := func(i int) rgb {
		p := img.Pixels[i]
		return rgb{float64(p.R), float64(p.G), float64(p.B)}
	}
	u, v := x-float64(a), y-float64(b)
	i := b*img.Width + a
	j := i + img.Width
	return get(i).mix(get(i+1), u).mix(get(j).mix(get(j+1), u), v)
}

// Coordinate-based noise keeps condensation and light on the same part
// of a surface when the object moves.
func hash(x, y int) float64 {
	n := uint32(x)*0x1f1f1f1f + uint32(y)*0xabc98389
	n = (n ^ (n >> 16)) * 0x7feb352d
	n = (n ^ (n >> 15)) * 0x846ca68b
	return float64(n^(n>>16)) / 4294967296
}
func noise(x, y float64) float64 {
	a, b := int(math.Floor(x)), int(math.Floor(y))
	u, v := smooth(0, 1, x-float64(a)), smooth(0, 1, y-float64(b))
	return lerp(lerp(hash(a, b), hash(a+1, b), u), lerp(hash(a, b+1), hash(a+1, b+1), u), v)
}
