package main

import (
	"math"
	"testing"
)

func TestMovingPour(t *testing.T) {
	p := newPour()
	previous := p.frame(0)
	for i := 1; i <= seconds*60; i++ {
		now := float64(i) / 60
		s := p.frame(now)
		if s.inBottle > previous.inBottle+.001 || s.inGlass < previous.inGlass-.001 || s.inAir < 0 || s.fill > 1 {
			t.Fatalf("invalid transfer at %.3f s", now)
		}
		if total := s.inGlass + s.inAir + s.inBottle; math.Abs(total-bottleML) > .001 {
			t.Fatalf("beer budget %.5f mL at %.3f s", total, now)
		}
		if s.zoom != 1 && (s.fill != 1 || s.inAir > 0) {
			t.Fatalf("glass was offered before pour finished at %.3f s", now)
		}
		if s.fill > 0 && s.top+1 < s.rim.y+105*math.Abs(s.rim.sin) {
			t.Fatalf("liquid would spill over the lower rim at %.3f s", now)
		}
		// The stream must pass through the aperture on every single
		// frame, including while the tumbler is changing orientation.
		for j, n := range s.trail {
			v := s.rim.local(n.x, n.y)
			if v.y >= 0 && v.y <= floor && math.Abs(v.x)+n.radius > glassRadius(v.y)-7 {
				t.Fatalf("jet hit the side at %.3f s", now)
			}
			if j > 0 && (n.x < s.trail[j-1].x || n.y < s.trail[j-1].y) {
				t.Fatalf("jet folded at %.3f s", now)
			}
			if n.radius > 2 && s.trail.shade(n.x, n.y, now, rgb{}).r < 50 {
				t.Fatalf("gap in stream at %.3f s", now)
			}
		}
		previous = s
	}
	if previous.fill != 1 || previous.zoom != keys[5].zoom || previous.head != foamShare || previous.inAir != 0 {
		t.Fatal("missing final serving pose")
	}
}

func TestFlightBeforeAndAfterPour(t *testing.T) {
	p := newPour()
	start := p.frame(pourStart + .08)
	if start.inAir <= 0 || start.inGlass != 0 || len(start.trail) == 0 {
		t.Fatal("glass filled before the jet arrived")
	}
	last := p.frame(detach + .04)
	if len(last.trail) != 0 || last.drop.radius == 0 || math.Abs(last.inAir-p.dropML) > 1e-6 || last.drop.y <= p.drop.start.y {
		t.Fatal("missing final free-falling drop")
	}
	if last.inGlass >= p.full || p.frame(detach+.15).inGlass != p.full {
		t.Fatal("last drop was not transferred at impact")
	}
}
