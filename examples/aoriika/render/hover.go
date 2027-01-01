package main

import (
	"math"

	"ekaki/internal/canvas"
)

// Looking into the crown from just above the animal. The eyes stay
// almost level while the fins push two waves through each slow drift.
// To rebuild the transparent sprite and the preview over the reef:
//
//	d=$(mktemp -d)
//	go run ./examples/aoriika/render -assets -out "$d"
//	sprite=assets/characters/aoriika/hover
//	cp "$d/$sprite".{gif,json,png} examples/assets/characters/aoriika/
//	filter='split[in][p];[p]palettegen[pal];[in][pal]paletteuse=dither=none:diff_mode=rectangle'
//	overlay='[1:v][0:v]overlay=shortest=1:format=rgb'
//	ffmpeg -i "$d/$sprite.gif" -loop 1 -framerate 25 -i "$d/assets/backgrounds/ocean.png" -filter_complex "$overlay,$filter" -loop 0 "$d/hover.gif"
//	go run ./cmd/ekaki import "$d/hover.gif" examples/aoriika-hover.json
//	ffmpeg -i "$d/$sprite.gif" -loop 1 -framerate 25 -i "$d/assets/backgrounds/ocean.png" -filter_complex "$overlay,scale=iw*2:ih*2:flags=neighbor,$filter" -loop 0 examples/aoriika-hover.gif
func hover(phase float64) canvas.Canvas {
	t := tau * (math.Mod(phase, 1) - .14)
	p := orient(vec{194 + 9*math.Sin(t), 102 + 6*math.Cos(t) - 2*math.Sin(2*t), 0}, .033*math.Sin(t-.4), .73)
	p.origin = p.at(-263, -162, 0)
	s := newScreen()
	s.hoverFin(p, t, -1)
	s.hoverFin(p, t, 1)
	for i, c := range s.pixels {
		if c.A != 0 {
			s.pixels[i].A = uint8(min(255, 146+int(c.R)/2+int(c.G)/5))
		}
	}
	s.hoverMantle(p, t)
	s.hoverArms(p, t)
	s.hoverEye(p, t, 1)
	s.hoverEye(p, t, -1)
	return s.sprite(0, 0, width, height)
}

// Each cross section goes from the mantle to the free edge. The fin
// curls in depth as the wave runs from the collar towards the tail.
func (s screen) hoverFin(p pose, t, side float64) {
	s.surface(144, 100, func(u, v float64) vertex {
		root := vec{215, 155 - 36*u, -12 - 136*u}
		edge := bezier(vec{116, 178, 0}, vec{54, 101, -45}, vec{131, 35, -112}, vec{175, 59, -140}, u)
		d := bezier(root, vec{181 - 9*u, 125 - 26*u, root.z}, vec{138 + 62*u, 136 - 63*u, edge.z}, edge, v)
		wave, roll := math.Sincos(tau*(.81*u-.19*v) - 2*t + .19*side)
		free := v * (2 - v)
		d.x -= free * (7*math.Cos(t-1.8*u) + 8*math.Cos(2*t-2.1*u+side*.23) - 4*roll)
		d.y += free*(15*wave+6*math.Sin(t-4*u)) - 7*ease(.87, 1, v)*ease(.08, 0, u)
		d.z += free * 33 * roll
		// Foreshorten the more distant, shaded fin.
		far := (side + 1) / 2
		if side > 0 {
			d.x = 318 + .84*(210-d.x)
			d.y = 151 + .78*(d.y-144) + 6*u
		}
		light := .43 + .24*roll + .12*wave + .19*math.Sin(5*u+2*v) + .16*v
		c := vec{22, 49, 79}.blend(vec{86, 153, 175}, light)
		c = c.blend(vec{186, 137, 75}, (.37+.22*roll+.15*wave)*(.95-.48*far))
		c = c.mul(1 - .35*ease(.32, 0, math.Abs(u-.22+.12*wave)))
		c = c.mul(.74 + .28*ease(.05, .84, v) - .10*far)
		c = c.add(vec{51, 87, 96}.mul(flecks(28*u, 19*v) + .045*math.Cos(161*u+9*v)))
		c = c.add(vec{42, 53, 58}.mul(ease(.35, 0, math.Abs(roll-.77)) * v))
		rim := ease(.967, 1, v) + ease(.033, 0, u) + ease(.964, 1, u)
		c = c.blend(vec{182, 222, 208}, unit(rim)*(.45+.33*roll))
		return vertex{p.at(d.x, d.y, d.z), c}
	})
}

