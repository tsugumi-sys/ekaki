package animation

import (
	"time"

	"ekaki/internal/canvas"
)

const DefaultDuration = 100 * time.Millisecond

type Frame struct {
	Canvas   canvas.Canvas
	Duration time.Duration
}

type Animation struct {
	Frames []Frame
}

func Still(c canvas.Canvas) Animation {
	return Animation{Frames: []Frame{{Canvas: c, Duration: DefaultDuration}}}
}
