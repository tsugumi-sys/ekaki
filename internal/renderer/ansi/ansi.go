// Package ansi draws two vertical pixels in each terminal cell.
package ansi

import (
	"bytes"
	"fmt"
	"io"

	"ekaki/internal/canvas"
)

type cell struct{ top, bottom int }

type Renderer struct {
	Mode                Mode
	Background          canvas.Pixel
	Scale               int
	MaxWidth, MaxHeight int

	colors   map[canvas.Pixel]int
	previous []cell
	width    int
	buf      bytes.Buffer
}

// Draw leaves the cursor on the last row. Successive calls update only
// changed runs, with one write per frame and no absolute screen coordinates.
func (r *Renderer) Draw(w io.Writer, c canvas.Canvas) error {
	c = c.Fit(r.MaxWidth, r.MaxHeight)
	if err := canvas.CheckSize(c.Width, c.Height, 1, r.Scale); err != nil {
		return err
	}
	width, height := c.Width*r.Scale, c.Height*r.Scale
	rows := (height + 1) / 2
	b := &r.buf
	b.Reset()
	if r.width != 0 && (width != r.width || rows*width != len(r.previous)) {
		// A watched document changed size. Erase just the old drawing.
		for y := len(r.previous) / r.width; y > 1; y-- {
			b.WriteString("\r\x1b[2K\x1b[A")
		}
		b.WriteString("\r\x1b[2K")
		r.previous = nil
	}
	first := r.previous == nil
	if first {
		r.width = width
		r.previous = make([]cell, width*rows)
	}
	last := cell{-1, -1}
	cursorY, cursorX := rows-1, -1
	for y := range rows {
		if first && y > 0 {
			// Some terminals fill the rest of a line with the active
			// background on line feed. End the color run before moving.
			if r.Mode != Mono {
				b.WriteString("\x1b[0m")
				last = cell{-1, -1}
			}
			b.WriteByte('\n')
		}
		for x := range width {
			top := c.Pixels[(2*y/r.Scale)*c.Width+x/r.Scale]
			bottom := r.Background
			if 2*y+1 < height {
				bottom = c.Pixels[((2*y+1)/r.Scale)*c.Width+x/r.Scale]
			}
			next := cell{r.code(top), r.code(bottom)}
			idx := y*width + x
			if !first && r.previous[idx] == next {
				continue
			}
			if !first && (y != cursorY || x != cursorX) {
				b.WriteByte('\r')
				moveY(b, y-cursorY)
				if x != 0 {
					fmt.Fprintf(b, "\x1b[%dC", x)
				}
			}
			if r.Mode == Mono {
				b.WriteRune([4]rune{' ', '▄', '▀', '█'}[next.top*2+next.bottom])
			} else {
				if last.top != next.top {
					r.Mode.setColor(b, next.top, false)
				}
				if last.bottom != next.bottom {
					r.Mode.setColor(b, next.bottom, true)
				}
				b.WriteRune('▀')
			}
			r.previous[idx], last = next, next
			cursorX, cursorY = x+1, y
		}
	}
	if b.Len() == 0 {
		return nil
	}
	if r.Mode != Mono {
		b.WriteString("\x1b[0m")
	}
	moveY(b, rows-1-cursorY)
	_, err := w.Write(b.Bytes())
	return err
}

func moveY(b *bytes.Buffer, delta int) {
	if delta < 0 {
		fmt.Fprintf(b, "\x1b[%dA", -delta)
	} else if delta > 0 {
		fmt.Fprintf(b, "\x1b[%dB", delta)
	}
}
