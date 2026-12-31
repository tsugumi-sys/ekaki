package main

import "math"

var crystal = at(1029, 296, -17.616)

// The rim, side wall, contents and base are shaded in that order of
// depth. The front half of the rim occludes the falling jet.
func (r renderer) glass(s scene, p point, x, y float64, behind rgb) rgb {
	radius := glassRadius(p.y)
	u := p.x / radius
	if math.Abs(u) >= 1 {
		return behind
	}
	depth := math.Sqrt(1 - u*u)
	front := 19 * depth
	if p.y < -front || p.y > base+front {
		return behind
	}

	// Coordinates on the chilled glass material. Use the same highlight
	// and condensation map across all six frames.
	v := p.y * 520 / floor
	if p.y > floor {
		v = 520 + (p.y-floor)*1.45
	}
	width := 129 + 13*math.Sin(v*math.Pi/520) - 12*smooth(410, 615, v)
	pos := crystal.world(u*width+4*smooth(410, 580, v), v)
	cold := sample(r.material, pos.x, pos.y)
	wall := cold.mul(.94 - .32*clamp(behind.r/175)).add(behind.mul(.86))
	if p.y < front {
		wall = behind.add(rgb{12, 12, 19})
	}

	d := p.y - floor - 16*depth
	if d > 0 {
		// Clear, heavy foot with refracted amber at the upper surface.
		pos = crystal.world(4+u*115, 532+1.24*d+12*depth)
		foot := sample(r.material, pos.x, pos.y)
		amber := rgb{232, 121, 13}.mul(glow((d-4)/5) + .63*glow((d-25)/4))
		foot = foot.add(amber.mul(depth * smooth(0, .075, s.fill)))
		wall = foot.add(rgb{123, 131, 160}.mul(glow((p.y - base - front + 3) / 2)))
	} else if s.fill > 0 {
		// Surface normals span the projected front and back of the glass.
		h := (y - s.top) / s.zoom
		if s.fill == 1 {
			h = p.y
		}
		if h > -40 {
			wet, alpha := s.contents(p, x, y, u, depth, h)
			// Surface glints stay on top of the beer, even where the
			// stream is behind the glass. Let the cold edge show through.
			glint := max(0, cold.b-148) * .39 * smooth(floor, floor-40, p.y)
			glint += 42 * glow((math.Abs(u)-.96)/.017)
			wet = wet.add(rgb{glint * .85, glint * .9, glint})
			edge := smooth(1.8, 8, radius-math.Abs(p.x))
			if s.fill == 1 && p.y < front {
				edge = 1
			}
			wall = wall.mix(wet, alpha*edge)
		}
	}
	if p.y < 23 {
		// Normalized elliptical section of the lip. Its far side is
		// behind the pour, its front edge always in front of it.
		ring := math.Hypot(u, p.y/19)
		if p.y > 0 || (s.fill < 1 && behind.r < 40) {
			rim := rgb{151, 155, 183}.add(rgb{101, 100, 94}.mul(glow((ring - .91) / .07)))
			if s.fill == 1 {
				rim = rgb{255, 243, 220}
			}
			wall = wall.mix(rim, smooth(.76, .95, ring)*smooth(1.14, 1, ring))
		}
	}
	return wall
}

