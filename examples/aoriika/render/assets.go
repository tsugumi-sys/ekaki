package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/gif"
	"ekaki/internal/codec/json"
	"ekaki/internal/codec/png"
)

// Each action lives in local coordinates. Phase 1 returns to phase 0,
// so a loop never needs an extra copy of its first frame.
type asset struct {
	path         string
	count, still int
	draw         func(phase float64) canvas.Canvas
}

func (r scene) assets() []asset {
	return []asset{
		{"characters/aoriika/idle", 50, 0, r.idle},
		{"characters/aoriika/swim", 30, 0, r.swim},
		{"characters/aoriika/hover", 100, 0, hover},
		{"characters/aoriika/hunt", 40, 16, r.hunt},
		{"characters/aji/swim", 25, 0, r.fishStroke},
		{"backgrounds/ocean", 1, 0, func(float64) canvas.Canvas {
			return r.sea.Fit(width, height)
		}},
		{"effects/bubbles", 60, 0, bubbles},
	}
}

// Crop the same rectangle on every frame to keep the anchor stationary.
// Unpainted samples retain zero alpha through the area reduction.
func (s screen) sprite(x, y, w, h int) canvas.Canvas {
	c := canvas.New(w*samples, h*samples)
	for j := range c.Height {
		from := (y*samples+j)*stride + x*samples
		copy(c.Pixels[j*c.Width:(j+1)*c.Width], s.pixels[from:from+c.Width])
	}
	return c.Fit(w, h)
}

func (r scene) idle(phase float64) canvas.Canvas {
	return r.squidLayer(phase, .12+.09*math.Sin(tau*phase), 0, 0).sprite(144, 12, 192, 160)
}

func (r scene) swim(phase float64) canvas.Canvas {
	return r.squidLayer(phase, .69+.13*math.Sin(tau*phase-.4), 0, 0).sprite(144, 12, 192, 160)
}

func (r scene) hunt(phase float64) canvas.Canvas {
	aim := ease(.02, .31, phase) * ease(.95, .63, phase)
	open := ease(.30, .40, phase) * ease(.78, .62, phase)
	// The two clubs reach the target on frame 16, then ease back
	// between the short arms. The target itself is never painted.
	reach := ease(.375, .40, phase) * ease(.74, .56, phase)
	return r.squidLayer(phase, aim, open, reach).sprite(48, 12, 288, 192)
}

func (r scene) squidLayer(phase, aim, open, reach float64) screen {
	s := newScreen()
	q := shot{squid: orient(vec{216, 104, 0}, .50, .864), aim: aim, reach: reach}
	// One full travelling wave per loop. Keep highlights opaque and
	// let light through the thinner parts of each fin on new backgrounds.
	q.t = phase / finRate
	r.finWaves(s, q)
	for i, c := range s.pixels {
		if c.A != 0 {
			s.pixels[i].A = uint8(min(255, 128+int(c.R)/2+int(c.G)/4))
		}
	}
	q.t = 1.2 + .55*math.Sin(tau*phase)
	r.mantle(s, q)
	q.t = 1.2 + .48*math.Sin(tau*phase-.8)
	r.crown(s, q, open)
	if reach > 0 {
		q.t = hit + (phase-.40)*1.6
		distance := 22 + 150*reach
		q.fish = orient(q.squid.origin.sub(q.squid.axis.mul(distance)), 0, .72)
		s.strike(q)
	}
	return s
}

func (r scene) fishStroke(phase float64) canvas.Canvas {
	s := newScreen()
	// One tail beat followed by a short glide, with no forward translation.
	q := shot{fish: orient(vec{20, 20, 0}, .04+.025*math.Sin(tau*phase), .72), t: phase - .12}
	r.aji(s, q)
	return s.sprite(0, 0, 80, 40)
}

func (r scene) writeAssets(dir string) error {
	for _, item := range r.assets() {
		base := filepath.Join(dir, item.path)
		if err := os.MkdirAll(filepath.Dir(base), 0755); err != nil {
			return err
		}
		if err := item.write(base); err != nil {
			return fmt.Errorf("%s: %w", item.path, err)
		}
	}
	return nil
}

func (item asset) write(base string) error {
	a := animation.Animation{Frames: make([]animation.Frame, item.count)}
	for i := range a.Frames {
		a.Frames[i] = animation.Frame{Canvas: item.draw(float64(i) / float64(item.count)), Duration: time.Second / fps}
	}
	// Quantize once for the whole action. GIF has binary transparency,
	// so restore partial coverage for the editable JSON and the PNG.
	var data bytes.Buffer
	if err := gif.EncodeShared(&data, a); err != nil {
		return err
	}
	if item.count > 1 {
		if err := os.WriteFile(base+".gif", data.Bytes(), 0644); err != nil {
			return err
		}
	}
	indexed, err := gif.Decode(bytes.NewReader(data.Bytes()))
	if err != nil {
		return err
	}
	for i, f := range indexed.Frames {
		for j, p := range f.Canvas.Pixels {
			if p.A != 0 {
				f.Canvas.Pixels[j].A = a.Frames[i].Canvas.Pixels[j].A
			}
		}
	}
	data.Reset()
	if err := png.Encode(&data, indexed.Frames[item.still].Canvas); err != nil {
		return err
	}
	if err := os.WriteFile(base+".png", data.Bytes(), 0644); err != nil {
		return err
	}
	data.Reset()
	if err := json.Encode(&data, indexed); err != nil {
		return err
	}
	return os.WriteFile(base+".json", data.Bytes(), 0644)
}
