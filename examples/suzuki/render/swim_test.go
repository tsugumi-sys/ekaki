package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"ekaki/internal/codec/gif"
)

func TestSwimmingSprites(t *testing.T) {
	const dir = "../../assets/characters"
	for _, m := range species {
		t.Run(m.name, func(t *testing.T) {
			texture, err := m.readTexture(dir)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(m.frame(texture, 0).Pixels, m.frame(texture, 1).Pixels) {
				t.Fatal("swim cycle does not return to the starting pose")
			}
			file, err := os.Open(filepath.Join(dir, m.name, "swim.gif"))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			a, err := gif.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			if len(a.Frames) != frames {
				t.Fatalf("got %d frames, want %d", len(a.Frames), frames)
			}
			for i, f := range a.Frames {
				c := f.Canvas
				if c.Width != width || c.Height != height || f.Duration != 40*time.Millisecond {
					t.Fatalf("unexpected size or timing at frame %d", i)
				}
				visible := 0
				for j, col := range c.Pixels {
					if col.A == 0 {
						continue
					}
					visible++
					x, y := j%width, j/width
					if x == 0 || x == width-1 || y == 0 || y == height-1 {
						t.Fatalf("frame %d touches the edge at %d,%d", i, x, y)
					}
				}
				if visible == 0 {
					t.Fatalf("empty frame %d", i)
				}
			}
		})
	}
}

func TestTailBeat(t *testing.T) {
	for _, m := range species {
		var head, tail float64
		for i := range frames {
			p := m.swim(float64(i) / frames)
			for j := 1; j < len(p.chain); j++ {
				a, b := p.chain[j-1], p.chain[j]
				if math.Abs(math.Hypot(b.x-a.x, b.z-a.z)-1) > 1e-9 {
					t.Fatalf("%s spine stretches at joint %d", m.name, j)
				}
			}
			// The shoulders lead. Most lateral motion is in the tail.
			head = max(head, math.Abs(p.chain[120].sine))
			tail = max(tail, math.Abs(p.chain[950].sine))
		}
		if tail < 2*head {
			t.Fatalf("%s tail does not drive the stroke", m.name)
		}
	}
}
