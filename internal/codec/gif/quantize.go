package gif

import (
	"image"
	"image/color"
	"slices"

	"ekaki/internal/canvas"
)

// Bucket similar colors before splitting, so memory use is independent of
// the number of distinct input colors.
func bucket(p canvas.Pixel) int {
	return int(p.R>>3)<<10 | int(p.G>>3)<<5 | int(p.B>>3)
}

type sample struct {
	count int64
	sum   [3]int64
}

func (s sample) mean() canvas.Pixel {
	channel := func(i int) uint8 { return uint8((s.sum[i] + s.count/2) / s.count) }
	return canvas.Pixel{R: channel(0), G: channel(1), B: channel(2), A: 255}
}

type box struct {
	colors []*sample
	center canvas.Pixel
	axis   int
	score  int64
}

func measure(colors []*sample) box {
	var total sample
	low, high := [3]int64{255, 255, 255}, [3]int64{}
	for _, s := range colors {
		total.count += s.count
		for i, n := range s.sum {
			total.sum[i] += n
			low[i] = min(low[i], n/s.count)
			high[i] = max(high[i], n/s.count)
		}
	}
	b := box{colors: colors, center: total.mean()}
	for i := range low {
		span := high[i] - low[i]
		if score := span * span * total.count; score > b.score {
			b.axis, b.score = i, score
		}
	}
	return b
}

// Split the most populous, widest color ranges first. Use nearest palette
// entries without dithering, preserving the solid areas in pixel art.
func quantize(c canvas.Canvas, img *image.Paletted) *image.Paletted {
	return makeMap([]canvas.Canvas{c}).apply(c, img)
}

type colorMap struct {
	palette color.Palette
	lut     [1 << 15]uint8
}

// Use one histogram for the whole shot so a stationary pixel doesn't
// shimmer when the colours elsewhere in the image change.
func makeMap(frames []canvas.Canvas) *colorMap {
	var bins [1 << 15]sample
	limit := 256
	for _, c := range frames {
		for _, p := range c.Pixels {
			if p.A < 128 {
				limit = 255
				continue
			}
			s := &bins[bucket(p)]
			s.count++
			s.sum[0] += int64(p.R)
			s.sum[1] += int64(p.G)
			s.sum[2] += int64(p.B)
		}
	}
	var colors []*sample
	for i := range bins {
		if bins[i].count > 0 {
			colors = append(colors, &bins[i])
		}
	}
	if len(colors) == 0 {
		return &colorMap{palette: color.Palette{color.Transparent}}
	}
	boxes := []box{measure(colors)}
	for len(boxes) < limit {
		best := 0
		for i, b := range boxes {
			if b.score > boxes[best].score {
				best = i
			}
		}
		b := boxes[best]
		if b.score == 0 {
			break
		}
		channel := func(s *sample) int { return int(s.sum[b.axis] / s.count) }
		slices.SortStableFunc(b.colors, func(a, c *sample) int { return channel(a) - channel(c) })
		mid := (channel(b.colors[0]) + channel(b.colors[len(b.colors)-1])) / 2
		cut := slices.IndexFunc(b.colors, func(s *sample) bool { return channel(s) > mid })
		boxes[best] = measure(b.colors[:cut])
		boxes = append(boxes, measure(b.colors[cut:]))
	}
	m := new(colorMap)
	for _, b := range boxes {
		m.palette = append(m.palette, b.center)
	}
	for i, s := range bins {
		if s.count > 0 {
			m.lut[i] = uint8(m.palette.Index(s.mean()))
		}
	}
	if limit == 255 {
		m.palette = append(m.palette, color.Transparent)
	}
	return m
}

func (m *colorMap) apply(c canvas.Canvas, img *image.Paletted) *image.Paletted {
	img.Palette = m.palette
	for i, p := range c.Pixels {
		if p.A < 128 {
			img.Pix[i] = uint8(len(m.palette) - 1)
		} else {
			img.Pix[i] = m.lut[bucket(p)]
		}
	}
	return img
}
