package main

import (
	"math"

	"ekaki/internal/canvas"
)

// The fish is already in the shot. A single kick leads into a coast
// with declining speed, then the tentacles take up the slack.
func glide(t float64) pose {
	u := unit(t / hit)
	travel := u * (1.8 - .8*u)
	tension := ease(hit+.04, hit+.44, t)
	shoulder := vec{191 - 92*travel + 4*tension, 182 + 13*travel - 3*tension, 0}
	return orient(shoulder, .17-.06*travel-.12*tension, .52)
}

// Pass each short impulse down the spine. In the quiet interval between
// the initial stroke and the startle at contact the tail trails freely.
func (q shot) flex(k float64) float64 {
	stroke := func(start, duration float64) float64 {
		u := unit((q.t - start - .10*k) / duration)
		return math.Sin(tau*u) * math.Sin(math.Pi*u)
	}
	return stroke(-.12, .58) + 1.2*stroke(hit-.03, .32)
}

func (q shot) spine(x float64) vec {
	k := unit(x / 61)
	bend := k * k * q.flex(k)
	return q.fish.at(x-2.2*bend*bend, bend*4.2, 8*bend)
}

func (s screen) mackerel(q shot, skin canvas.Canvas) {
	source := orient(vec{134, 207, 0}, .17, 1)
	// The two lobes turn a little later than the tail stock.
	tail := q.spine(61)
	beat := q.flex(1.5)
	for _, side := range []float64{-1, 1} {
		s.surface(30, 12, func(u, v float64) vertex {
			x := (u*16+v*7*(1-u))*(1-.32*beat*beat) - 2
			y := side*(12*u+(1-v)*(2*(1-u)+2.6*math.Sin(math.Pi*u))) + 4*u*beat
			p := tail.add(q.fish.at(x, y, 7*u*beat).sub(q.fish.origin))
			c := vec{203, 137, 29}.blend(vec{255, 235, 97}, .9*v+.09*math.Sin(u*18))
			return vertex{p, c}
		})
		// Dorsal and ventral fins, kept behind the flank.
		s.surface(50, 10, func(u, v float64) vertex {
			x := u*46 + v*10
			y := side*((10-5*u)+(5-2*u)*v*(1-u)) - 3.2
			p := q.spine(x).add(q.fish.at(0, y, -2).sub(q.fish.origin))
			c := vec{21, 78, 100}.blend(vec{128, 197, 202}, .4+.24*math.Sin(63*u-3*v))
			return vertex{p, c}
		})
	}
	s.surface(140, 44, func(u, v float64) vertex {
		x := 84 * u
		r := 1.1 + 11.1*math.Pow(max(0, math.Sin(math.Pi*u)), .79)*(1.44-1.12*u)
		y := r*(2*v-1) - 3.45*math.Sin(math.Pi*u)
		z := r * .65 * dome(2*v-1)
		p := q.spine(x - 23).add(q.fish.at(0, y, z).sub(q.fish.origin))
		c := texture(skin, source.at(x, y*.94, 0))
		c = c.mul(1 + .08*q.flex(u)*math.Sin(math.Pi*u))
		return vertex{p, c}
	})
	// Keep the pupil and reflective rim legible between tail beats.
	s.surface(15, 15, func(u, v float64) vertex {
		x, y := 2*u-1, (2*v-1)*dome(2*u-1)
		c := vec{10, 26, 36}.blend(vec{255, 219, 131}, ease(.58, .79, math.Hypot(x, y)))
		if math.Hypot(x+.28, y+.34) < .24 {
			c = vec{255, 253, 222}
		}
		return vertex{q.fish.at(-14+3.55*x, -2+3.55*y, 7), c}
	})
}
