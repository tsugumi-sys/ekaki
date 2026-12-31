package main

import "math"

const (
	width  = 384
	height = 256
	fps    = 25
	frames = 130
	period = float64(frames) / fps
	hit    = 3.72
	fire   = hit - 1.0/fps // reach the fish on the very next frame
	tau    = 2 * math.Pi
)

func unit(t float64) float64 { return min(1, max(0, t)) }
func ease(start, end, t float64) float64 {
	x := unit((t - start) / (end - start))
	return x * x * (3 - 2*x)
}

// In camera space, depth increases towards the viewer.
type vec struct{ x, y, z float64 }

func (p vec) add(q vec) vec              { return vec{p.x + q.x, p.y + q.y, p.z + q.z} }
func (p vec) sub(q vec) vec              { return vec{p.x - q.x, p.y - q.y, p.z - q.z} }
func (p vec) mul(s float64) vec          { return vec{p.x * s, p.y * s, p.z * s} }
func (p vec) blend(q vec, t float64) vec { return p.add(q.sub(p).mul(t)) }

type pose struct {
	origin, axis, normal vec
	size                 float64
}

func orient(p vec, angle, size float64) pose {
	s, c := math.Sincos(angle)
	return pose{p, vec{c, -s, 0}, vec{s, c, 0}, size}
}
func (p pose) at(x, y, z float64) vec {
	return p.origin.add(p.axis.mul(x).add(p.normal.mul(y)).add(vec{0, 0, z}).mul(p.size))
}

type shot struct {
	t, noticeAt, aim, reach float64
	squid, fish             pose
}

// The squid faces down and left for the entire shot. It initially aims
// ahead of the fish, then glides parallel to it without changing heading.
func motion(t float64, enter bool) shot {
	// Match the fish's speed gradually over the second before alignment.
	const aligned = 2.18
	track := min(t, hit)
	if t < aligned {
		u := max(0, t-(aligned-1))
		track = aligned - .5 + .5*u*u
	}
	squid := orient(glide(track).origin, math.Atan2(3, 4), .72)
	// Stage the approach in canvas pixels, independent of the animal's size.
	distance := 172 + 8*(1-ease(.85, fire-.12, t))
	noticeAt := .40
	if enter {
		// Coast into the shot along the same axis and ease to a stop.
		u := max(0, 1-t/2.52)
		distance += 390 * u * u
		noticeAt = 1.88
	}
	squid.origin = squid.origin.add(squid.axis.mul(distance))
	aim := ease(noticeAt+.43, min(noticeAt+1.78, fire-.32), t)
	return shot{t, noticeAt, aim, ease(fire, hit, t), squid, glide(t)}
}
