package kitty

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"io"
	"math/rand/v2"
	"reflect"
	"regexp"
	"testing"

	"ekaki/internal/canvas"
)

func TestReply(t *testing.T) {
	const da = "\x1b[?1;2c"
	for _, tt := range []struct {
		input    string
		ok, done bool
	}{
		{da, false, true},
		{"\x1b_Gi=31;OK\x1b\\", true, false},
		{"\x1b_Gi=31;OK\x1b\\" + da, true, true},
		{"\x1b_Gi=31;ENOTSUP\x1b\\" + da, false, true},
		{"\x1b_Gi=30;OK\x1b\\" + da, false, true},
		{"\x1b_Gi=31;O", false, false},
		{da + "\x1b_Gi=31;OK\x1b\\", false, true},
	} {
		if ok, done := parseReply([]byte(tt.input)); ok != tt.ok || done != tt.done {
			t.Errorf("reply %q = %t %t", tt.input, ok, done)
		}
	}
}

func TestFullPNGInSmallPlacement(t *testing.T) {
	c := canvas.New(128, 128)
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range c.Pixels {
		n := rng.Uint32()
		c.Pixels[i] = canvas.Pixel{R: uint8(n), G: uint8(n >> 8), B: uint8(n >> 16), A: uint8(n >> 24)}
	}
	var b bytes.Buffer
	r := Renderer{Columns: 100, Rows: 20, Scale: 1}
	if err := r.Draw(&b, c); err != nil {
		t.Fatal(err)
	}
	header := fmt.Sprintf("a=T,f=100,t=d,i=%d,p=1,c=40,r=20,C=1,q=2,", r.id)
	if r.id == 0 || !bytes.Contains(b.Bytes(), []byte(header)) || bytes.Count(b.Bytes(), []byte("\n")) != 19 {
		t.Fatalf("placement %.120q", b.Bytes())
	}
	checkChunkedPNG(t, b.Bytes(), c)
	first := r.id
	for i := 1; i <= 3; i++ {
		b.Reset()
		prev := r.id
		if err := r.Draw(&b, c); err != nil || b.Len() != 0 || r.id != prev {
			t.Fatal("identical frame advanced the buffers")
		}
		c.Pixels[0].B++
		if err := r.Draw(&b, c); err != nil {
			t.Fatal(err)
		}
		if r.id == 0 || r.id == prev || (r.id == first) != (i%2 == 0) {
			t.Fatalf("expected alternating IDs, got first=%d previous=%d current=%d", first, prev, r.id)
		}
		upload, swap, ok := bytes.Cut(b.Bytes(), []byte("\x1b[?2026h"))
		wantHeader := fmt.Sprintf("\x1b_Ga=t,f=100,t=d,i=%d,q=2,m=1;", r.id)
		if !ok || !bytes.HasPrefix(upload, []byte(wantHeader)) || bytes.Contains(upload, []byte("a=d")) {
			t.Fatalf("expected upload before swap: %.120q", upload)
		}
		checkChunkedPNG(t, upload, c)
		wantSwap := fmt.Sprintf("\r\x1b[19A\x1b_Ga=p,i=%d,p=1,c=40,r=20,C=1,q=2\x1b\\"+
			"\x1b_Ga=d,d=I,i=%d,q=2\x1b\\\x1b[19B\x1b[?2026l", r.id, prev)
		if string(swap) != wantSwap {
			t.Fatalf("expected synchronized placement then deletion, got %q", swap)
		}
	}
}

func checkChunkedPNG(t *testing.T, upload []byte, c canvas.Canvas) {
	t.Helper()
	chunks := regexp.MustCompile("\\x1b_G[^;]*m=([01]);([A-Za-z0-9+/=]+)\\x1b\\\\").FindAllSubmatch(upload, -1)
	if len(chunks) < 2 {
		t.Fatal("expected chunked data")
	}
	var data []byte
	for i, m := range chunks {
		last := i == len(chunks)-1
		if last != (string(m[1]) == "0") || len(m[2]) > 4096 || len(m[2])%4 != 0 {
			t.Errorf("invalid chunk %d", i)
		}
		part, err := base64.StdEncoding.DecodeString(string(m[2]))
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, part...)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil || !reflect.DeepEqual(canvas.FromImage(img), c) {
		t.Fatalf("PNG round-trip failed: %v", err)
	}
}

type interruptedSwap struct{ bytes.Buffer }

func (w *interruptedSwap) Write(p []byte) (int, error) {
	if i := bytes.Index(p, []byte("\x1b_Ga=p")); i >= 0 {
		n, _ := w.Buffer.Write(p[:i+6])
		return n, io.ErrClosedPipe
	}
	return w.Buffer.Write(p)
}

func TestInterruptedSwap(t *testing.T) {
	c := canvas.New(1, 1)
	r := Renderer{Scale: 1}
	if err := r.Draw(io.Discard, c); err != nil {
		t.Fatal(err)
	}
	first := r.id
	c.Pixels[0].A = 255
	var w interruptedSwap
	if err := r.Draw(&w, c); err != io.ErrClosedPipe {
		t.Fatalf("expected write error, got %v", err)
	}
	if !bytes.HasSuffix(w.Bytes(), []byte("\x1b\\\x1b[?2026l")) {
		t.Fatal("partial write left synchronized output active")
	}
	if r.id != first || r.last.Pixels[0].A != 0 {
		t.Fatal("failed swap advanced the displayed frame")
	}
}
