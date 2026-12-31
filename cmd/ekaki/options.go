package main

import (
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"ekaki/internal/canvas"
	"ekaki/internal/renderer"
	"ekaki/internal/renderer/ansi"
	"ekaki/internal/renderer/kitty"
)

const usage = `ekaki — terminal pixel art and animation

Usage:
  ekaki --version
  ekaki new FILE.json WIDTHxHEIGHT
  ekaki view FILE.json|FILE.gif [--frame N] [--watch] [--renderer auto|kitty|ansi]
  ekaki play FILE.json|FILE.gif [--loop] [--speed N] [--watch] [--renderer auto|kitty|ansi]
  ekaki info FILE.json
  ekaki validate FILE.json
  ekaki import FILE.png|FILE.gif FILE.json
  ekaki export FILE.json FILE.png|FILE.gif|FILE.ansi [--frame N]

Use "ekaki COMMAND --help" for rendering and playback options.
`

type options struct {
	frame       int
	selectFrame bool
	loop, watch bool
	speed       float64
	scale       int
	width       int
	height      int
	bg          *canvas.Pixel
	mode        ansi.Mode
	backend     string
}

// Resolve the backend just once, including for watched files. A reduced
// color mode explicitly asks for the corresponding ANSI representation.
func (o *options) configureTerminal(out io.Writer) {
	if o.backend == "auto" {
		o.backend = "ansi"
		if o.mode == ansi.TrueColor && kitty.Supported(os.Stdin, out) {
			o.backend = "kitty"
		}
	}
	cols, rows := terminalSize(out)
	if o.backend == "kitty" {
		if o.width == 0 || (cols > 0 && o.width > cols) {
			o.width = cols
		}
		o.height = max(0, rows-1)
	} else if o.width == 0 && o.scale == 1 {
		o.width, o.height = cols, max(0, 2*(rows-1))
	}
}

func (o options) renderer() renderer.Renderer {
	if o.backend == "kitty" {
		return &kitty.Renderer{Columns: o.width, Rows: o.height, Scale: o.scale, Background: o.bg}
	}
	bg := canvas.Pixel{A: 255}
	if o.bg != nil {
		bg = *o.bg
	}
	return &ansi.Renderer{Mode: o.mode, Background: bg, Scale: o.scale, MaxWidth: o.width, MaxHeight: o.height}
}

func (o *options) parse(args []string, out io.Writer) ([]string, error) {
	command := args[0]
	o.scale, o.speed = 1, 1
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var mode, background string
	want := 1
	switch command {
	case "new", "import", "export":
		want = 2
	case "view", "play", "info", "validate":
	default:
		return nil, fmt.Errorf("unknown command %q (try ekaki --help)", command)
	}
	if command == "view" || command == "export" {
		flags.IntVar(&o.frame, "frame", 0, "zero-based frame (GIF exports all frames by default)")
	}
	if command == "view" || command == "play" {
		flags.StringVar(&o.backend, "renderer", "auto", "terminal renderer: auto, kitty, ansi")
		flags.BoolVar(&o.watch, "watch", false, "reload when the input changes")
	}
	if command == "play" {
		flags.BoolVar(&o.loop, "loop", false, "repeat until interrupted")
		flags.Float64Var(&o.speed, "speed", 1, "playback speed multiplier")
	}
	if command == "view" || command == "play" || command == "export" {
		flags.IntVar(&o.width, "width", 0, "limit width in pixels before scaling (Kitty: placement columns)")
		flags.IntVar(&o.scale, "scale", 1, "positive integer zoom")
		flags.StringVar(&background, "background", "", "opaque background #RRGGBB (default black in terminal)")
		flags.StringVar(&mode, "color-mode", "truecolor", "ANSI colors: truecolor, 256, 16, mono")
	}
	paths, err := parseArgs(flags, args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(out, usage)
		flags.SetOutput(out)
		flags.PrintDefaults()
		return nil, flag.ErrHelp
	}
	if err != nil {
		return nil, err
	}
	if len(paths) != want {
		return nil, fmt.Errorf("%s expects %d argument(s) (try ekaki %s --help)", command, want, command)
	}

	set := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })
	o.selectFrame = set["frame"]
	o.mode = ansi.Mode(mode)
	switch {
	case set["renderer"] && o.backend != "auto" && o.backend != "kitty" && o.backend != "ansi":
		return nil, fmt.Errorf("--renderer must be auto, kitty or ansi")
	case o.backend == "kitty" && o.mode != ansi.TrueColor:
		return nil, fmt.Errorf("reduced color modes require the ANSI renderer")
	case o.speed <= 0 || math.IsNaN(o.speed) || math.IsInf(o.speed, 0):
		return nil, fmt.Errorf("--speed must be a positive finite number")
	case o.scale < 1:
		return nil, fmt.Errorf("--scale must be a positive integer")
	case set["width"] && o.width < 1:
		return nil, fmt.Errorf("--width must be a positive integer")
	case set["color-mode"] && !o.mode.Valid():
		return nil, fmt.Errorf("unknown --color-mode %q", mode)
	case set["color-mode"] && command == "export" && extension(paths[1]) != ".ansi":
		return nil, fmt.Errorf("--color-mode applies to ANSI output only")
	}
	if set["background"] {
		rgb, err := hex.DecodeString(strings.TrimPrefix(background, "#"))
		if err != nil || len(rgb) != 3 || !strings.HasPrefix(background, "#") {
			return nil, fmt.Errorf("--background must be #RRGGBB")
		}
		o.bg = &canvas.Pixel{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
	}
	return paths, nil
}

// flag stops at the first positional argument. Continue parsing so options
// can go before or after the file names, while respecting an explicit "--".
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var paths []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		used := len(args) - fs.NArg()
		if used > 0 && args[used-1] == "--" {
			return append(paths, fs.Args()...), nil
		}
		args = fs.Args()
		if len(args) > 0 {
			paths = append(paths, args[0])
			args = args[1:]
		}
	}
	return paths, nil
}
