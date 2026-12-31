package json

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"ekaki/internal/canvas"
)

const valid = `{"version":1,"width":2,"height":1,"palette":["#e6A01BFF","#ffffff80"],
"frames":[{"duration":80,"pixels":[[0,1]]},{"duration":300,"pixels":[[1,0]]}]}`

func TestRoundTrip(t *testing.T) {
	a, err := Decode(strings.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Frames) != 2 || a.Frames[1].Duration != 300*time.Millisecond ||
		a.Frames[0].Canvas.Pixels[1] != (canvas.Pixel{R: 255, G: 255, B: 255, A: 128}) {
		t.Fatal(a)
	}
	var b bytes.Buffer
	if err := Encode(&b, a); err != nil {
		t.Fatal(err)
	}
	if strings.Count(b.String(), "#FFFFFF80") != 1 || !strings.Contains(b.String(), "[1,0]") {
		t.Fatal(b.String())
	}
	again, err := Decode(&b)
	if err != nil || !reflect.DeepEqual(a, again) {
		t.Fatalf("round trip = %+v, %v", again, err)
	}
}

func TestInvalidDocuments(t *testing.T) {
	for _, tt := range [][2]string{
		{`"version":1`, `"version":2`}, {`"width":2`, `"width":0`}, {`"height":1`, `"height":2`},
		{`"#e6A01BFF","#ffffff80"`, ""}, {"#ffffff80", "#ffffff"}, {"#ffffff80", "#ffffffgg"},
		{`"duration":80`, `"duration":0`}, {`"duration":80`, `"duration":9223372036855`},
		{"[0,1]", "[0]"}, {"[0,1]", "[-1,0]"}, {"[0,1]", "[2,1]"}, {"[0,1]", "[null,1]"}, {"[0,1]", "[0.5,1]"},
		{`"width"`, `"typo"`}, {`"frames"`, `"frames":[],"extra"`}, {valid, valid + "{}"},
	} {
		input := strings.Replace(valid, tt[0], tt[1], 1)
		if _, err := Decode(strings.NewReader(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
