package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/gif"
	"ekaki/internal/codec/json"
	"ekaki/internal/codec/png"
)

func extension(path string) string { return strings.ToLower(filepath.Ext(path)) }

func create(path, size string) error {
	w, h, _ := strings.Cut(size, "x")
	width, ew := strconv.Atoi(w)
	height, eh := strconv.Atoi(h)
	if ew != nil || eh != nil {
		return fmt.Errorf("expected WIDTHxHEIGHT, got %q", size)
	}
	if err := canvas.CheckSize(width, height, 1, 1); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	err = json.Encode(f, animation.Still(canvas.New(width, height)))
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(path)
	}
	return err
}

func importFile(src, dst string) error {
	if extension(dst) != ".json" {
		return fmt.Errorf("import destination must be .json")
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	var a animation.Animation
	switch extension(src) {
	case ".png":
		a, err = png.Decode(f)
	case ".gif":
		a, err = gif.Decode(f)
	default:
		return fmt.Errorf("import expects a .png or .gif file")
	}
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	return writeFile(dst, func(w io.Writer) error { return json.Encode(w, a) })
}

func exportFile(path string, a animation.Animation, o options) error {
	ext := extension(path)
	if o.selectFrame || ext != ".gif" {
		a.Frames = a.Frames[o.frame : o.frame+1]
	}
	a = o.fit(a)
	c := a.Frames[0].Canvas
	if err := canvas.CheckSize(c.Width, c.Height, len(a.Frames), o.scale); err != nil {
		return err
	}
	return writeFile(path, func(w io.Writer) error {
		switch ext {
		case ".png":
			return png.Encode(w, c.Render(o.scale, o.bg))
		case ".gif":
			frames := make([]animation.Frame, len(a.Frames))
			for i, f := range a.Frames {
				frames[i] = animation.Frame{Canvas: f.Canvas.Render(o.scale, o.bg), Duration: f.Duration}
			}
			return gif.Encode(w, animation.Animation{Frames: frames})
		case ".ansi":
			return view(w, o.renderer(), c)
		default:
			return fmt.Errorf("export expects a .png, .gif or .ansi destination")
		}
	})
}

// Encode beside the destination so a failed conversion leaves it intact.
func writeFile(path string, encode func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".ekaki-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := errors.Join(encode(f), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
