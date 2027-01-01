package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	"ekaki/internal/canvas"
	"ekaki/internal/codec/png"
)

// The background and the skin textures share the same illumination.
// The meshes determine the silhouettes, depths and motion at each instant.
func readReef(dir string) (scene, error) {
	load := func(name string) (canvas.Canvas, error) {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return canvas.Canvas{}, err
		}
		defer f.Close()
		a, err := png.Decode(f)
		if err != nil {
			return canvas.Canvas{}, err
		}
		c := a.Frames[0].Canvas
		if c.Width != 1536 || c.Height != 1024 {
			return canvas.Canvas{}, fmt.Errorf("%s: expected a 1536x1024 study", name)
		}
		return c, nil
	}
	plate, err := load("sea.png")
	if err != nil {
		return scene{}, err
	}
	skin, err := load("skin.png")
	if err != nil {
		return scene{}, err
	}
	return scene{sea: plate.Fit(stride, height*samples), squid: skin, realistic: true}, nil
}

// Frame the animals a little tighter and keep that scale throughout the shot.
func (r scene) dive(s screen, q shot) canvas.Canvas {
	for _, p := range []*pose{&q.squid, &q.fish} {
		p.origin = p.origin.sub(vec{188, 108, 0}).mul(1.2).add(vec{190, 124, 0})
		p.size *= 1.2
	}
	r.finWaves(s, q)
	r.mantle(s, q)
	r.crown(s, q, ease(fire-.08, hit+.04, q.t))
	r.aji(s, q)
	s.strike(q)
	// Resolve the light and textures onto the same pixel grid as the original.
	return r.ocean(s, q.t).Fit(width, height)
}

func (r scene) ocean(s screen, t float64) canvas.Canvas {
	c := canvas.Canvas{Width: stride, Height: height * samples, Pixels: s.pixels}
	phase := tau * t / period
	for i, p := range r.sea.Pixels {
		if s.depth[i] != farPlane {
			continue
		}
		x, y := float64(i%stride), float64(i/stride)
		if y < 210 && x < 430 {
			// Slowly varying light in the sunbeams and reflections at the surface.
			h := ease(210, 10, y) * ease(430, 80, x)
			w := math.Sin(.067*x-.05*y+phase*2) + .47*math.Sin(.139*x-.095*y-3*phase)
			w += 1.3 * ease(68, 0, y) * math.Sin(x*.079+y*.28+4*phase)
			p = pixel(colorAt(r.sea, int(x), int(y)).mul(1 + .092*w*h))
		}
		c.Pixels[i] = p
	}
	// Fine suspended particles follow a slow eddy, behind the animals.
	for j := range 138 {
		a := float64(j) * 2.4
		x := (j*233 + int(11*math.Sin(phase+a)) + stride) % stride
		y := (j*97 + int(8*math.Cos(phase+a*.7)) + c.Height) % c.Height
		i := y*stride + x
		if s.depth[i] == farPlane {
			k := .12 + .09*math.Sin(a+phase*2)
			c.Pixels[i] = pixel(colorAt(c, x, y).blend(vec{161, 228, 243}, k))
		}
	}
	return c
}

// Keep the tiny iridescent flecks locked to local skin coordinates. Each
// cell has an irregularly positioned highlight with its own brightness.
func flecks(x, y float64) float64 {
	ax, ay := math.Floor(x), math.Floor(y)
	h := math.Sin(ax*125.3+ay*53.87) * 471.321
	dx, dy := x-ax-.5-.29*math.Sin(13*h), y-ay-.5-.32*math.Cos(9*h)
	return ease(.036, 0, dx*dx+dy*dy) * unit(.56+math.Sin(h))
}

const finRate = .62

