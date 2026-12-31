// Package json reads and writes version 1 of the ekaki format.
package json

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
)

type document struct {
	Version int      `json:"version"`
	Width   int      `json:"width"`
	Height  int      `json:"height"`
	Palette []string `json:"palette"`
	Frames  []frame  `json:"frames"`
}

type frame struct {
	Duration int64     `json:"duration"`
	Pixels   [][]index `json:"pixels"`
}

type index int

// The default integer decoder silently treats null as index zero.
func (i *index) UnmarshalJSON(b []byte) error {
	n, err := strconv.Atoi(string(b))
	if err != nil {
		return fmt.Errorf("expected an integer palette index, got %s", b)
	}
	*i = index(n)
	return nil
}

func Decode(r io.Reader) (animation.Animation, error) {
	var a animation.Animation
	var d document
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return a, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return a, fmt.Errorf("unexpected data after JSON document")
	}
	if d.Version != 1 {
		return a, fmt.Errorf("unsupported version %d (expected 1)", d.Version)
	}
	if err := canvas.CheckSize(d.Width, d.Height, len(d.Frames), 1); err != nil {
		return a, err
	}
	if len(d.Palette) == 0 {
		return a, fmt.Errorf("palette must contain at least one color")
	}
	palette := make([]canvas.Pixel, len(d.Palette))
	for i, s := range d.Palette {
		var rgba [4]byte
		if len(s) != 9 || s[0] != '#' {
			return a, fmt.Errorf("palette[%d]: expected #RRGGBBAA", i)
		}
		if _, err := hex.Decode(rgba[:], []byte(s[1:])); err != nil {
			return a, fmt.Errorf("palette[%d]: %w", i, err)
		}
		palette[i] = canvas.Pixel{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}
	}
	for i, f := range d.Frames {
		if f.Duration <= 0 || f.Duration > math.MaxInt64/int64(time.Millisecond) {
			return a, fmt.Errorf("frames[%d].duration: expected positive milliseconds within time.Duration range", i)
		}
		if len(f.Pixels) != d.Height {
			return a, fmt.Errorf("frames[%d].pixels: got %d rows, expected %d", i, len(f.Pixels), d.Height)
		}
		c := canvas.New(d.Width, d.Height)
		for y, row := range f.Pixels {
			if len(row) != d.Width {
				return a, fmt.Errorf("frames[%d].pixels[%d]: got %d columns, expected %d", i, y, len(row), d.Width)
			}
			for x, idx := range row {
				if idx < 0 || int(idx) >= len(palette) {
					return a, fmt.Errorf("frames[%d].pixels[%d][%d]: palette index %d out of range", i, y, x, idx)
				}
				c.Pixels[y*d.Width+x] = palette[idx]
			}
		}
		a.Frames = append(a.Frames, animation.Frame{Canvas: c, Duration: time.Duration(f.Duration) * time.Millisecond})
	}
	return a, nil
}

// Encode keeps one pixel row per line so the file is easy to edit and diff.
func Encode(w io.Writer, a animation.Animation) error {
	out := bufio.NewWriter(w)
	first := a.Frames[0].Canvas
	fmt.Fprintf(out, "{\n  \"version\": 1,\n  \"width\": %d,\n  \"height\": %d,\n  \"palette\": [\n", first.Width, first.Height)
	indices := make(map[canvas.Pixel]int)
	for _, f := range a.Frames {
		for _, p := range f.Canvas.Pixels {
			if _, ok := indices[p]; ok {
				continue
			}
			if len(indices) > 0 {
				out.WriteString(",\n")
			}
			indices[p] = len(indices)
			fmt.Fprintf(out, "    \"#%02X%02X%02X%02X\"", p.R, p.G, p.B, p.A)
		}
	}
	out.WriteString("\n  ],\n  \"frames\": [\n")
	row := make([]int, first.Width)
	for i, f := range a.Frames {
		if i != 0 {
			out.WriteString(",\n")
		}
		fmt.Fprintf(out, "    {\n      \"duration\": %d,\n      \"pixels\": [\n", f.Duration.Milliseconds())
		for y := range first.Height {
			if y != 0 {
				out.WriteString(",\n")
			}
			for x := range row {
				row[x] = indices[f.Canvas.Pixels[y*first.Width+x]]
			}
			b, err := json.Marshal(row)
			if err != nil {
				return err
			}
			out.WriteString("        ")
			out.Write(b)
		}
		out.WriteString("\n      ]\n    }")
	}
	out.WriteString("\n  ]\n}\n")
	return out.Flush()
}
