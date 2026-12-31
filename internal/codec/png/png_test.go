package png

import (
	"bytes"
	"reflect"
	"testing"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
)

func TestStraightAlpha(t *testing.T) {
	c := canvas.Canvas{Width: 3, Height: 1, Pixels: []canvas.Pixel{
		{R: 1, G: 2, B: 3, A: 0}, {R: 45, G: 180, B: 255, A: 2}, {R: 123, G: 255, B: 7, A: 255},
	}}
	var buf bytes.Buffer
	if err := Encode(&buf, c); err != nil {
		t.Fatal(err)
	}
	a, err := Decode(bytes.NewReader(buf.Bytes()))
	if err != nil || !reflect.DeepEqual(a, animation.Still(c)) {
		t.Fatalf("round trip: %+v, %v", a, err)
	}
}
