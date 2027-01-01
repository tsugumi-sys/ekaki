package main

import (
	"math"
	"testing"
)

func TestDoubleLift(t *testing.T) {
	prev := retrieve(pursuit(0))
	for i := 1; float64(i)/fps <= jigHit; i++ {
		at := float64(i) / fps
		j := retrieve(pursuit(at))
		rising := (at > firstLift && at <= firstPeak) || (at > secondLift && at <= fallStart)
		if (j.origin.y < prev.origin.y) != rising || j.origin.x < prev.origin.x {
			t.Fatalf("frame %d: unexpected reversal during the retrieve", i)
		}
		if at > fallStart+.3 && j.axis.y >= 0 {
			t.Fatalf("frame %d: expected a nose-down fall", i)
		}
		prev = j
	}
}

func TestTentacleCatchAndPull(t *testing.T) {
	distance := func(q shot) float64 {
		d := q.squid.origin.sub(retrieve(q).origin)
		return math.Hypot(d.x, d.y)
	}
	hitPose := pursuit(jigHit)
	if hitPose.reach != 1 || distance(hitPose) < 130 {
		t.Fatal("the tentacles must catch the jig beyond the short arms")
	}
	prev := retrieve(pursuit(pullStart))
	for i := 0; float64(i)/fps <= hookSet; i++ {
		at := float64(i) / fps
		q := pursuit(at)
		j := retrieve(q)
		switch {
		case at < jigHit-.15:
			if q.reach != 0 || distance(q) < 120 {
				t.Fatalf("frame %d: premature contact", i)
			}
		case at >= jigHit && at <= tucked:
			if q.reach != 1 || (at > pullStart && j.origin.x >= prev.origin.x) {
				t.Fatalf("frame %d: lost the jig during the pull", i)
			}
			prev = j
		case at >= held:
			if q.reach != 0 || distance(q) > 50 {
				t.Fatalf("frame %d: jig should be held by the short arms", i)
			}
		}
	}
}

func TestHookSetAndLift(t *testing.T) {
	before, jig := jigMotion(hookSet)
	catch, raised := jigMotion(hooked)
	if raised.at(-36, 0, 0).y >= jig.at(-36, 0, 0).y-40 ||
		math.Abs(catch.squid.origin.y-before.squid.origin.y) > 2 {
		t.Fatal("the jig should lift before the squid reacts")
	}
	for i := int(hooked * fps); i < jigFrames; i++ {
		q, j := jigMotion(float64(i) / fps)
		anchor := j.at(hookX, hookY, 0)
		for _, z := range []float64{-1, 1} {
			start := q.squid.at(-12, 0, z*9)
			_, _, end := liftedArm(q, j, start, 0, z, 0)
			if math.Hypot(end.x-anchor.x, end.y-anchor.y) > 6 {
				t.Fatalf("frame %d: arm slipped off hook", i)
			}
		}
	}
	last, _ := jigMotion(fadeEnd)
	if last.squid.at(137, 0, 0).y >= 0 {
		t.Fatal("mantle still visible at the end of the lift")
	}
}

func TestJigFade(t *testing.T) {
	r, err := readReef("../realistic")
	if err != nil {
		t.Fatal(err)
	}
	// Sample the stationary reef outside the path of the squid.
	level := func(at float64) int {
		c := r.jigChase(at)
		p := c.Pixels[len(c.Pixels)-1]
		return int(p.R) + int(p.G) + int(p.B)
	}
	start, middle, end := level(fadeStart), level((fadeStart+fadeEnd)/2), level(float64(jigFrames-1)/fps)
	if start <= middle || middle <= end || end != 0 {
		t.Fatalf("expected fade to black, got %d, %d, %d", start, middle, end)
	}
}
