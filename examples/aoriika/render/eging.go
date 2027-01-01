package main

import (
	"math"

	"ekaki/internal/canvas"
)

const (
	firstLift  = .44
	firstPeak  = .84
	secondLift = 1.28
	fallStart  = 1.80
	jigHit     = 3.24
	pullStart  = 3.44
	tucked     = 4.08
	held       = 4.28
	hookSet    = 5.00
	hooked     = 5.20
	fadeStart  = 6.00
	fadeEnd    = 6.64
	jigFrames  = 168
)

// Both animals and jigs use a local axis running from nose to tail.
// Mirror the basis so the retrieve travels right, keeping the belly down.
func faceRight(p vec, pitch, size float64) pose {
	b := orient(p, pitch, size)
	b.axis.x = -b.axis.x
	b.normal.x = -b.normal.x
	return b
}

// Two upward strokes separated by a short drop. The horizontal tangents
// round off each reversal without stopping the lure at the crests.
func jigPath(t float64) vec {
	start := vec{88, 174, 0}
	low := vec{100, 198, 0}
	first := vec{145, 114, 0}
	dip := vec{159, 149, 0}
	top := vec{211, 55, 0}
	catch := vec{281, 154, 0}
	switch {
	case t < firstLift:
		return bezier(start, vec{92, 183, 0}, vec{95, 198, 0}, low, t/firstLift)
	case t < firstPeak:
		return bezier(low, vec{105, 198, 0}, vec{131, 114, 0}, first, (t-firstLift)/(firstPeak-firstLift))
	case t < secondLift:
		return bezier(first, vec{160, 114, 0}, vec{149, 149, 0}, dip, (t-firstPeak)/(secondLift-firstPeak))
	case t < fallStart:
		return bezier(dip, vec{171, 149, 0}, vec{197, 55, 0}, top, (t-secondLift)/(fallStart-secondLift))
	case t < jigHit:
		return bezier(top, vec{250, 55, 0}, vec{257, 118, 0}, catch, (t-fallStart)/(jigHit-fallStart))
	default:
		// The clubs arrest the fall over a few frames before contracting.
		u := unit((t - jigHit) / (pullStart - jigHit))
		return catch.add(vec{5, 7.5, 0}.mul(u * (1 - .5*u)))
	}
}

func pursuit(t float64) shot {
	// Track the general drift instead of bobbing with each twitch.
	advance := ease(pullStart, tucked, t)
	coast := ease(held, period, t)
	x := -98 + 244*ease(-.54, 3.55, t) + 34*advance - 6*coast
	y := 143 - 59*ease(.56, 2.24, t) + 7*ease(2.42, 3.34, t) + 33*advance - 4*coast
	angle := .16 - .33*ease(.45, 1.98, t) + .61*ease(1.92, jigHit, t) + .27*advance
	return shot{
		t: t, squid: faceRight(vec{x, y, 0}, angle, .96),
		aim:   .27 + .71*ease(.9, jigHit-.25, t),
		reach: ease(jigHit-3.0/fps, jigHit, t) * ease(held, tucked, t),
	}
}

func retrieve(q shot) pose {
	t := q.t
	// The nose lifts just ahead of each stroke. The keel tips it back
	// down as soon as the jig starts to coast.
	pitch := .53 - .96*ease(.32, .54, t) + .89*ease(.77, 1.06, t)
	pitch += -.93*ease(1.16, 1.38, t) + .92*ease(1.72, 2.09, t)
	pitch += .035 * math.Sin(7*t) * ease(fallStart, 2.25, t)
	pull := ease(pullStart, tucked, t)
	p := jigPath(t).blend(q.squid.at(-48, 0, 0), pull)
	return faceRight(p, pitch*(1-.9*pull), 1)
}

// Pivot the jig around the first crown of hooks. The rod lifts the nose
// first, then the arms load up and the heavier mantle swings underneath.
func jigMotion(t float64) (shot, pose) {
	q := pursuit(t)
	j := retrieve(q)
	if t <= hookSet {
		return q, j
	}
	snap := ease(hookSet, 5.38, t)
	load := ease(hooked, 5.44, t)
	swing := ease(hooked, 6.16, t)
	rise := math.Max(0, t-5.56)
	anchor := j.at(hookX, hookY, 0)
	anchor = anchor.add(vec{82, -56, 0}.mul(snap))
	anchor = anchor.add(vec{6, -7, 0}.mul(ease(5.32, 5.76, t)))
	anchor = anchor.add(vec{.20, -1, 0}.mul(306 * rise * rise))

	pitch := math.Atan2(-j.axis.y, -j.axis.x)
	pitch += (-.76-pitch)*ease(hookSet, 5.24, t) - .40*ease(hooked, 5.64, t) - .21*swing
	j = faceRight(anchor, pitch, 1)
	j.origin = j.at(-hookX, -hookY, 0)

	// Tension reaches the head before the rear of the squid. The free
	// arms trail behind while the hooked pair remains at the crown.
	sn, cs := math.Sincos(.47 + .86*ease(5.35, 6.08, t))
	head := anchor.sub(vec{cs, -sn, 0}.mul(54))
	angle := math.Atan2(-q.squid.axis.y, -q.squid.axis.x)
	q.squid = faceRight(q.squid.origin.blend(head, load), angle-1.95*swing, q.squid.size)
	return q, j
}

func liftedArm(q shot, j pose, start vec, side, near, curl float64) (vec, vec, vec) {
	// The two arms nearest the centreline catch on opposite tines.
	if math.Abs(side) < .2 {
		z := math.Copysign(1, near)
		hook := j.at(hookX, hookY, 0)
		base := start.blend(hook, .4).add(vec{0, 3, 6 * z})
		return base, j.at(hookX-8, 6*z, 5*z), j.at(hookX+1, 4*z, z)
	}
	// Stagger the bend as each free tip sweeps back in the current.
	drag := ease(hooked+.12*near, 6.04+.1*near, q.t)
	base := q.squid.at(-30, 15*side, near*13)
	bend := q.squid.at(-52+5*near, side*(28+6*drag)+7*near, near*16)
	tip := q.squid.at(-51+33*drag+10*curl+6*near, side*(24+8*drag)+13*near+7*curl, near*15)
	return base, bend, tip
}

func (r scene) jigChase(t float64) canvas.Canvas {
	s := newScreen()
	q, j := jigMotion(t)
	s.drawJig(j, t)
	r.finWaves(s, q)
	r.mantle(s, q)
	open := ease(jigHit-.25, jigHit, t)
	r.drawCrown(s, q, open, j, ease(tucked-.16, held, t))
	if q.reach > 0 {
		for _, side := range []float64{-1, 1} {
			// Keep the two clubs on opposite flanks until the short
			// arms have taken the weight. Only then tuck them back in.
			end := q.squid.at(-32, side*3, side*3).blend(j.at(-4*side, 5.5*side-2.5, side*6), q.reach)
			s.feedingArm(q.squid, side, end, max(0, t-jigHit))
		}
	}
	c := r.ocean(s, t).Fit(width, height)
	if t > fadeStart {
		light := ease(fadeEnd, fadeStart, t)
		for i, p := range c.Pixels {
			c.Pixels[i] = pixel(vec{float64(p.R), float64(p.G), float64(p.B)}.mul(light))
		}
	}
	return c
}
