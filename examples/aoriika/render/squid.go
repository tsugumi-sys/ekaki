package main

import (
	"math"

	"ekaki/internal/canvas"
)

func dome(x float64) float64 { return math.Sqrt(max(0, 1-x*x)) }

// Keep the head and arm lengths independent of the rounder mantle.
func mantleX(x float64) float64 { return 12 + .84*(x-12) }

// Each fin carries a travelling wave, with the trailing edge lagging its
// root. Rolling that edge in depth changes its projected width and glint.
func (s screen) fins(q shot) {
	for _, side := range []float64{-1, 1} {
		s.surface(170, 44, func(u, v float64) vertex {
			x := 15 + 150*u
			phase := tau*(1.52*u-.53*q.t-.075*v) + side*1.22
			curl := math.Sin(phase)
			w := (23 + 23*ease(0, .30, u) - 3*ease(.70, .96, u)) * dome(max(0, (u-.73)/.27))
			w += 7 * curl * ease(0, .18, u) * ease(1, .80, u)
			y := side * w * v
			z := (-9 + 12*v*v*math.Cos(phase)) * (1 - ease(.86, 1, u))
			edge := ease(.78, 1, v)
			c := vec{62, 153, 159}.blend(vec{6, 71, 111}, ease(.06, .88, v))
			c = c.add(vec{20, 55, 49}.mul(edge + .45*curl*v))
			spark := math.Sin(x*.34+v*4) * math.Cos(v*24-u*7)
			c = c.blend(vec{102, 227, 227}, .94*ease(.87, 1, spark))
			c = c.blend(vec{255, 224, 137}, ease(.951, 1, v))
			return vertex{q.squid.at(mantleX(x), y, z), c}
		})
	}
}

// The third keyframe supplies the mantle pattern in an axial coordinate
// system from the eye line towards the back. The surface breathes around
// that axis independently of the projected size of the squid.
func (s screen) body(q shot, skin canvas.Canvas) {
	source := orient(vec{216, 112, 0}, .543, 1)
	s.fins(q)
	s.surface(210, 72, func(u, v float64) vertex {
		x := 12 + 144*u
		b := 2*v - 1
		texRadius := (17.3 + 6.6*math.Sin(math.Pi*u) - 3.2*u) * dome(max(0, (u-.82)/.18))
		r := (19 + 8*math.Sin(math.Pi*u) + 3*u) * dome(max(0, (u-.72)/.28))
		pulse := 1 + .016*math.Sin(4.6*q.t-u*2.8)
		c := texture(skin, source.at(x, texRadius*b*.92, 0))
		c = c.mul(.98 + .07*dome(b) + .035*math.Sin(u*9-2*q.t))
		c = c.blend(vec{235, 170, 75}, .08*q.aim)
		c = c.blend(vec{255, 230, 176}, .61*ease(.91, 1, math.Abs(b)))
		return vertex{q.squid.at(mantleX(x), r*b*pulse, 1+r*dome(b)*pulse), c}
	})
	s.surface(55, 60, func(u, v float64) vertex {
		x, b := -19+33*u, 2*v-1
		r := 12 + 5.4*math.Sin(math.Pi*u)
		c := texture(skin, source.at(x, r*b*.93, 0))
		return vertex{q.squid.at(x, b*r, 2+r*dome(b)), c}
	})
	// The visible eye sits proud of the mantle. Its highlight stays high
	// while the pupil swings slightly towards the prey.
	s.surface(27, 25, func(u, v float64) vertex {
		x, y := 2*u-1, (2*v-1)*dome(2*u-1)
		r := math.Hypot(x, y)
		c := vec{16, 87, 108}.blend(vec{246, 193, 74}, unit(.35-y))
		c = c.blend(vec{141, 222, 207}, ease(.87, .7, r))
		c = c.blend(vec{255, 244, 184}, ease(.73, .55, r))
		if math.Hypot(x+.09*q.aim, y*1.28) < .60 && y > -.16-.93*x*x {
			c = vec{8, 29, 47}
		}
		if math.Hypot(x+.34, y+.28) < .136 {
			c = vec{255, 255, 234}
		}
		return vertex{q.squid.at(8.6*x, 12.6+8*y, 12+8*dome(r)), c}
	})
}

// Carry the mantle's amber bands down the short arms. The pattern stays
// attached to the skin as the individual arms bend and fold together.
func armColor(u, v, phase float64) vec {
	band := math.Sin(13*u + 1.3*math.Sin(phase) + .45*v)
	tone := vec{153, 79, 34}.blend(vec{242, 193, 117}, ease(-.82, .94, band))
	c := vec{64, 66, 71}.blend(tone, dome(v))
	return c.blend(vec{255, 227, 170}, .46*ease(.4, 0, math.Abs(v-.36)))
}

// The eight arms align when stalking, then part for the feeding tentacles.
func (s screen) arms(q shot) {
	for i := range 8 {
		a := (float64(i) + .5) * tau / 8
		side, near := math.Cos(a), math.Sin(a)
		length := 54 + 7*math.Cos(3*a)
		relax := 1 - q.aim
		open := ease(fire-.10, hit, q.t)
		start := q.squid.at(-9, side*10, near*9)
		out := 25*relax + 17*open
		sway := (relax*4 + open*1.2) * math.Sin(3*q.t+2*a)
		endX := -10 - length + open*14 + 5*relax*math.Sin(2*q.t+a)
		endY := side*out + sway
		endZ := near * (4 + 10*open)
		a1 := q.squid.at(-27, side*9, near*11)
		a2 := q.squid.at(endX-9*relax, endY+relax*17*math.Sin(a+2.2*q.t)+open*side*6, endZ)
		end := q.squid.at(endX, endY, endZ)
		s.tube(48, func(u float64) vec {
			p := bezier(start, a1, a2, end, u)
			return p.add(q.squid.normal.mul(relax * 2 * math.Sin(7*u-2.6*q.t+a) * u))
		}, func(u float64) float64 {
			return q.squid.size * (.40 + 3.55*(1-u*u))
		}, func(u, v float64) vec {
			c := armColor(u, v, a).mul(.94 + .12*near)
			if u > .4 && v > .3 && math.Sin(73*u+3*a) > .52 {
				c = c.blend(vec{255, 232, 184}, .40)
			}
			return c
		})
	}
}

func (s screen) tentacles(q shot) {
	if q.reach == 0 {
		return
	}
	for _, side := range []float64{-1, 1} {
		root := q.squid.at(-11, side*2, side*2)
		// The far club runs behind the dorsal edge. The near one presses
		// into the silver side, with the stalk in front of the fish.
		shoulder := q.fish.at(4, side*7-2, side*11)
		end := q.squid.at(-39, side*3, side*2).blend(shoulder, q.reach)
		a := root.blend(end, .45).add(q.squid.normal.mul(side * 2.1))
		b := root.blend(end, .81).add(q.squid.normal.mul(side * 3.5))
		b.z += side * 12
		s.tube(110, func(u float64) vec { return bezier(root, a, b, end, u) },
			func(u float64) float64 {
				club := ease(.88, .98, u) * dome(max(0, (u-.98)/.02))
				return (1.45 + 2.15*club) * q.squid.size
			}, func(u, v float64) vec {
				c := vec{84, 124, 150}.blend(vec{255, 251, 233}, dome(v)*(.91+.15*v))
				if u > .92 && math.Abs(v) < .56 && math.Sin(u*230+v*4) > .46 {
					c = vec{255, 255, 244}
				}
				return c.mul(.97 + .09*side)
			})
	}
}
