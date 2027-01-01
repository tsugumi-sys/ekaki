package main

import (
	"math"

	"ekaki/internal/canvas"
)

// Work at twice the pixel grid for subpixel motion of the thin tentacles.
// A shared depth buffer lets a club pass behind the fish as its mate closes.
const samples = 2
const stride = width * samples
const farPlane = -1000

type vertex struct{ p, rgb vec }
type screen struct {
	pixels []canvas.Pixel
	depth  []float64
}

func newScreen() screen {
	s := screen{make([]canvas.Pixel, stride*height*samples), make([]float64, stride*height*samples)}
	for i := range s.depth {
		s.depth[i] = farPlane
	}
	return s
}

func colorAt(img canvas.Canvas, x, y int) vec {
	p := img.Pixels[y*img.Width+x]
	return vec{float64(p.R), float64(p.G), float64(p.B)}
}

func channel(x float64) uint8 { return uint8(min(255, max(0, x+.5))) }
func pixel(c vec) canvas.Pixel {
	return canvas.Pixel{R: channel(c.x), G: channel(c.y), B: channel(c.z), A: 255}
}

// Sample the pigment in the approved keyframes as a texture on the skin.
func texture(img canvas.Canvas, p vec) vec {
	x, y := int(p.x), int(p.y)
	u, v := p.x-float64(x), p.y-float64(y)
	a := colorAt(img, x, y).blend(colorAt(img, x+1, y), u)
	b := colorAt(img, x, y+1).blend(colorAt(img, x+1, y+1), u)
	return a.blend(b, v)
}

func (s screen) triangle(a, b, c vertex) {
	u, v := b.p.sub(a.p), c.p.sub(a.p)
	det := u.x*v.y - u.y*v.x
	if math.Abs(det) < 1e-8 {
		return
	}
	x0 := max(0, int(math.Ceil(min(a.p.x, b.p.x, c.p.x))))
	x1 := min(stride-1, int(max(a.p.x, b.p.x, c.p.x)))
	y0 := max(0, int(math.Ceil(min(a.p.y, b.p.y, c.p.y))))
	y1 := min(height*samples-1, int(max(a.p.y, b.p.y, c.p.y)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx, dy := float64(x)-a.p.x, float64(y)-a.p.y
			j, k := (dx*v.y-dy*v.x)/det, (u.x*dy-u.y*dx)/det
			if j < -1e-8 || k < -1e-8 || j+k > 1.00000001 {
				continue
			}
			z := a.p.z + u.z*j + v.z*k
			i := y*stride + x
			if z > s.depth[i] {
				s.depth[i] = z
				s.pixels[i] = pixel(a.rgb.mul(1 - j - k).add(b.rgb.mul(j)).add(c.rgb.mul(k)))
			}
		}
	}
}

// Sample a parametric surface, keeping just two rows of its mesh.
func (s screen) surface(n, m int, fn func(u, v float64) vertex) {
	last, row := make([]vertex, m+1), make([]vertex, m+1)
	for i := 0; i <= n; i++ {
		for j := 0; j <= m; j++ {
			next := fn(float64(i)/float64(n), float64(j)/float64(m))
			next.p.x = (next.p.x+.5)*samples - .5
			next.p.y = (next.p.y+.5)*samples - .5
			row[j] = next
			if i > 0 && j > 0 {
				s.triangle(last[j-1], last[j], row[j-1])
				s.triangle(row[j-1], last[j], row[j])
			}
		}
		last, row = row, last
	}
}

// A rounded tube following a three-dimensional centreline. Cross sections
// are perpendicular to its projected tangent and may taper along its length.
func (s screen) tube(n int, curve func(float64) vec, radius func(float64) float64, paint func(float64, float64) vec) {
	var p, normal vec
	var r float64
	s.surface(n, 10, func(u, v float64) vertex {
		if v == 0 {
			p, r = curve(u), radius(u)
			d := curve(min(1, u+.005)).sub(curve(max(0, u-.005)))
			normal = vec{-d.y, d.x, 0}.mul(1 / max(.001, math.Hypot(d.x, d.y)))
		}
		b := 2*v - 1
		q := p.add(normal.mul(b * r))
		q.z += r * math.Sqrt(1-b*b)
		return vertex{q, paint(u, b)}
	})
}

func bezier(a, b, c, d vec, u float64) vec {
	v := 1 - u
	return a.mul(v * v * v).add(b.mul(3 * v * v * u)).add(c.mul(3 * v * u * u)).add(d.mul(u * u * u))
}

func (s screen) finish(bg canvas.Canvas) canvas.Canvas {
	for y := range height {
		for x := range width {
			i := 2*y*stride + 2*x
			if s.depth[i]+s.depth[i+1]+s.depth[i+stride]+s.depth[i+stride+1] == 4*farPlane {
				continue
			}
			base := bg.Pixels[y*width+x]
			var r, g, b int
			for _, p := range [...]int{i, i + 1, i + stride, i + stride + 1} {
				c := s.pixels[p]
				if s.depth[p] == farPlane {
					c = base
				}
				r += int(c.R)
				g += int(c.G)
				b += int(c.B)
			}
			bg.Pixels[y*width+x] = canvas.Pixel{R: uint8((r + 2) / 4), G: uint8((g + 2) / 4), B: uint8((b + 2) / 4), A: 255}
		}
	}
	return bg
}
