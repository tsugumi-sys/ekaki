// Command render builds two transparent, looping sea bass sprites.
// Run from the repository root with go run ./examples/suzuki/render.
// Each species uses its side.png as the texture for the swimming fish.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/gif"
	"ekaki/internal/codec/json"
	"ekaki/internal/codec/png"
)

const (
	assets = "examples/assets/characters"
	frames = 50
)

func (m model) readTexture(dir string) (canvas.Canvas, error) {
	f, err := os.Open(filepath.Join(dir, m.name, "side.png"))
	if err != nil {
		return canvas.Canvas{}, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return canvas.Canvas{}, err
	}
	c := img.Frames[0].Canvas
	if c.Width != 1040 || c.Height != 480 {
		return canvas.Canvas{}, fmt.Errorf("expected a 1040x480 side view for %s", m.name)
	}
	return c, nil
}

func (m model) render(dir string) error {
	c, err := m.readTexture(assets)
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, m.name)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	a := animation.Animation{Frames: make([]animation.Frame, frames)}
	for i := range a.Frames {
		a.Frames[i] = animation.Frame{Canvas: m.frame(c, float64(i)/frames), Duration: 40 * time.Millisecond}
	}
	// Share one palette to keep the silver scales stable. Read the indexed
	// frames back so ekaki export reproduces the GIF without requantization.
	var data bytes.Buffer
	if err = gif.EncodeShared(&data, a); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "swim.gif"), data.Bytes(), 0644); err != nil {
		return err
	}
	indexed, err := gif.Decode(bytes.NewReader(data.Bytes()))
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, "swim.json"))
	if err != nil {
		return err
	}
	if err = json.Encode(f, indexed); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func main() {
	out := flag.String("out", assets, "parent directory for the generated character assets")
	flag.Parse()
	for _, m := range species {
		if err := m.render(*out); err != nil {
			log.Fatal(err)
		}
	}
}
