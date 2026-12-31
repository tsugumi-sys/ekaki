package main

import (
	"math"

	"ekaki/internal/canvas"
)

type renderer struct {
	material, label canvas.Canvas
}

func (r renderer) frame(s scene) canvas.Canvas {
	img := canvas.New(1536, 1024)
	for y := range img.Height {
		for x := range img.Width {
			var c rgb
			// Four subpixel samples along the edges and inside the objects.
			for _, dy := range [...]float64{-.25, .25} {
				for _, dx := range [...]float64{-.25, .25} {
					c = c.add(r.shade(s, float64(x)+dx, float64(y)+dy))
				}
			}
			img.Pixels[y*img.Width+x] = c.mul(.25).pixel()
		}
	}
	return img
}

func (r renderer) shade(s scene, x, y float64) rgb {
	var c rgb
	b := s.lip.local(x, y)
	if b.x >= -875 && b.x < 19 && math.Abs(b.y) < 119 && !(b.x > -147 && b.y > 60) {
		c = r.bottle(s, b, y)
	}
	if len(s.trail) > 0 {
		c = s.trail.shade(x, y, s.time, c)
	} else if s.flow > 0 && y >= s.jet.start.y-36 && y <= s.top+35 {
		c = s.jet.shade(x, y, c)
	}
	if d := s.drop; d.radius > 0 && math.Abs(x-d.x) < d.radius {
		u, v := (x-d.x)/d.radius, (y-d.y)/(d.radius*1.25)
		if u*u+v*v < 1 {
			c = rgb{234, 157, 40}.add(rgb{95, 117, 152}.mul(glow((u+.48)*6) + glow((v-.74)*8)))
		}
	}
	g := s.rim.local(x, y)
	g.x /= s.zoom
	g.y /= s.zoom
	if math.Abs(g.x) < 129 && g.y > -35 && g.y < base+24 {
		return r.glass(s, g, x, y, c)
	}
	return c
}

// Use one ballistic curve on both sides of the rim. The flow rate is
// constant along it, so the accelerating jet gets narrower (Q = A v).
func (j jet) shade(x, y float64, bg rgb) rgb {
	dx, dy := x-j.start.x, y-j.start.y
	if dx < -6 || dx > 350 || dy < -33 {
		return bg
	}
	// Project the sample onto the curved centreline. Using a tangent
	// taken at the same screen Y would flare the upper edge at the lip.
	t := j.travel(max(0, dy))
	if math.Abs(dx-j.vx*t) > 90 {
		return bg
	}
	for range 4 {
		center := j.position(t)
		vy := j.vy + gravity*t
		ex, ey := center.x-x, center.y-y
		dt := (ex*j.vx + ey*vy) / (j.vx*j.vx + vy*vy + gravity*ey)
		t = max(0, t-dt)
	}
	center := j.position(t)
	radius := j.radius(t)
	distance := math.Hypot(x-center.x, y-center.y)
	dist := math.Copysign(distance, x-center.x)
	if distance > radius {
		return bg
	}
	u := dist / radius
	edge := smooth(0, 1.6, radius-distance) * smooth(-4, 1, dx)
	return bg.mix(beerLight(u, t, noise(x/1.6, y/1.6)), edge)
}

func beerLight(u, t, fine float64) rgb {
	ripple := noise(u*4, t*180) - .5
	v := u + .22*ripple
	spec := glow((v+.72)/.08) + .9*glow((v-.86)/.055) + .42*glow((v-.15)/.14)
	c := rgb{181, 100, 13}.mix(rgb{255, 209, 95}, .48+.26*math.Abs(u)+.55*ripple)
	c = c.add(rgb{137, 129, 173}.mul(spec + smooth(.72, .96, fine)))
	return c
}
