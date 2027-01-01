package main

import (
	"math"

	"ekaki/internal/canvas"
)

const (
	width  = 480
	height = 240
	aa     = 2
)

type vertex struct{ x, y, z, u, v, light float64 }

type raster struct {
	texture, dst canvas.Canvas
	depth        []float64
}

func newRaster(texture canvas.Canvas) raster {
	dst := canvas.New(width*aa, height*aa)
	return raster{texture, dst, make([]float64, len(dst.Pixels))}
}

// Tessellate in texture space. The z buffer resolves the flanks and fin
// edges when the tail swings behind the trunk.
func (r raster) draw(surface func(int, int) vertex) {
	const step = 4
	a, b := make([]vertex, r.texture.Width/step+1), make([]vertex, r.texture.Width/step+1)
	for y := 0; y <= r.texture.Height; y += step {
		for i := range b {
			b[i] = surface(i*step, y)
			if y > 0 && i > 0 {
				r.triangle(a[i-1], a[i], b[i-1])
				r.triangle(a[i], b[i-1], b[i])
			}
		}
		a, b = b, a
	}
}

func (r raster) triangle(a, b, c vertex) {
	bx, by, cx, cy := b.x-a.x, b.y-a.y, c.x-a.x, c.y-a.y
	det := bx*cy - by*cx
	if math.Abs(det) < 1e-6 {
		return
	}
	x0, x1 := max(0, int(min(a.x, b.x, c.x))), min(r.dst.Width-1, int(max(a.x, b.x, c.x)))
	y0, y1 := max(0, int(min(a.y, b.y, c.y))), min(r.dst.Height-1, int(max(a.y, b.y, c.y)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx, dy := float64(x)+.5-a.x, float64(y)+.5-a.y
			j, k := (dx*cy-dy*cx)/det, (dy*bx-dx*by)/det
			i := 1 - j - k
			if min(i, j, k) < -1e-8 {
				continue
			}
			idx := y*r.dst.Width + x
			z := i*a.z + j*b.z + k*c.z + 1040
			if z <= r.depth[idx] {
				continue
			}
			u, v := i*a.u+j*b.u+k*c.u, i*a.v+j*b.v+k*c.v
			col := r.sample(u-.5, v-.5, i*a.light+j*b.light+k*c.light)
			if col.A < 8 {
				continue
			}
			r.dst.Pixels[idx] = col
			r.depth[idx] = z
		}
	}
}

// Filter the scale rows in premultiplied alpha. Nearest-neighbour samples
// shimmer as each fine scale moves across the pixel grid.
func (r raster) sample(u, v, light float64) canvas.Pixel {
	x, y := int(u), int(v)
	w := r.texture.Width
	if u < 0 || v < 0 || x+1 >= w || y+1 >= r.texture.Height {
		return canvas.Pixel{}
	}
	p := r.texture.Pixels[y*w+x:]
	a, b, c, d := p[0], p[1], p[w], p[w+1]
	f, g := u-float64(x), v-float64(y)
	wa, wb := (1-f)*(1-g)*float64(a.A), f*(1-g)*float64(b.A)
	wc, wd := (1-f)*g*float64(c.A), f*g*float64(d.A)
	alpha := wa + wb + wc + wd
	if alpha == 0 {
		return canvas.Pixel{}
	}
	channel := func(a, b, c, d uint8) uint8 {
		sum := wa*float64(a) + wb*float64(b) + wc*float64(c) + wd*float64(d)
		return uint8(min(255, sum*light/alpha+.5))
	}
	return canvas.Pixel{R: channel(a.R, b.R, c.R, d.R), G: channel(a.G, b.G, c.G, d.G), B: channel(a.B, b.B, c.B, d.B), A: uint8(alpha + .5)}
}
