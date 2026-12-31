package ansi

import (
	"bytes"
	"fmt"
	"image/color"

	"ekaki/internal/canvas"
)

type Mode string

const (
	TrueColor Mode = "truecolor"
	Indexed   Mode = "256"
	Basic     Mode = "16"
	Mono      Mode = "mono"
)

func (m Mode) Valid() bool {
	return m == TrueColor || m == Indexed || m == Basic || m == Mono
}

var basic = color.Palette{
	color.RGBA{0, 0, 0, 255}, color.RGBA{128, 0, 0, 255}, color.RGBA{0, 128, 0, 255}, color.RGBA{128, 128, 0, 255},
	color.RGBA{0, 0, 128, 255}, color.RGBA{128, 0, 128, 255}, color.RGBA{0, 128, 128, 255}, color.RGBA{192, 192, 192, 255},
	color.RGBA{128, 128, 128, 255}, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{255, 255, 0, 255},
	color.RGBA{0, 0, 255, 255}, color.RGBA{255, 0, 255, 255}, color.RGBA{0, 255, 255, 255}, color.RGBA{255, 255, 255, 255},
}

// The xterm cube and gray ramp start at index 16. The first 16 entries
// depend on the user's terminal theme.
var extended = func() color.Palette {
	var p color.Palette
	steps := []uint8{0, 95, 135, 175, 215, 255}
	for _, r := range steps {
		for _, g := range steps {
			for _, b := range steps {
				p = append(p, color.RGBA{r, g, b, 255})
			}
		}
	}
	for i := range 24 {
		v := uint8(8 + 10*i)
		p = append(p, color.RGBA{v, v, v, 255})
	}
	return p
}()

func (r *Renderer) code(p canvas.Pixel) int {
	p = canvas.Over(p, r.Background)
	switch r.Mode {
	case Mono:
		if 299*int(p.R)+587*int(p.G)+114*int(p.B) >= 128000 {
			return 1
		}
		return 0
	case Indexed, Basic:
		if n, ok := r.colors[p]; ok {
			return n
		}
		var n int
		if r.Mode == Indexed {
			n = 16 + extended.Index(p)
		} else {
			n = basic.Index(p)
		}
		if r.colors == nil {
			r.colors = make(map[canvas.Pixel]int)
		}
		r.colors[p] = n
		return n
	default:
		return int(p.R)<<16 | int(p.G)<<8 | int(p.B)
	}
}

func (m Mode) setColor(b *bytes.Buffer, code int, background bool) {
	base := 30
	if background {
		base = 40
	}
	switch m {
	case TrueColor:
		fmt.Fprintf(b, "\x1b[%d;2;%d;%d;%dm", base+8, code>>16, (code>>8)&255, code&255)
	case Indexed:
		fmt.Fprintf(b, "\x1b[%d;5;%dm", base+8, code)
	case Basic:
		if code >= 8 {
			base += 60
		}
		fmt.Fprintf(b, "\x1b[%dm", base+code%8)
	}
}