func (r scene) finWaves(s screen, q shot) {
	for _, side := range []float64{-1, 1} {
		s.surface(272, 92, func(u, v float64) vertex {
			phase := tau*(1.78*u-finRate*q.t-.16*v) + side*.61
			wave, roll := math.Sincos(phase)
			falloff := dome(max(0, (u-.70)/.30))
			fan := (18 + 34*dome((u-.51)/.53)) * falloff
			bend := ease(0, .27, u) * ease(1, .81, u)
			w := fan * (1 + .17*wave*bend*v)
			x := 12 + 125*u - 5*v*v*ease(.3, 0, u)
			z := (-10 + (5+15*roll)*v*v*bend) * falloff
			p := q.squid.at(x, side*w*v, z)
			light := .58 + .20*side*wave + .22*roll
			// Thin translucent tissue over the local colour of the water.
			i, j := int(p.x*samples), int(p.y*samples)
			water := colorAt(r.sea, min(stride-1, max(0, i)), min(r.sea.Height-1, max(0, j)))
			fold := ease(.61, 1, roll) * v * v
			c := water.blend(vec{185, 160, 132}, .14+.22*light+.05*math.Sin(21*v+6*u))
			c = c.add(vec{59, 75, 92}.mul(.12 + .35*light + 1.06*fold))
			c = c.add(vec{9, 15, 21}.mul(math.Sin(228*u-7*v) * fold))
			dots := flecks(34*u+1.2*side, 13*v+3*u)
			c = c.blend(vec{76, 219, 249}, dots*(.43+.72*light))
			c = c.add(vec{27, 23, 19}.mul(.7 * flecks(77*u, 26*v)))
			c = c.blend(vec{250, 216, 155}, ease(.957, 1, v)*(.62+.32*light))
			return vertex{p, c}
		})
	}
}

func (r scene) mantle(s screen, q shot) {
	// Texture coordinates run from the eye down the ridge of the mantle.
	uv := orient(vec{902, 350, 0}, .455, 1)
	s.surface(295, 124, func(u, v float64) vertex {
		b := 2*v - 1
		root := ease(.21, 0, u)
		x := 12 + 125*u + root*(4.5*b-3*b*b)
		envelope := dome(max(0, (u-.71)/.29))
		rad := (18 + 7.3*math.Sin(math.Pi*u) + 2*u) * envelope
		rad *= 1 + .019*math.Sin(4.6*q.t-3*u)
		p := q.squid.at(x, b*rad, 1+rad*dome(b))
		sx := 68 + 573*u + root*(23*b-16*b*b)
		sy := (76+24*math.Sin(math.Pi*u))*b*dome(max(0, (u-.69)/.31)) + 10*u
		c := texture(r.squid, uv.at(sx, sy, 0))
		// A moving caustic crosses the raised, wet dorsal ridge.
		sheen := .5 + .5*math.Sin(10*u-2.45*q.t+1.7*b)
		edge := ease(.68, 1, math.Abs(b))
		c = c.mul(.97 + .14*sheen - .06*q.aim)
		c = c.blend(vec{191, 225, 221}, .34*edge)
		c = c.add(vec{79, 102, 114}.mul(ease(.24, 0, math.Abs(b+.48+.1*sheen)) * sheen))
		c = c.add(vec{65, 165, 175}.mul(flecks(33*u, 9*b) * .66))
		c = c.blend(vec{246, 222, 191}, ease(.027, 0, u)*.82)
		return vertex{p, c}
	})
	s.surface(108, 91, func(u, v float64) vertex {
		b := 2*v - 1
		rad := 12.6 + 5.2*math.Sin(math.Pi*u)
		p := q.squid.at(-25+44*u, rad*b, 1+rad*dome(b))
		c := texture(r.squid, uv.at(-111+168*u, rad*4.25*b, 0))
		return vertex{p, c}
	})
	// A separate convex cornea keeps the catchlight above the curved pupil.
	s.surface(57, 58, func(u, v float64) vertex {
		x, y := 2*u-1, (2*v-1)*dome(2*u-1)
		d := math.Hypot(x, y)
		c := texture(r.squid, uv.at(2+47*x+3*q.aim, 52+47*y, 0))
		c = c.mul(1.09 - .18*ease(.8, 1, d))
		c = c.blend(vec{243, 254, 255}, ease(.135, 0, math.Hypot(x+.26, y+.32)))
		return vertex{q.squid.at(x*9.6, 10.3+y*9, 13+9*dome(d)), c}
	})
}
