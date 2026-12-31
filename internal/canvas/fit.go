package canvas

// Fit reduces an image to fit within the requested pixel bounds, preserving
// its aspect ratio. A zero bound leaves that axis unconstrained.
func (c Canvas) Fit(maxWidth, maxHeight int) Canvas {
	w, h := c.FitSize(maxWidth, maxHeight)
	if w == c.Width && h == c.Height {
		return c
	}
	return c.reduce(w, h)
}

// FitSize computes the bounds without resampling the source.
func (c Canvas) FitSize(maxWidth, maxHeight int) (int, int) {
	w, h := c.Width, c.Height
	if maxWidth > 0 && maxWidth < w {
		w = maxWidth
		h = max(1, int((int64(c.Height)*int64(w)+int64(c.Width)/2)/int64(c.Width)))
	}
	if maxHeight > 0 && maxHeight < h {
		h = maxHeight
		w = max(1, int((int64(c.Width)*int64(h)+int64(c.Height)/2)/int64(c.Height)))
	}
	return w, h
}

func (c Canvas) reduce(w, h int) Canvas {
	dst := New(w, h)
	// Use units of 1/w by 1/h source pixels. Area weighting avoids losing
	// narrow details, and premultiplication prevents transparent color halos.
	area := int64(c.Width) * int64(c.Height)
	for y := range h {
		y0, y1 := int64(y)*int64(c.Height), int64(y+1)*int64(c.Height)
		for x := range w {
			x0, x1 := int64(x)*int64(c.Width), int64(x+1)*int64(c.Width)
			var r, g, b, a int64
			for sy := y0 / int64(h); sy*int64(h) < y1; sy++ {
				dy := min(y1, (sy+1)*int64(h)) - max(y0, sy*int64(h))
				for sx := x0 / int64(w); sx*int64(w) < x1; sx++ {
					dx := min(x1, (sx+1)*int64(w)) - max(x0, sx*int64(w))
					p := c.Pixels[int(sy)*c.Width+int(sx)]
					weight := int64(p.A) * dx * dy
					r += int64(p.R) * weight
					g += int64(p.G) * weight
					b += int64(p.B) * weight
					a += weight
				}
			}
			if a > 0 {
				dst.Pixels[y*w+x] = Pixel{R: uint8((r + a/2) / a), G: uint8((g + a/2) / a), B: uint8((b + a/2) / a), A: uint8((a + area/2) / area)}
			}
		}
	}
	return dst
}
