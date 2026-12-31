package main

import "math"

// The camera looks at a vertical plane, with Y increasing downwards.
// Both objects rotate in this plane. The camera scale only changes at service.
type point struct{ x, y float64 }
type pose struct {
	point
	cos, sin float64
}

func at(x, y, degrees float64) pose {
	s, c := math.Sincos(degrees * math.Pi / 180)
	return pose{point{x, y}, c, s}
}
func (p pose) local(x, y float64) point {
	x, y = x-p.x, y-p.y
	return point{x*p.cos + y*p.sin, y*p.cos - x*p.sin}
}
func (p pose) world(x, y float64) point {
	return point{p.x + x*p.cos - y*p.sin, p.y + x*p.sin + y*p.cos}
}

const (
	bottleML   = 500
	capacityML = 530  // includes the air in the neck
	base       = 494  // distance from the centre of the rim to the foot
	floor      = 454  // inner floor, above the thick glass base
	foamShare  = 0.30 // by height, inside the glass
	wetness    = 0.08 // liquid fraction in the settled head
)

// Outer radius, modelled after the reference tumbler. The mouth and
// foot narrow around a slightly convex belly.
func glassRadius(y float64) float64 {
	t := clamp(y / base)
	return 112 + 14*math.Sin(math.Pi*t) - 19*square(max(0, (t-.63)/.37))
}

// Axial slices of a solid of revolution. Positions and radii are in
// pixels before the final camera move. The bottle origin is its lip.
type slice struct{ pos, radius float64 }
type vessel []slice

func tumbler() vessel {
	g := make(vessel, floor)
	for i := range g {
		y := float64(i) + .5
		g[i] = slice{y, glassRadius(y) - 7}
	}
	return g
}

func longneck() vessel {
	profile := []slice{{-831, 87}, {-812, 105}, {-409, 105}, {-355, 99}, {-310, 89}, {-228, 60}, {-170, 43}, {-110, 33}, {-30, 29}, {0, 29}}
	var b vessel
	for i, s := range profile[1:] {
		prev := profile[i]
		for x := prev.pos + .5; x < s.pos; x++ {
			b = append(b, slice{x, lerp(prev.radius, s.radius, (x-prev.pos)/(s.pos-prev.pos))})
		}
	}
	return b
}

// Integrate the circular segment below a horizontal free surface in each
// 1 px slice. dy is the projection of the vessel's longitudinal unit axis
// onto world Y. A projected area alone would miscount a tilted vessel.
func (v vessel) volume(dy, level float64) float64 {
	cross := math.Sqrt(max(0, 1-dy*dy))
	vol := 0.0
	for _, s := range v {
		h, r := level-dy*s.pos, s.radius
		if h >= cross*r {
			continue
		}
		if h <= -cross*r {
			vol += math.Pi * r * r
			continue
		}
		z := h / (cross * r)
		vol += r * r * (math.Acos(z) - z*math.Sqrt(1-z*z))
	}
	return vol
}

func (v vessel) level(dy, volume float64) float64 {
	lo, hi := -1024.0, 1024.0
	for range 26 {
		mid := (lo + hi) / 2
		if v.volume(dy, mid) > volume {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

var (
	bottle      = longneck()
	glass       = tumbler()
	unit        = bottle.volume(0, -1024) / capacityML // cubic pixels per mL
	gravity     = 9810 * math.Cbrt(unit/1000)          // px/s²
	glassVolume = glass.volume(1, 0)
)

// Jet centreline in free flight. vx,vy in px/s, flow in mL/s.
type jet struct {
	start        point
	vx, vy, flow float64
}

func (j jet) travel(drop float64) float64 {
	return 2 * drop / (math.Sqrt(j.vy*j.vy+2*gravity*drop) + j.vy)
}
func (j jet) position(t float64) point {
	return point{j.start.x + j.vx*t, j.start.y + j.vy*t + gravity*t*t/2}
}

func (j jet) radius(t float64) float64 {
	speed := math.Hypot(j.vx, j.vy+gravity*t)
	return math.Sqrt(j.flow * unit / (math.Pi * speed))
}

type key struct {
	name                 string
	ms                   int
	lip, rim             pose
	zoom, fill, head     float64
	offset, vx, vy, flow float64
}

// Shot parameters. The head is a fraction of the occupied volume except
// for the final two poses, when it is set by visible height.
var keys = []key{
	{"01-empty", 850, at(958, 250, -17), at(1040, 350, -16), 1, 0, 0, 0, 0, 0, 0},
	{"02-quarter", 650, at(948, 326, 11), at(994, 382, -26), 1, .25, 0, 1, 1590, 648, 107},
	{"03-half", 650, at(962, 234, 6), at(1030, 350, -16), 1, .5, .085, 4, 1100, 588, 60},
	{"04-three-quarters", 750, at(1046, 175, 2.5), at(1100, 329, 0), 1, .75, .184, 13, 366, 492, 8},
	{"05-full", 1050, at(913, 230, -18), at(1100, 329, 0), 1, 1, foamShare, 0, 0, 0, 0},
	{"06-serve", 1600, at(-128, 0, 0), at(819, 221, 0), 1.18, 1, foamShare, 0, 0, 0, 0},
}

type scene struct {
	key
	time                     float64
	trail                    stream
	drop                     section
	jet                      jet
	top, split, level        float64 // world-space Y coordinates
	inGlass, inAir, inBottle float64 // mL of liquid beer
	impact                   point
}

func build(k key) scene {
	s := scene{key: k}
	bulk := k.fill * glassVolume
	clear := bulk * (1 - k.head)
	s.top = k.rim.y + glass.level(k.rim.cos, bulk)
	s.split = k.rim.y + glass.level(k.rim.cos, clear)
	if k.fill == 1 {
		s.top = k.rim.y
		s.split = s.top + floor*k.head
		clear = glass.volume(1, floor*k.head)
	}
	s.inGlass = (clear + wetness*(bulk-clear)) / unit
	if k.flow > 0 {
		s.jet = jet{k.lip.world(0, k.offset), k.vx, k.vy, k.flow}
		flight := s.jet.travel(s.top - s.jet.start.y)
		s.impact = s.jet.position(flight)
		s.inAir = flight * k.flow
	}
	s.inBottle = bottleML - s.inAir - s.inGlass
	s.level = k.lip.y + bottle.level(k.lip.sin, s.inBottle*unit)
	return s
}
