// Package renderer defines the contract shared by terminal backends.
package renderer

import (
	"io"

	"ekaki/internal/canvas"
)

// Renderer draws in place and leaves the cursor on the last row of the
// drawing. A renderer belongs to a single view or playback session.
type Renderer interface {
	Draw(io.Writer, canvas.Canvas) error
}
