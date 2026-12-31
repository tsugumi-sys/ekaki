package main

import (
	"bytes"
	"context"
	"fmt"
	"image/gif"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sample = `{"version":1,"width":2,"height":1,"palette":["#FF0000FF","#00000000"],"frames":[{"duration":10,"pixels":[[0,1]]},{"duration":20,"pixels":[[1,0]]}]}`

func invoke(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(context.Background(), args, &out, io.Discard); err != nil {
		t.Fatalf("ekaki %v: %v", args, err)
	}
	return out.String()
}

func TestVersionAndHelp(t *testing.T) {
	if got := invoke(t, "--version"); got != "ekaki "+version+"\n" {
		t.Fatalf("version = %q", got)
	}
	if !strings.Contains(invoke(t, "--help"), "ekaki --version") {
		t.Fatal("missing --version in help")
	}
	if err := run(context.Background(), []string{"--version", "extra"}, io.Discard, io.Discard); err == nil {
		t.Fatal("accepted extra argument to --version")
	}
}

func TestCommands(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "art.json")
	invoke(t, "new", src, "2x1")
	if s := invoke(t, "info", src); !strings.Contains(s, "Size: 2x1\nFrames: 1") {
		t.Fatal(s)
	}
	if err := os.WriteFile(src, []byte(sample), 0600); err != nil {
		t.Fatal(err)
	}
	if s := invoke(t, "validate", src); s != "OK\n" {
		t.Fatal(s)
	}
	gif := filepath.Join(dir, "art.gif")
	png := filepath.Join(dir, "art.png")
	ansi := filepath.Join(dir, "art.ansi")
	out := filepath.Join(dir, "out.json")
	invoke(t, "export", src, gif)
	invoke(t, "import", gif, out)
	for _, args := range [][]string{{"view", "--frame", "1"}, {"play", "--speed", "10"}} {
		if invoke(t, append(args, gif)...) != invoke(t, append(args, out)...) {
			t.Errorf("direct GIF output differs from its JSON import for %v", args)
		}
	}
	if s := invoke(t, "info", out); !strings.Contains(s, "Frames: 2\nDuration: 30 ms") {
		t.Fatal(s)
	}
	view := invoke(t, "view", "--frame", "1", src, "--color-mode", "mono", "--background", "#ffffff")
	if view != "█▄\n" {
		t.Errorf("view: %q", view)
	}
	invoke(t, "export", src, ansi, "--frame=1", "--color-mode=mono", "--background=#ffffff")
	if b, err := os.ReadFile(ansi); err != nil || string(b) != view {
		t.Errorf("exported ANSI = %q, %v", b, err)
	}
	invoke(t, "export", src, png, "--frame", "1", "--scale", "3")
	invoke(t, "import", png, out)
	if s := invoke(t, "info", out); !strings.Contains(s, "Size: 6x3\nFrames: 1") {
		t.Fatal(s)
	}
	invoke(t, "export", src, gif, "--frame", "0", "--width=1")
	invoke(t, "import", gif, out)
	if s := invoke(t, "info", out); !strings.Contains(s, "Size: 1x1\nFrames: 1") {
		t.Fatal(s)
	}
	if s := invoke(t, "play", src, "--speed", "10"); !strings.HasPrefix(s, "\x1b[?25l") || !strings.HasSuffix(s, "\x1b[?25h\n") || strings.Count(s, "▀") != 4 {
		t.Errorf("play: %q", s)
	}
	for _, args := range [][]string{
		{"new", src, "1x1"}, {"view", src, "--frame", "2"}, {"play", src, "--speed", "NaN"}, {"view", src, "--scale", "0"},
		{"view", src, "--width=-1"}, {"view", src, "--color-mode", "invalid"}, {"export", src, png, "--background", "cyan"},
		{"view", src, "--loop"}, {"import", src, out}, {"export", src, src},
	} {
		if err := run(context.Background(), args, io.Discard, io.Discard); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	if b, err := os.ReadFile(src); err != nil || string(b) != sample {
		t.Fatal("input overwritten")
	}
}

type writeFunc func([]byte) (int, error)

func (w writeFunc) Write(b []byte) (int, error) { return w(b) }

func TestWatchRecoversAfterIncompleteSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.json")
	save := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save(sample)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	var out bytes.Buffer
	first := true
	output := writeFunc(func(b []byte) (int, error) {
		if first && bytes.Contains(b, []byte("255;0;0m")) {
			save("{")
			first = false
		}
		if bytes.Contains(b, []byte("0;255;0m")) {
			cancel()
		}
		return out.Write(b)
	})
	diagnostics := writeFunc(func(b []byte) (int, error) {
		save(strings.Replace(sample, "FF0000FF", "00FF00FF", 1))
		return len(b), nil
	})
	if err := run(ctx, []string{"view", path, "--watch"}, output, diagnostics); err != nil {
		t.Fatal(err)
	}
	if first || ctx.Err() != context.Canceled || !strings.HasSuffix(out.String(), "\x1b[?25h\n") {
		t.Fatalf("watch: %q, %v", out.String(), ctx.Err())
	}
}

func TestLagerFrame(t *testing.T) {
	// Decode just the first frame to keep the round trip small.
	f, err := os.Open(filepath.Join("..", "..", "examples", "lager.gif"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	frame, err := gif.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	still := filepath.Join(dir, "frame.gif")
	if err := writeFile(still, func(w io.Writer) error { return gif.Encode(w, frame, nil) }); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "frame.json")
	invoke(t, "import", still, src)
	got := invoke(t, "view", src, "--width", "120")
	if strings.Count(got, "\n") != 40 || strings.Count(got, "▀") != 120*40 {
		t.Fatal("expected 120 x 40 cells")
	}
	out := filepath.Join(dir, "exported.gif")
	invoke(t, "export", src, out)
	restored := filepath.Join(dir, "restored.json")
	invoke(t, "import", out, restored)
	for _, path := range []string{src, restored} {
		info := invoke(t, "info", path)
		if !strings.Contains(info, "Size: 768x512\nFrames: 1") {
			t.Fatal(info)
		}
	}
	if invoke(t, "view", restored, "--width", "120") != got {
		t.Fatal("preview changed after GIF conversion")
	}
}

func TestWriteFailureLeavesDestinationIntact(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "out.png")
	if err := os.WriteFile(dst, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	err := writeFile(dst, func(w io.Writer) error {
		fmt.Fprint(w, "partial")
		return io.ErrUnexpectedEOF
	})
	if err == nil {
		t.Fatal("ignored write failure")
	}
	if b, err := os.ReadFile(dst); err != nil || string(b) != "old" {
		t.Fatal("damaged destination")
	}
}

func TestRendererSelection(t *testing.T) {
	src := filepath.Join(t.TempDir(), "image.json")
	invoke(t, "new", src, "2x2")
	got := invoke(t, "view", src)
	if got != invoke(t, "view", src, "--renderer", "ansi") || strings.Contains(got, "\x1b_G") {
		t.Fatal("redirected output should use ANSI without probing")
	}
	if s := invoke(t, "view", src, "--renderer", "kitty"); !strings.Contains(s, "\x1b_Ga=T,f=100") || strings.Contains(s, "a=q") {
		t.Errorf("forced kitty output = %q", s)
	}
	for _, args := range [][]string{
		{"view", src, "--renderer", "bad"},
		{"play", src, "--renderer", "kitty", "--color-mode", "16"},
	} {
		if run(context.Background(), args, io.Discard, io.Discard) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
