package main

import "math"

// Sample the stream in order of increasing flight time. Keeping the
// path in scene space lets the same curve cross both sides of the rim.
type section struct {
	point
	radius, age float64
}
type stream []section

func (p *pour) trail(now, first, last float64) stream {
	count := max(2, int(math.Ceil((last-first)*600)))
	path := make(stream, count+1)
	for i := range path {
		age := lerp(first, last, float64(i)/float64(count))
		j := p.launch(now - age)
		path[i] = section{j.position(age), j.radius(age), age}
	}
	return path
}

func (path stream) shade(x, y, now float64, bg rgb) rgb {
	start, end := path[0], path[len(path)-1]
	if x < start.x-32 || x > end.x+32 || y < start.y-32 || y > end.y+32 {
		return bg
	}
	// Project onto the nearest segment of this monotone, convex path.
	lo, hi := 0, len(path)-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		a, b := path[mid], path[mid+1]
		if (x-a.x)*(b.x-a.x)+(y-a.y)*(b.y-a.y) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	a, b := path[lo], path[hi]
	dx, dy := b.x-a.x, b.y-a.y
	f := clamp(((x-a.x)*dx + (y-a.y)*dy) / (dx*dx + dy*dy))
	radius := lerp(a.radius, b.radius, f)
	d := math.Hypot(x-a.x-f*dx, y-a.y-f*dy)
	if d >= radius {
		return bg
	}
	u := math.Copysign(d/radius, (x-a.x)*dy-(y-a.y)*dx)
	edge := smooth(0, 1.6, radius-d)
	if start.age == 0 {
		edge *= smooth(-4, 1, x-start.x)
	}
	// Highlights travel with the liquid instead of sticking to the screen.
	emitted := now - lerp(a.age, b.age, f)
	return bg.mix(beerLight(u, emitted, noise(13*u, emitted*1260)), edge)
}
