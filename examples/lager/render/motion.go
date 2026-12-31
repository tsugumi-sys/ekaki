package main

import "math"

const (
	seconds    = 8
	fps        = 20
	pourStart  = .56
	pourStop   = 5.44
	detach     = 5.53
	dropRadius = 8
	steps      = 1000 // integrate the changing flow in milliseconds
)

// A pose only sets the geometry. The volume that actually reaches the
// glass, including the travel time from the moving lip, determines fill.
func blend(a, b pose, t float64) pose {
	angle := lerp(math.Atan2(a.sin, a.cos), math.Atan2(b.sin, b.cos), t)
	return at(lerp(a.x, b.x, t), lerp(a.y, b.y, t), angle*180/math.Pi)
}

func gesture(t float64) key {
	k := keys[0]
	k.lip = blend(k.lip, keys[1].lip, smooth(.16, 1.08, t))
	k.rim = blend(k.rim, keys[1].rim, smooth(.12, .91, t))

	// Ease the bottle up while straightening the tumbler. Overlap the
	// movements through the halfway pose to avoid stopping at each key.
	lift := smooth(1.45, 3.42, t)
	finish := smooth(2.88, 4.88, t)
	k.lip = blend(blend(k.lip, keys[2].lip, lift), keys[3].lip, finish)
	k.rim = blend(blend(k.rim, keys[2].rim, lift), keys[3].rim, finish)

	// Roll the lip up to stop, leave a beat for the head, then offer
	// the beer. Slide the bottle out through the left edge.
	k.lip = blend(k.lip, keys[4].lip, smooth(5.47, 6.05, t))
	k.lip = blend(k.lip, at(keys[5].lip.x, 116, -26), smooth(6.14, 7.05, t))
	serve := smooth(6.40, 7.27, t)
	k.rim = blend(k.rim, keys[5].rim, serve)
	k.rim.y -= 16 * math.Sin(math.Pi*serve)
	k.zoom = lerp(1, keys[5].zoom, serve)
	return k
}

// Integrate a strong initial pour, a slower finish and a gentle pulse
// from air entering the bottle. Normalize once to the final glass volume.
type pour struct {
	released   [seconds*steps + 1]float64
	full, foam float64
	dropML     float64
	drop       jet
}

func newPour() *pour {
	p := &pour{full: build(keys[4]).inGlass}
	p.dropML = 4 * math.Pi * dropRadius * dropRadius * dropRadius / (3 * unit)
	p.drop = jet{start: gesture(detach).lip.world(0, 34), vx: 38, vy: 92}
	p.foam = (1 - p.full*unit/glassVolume) / (1 - wetness)
	for i := 1; i < len(p.released); i++ {
		t := (float64(i) - .5) / steps
		weight := smooth(pourStart, .80, t) * smooth(pourStop, 5.20, t)
		weight *= lerp(1, .074, smooth(2.02, 5.30, t))
		weight *= 1 + .037*math.Sin(t*22) + .026*math.Sin(31*t+.6)
		p.released[i] = p.released[i-1] + weight
	}
	scale := (p.full - p.dropML) / p.released[len(p.released)-1]
	for i := range p.released {
		p.released[i] *= scale
	}
	return p
}

func (p *pour) amount(t float64) float64 {
	if t <= pourStart {
		return 0
	}
	if t >= pourStop {
		return p.full - p.dropML
	}
	n := t * steps
	return lerp(p.released[int(n)], p.released[int(n)+1], n-math.Floor(n))
}

// Each parcel keeps the initial velocity and position it had when it
// left the lip, even when the bottle has since moved away.
func (p *pour) launch(t float64) jet {
	k := gesture(t)
	rate := (p.amount(t+.0005) - p.amount(t-.0005)) * steps
	trim := smooth(2.02, 5.3, t)
	vx := lerp(1660, keys[3].vx, trim)
	vy := lerp(650, keys[3].vy, trim)
	radius := math.Sqrt(rate * unit / (math.Pi * math.Hypot(vx, vy)))
	return jet{k.lip.world(0, max(0, 28-radius)), vx, vy, rate}
}

// The reference poses specify intermediate head volumes. The final
// pose instead specifies the head height, converted to volume in newPour.
func (p *pour) fill(ml float64) (bulk, head float64) {
	if ml >= p.full {
		return 1, foamShare
	}
	fraction := ml / p.full
	head = keys[2].head * smooth(.30, .63, fraction)
	head += (keys[3].head - keys[2].head) * smooth(.59, .85, fraction)
	head += (p.foam - keys[3].head) * smooth(.82, 1, fraction)
	return (ml * unit / glassVolume) / (1 - head*(1-wetness)), head
}

// Find the oldest parcel still flying. Its departure time gives both
// the surface height and the amount already in the glass.
func (p *pour) flight(t float64, k key) float64 {
	lo, hi := 0.0, min(.24, t-pourStart)
	for range 16 {
		age := (lo + hi) / 2
		fill, _ := p.fill(p.amount(t - age))
		surface := k.rim.y + glass.level(k.rim.cos, fill*glassVolume)
		if p.launch(t-age).position(age).y < surface {
			lo = age
		} else {
			hi = age
		}
	}
	return hi
}

func (p *pour) frame(t float64) scene {
	k := gesture(t)
	flight := 0.0
	if t > pourStart && t < pourStop+.24 {
		flight = p.flight(t, k)
	}
	landed := p.amount(t - flight)
	released := p.amount(t)
	// Reserve a bead at the lip. Once it detaches it falls independently
	// of the retreating bottle, then joins the head at impact.
	age := t - detach
	hit := p.drop.travel(keys[4].rim.y - p.drop.start.y)
	if age >= 0 {
		released = p.full
	}
	if age >= hit {
		landed = p.full
	}
	k.fill, k.head = p.fill(landed)
	s := build(k)
	s.time = t
	s.inAir = released - landed
	s.inBottle = bottleML - released
	s.level = k.lip.y + bottle.level(k.lip.sin, s.inBottle*unit)
	if flight > max(0, t-pourStop) && p.amount(t)-p.amount(t-flight) > 1e-6 {
		first := max(0, t-pourStop)
		s.trail = p.trail(t, first, flight)
		s.impact = s.trail[len(s.trail)-1].point
		if landed > 0 {
			s.flow = p.launch(t - flight).flow
		}
	}
	if t > pourStop && age < hit {
		s.drop = section{k.lip.world(0, 34), dropRadius * smooth(pourStop, detach, t), 0}
		if age >= 0 {
			s.drop.point = p.drop.position(age)
		}
	}
	return s
}
