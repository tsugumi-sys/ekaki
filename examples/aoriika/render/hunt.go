package main

import "math"

// The short arms trail separately, gather into a point while tracking,
// then peel apart as the two stalks pass between them.
func (r scene) crown(s screen, q shot, open float64) {
	r.drawCrown(s, q, open, pose{}, 0)
}

func (r scene) drawCrown(s screen, q shot, open float64, j pose, grip float64) {
	relax := 1 - q.aim
	for i := range 8 {
		a := tau * (float64(i) + .14) / 8
		near, side := math.Sincos(a)
		length := 72 + 9*math.Cos(3*a) - open*(11+3*near)
		curl := math.Sin(3*a - 3.6*q.t)
		start := q.squid.at(-12, 11*side, 9*near)
		p1 := q.squid.at(-33, 11*side, 13*near)
		p2 := q.squid.at(-length+6, side*(5+26*relax+22*open)+curl*relax*6, near*12)
		end := q.squid.at(-length, side*(1.4+20*relax+16*open)+curl*(relax*10+open*6), near*(4+open*9))
		if grip > 0 {
			// Pass four arms behind the lure and four in front. Spread
			// the tips along the flanks and curl them under the belly.
			x, z := 3+17*side, math.Copysign(1, near)
			p1 = p1.blend(q.squid.at(-29, 15*side, z*13), grip)
			p2 = p2.blend(j.at(x-5, -3, z*16), grip)
			end = end.blend(j.at(x-2+3*curl, 10+3*near, z*2), grip)
			if q.t > hookSet {
				slip := ease(hookSet, hooked, q.t)
				a1, a2, tip := liftedArm(q, j, start, side, near, curl)
				p1, p2, end = p1.blend(a1, slip), p2.blend(a2, slip), end.blend(tip, slip)
			}
		}
		s.tube(92, func(u float64) vec {
			bend := math.Sin(u*8-3*q.t+a) * u * u * (relax*4 + open*1.9)
			return bezier(start, p1, p2, end, u).add(q.squid.normal.mul(bend * (1 - grip)))
		}, func(u float64) float64 {
			return q.squid.size * (.24 + 5.45*(1-u)*(.95+.82*u))
		}, func(u, v float64) vec {
			// Sample the transition from the speckled skin of the head
			// into a narrow streak of bronze along each tapering arm.
			c := texture(r.squid, vec{810 - 151*u + 12*v, 375 + 100*u - 18*v + 7*near, 0})
			c = c.blend(vec{226, 196, 151}, .52*ease(.32, .92, math.Abs(v)))
			c = c.add(vec{68, 85, 108}.mul(.61 * ease(.34, .03, math.Abs(v-.49+.11*curl))))
			c = c.mul((.76 + .34*dome(v)) * (.86 + .16*near))
			if u > .38 && v*side > .36 && math.Sin(95*u+3*a) > .55 {
				c = c.blend(vec{255, 239, 213}, .77)
			}
			return c
		})
	}
}

func (s screen) strike(q shot) {
	if q.reach == 0 {
		return
	}
	for _, side := range []float64{-1, 1} {
		// The far club disappears behind the fish and the near club
		// curls around its flank just behind the gill cover.
		end := q.fish.at(6-3*side, 7*side-3, side*12)
		s.feedingArm(q.squid, side, end, q.t-hit)
	}
}

