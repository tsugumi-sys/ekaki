package ansi

import (
	"bytes"
	"strings"
	"testing"

	"ekaki/internal/canvas"
)

func TestHalfBlocksAndDiff(t *testing.T) {
	r := Renderer{Mode: TrueColor, Scale: 1, Background: canvas.Pixel{B: 255, A: 255}}
	c := canvas.New(3, 3)
	for i := range c.Pixels {
		c.Pixels[i] = canvas.Pixel{R: 255, A: 128}
	}
	var buf bytes.Buffer
	draw := func() string {
		t.Helper()
		buf.Reset()
		if err := r.Draw(&buf, c); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	want := "\x1b[38;2;128;0;127m\x1b[48;2;128;0;127m▀▀▀\x1b[0m\n\x1b[38;2;128;0;127m\x1b[48;2;0;0;255m▀▀▀\x1b[0m"
	if got := draw(); got != want {
		t.Fatalf("first draw = %q, want %q", got, want)
	}
	if got := draw(); got != "" {
		t.Errorf("unchanged frame = %q", got)
	}
	c.Pixels[1] = canvas.Pixel{G: 255, A: 255}
	want = "\r\x1b[1A\x1b[1C\x1b[38;2;0;255;0m\x1b[48;2;128;0;127m▀\x1b[0m\x1b[1B"
	if got := draw(); got != want {
		t.Errorf("diff = %q, want %q", got, want)
	}
	c = canvas.New(1, 1)
	if got := draw(); strings.Count(got, "\x1b[2K") != 2 || strings.Count(got, "▀") != 1 {
		t.Errorf("resize = %q", got)
	}
}

func TestModesAndScale(t *testing.T) {
	c := canvas.Canvas{Width: 1, Height: 2, Pixels: []canvas.Pixel{{R: 255, G: 255, B: 255, A: 255}, {A: 255}}}
	for _, tt := range []struct {
		mode Mode
		text string
	}{
		{Indexed, "\x1b[38;5;231m\x1b[48;5;231m▀▀\x1b[0m\n\x1b[38;5;16m\x1b[48;5;16m▀▀\x1b[0m"},
		{Basic, "\x1b[97m\x1b[107m▀▀\x1b[0m\n\x1b[30m\x1b[40m▀▀\x1b[0m"},
		{Mono, "██\n  "},
	} {
		r := Renderer{Mode: tt.mode, Scale: 2}
		var buf bytes.Buffer
		if err := r.Draw(&buf, c); err != nil {
			t.Fatal(err)
		}
		if buf.String() != tt.text {
			t.Errorf("%s = %q, want %q", tt.mode, buf.String(), tt.text)
		}
	}
}

func TestEveryRowResetsAndRestoresColors(t *testing.T) {
	// Identical rows still need to set both colors after the previous reset.
	c := canvas.New(2, 6)
	for i := range c.Pixels {
		c.Pixels[i] = canvas.Pixel{R: 255, G: 128, A: 255}
	}
	for _, mode := range []Mode{TrueColor, Indexed, Basic} {
		t.Run(string(mode), func(t *testing.T) {
			var buf bytes.Buffer
			r := Renderer{Mode: mode, Scale: 1}
			if err := r.Draw(&buf, c); err != nil {
				t.Fatal(err)
			}
			rows := strings.Split(buf.String(), "\n")
			if len(rows) != 3 {
				t.Fatalf("rows = %d", len(rows))
			}
			for i, row := range rows {
				if !strings.HasSuffix(row, "▀▀\x1b[0m") || strings.Count(row, "\x1b[") != 3 || row != rows[0] {
					t.Errorf("row %d: %q", i, row)
				}
			}
		})
	}
}
