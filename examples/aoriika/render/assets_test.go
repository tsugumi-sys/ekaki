package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ekaki/internal/codec/gif"
)

func TestSpriteLoops(t *testing.T) {
	r, err := readReef("../realistic")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range r.assets() {
		if item.count == 1 {
			continue
		}
		t.Run(item.path, func(t *testing.T) {
			start, end := item.draw(0), item.draw(1)
			if !slices.Equal(start.Pixels, end.Pixels) {
				t.Fatal("motion does not return to its starting pose")
			}
			file, err := os.Open(filepath.Join("../../assets", item.path+".gif"))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			a, err := gif.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			if len(a.Frames) != item.count {
				t.Fatalf("got %d frames, want %d", len(a.Frames), item.count)
			}
			for i, f := range a.Frames {
				c := f.Canvas
				if c.Bounds() != start.Bounds() {
					t.Fatalf("frame %d: size changed", i)
				}
				visible := false
				for j, p := range c.Pixels {
					if p.A == 0 {
						continue
					}
					visible = true
					x, y := j%c.Width, j/c.Width
					if x == 0 || y == 0 || x == c.Width-1 || y == c.Height-1 {
						t.Fatalf("frame %d: sprite touches boundary at (%d,%d)", i, x, y)
					}
				}
				if !visible {
					t.Fatalf("frame %d: empty sprite", i)
				}
			}
		})
	}
}