// From this angle only the far end of the mantle and its raised
// collar show above the head. The mantle contracts slightly on each beat.
func (s screen) hoverMantle(p pose, t float64) {
	s.surface(180, 72, func(u, v float64) vertex {
		b := 2*u - 1
		h := dome(b)
		y := 142 - 52*h + v*(13+31*h) + 3*math.Sin(2*t-1.1)*(1-v)*h
		c := vec{58, 41, 51}.blend(vec{144, 96, 61}, .78*h+.19*math.Sin(7*b))
		c = c.blend(vec{67, 139, 158}, .74*ease(.54, 0, v))
		c = c.mul(1 - .42*ease(.27, 0, math.Abs(v-.5-.05*math.Sin(5*b))))
		c = c.add(vec{59, 88, 97}.mul(ease(.085, 0, v) + .55*ease(.13, 0, math.Abs(v-.65))))
		c = c.blend(vec{32, 27, 44}, .8*flecks(49*u, 13*v))
		c = c.add(vec{58, 98, 117}.mul(flecks(28*u, 8*v)))
		return vertex{p.at(262+74*b, y, 8*h-11*(1-v)), c}
	})
}

// Chromatophores and the much sparser iridescent spots stay attached
// to the skin as the arms change shape.
func hoverSkin(c vec, x, y float64) vec {
	mottle := math.Sin(x*.48+2*math.Sin(.37*y)) * math.Cos(.28*y+math.Sin(.28*x))
	spots := flecks(x, y) + .7*flecks(x*1.33+.7, y*1.42)
	c = c.mul(1 + .13*mottle)
	c = c.blend(vec{38, 19, 28}, .95*unit(spots))
	return c.add(vec{32, 64, 87}.mul(flecks(.52*x, .56*y)))
}

// The two outer arms flare away from the cheeks. The inner arms stay
// together and trail slightly behind the head's turn.
func (s screen) hoverArms(p pose, t float64) {
	sway := func(d vec) vec {
		w := ease(173, 335, d.y)
		d.x += w * (11*math.Sin(t-1.8*w) + 4*math.Sin(2*t-3*w))
		d.y += w * 5 * math.Cos(2*t-2*w)
		return d
	}
	for _, side := range []float64{-1, 1} {
		s.surface(140, 78, func(u, v float64) vertex {
			var outer, inner vec
			if side < 0 {
				outer = bezier(vec{212, 176, 5}, vec{220, 225, 9}, vec{182, 249, 15}, vec{303, 310, 40}, u)
				inner = bezier(vec{263, 171, 4}, vec{303, 213, 6}, vec{295, 289, 14}, vec{303, 310, 40}, u)
			} else {
				outer = bezier(vec{327, 155, 4}, vec{326, 200, 14}, vec{417, 217, 36}, vec{331, 273, 77}, u)
				inner = bezier(vec{291, 151, 4}, vec{293, 204, 9}, vec{311, 231, 28}, vec{331, 273, 77}, u)
			}
			d := sway(outer.blend(inner, v))
			d.x += side * 9 * math.Sin(2*t-3*u+.39*side) * u * u
			c := vec{93, 51, 39}.blend(vec{195, 140, 70}, .88*dome(2*v-1)*ease(0, .86, u))
			c = c.blend(vec{84, 147, 163}, .54*ease(.29, 0, v))
			c = c.add(vec{76, 78, 65}.mul(ease(.036, 0, v) + .67*ease(.07, 0, math.Abs(v-.17))))
			c = hoverSkin(c, v*19, 42*u)
			return vertex{p.at(d.x, d.y, d.z+8*dome(2*v-1)), c}
		})
	}

	s.surface(284, 206, func(u, v float64) vertex {
		left := bezier(vec{193, 144, 18}, vec{202, 210, 25}, vec{256, 277, 63}, vec{320, 334, 95}, u)
		right := bezier(vec{330, 132, 18}, vec{329, 189, 25}, vec{352, 269, 65}, vec{334, 334, 95}, u)
		b := 2*v - 1
		h := dome(b)
		d := left.blend(right, v)
		d.y -= 24*h*(1-u)*(1-u) - 3*h*u*u
		d = sway(d)
		// Smooth webbing at the brow gives way to longitudinal ridges.
		arm := ease(.12, .64, u)
		fold := tau * (5*v + .21*math.Sin(4*u+v*4) + .09*math.Sin(t-4*u)*arm)
		valley := ease(.38, 1, math.Cos(fold))
		d.z += h*(19-12*u) + arm*(1-valley)*3
		d.y -= 1.55 * ease(.92, 1, u) * math.Cos(2*tau*v)
		c := vec{112, 76, 43}.blend(vec{188, 133, 66}, ease(.06, .85, u))
		c = c.mul(.75 + .24*h - .11*b + .07*math.Sin(17*v+u*4))
		c = c.blend(vec{118, 74, 83}, .42*ease(.24, 0, math.Abs(v-.68))*arm)
		c = c.mul(1 - .20*valley*arm)
		c = c.add(vec{33, 36, 47}.mul(arm * ease(.53, 1, math.Sin(fold)) * (.62 + .38*math.Sin(11*u))))
		c = c.blend(vec{67, 117, 147}, .54*ease(.70, 1, math.Abs(b)))
		c = c.add(vec{49, 72, 85}.mul(ease(.108, 0, u) + .42*ease(.15, 0, math.Abs(v-.14))))
		// Refracted surface light slides over the brow and along one ridge.
		glint := ease(.095, 0, math.Abs(v-.5-.09*math.Sin(t-4*u))) * ease(.24, 0, math.Abs(u-.48))
		brow := ease(.085, 0, math.Abs(u-.11+.14*v-.07*math.Sin(t)))
		c = c.add(vec{32, 45, 76}.mul(glint*ease(.4, 1, math.Sin(fold)) + .34*brow))
		c = hoverSkin(c, v*44+u*2, u*67)
		c = c.add(vec{77, 75, 63}.mul(.74*ease(.02, 0, u) + .63*ease(.94, 1, u)))
		return vertex{p.at(d.x, d.y, d.z), c}
	})
}

