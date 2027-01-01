package main

import "math"

// Each control point stores the axial position, back and belly. The
// fullest part of the belly lies forward of the hump on the back.
func jigProfile(u float64) vec {
	waist := vec{-3, -6, 8.1}
	if u < .5 {
		return bezier(vec{-36, -3, -1.7}, vec{-25, -4.7, 5}, vec{-18, -3.1, 9.4}, waist, 2*u)
	}
	return bezier(waist, vec{10, -9.4, 7}, vec{19, -8.2, 0}, vec{36, -2.3, 2}, 2*u-1)
}

func (s screen) drawJig(j pose, t float64) {
	// Small tow eye at the tapered nose. The fishing line is omitted.
	s.tube(24, func(u float64) vec {
		return j.at(-36.5+1.45*math.Cos(tau*u), -2.35+1.05*math.Sin(tau*u), 0)
	}, func(float64) float64 { return .62 }, silver)
	s.surface(146, 52, func(u, v float64) vertex {
		d := jigProfile(u)
		sn, cs := math.Sincos(tau * v)
		r := (d.z - d.y) * .5
		x, y := d.x, d.y+r*(1+sn)
		p := j.at(x, y, .73*r*cs)

		// Pink woven jacket, blue cheek, gold flash and violet chevrons.
		c := vec{237, 13, 112}.blend(vec{255, 119, 173}, ease(-.8, .56, sn))
		c = c.blend(vec{71, 50, 157}, ease(-11, -23, x)*ease(.78, .18, sn))
		stripe := y + 1 + 2.8*math.Sin(.109*x) - .045*x
		bars := math.Cos(.94*x + .88*math.Abs(stripe-4.2))
		c = c.blend(vec{74, 32, 135}, .87*ease(.28, .8, bars)*ease(.1, 2, stripe))
		c = c.blend(vec{255, 174, 46}, ease(2.05, .60, math.Abs(stripe))*ease(-29, -14, x)*ease(35, 18, x))
		c = c.blend(vec{255, 218, 209}, ease(32, 34, x))
		weave := math.Sin(4*x+3*y) * math.Cos(4*x-3*y)
		c = c.mul(.83 + .19*math.Abs(cs) - .1*sn + .11*weave)
		c = c.add(vec{49, 61, 70}.mul(ease(.2, 0, math.Abs(sn+.65))))
		return vertex{p, c}
	})
	// The weight rakes back under the throat, with two trim holes.
	s.surface(56, 30, func(u, v float64) vertex {
		x := -29 + 18*u + (10-6*u)*v
		y := 2 + u*3 + (11+u)*v
		d := math.Min(math.Hypot(x+17.1, y-10.1), math.Hypot(x+11.4, y-11.6))
		c := vec{116, 108, 118}.blend(vec{249, 232, 210}, .29+.22*math.Sin(9*v+2*u))
		c = c.blend(vec{236, 231, 219}, ease(.14, .02, min(1-v, u, 1-u)))
		c = c.blend(vec{237, 237, 222}, ease(1.65, 1.2, d))
		c = c.blend(vec{33, 32, 45}, ease(1.33, .90, d))
		return vertex{j.at(x, y, 0), c}
	})
	s.surface(36, 30, func(u, v float64) vertex {
		x, y := 2*u-1, (2*v-1)*dome(2*u-1)
		d := math.Hypot(x, y)
		p := j.at(-25.3+3.24*x, -.4+3.24*y, 3.8+1.4*dome(d))
		c := vec{254, 238, 191}.blend(vec{88, 81, 91}, ease(.73, 1, d))
		c = c.blend(vec{12, 15, 25}, ease(.63, .53, math.Hypot(x, y-.08)))
		c = c.blend(vec{255, 255, 253}, ease(.4, .21, math.Hypot(x+.2, y+.24)))
		return vertex{p, c}
	})
	// A small tuft of fibres trails flat along the cheek.
	for i := range 8 {
		f := float64(i) / 7
		light := .36 * float64(i%2)
		s.tube(28, func(u float64) vec {
			x := -28 + u*(17+8*f)
			y := 2 + 2.8*math.Sin(2.8*u) + u*(2-6*f) + u*u*.65*math.Sin(9*t-4*u)
			return j.at(x, y, 3.4+3*u)
		}, func(u float64) float64 { return .64 - .52*u }, func(u, v float64) vec {
			return vec{102, 46, 43}.blend(vec{236, 184, 109}, .32*u+light)
		})
	}
	s.hooks(j)
}

func silver(u, v float64) vec {
	return vec{49, 77, 105}.blend(vec{230, 250, 255}, .26+.66*dome(v)*(.78+.22*math.Sin(13*u)))
}

// The first ring also anchors the jig during the hook set.
const hookX, hookY = 40.5, .8

// Two ranks of swept hooks. Each tine bends back towards the body.
func (s screen) hooks(j pose) {
	s.tube(20, func(u float64) vec { return j.at(35+14*u, .3+1.35*u, 0) },
		func(u float64) float64 { return 1.5 - .65*u }, silver)
	for k := range 2 {
		for i := range 8 {
			sn, cs := math.Sincos(tau * (float64(i) + .5*float64(k)) / 8)
			s.tube(22, func(u float64) vec {
				r := 5.55 * math.Sin(1.37*u)
				x := hookX + 7.6*float64(k) + 2*math.Sin(math.Pi*u) - 3.9*u*u
				return j.at(x, hookY+.7*float64(k)+r*sn, r*cs)
			}, func(u float64) float64 { return .62 - .41*u*u }, silver)
		}
	}
}
