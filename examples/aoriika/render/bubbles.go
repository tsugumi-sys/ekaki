package main

import (
	"math"

	"ekaki/internal/canvas"
)

// Stagger groups of small bubbles around a few larger ones. Each bubble
// forms near the bottom, drifts upward and dissolves before wrapping.
func bubbles(phase float64) canvas.Canvas {
	c := canvas.New(80, 144)
	for _, b := range []struct{ x, r, delay float64 }{
		{29, 1, .00}, {38, 5, .05}, {43, 2, .08}, {27, 2, .15},
		{57, 1, .19}, {46, 3, .23}, {40, 1, .26}, {19, 2, .29},
		{32, 6, .34}, {53, 2, .38}, {30, 1, .41}, {36, 2, .44},
		{51, 4, .53}, {55, 1, .57}, {24, 2, .61}, {39, 1, .63},
		{46, 2, .71}, {59, 3, .74}, {33, 4, .81}, {28, 1, .83},
		{42, 2, .85}, {55, 1, .93},
	} {
		u := math.Mod(phase+b.delay, 1)
		wave := tau * (1.7*u + 3*b.delay)
		x := b.x + 6*math.Sin(wave) + 2*math.Cos(2*wave)
		y := 135 - 126*u + 2*math.Sin(math.Pi*u)
		r := b.r * ease(0, .095, u) * ease(1, .9, u)
		if r >= .52 {
			bubble(c, x, y, r, 1+.08*math.Sin(wave*2))
		}
	}
	return c
}

// A cool lower reflection, a narrow rim and a broken highlight at the
// top left leave the centre clear, even with GIF's binary alpha.
func bubble(c canvas.Canvas, x, y, r, stretch float64) {
	margin := int(math.Ceil(r)) + 2
	for j := int(y) - margin; j <= int(y)+margin; j++ {
		for i := int(x) - margin; i <= int(x)+margin; i++ {
			dx, dy := (float64(i)-x)/stretch, (float64(j)-y)*stretch
			d := math.Hypot(dx, dy)
			if d > r+.3 {
				continue
			}
			var p canvas.Pixel
			switch {
			case math.Hypot(dx+.44*r, dy+.55*r) < .24*r+.56:
				p = canvas.Pixel{R: 242, G: 255, B: 255, A: 255}
			case d > r-.60:
				p = canvas.Pixel{R: 43, G: 132, B: 185, A: 210}
				if dy < -.20*r || dx > .48*r {
					p = canvas.Pixel{R: 127, G: 224, B: 250, A: 230}
				}
			case dy > .47*r && d > r-1.65:
				p = canvas.Pixel{R: 177, G: 245, B: 255, A: 204}
			case d > r-1.45 && dx+dy < 0:
				p = canvas.Pixel{R: 90, G: 188, B: 230, A: 146}
			default:
				continue
			}
			c.Pixels[j*c.Width+i] = p
		}
	}
}