// The eyes sit on opposite sides of the head. Mirror their local
// coordinates so the narrow silver crescent faces the brow on both.
func (s screen) hoverEye(p pose, t, side float64) {
	s.surface(68, 80, func(u, v float64) vertex {
		x, y := 2*u-1, (2*v-1)*dome(2*u-1)
		r := math.Hypot(x, y)
		inward := -side * x
		c := vec{47, 58, 73}.blend(vec{149, 108, 62}, ease(-.8, .8, inward-.45*y))
		c = hoverSkin(c, 5*x, 9*y)
		// Let the blue of the cornea fade into the surrounding pigment.
		a := inward + .12
		lens := vec{40, 47, 87}.blend(vec{89, 119, 155}, ease(.53, -.72, y+.16*inward))
		lens = lens.add(vec{32, 55, 47}.mul(ease(.32, 0, math.Abs(a-.40+.36*y))))
		lens = lens.mul(1 + .13*math.Cos(11*y-2*a) - .27*flecks(x*6, y*11))
		c = c.blend(lens, ease(.95, .60, math.Hypot(a, y))*ease(1, .85, r))
		// The dark pupil is seen obliquely through the curved surface.
		dx, dy := a+.025*math.Sin(t)+.17*y, y-.04
		pupil := math.Hypot(dx/.39, dy/.33)
		black := vec{4, 7, 18}.blend(vec{19, 40, 74}, ease(.44, 0, math.Hypot(dx+.27, dy+.11)))
		c = c.blend(black, ease(1.12, .84, pupil))
		c = c.add(vec{165, 146, 85}.mul(ease(.27, 0, math.Abs(pupil-1.19)) * ease(-.10, .32, dx)))
		arc := dy + .33 - .72*dx*dx + .04*math.Sin(t)
		c = c.add(vec{104, 119, 146}.mul(ease(.063, 0, math.Abs(arc)) * ease(.46, .11, math.Abs(dx))))
		c = c.add(vec{181, 186, 175}.mul(ease(.13, 0, math.Hypot(dx+.32, dy+.22))))
		c = c.add(vec{65, 78, 91}.mul(ease(.15, 0, math.Hypot(dx-.13, dy+.51))))
		if side > 0 {
			return vertex{p.at(331+10*x-2*y, 158+24*y, 16+9*dome(r)), c.mul(.79)}
		}
		return vertex{p.at(201+16*x+7*y, 169+29*y, 20+17*dome(r)), c}
	})
}
