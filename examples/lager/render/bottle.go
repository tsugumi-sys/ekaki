package main

import "math"

// Calibrated axes in the material atlas. Only the surface colour is
// sampled here. Poses, liquid levels and the wet surfaces live in the scene.
var amberGlass = at(947, 221, -13.064)

func (r renderer) bottle(s scene, p point, y float64) rgb {
	x, v := p.x, p.y
	uv := amberGlass.world(x, v)
	c := sample(r.material, uv.x, uv.y)
	if c.r < 6 {
		return rgb{}
	}

	// Map the print around the cylindrical body. The top of the medallion
	// points towards the lip. Its size is independent of the bottle tilt.
	if math.Abs(x+550) < 162 && math.Abs(v) < 117 {
		u := math.Asin(v/118) / 1.28
		w := -(x+550)/158 + .055*u*u
		if u*u+w*w < 1 {
			label := sample(r.label, 253+249*u, 253+249*w)
			shine := .80 + .23*math.Sqrt(1-square(v/117)) - .12*v/117
			return label.mul(shine).add(rgb{49, 42, 27}.mul(glow((v + 73) / 8)))
		}
	}

	// The original amber material has a baked-in liquid line. Interpolate
	// the light from either side before shading the actual free surface.
	band := -12.0
	if x > -550 {
		band = -24 + (x+405)*.27
	}
	if math.Abs(v-band) < 19 && (x < -697 || x > -404) {
		// Average both edges of the band so a single glint doesn't
		// turn into a vertical stripe across the entire fill.
		var dry rgb
		for i := -6; i <= 6; i++ {
			a, b := amberGlass.world(x+float64(i), band-19), amberGlass.world(x+float64(i), band+19)
			dry = dry.add(sample(r.material, a.x, a.y).mix(sample(r.material, b.x, b.y), smooth(-20, 20, v-band)))
		}
		sparkle := smooth(.82, .98, noise(x/1.8, v/1.8))
		fade := smooth(-834, -813, x) * smooth(-158, -210, x) * smooth(19, 6, math.Abs(v-band))
		c = c.mix(dry.mul(1.0/13).add(rgb{132, 102, 57}.mul(sparkle)), fade)
	}

	// Keep the specular reflections and droplets on the outer glass in
	// both the dark empty region and the backlit beer below the meniscus.
	d := y - s.level
	depth := smooth(24, 52, x+871) * smooth(-1, -26, x)
	spec := smooth(90, 208, c.g) + .5*smooth(45, 130, c.b)
	trans := depth * (1 - clamp(spec))
	dark := rgb{c.r*.23 + 5, c.g*.24 + 2, c.b*.56 + 4}
	c = c.mix(dark, trans*smooth(2, -2, d))
	line := glow((d-1)/1.6) + .3*glow((d-4)/5)
	return c.add(rgb{193, 109, 27}.mul(line * trans))
}
