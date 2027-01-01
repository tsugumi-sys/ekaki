package main

import (
	"math"

	"ekaki/internal/canvas"
)

// Stations measured on each full-size side view. The two outlines trace
// the trunk, excluding the fins. Beyond the last station is the caudal fin.
type station struct{ x, back, belly float64 }

type model struct {
	name          string
	shape         []station
	girth, stroke float64
}

var species = []model{
	{"suzuki", []station{
		{17, 267, 275}, {35, 242, 289}, {90, 217, 313}, {150, 192, 329}, {210, 169, 339},
		{275, 154, 345}, {350, 147, 350}, {430, 148, 349}, {510, 153, 344}, {600, 160, 329},
		{660, 173, 312}, {730, 197, 290}, {775, 205, 283}, {816, 208, 284},
		{840, 205, 292}, {875, 205, 292}, {910, 246, 246},
	}, .68, .86},
	{"hirasuzuki", []station{
		{23, 281, 290}, {48, 245, 310}, {90, 224, 333}, {150, 190, 354}, {210, 151, 368},
		{275, 125, 378}, {350, 114, 383}, {430, 116, 382}, {510, 126, 377}, {600, 141, 360},
		{660, 161, 337}, {730, 192, 314}, {780, 198, 306}, {816, 194, 311},
		{840, 201, 303}, {868, 250, 250},
	}, .51, .77},
}

const tau = 2 * math.Pi

func smooth(a, b, x float64) float64 {
	t := min(1, max(0, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

func (m model) profile(x float64) (float64, float64) {
	prev := m.shape[0]
	for _, p := range m.shape[1:] {
		if x <= p.x {
			u := max(0, (x-prev.x)/(p.x-prev.x))
			return prev.back + u*(p.back-prev.back), prev.belly + u*(p.belly-prev.belly)
		}
		prev = p
	}
	return prev.back, prev.belly
}

type joint struct {
	x, z, sine, cosine float64
	back, belly        float64
}

type pose struct {
	chain                    [1041]joint
	phase, beat, pitch, roll float64
}

// Two tail strokes with a brief glide. Integrate unit tangents along the
// spine so turning toward the camera never stretches a body segment.
func (m model) swim(t float64) *pose {
	phase := tau * (t - math.Floor(t))
	beat := 2*phase + .36*math.Sin(phase)
	p := &pose{phase: phase, beat: beat, pitch: .013 * math.Sin(phase+.32), roll: .042 * math.Sin(beat-1.1)}
	drive := .74 + .26*math.Cos(phase-.6)
	for x := range p.chain {
		u := float64(x) / 1040
		bend := smooth(.23, 1.03, u)
		wave := beat - 6.7*max(.24, u) - .9*smooth(.8, 1, u)
		yaw := -.16 + .057*math.Sin(beat+.64) + drive*m.stroke*bend*bend*math.Sin(wave)
		q := &p.chain[x]
		q.sine, q.cosine = math.Sincos(yaw)
		q.back, q.belly = m.profile(float64(x))
		if x > 0 {
			prev := p.chain[x-1]
			q.x, q.z = prev.x+q.cosine, prev.z+q.sine
		}
	}
	return p
}

// The two halves of each elliptical cross-section share a scale pattern.
// Fins extend from the midline, with the pectorals raised above the flank.
func (m model) surface(p *pose, x, y int, side float64) vertex {
	q := p.chain[x]
	u, v := float64(x), float64(y)
	half := (q.belly - q.back) * .5
	dy := v - q.back - half
	r := math.Sqrt(max(0, half*half-dy*dy))
	// Join the two surfaces inside the silhouette, even where a thin
	// translucent edge falls between the measured stations.
	r *= smooth(3, 16, half-math.Abs(dy))
	thickness := m.girth * r
	// A small breath at the gill cover and lower jaw.
	thickness += smooth(169, 269, u) * smooth(305, 274, u) * r * .023 * math.Sin(p.phase)
	lower := smooth(160, 30, u) * smooth(251, 302, v)
	vertical := v - 240 + 2.8*lower*(.5+.5*math.Sin(p.phase-.5))
	along := 0.0
	// Pectoral rays rotate about their root just behind the operculum.
	fan := smooth(278, 412, u) * smooth(1.38, .73, math.Hypot((u-358)/78, (v-270+.22*(u-358))/39))
	scull := .5 + .5*math.Sin(p.beat-1.9)
	thickness += fan * (9 + 21*scull)
	along -= fan * 6 * scull
	vertical += fan * (6*scull - 3)
	// The spiny dorsal stays steadier than the soft trailing fins.
	web := max(0, math.Abs(dy)-half) * smooth(200, 285, u) * smooth(811, 739, u)
	fold := web * (.06 + .055*math.Sin(p.beat-.006*u))
	along += fold
	vertical -= math.Copysign(.68*fold, dy)
	flex := web * .085 * math.Sin(p.beat-.008*u)
	depth := side*thickness + flex - p.roll*dy
	// Orthographic view from slightly above, centred on the shoulder.
	pivot := p.chain[330]
	dx := q.x - pivot.x + along*q.cosine - depth*q.sine
	dz := q.z - pivot.z + along*q.sine + depth*q.cosine
	h := vertical + p.roll*side*thickness + p.pitch*dx
	sy := h*.96 + dz*.28
	sz := dz*.96 - h*.28
	sx := dx - 190 + 4*math.Sin(p.phase)
	sy += 3 * math.Sin(p.phase-.7)
	// Rolling scales catch the overhead light in sequence along the flank.
	flank := r / max(1, half)
	shine := 1 + flank*(.10*(q.sine+.16)+.029*math.Sin(p.beat-.008*u)) + .038*fan*scull
	return vertex{(sx*.45 + width/2) * aa, (sy*.45 + height/2) * aa, sz, u, v, shine}
}

func (m model) frame(texture canvas.Canvas, t float64) canvas.Canvas {
	p := m.swim(t)
	r := newRaster(texture)
	for _, side := range []float64{-1, 1} {
		r.draw(func(x, y int) vertex { return m.surface(p, x, y, side) })
	}
	return r.dst.Fit(width, height)
}
