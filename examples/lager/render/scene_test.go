package main

import (
	"math"
	"testing"
)

func TestBeerBudget(t *testing.T) {
	previous := bottleML * 1.0
	for _, k := range keys {
		s := build(k)
		// Recover the amounts from the actual surface heights, independent
		// of the nominal fraction assigned to the key pose.
		left := bottle.volume(k.lip.sin, s.level-k.lip.y) / unit
		bulk := glass.volume(k.rim.cos, s.top-k.rim.y)
		clear := glass.volume(k.rim.cos, s.split-k.rim.y)
		poured := (clear + wetness*(bulk-clear)) / unit
		if math.Abs(bulk/glassVolume-k.fill) > .002 || clear > bulk || left > previous+.01 || left < 0 {
			t.Errorf("%s: inconsistent levels, %.2f mL in bottle, %.2f mL in glass", k.name, left, poured)
		}
		if total := left + poured + s.inAir; math.Abs(total-bottleML) > .05 {
			t.Errorf("%s: accounted for %.2f mL", k.name, total)
		}
		previous = left
	}
}

func TestFreeFall(t *testing.T) {
	for _, k := range keys {
		if k.flow == 0 {
			continue
		}
		s := build(k)
		j := s.jet
		end := j.travel(s.top - j.start.y)
		if math.Abs(k.offset)+j.radius(0) > 29 || math.Abs(j.position(end).y-s.top) > .001 {
			t.Fatalf("%s: stream must fit the neck and reach the surface", k.name)
		}
		entered := false
		for i := 0; i <= 100; i++ {
			dt := end * float64(i) / 100
			p := j.position(dt)
			if math.Abs(p.x-j.start.x-j.vx*dt) > .001 || math.Abs(p.y-j.start.y-j.vy*dt-.5*gravity*dt*dt) > .001 {
				t.Fatalf("%s: path deflected in free flight", k.name)
			}
			if j.shade(p.x, p.y, rgb{}).r < 100 {
				t.Fatalf("%s: gap in visible stream at %v", k.name, p)
			}
			q := k.rim.local(p.x, p.y)
			if q.y >= 0 {
				entered = true
				if math.Abs(q.x)+j.radius(dt) > glassRadius(q.y)-7 {
					t.Fatalf("%s: jet contacts wall before reaching the surface", k.name)
				}
			}
		}
		if !entered || j.radius(end) >= j.radius(0) {
			t.Fatalf("%s: stream must narrow and enter glass", k.name)
		}
	}
}

func TestProportions(t *testing.T) {
	for i, k := range keys {
		if i < 5 && k.zoom != 1 {
			t.Errorf("%s: scale changed during pour", k.name)
		}
		if k.fill == 1 {
			s := build(k)
			if math.Abs((s.split-s.top)/floor-.30) > .001 {
				t.Errorf("%s: expected 30%% head by height", k.name)
			}
		}
	}
	full, served := build(keys[4]), build(keys[5])
	if served.zoom <= full.zoom || full.inGlass != served.inGlass {
		t.Fatal("serving should bring the same full glass closer")
	}
	// The rim and foot each extend 19 px beyond their centre.
	ratio := (base + 2*19) / (2 * glassRadius(base/2))
	if math.Abs(ratio-2.1) > .04 {
		t.Errorf("tumbler height / width = %.2f", ratio)
	}
}
