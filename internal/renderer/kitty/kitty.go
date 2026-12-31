// Package kitty implements direct PNG transmission over the Kitty graphics
// protocol. See https://sw.kovidgoyal.net/kitty/graphics-protocol/.
package kitty

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"io"
	"math/rand/v2"
	"slices"

	"ekaki/internal/canvas"
)

const (
	beginUpdate = "\x1b[?2026h"
	endUpdate   = "\x1b[?2026l"
)

type Renderer struct {
	Columns, Rows int
	Scale         int
	Background    *canvas.Pixel

	id       uint32 // Currently displayed image, or zero before the first draw.
	lastRows int
	last     canvas.Canvas
	buf      bytes.Buffer
}

func (r *Renderer) Draw(w io.Writer, c canvas.Canvas) error {
	if err := canvas.CheckSize(c.Width, c.Height, 1, r.Scale); err != nil {
		return err
	}
	if c.Width == r.last.Width && c.Height == r.last.Height && slices.Equal(c.Pixels, r.last.Pixels) {
		return nil
	}
	// Limit the placement in cells, keeping full-resolution PNG data.
	pixels := c.Render(r.Scale, r.Background)
	width, height := pixels.FitSize(r.Columns, 2*r.Rows)
	cols, rows := width, (height+1)/2
	var data bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&data, pixels); err != nil {
		return err
	}
	b := &r.buf
	b.Reset()
	// Reusing a visible ID removes its placements as soon as the first
	// chunk arrives. Alternate between two odd, nonzero IDs instead.
	var id uint32
	if r.id == 0 {
		id = rand.Uint32() | 1
	} else {
		id = r.id ^ 2
		fmt.Fprintf(b, "\x1b_Ga=t,f=100,t=d,i=%d,q=2,", id)
		writeChunks(b, data.Bytes())
		// Keep the potentially large upload outside synchronized output.
		b.WriteString(beginUpdate)
	}
	// Reserve space before placing the image. C=1 keeps the terminal from
	// scrolling a second time.
	b.WriteByte('\r')
	for i := max(1, r.lastRows); i < rows; i++ {
		b.WriteByte('\n')
	}
	if up := max(rows, r.lastRows) - 1; up > 0 {
		fmt.Fprintf(b, "\x1b[%dA", up)
	}
	if r.id == 0 {
		fmt.Fprintf(b, "\x1b_Ga=T,f=100,t=d,i=%d,p=1,c=%d,r=%d,C=1,q=2,", id, cols, rows)
		writeChunks(b, data.Bytes())
	} else {
		// Place first, even on terminals that ignore synchronized output.
		fmt.Fprintf(b, "\x1b_Ga=p,i=%d,p=1,c=%d,r=%d,C=1,q=2\x1b\\", id, cols, rows)
		fmt.Fprintf(b, "\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", r.id)
	}
	if rows > 1 {
		fmt.Fprintf(b, "\x1b[%dB", rows-1)
	}
	if r.id != 0 {
		b.WriteString(endUpdate)
	}
	n, err := w.Write(b.Bytes())
	if n < b.Len() && err == nil {
		err = io.ErrShortWrite
	}
	if err != nil {
		if n > 0 && r.id != 0 {
			// Terminate any partial APC and release synchronized output.
			io.WriteString(w, "\x1b\\"+endUpdate)
		}
		return err
	}
	r.id = id
	r.lastRows = rows
	r.last.Width, r.last.Height = c.Width, c.Height
	r.last.Pixels = append(r.last.Pixels[:0], c.Pixels...)
	return nil
}

// 3072 input bytes encode to the protocol's maximum 4096 base64 bytes.
func writeChunks(b *bytes.Buffer, data []byte) {
	const chunk = 3072
	for len(data) > 0 {
		n := min(len(data), chunk)
		if n < len(data) {
			b.WriteString("m=1;")
		} else {
			b.WriteString("m=0;")
		}
		b.Grow(base64.StdEncoding.EncodedLen(n))
		b.Write(base64.StdEncoding.AppendEncode(b.AvailableBuffer(), data[:n]))
		b.WriteString("\x1b\\")
		data = data[n:]
		if len(data) > 0 {
			b.WriteString("\x1b_Gq=2,")
		}
	}
}
