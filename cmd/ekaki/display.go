package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/gif"
	"ekaki/internal/codec/json"
	"ekaki/internal/renderer"
)

func view(w io.Writer, r renderer.Renderer, c canvas.Canvas) error {
	if err := r.Draw(w, c); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w)
	return err
}

func (o options) fit(a animation.Animation) animation.Animation {
	for i, f := range a.Frames {
		a.Frames[i].Canvas = f.Canvas.Fit(o.width, o.height)
	}
	return a
}

// Playback can use the full-resolution GIF without creating a much
// larger intermediate JSON document. Watch uses the same decoder.
func decodeDisplay(path string, data []byte) (animation.Animation, error) {
	if extension(path) == ".gif" {
		return gif.Decode(bytes.NewReader(data))
	}
	return json.Decode(bytes.NewReader(data))
}

func (o options) reload(path string, data []byte) (animation.Animation, error) {
	a, err := decodeDisplay(path, data)
	if err != nil {
		return a, err
	}
	if o.frame >= len(a.Frames) {
		return a, fmt.Errorf("frame %d no longer exists", o.frame)
	}
	c := a.Frames[0].Canvas
	return a, canvas.CheckSize(c.Width, c.Height, 1, o.scale)
}

func display(ctx context.Context, out, diagnostics io.Writer, path string, data []byte, a animation.Animation, play bool, o options) error {
	r := o.renderer()
	if !play && !o.watch {
		return view(out, r, a.Frames[o.frame].Canvas)
	}
	defer io.WriteString(out, "\x1b[0m\x1b[?25h\n")
	if _, err := io.WriteString(out, "\x1b[?25l"); err != nil {
		return err
	}
	var poll <-chan time.Time
	if o.watch {
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		poll = ticker.C
	}
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	var next <-chan time.Time
	i := o.frame
	redraw := true
	var lastError string
	for {
		if redraw {
			f := a.Frames[i]
			start := time.Now()
			if err := r.Draw(out, f.Canvas); err != nil {
				return err
			}
			redraw = false
			if timer != nil {
				timer.Stop()
				next = nil
			}
			// A looping still can wait for a new file or cancellation.
			if play && !(o.loop && len(a.Frames) == 1) {
				d := float64(f.Duration) / o.speed
				if d >= float64(math.MaxInt64) {
					return fmt.Errorf("frame delay too long at speed %g", o.speed)
				}
				timer = time.NewTimer(max(time.Millisecond, time.Duration(d)) - time.Since(start))
				next = timer.C
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-next:
			i++
			if i == len(a.Frames) {
				if !o.loop {
					if !o.watch {
						return nil
					}
					next = nil
					continue
				}
				i = 0
			}
			redraw = true
		case <-poll:
			// Compare content so even same-size saves and atomic renames work.
			b, err := os.ReadFile(path)
			var updated animation.Animation
			if err != nil {
				data = nil
			} else if data != nil && bytes.Equal(data, b) {
				continue
			} else {
				data = b
				updated, err = o.reload(path, b)
			}
			if err != nil {
				// Editors can briefly leave an empty or incomplete file.
				if err.Error() != lastError {
					fmt.Fprintf(diagnostics, "\nekaki: %v (watching for changes)\n", err)
					lastError = err.Error()
					r = o.renderer()
				}
				continue
			}
			lastError = ""
			a, i, redraw = updated, o.frame, true
		}
	}
}