func (s scene) contents(p point, x, y, u, depth, h float64) (rgb, float64) {
	// The free surface is horizontal in world space. Only the disturbance
	// at impact introduces short, decaying waves.
	dx := x - s.impact.x
	swell := 0.0
	if s.flow > 0 {
		dist := math.Abs(dx)
		swell = math.Sqrt(s.flow/107) * (9*noise(x/14, y/11+s.time*5) + 4*noise(x/4+s.time*5, y/6) - 6 +
			(21*glow((dist-27-4*math.Sin(24*s.time))/10)-12*glow(dist/10))*glow(dist/55))
	}
	crest := h + depth*16 + swell
	alpha := smooth(-1, 1, crest)
	if alpha == 0 {
		return rgb{}, 0
	}
	skin := 1 - smooth(-5, 8, h-depth*12+swell)
	fine := noise(p.x/1.45, p.y/1.45)
	// Clouds of entrained bubbles are strongest under the stream.
	// The last two poses have a quiet, distinct beer/foam interface.
	cloud := 0.0
	boundary := (y - s.split) / s.zoom
	if s.fill < 1 {
		// Mix the suspended cloud, settling swirls and clear phases
		// continuously as the liquid rises. The cloud drifts upward.
		v := y + s.time*48
		n := noise(x/34+h*.013, v/31) + .42*noise(x/11, v/14) + .21*noise(x/5, v/4) - .8
		mixed := clamp(.81 + n*.38 + .09*glow(dx/51))
		swirl := clamp((.82 - .006*h + .87*n + .32*glow(dx/44)) * smooth(241, 109, h))
		settle := smooth(.25, .50, s.fill)
		clear := smooth(.50, .75, s.fill)
		cloud = lerp(lerp(mixed, swirl, settle), .14*glow(boundary/18), clear) * smooth(1, .75, s.fill)
		boundary += n * settle * lerp(28, 9, clear) * smooth(1, .75, s.fill)
	}
	beer := lager(p, u, depth, fine, s.fill+s.time*.43)
	haze := rgb{244, 133, 0}.add(rgb{14, 73, 81}.mul(cloud + .36*(fine-.5)))
	beer = beer.mix(haze, cloud)
	foam := rgb{233, 181, 113}.mix(rgb{255, 251, 234}, clamp(.44+skin*.39+.29*depth-.002*h))
	foam = foam.add(rgb{21, 27, 35}.mul(fine - .47))
	foam = foam.add(rgb{35, 47, 59}.mul(smooth(.72, .92, fine)))
	if s.flow > 0 {
		foam = foam.mul(1 - .14*skin*glow(dx/13))
	}
	blur := 22 - 15*smooth(.50, .75, s.fill) - 5.2*smooth(.75, 1, s.fill)
	cap := lerp(skin*.34, max(skin, smooth(blur, -blur, boundary-4*depth)), smooth(0, .07, s.head))
	return beer.mix(foam, cap), alpha
}

// Transmitted light through the beer, edge caustics and rising bubbles.
func lager(p point, u, depth, fine, rise float64) rgb {
	a := math.Abs(u)
	edge := glow((a - .84) / .071)
	light := glow((p.y - 287 - 16*u) / 64)
	c := rgb{93, 36, 0}.add(rgb{138, 68, 2}.mul(light))
	c = c.add(rgb{77, 71, 7}.mul(edge + .51*a))
	c = c.add(rgb{141, 96, 14}.mul(glow((p.y - 449 - 13*depth) / 13)))
	c = c.add(rgb{79, 72, 32}.mul(glow((a-.92)/.013) + .4*glow((a-.76)/.018)))
	c = c.add(rgb{18, 14, 5}.mul(fine - .5))
	sparkle := smooth(.89, .992, fine) * .59
	sparkle += bubbles(p.x, p.y+rise*137, 19, 1.55)
	sparkle += .87 * bubbles(p.x+30, p.y+rise*86, 11, 1.12)
	sparkle += .57 * bubbles(p.x-10, p.y+rise*159, 8, .72)
	return c.add(rgb{203, 165, 63}.mul(sparkle))
}

// Carbonation follows thin rising trails, with different speeds and
// apparent bubble sizes at different depths.
func bubbles(x, y, spacing, r float64) float64 {
	a, b := int(math.Floor(x/spacing)), int(math.Floor(y/spacing))
	cx := spacing * (float64(a) + .18 + .5*hash(a, 23) + .15*hash(a, b))
	cy := spacing * (float64(b) + .17 + .66*hash(b, a))
	size := r * (.3 + .86*hash(a+9, b))
	d := square(x-cx) + square(y-cy)
	return smooth(size*size+.7, 0, d)
}
