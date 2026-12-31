package main

import "testing"

func TestReefStrike(t *testing.T) {
	r, err := readReef("../realistic")
	if err != nil {
		t.Fatal(err)
	}
	r.enter = true
	for _, tc := range []struct {
		time   float64
		stalks int
	}{{fire, 0}, {hit, 2}} {
		frame := r.frame(tc.time)
		for _, scale := range []int{1, 2} {
			c := frame.Render(scale, nil)
			if c.Width != width*scale || c.Height != height*scale {
				t.Fatalf("scale %d: got %dx%d", scale, c.Width, c.Height)
			}
			// Count separate pale shafts in the water between the animals.
			count := 0
			bright := false
			for y := c.Height / 2; y < c.Height*4/5; y++ {
				p := c.Pixels[y*c.Width+7*c.Width/16]
				lit := p.R > 128 && p.G > 135 && p.B > 144
				if lit && !bright {
					count++
				}
				bright = lit
			}
			if count != tc.stalks {
				t.Errorf("at %.2fs, scale %d: saw %d stalks, want %d", tc.time, scale, count, tc.stalks)
			}
		}
	}
}
