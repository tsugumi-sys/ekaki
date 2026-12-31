package main

import (
	"math"
	"testing"
)

func TestFixedHeadingAndScale(t *testing.T) {
	for _, enter := range []bool{false, true} {
		first := motion(0, enter)
		if (first.squid.origin.x > width) != enter {
			t.Fatalf("enter=%t: wrong starting position %v", enter, first.squid.origin)
		}
		for i := range frames {
			q := motion(float64(i)/fps, enter)
			if q.squid.axis != first.squid.axis {
				t.Fatalf("enter=%t, frame %d: squid turned", enter, i)
			}
			if q.squid.size != first.squid.size || q.fish.size != first.fish.size {
				t.Fatalf("frame %d: animal scale changed", i)
			}
		}
	}
}

func TestGlide(t *testing.T) {
	start := motion(0, true)
	last := start.fish.origin.x
	for i := 1; i <= int(hit*fps); i++ {
		q := motion(float64(i)/fps, true)
		if q.fish.origin.x >= last {
			t.Fatalf("frame %d: fish stopped coasting", i)
		}
		if q.t > .7 && q.t < hit-.1 && math.Abs(q.flex(1)) > .001 {
			t.Fatalf("frame %d: unexpected tail beat during glide", i)
		}
		last = q.fish.origin.x
	}
	if start.fish.origin.x-last > width/4 {
		t.Fatal("fish swims more than a quarter of the shot")
	}
}

func TestStrikeFromDistance(t *testing.T) {
	// Keep clear water between the folded arms and the fish until the
	// strike. The tentacles go from hidden to attached in one frame.
	for i := range frames {
		q := motion(float64(i)/fps, true)
		if q.aim == 1 && q.t <= hit {
			d := q.squid.origin.sub(q.fish.origin)
			if math.Hypot(d.x, d.y) < 0.4*width {
				t.Fatalf("frame %d: squid closed the gap before striking", i)
			}
		}
		if q.t < hit && q.reach != 0 {
			t.Fatalf("frame %d: tentacles visible before contact", i)
		}
	}
}

func TestAimAndHold(t *testing.T) {
	contact := motion(hit, true)
	for i := range frames {
		q := motion(float64(i)/fps, true)
		if q.t < 2.24 {
			continue
		}
		d := q.squid.origin.sub(q.fish.origin)
		miss := math.Abs(d.x*q.squid.normal.x + d.y*q.squid.normal.y)
		if d.x <= 0 || d.y >= 0 || q.fish.axis.x <= 0 || miss > 1 {
			t.Fatalf("frame %d: squid must aim at the shoulder from above and behind", i)
		}
		if q.t >= hit {
			for _, delta := range []vec{q.fish.origin.sub(contact.fish.origin), q.squid.origin.sub(contact.squid.origin)} {
				if q.reach != 1 || math.Hypot(delta.x, delta.y) > 6 {
					t.Fatalf("frame %d: catch did not hold in place", i)
				}
			}
		}
	}
}