func (s screen) feedingArm(p pose, side float64, end vec, elapsed float64) {
	root := p.at(-13, side*2, side*2)
	spring := math.Sin(elapsed*22) * ease(.48, 0, elapsed)
	sag := 3.7 * ease(0, .42, elapsed)
	a := root.blend(end, .37).add(p.normal.mul(2.6*side + 3*spring + sag))
	b := root.blend(end, .83).add(p.normal.mul(3.5*side - 6*spring + sag))
	b.z += 12 * side
	s.tube(200, func(u float64) vec {
		return bezier(root, a, b, end, u)
	}, func(u float64) float64 {
		club := ease(.863, .974, u) * dome(max(0, (u-.975)/.025))
		return p.size * (1.46 + .83*ease(.53, .17, u) + 2.73*club)
	}, func(u, v float64) vec {
		c := vec{65, 99, 134}.blend(vec{245, 238, 232}, dome(v)*(.82+.15*v))
		c = c.add(vec{46, 63, 77}.mul(ease(.45, .03, math.Abs(v-.42))))
		if u > .9 {
			c = c.blend(vec{245, 233, 216}, .53)
			d := math.Hypot(2*math.Abs(v)-.72, math.Sin(u*164+v*2))
			c = c.mul(1 - .28*ease(.72, .19, d))
		}
		return c.mul(.96 + side*.08)
	})
}

func (r scene) aji(s screen, q shot) {
	tail := q.spine(61)
	beat := q.flex(1.5)
	for _, side := range []float64{-1, 1} {
		s.surface(45, 19, func(u, v float64) vertex {
			x := (19*u+v*7*(1-u))*(1-.27*beat*beat) - 2
			y := side*(14*u+(1-v)*(2*(1-u)+2.6*math.Sin(math.Pi*u))) + 4*u*beat
			p := tail.add(q.fish.at(x, y, 7*u*beat).sub(q.fish.origin))
			c := vec{101, 95, 36}.blend(vec{243, 213, 77}, .26+.52*v+.19*math.Sin(21*v+3*u))
			return vertex{p, c.mul(1 - .17*side)}
		})
		s.surface(73, 13, func(u, v float64) vertex {
			x := u*47 + v*9
			h := 4 + 3*ease(.25, 0, u)
			if side > 0 {
				h *= .73
			}
			y := side*((11-5*u)+h*v*(1-u)) - 2.3
			p := q.spine(x).add(q.fish.at(0, y, -3).sub(q.fish.origin))
			c := vec{31, 75, 100}.blend(vec{158, 190, 202}, .28+.21*math.Sin(u*113-3*v))
			return vertex{p, c}
		})
	}
	s.surface(154, 48, func(u, v float64) vertex {
		x, b := u*84, 2*v-1
		rad := 1.16 + 10.8*math.Pow(max(0, math.Sin(math.Pi*u)), .78)*(1.45-1.09*u)
		y := rad*b - 2.3*math.Sin(math.Pi*u)
		p := q.spine(x - 23).add(q.fish.at(0, y, rad*.67*dome(b)).sub(q.fish.origin))
		// Avoid the tentacles in the sample by repeating a strip of
		// scales over the contact area. The head has its own UVs.
		sx := 51 + 370*u
		if sx > 185 {
			sx = 357 + 63*(sx-185)/236
		}
		sy := 852 + rad*3.72*b
		if sx > 350 {
			sy = 849 + rad*1.47*b
		}
		c := texture(r.squid, vec{sx, sy, 0})
		c = c.blend(vec{24, 56, 66}, .54*ease(-.34, -1, b))
		c = c.blend(vec{223, 238, 237}, .55*ease(.22, .86, b))
		if u > .28 {
			line := .09 - .43*ease(.48, .1, u)
			c = c.add(vec{58, 52, 32}.mul(ease(.15, 0, math.Abs(b-line))))
			c = c.add(vec{19, 31, 43}.mul(ease(.50, .94, math.Cos(194*u+4*b)) * dome(b)))
		}
		c = c.mul(1.09 + .12*q.flex(u)*math.Sin(math.Pi*u))
		return vertex{p, c}
	})
	s.surface(26, 28, func(u, v float64) vertex {
		x, y := 2*u-1, (2*v-1)*dome(2*u-1)
		c := texture(r.squid, vec{101 + 17*x, 845 + 17*y, 0})
		c = c.blend(vec{236, 248, 252}, ease(.22, .03, math.Hypot(x+.3, y+.29)))
		return vertex{q.fish.at(-11.5+3.97*x, -2.4+3.97*y, 7+1.8*dome(math.Hypot(x, y))), c}
	})
}
