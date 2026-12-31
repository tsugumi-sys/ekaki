package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/json"
)

// scripts/package-release.sh sets this to the release tag at link time.
var version = "dev"

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "ekaki:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, diagnostics io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		_, err := io.WriteString(out, usage)
		return err
	}
	if len(args) == 1 && args[0] == "--version" {
		_, err := fmt.Fprintln(out, "ekaki", version)
		return err
	}
	command := args[0]
	var o options
	paths, err := o.parse(args, out)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	path := paths[0]
	switch command {
	case "new":
		return create(path, paths[1])
	case "import":
		return importFile(path, paths[1])
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var a animation.Animation
	if command == "view" || command == "play" {
		a, err = decodeDisplay(path, data)
	} else {
		a, err = json.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if o.frame < 0 || o.frame >= len(a.Frames) {
		return fmt.Errorf("--frame must be between 0 and %d", len(a.Frames)-1)
	}
	switch command {
	case "validate":
		_, err = fmt.Fprintln(out, "OK")
	case "info":
		err = info(out, a)
	case "export":
		if filepath.Clean(path) == filepath.Clean(paths[1]) {
			return fmt.Errorf("input and output must be different files")
		}
		err = exportFile(paths[1], a, o)
	case "view", "play":
		ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		o.configureTerminal(out)
		err = display(ctx, out, diagnostics, path, data, a, command == "play", o)
	}
	return err
}

func info(out io.Writer, a animation.Animation) error {
	c := a.Frames[0].Canvas
	var ms int64
	colors := make(map[canvas.Pixel]bool)
	for _, f := range a.Frames {
		ms += f.Duration.Milliseconds()
		for _, p := range f.Canvas.Pixels {
			colors[p] = true
		}
	}
	_, err := fmt.Fprintf(out, "Version: 1\nSize: %dx%d\nFrames: %d\nDuration: %d ms\nColors used: %d\n", c.Width, c.Height, len(a.Frames), ms, len(colors))
	return err
}
