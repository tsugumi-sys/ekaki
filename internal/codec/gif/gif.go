package gif

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"io"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
)

const tick = 10 * time.Millisecond

// Decode snapshots the logical screen after applying each GIF subrectangle.
func Decode(r io.ReadSeeker) (animation.Animation, error) {
	var a animation.Animation
	cfg, err := gif.DecodeConfig(r)
	if err != nil {
		return a, err
	}
	if err := canvas.CheckSize(cfg.Width, cfg.Height, 1, 1); err != nil {
		return a, err
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return a, err
	}
	g, err := gif.DecodeAll(r)
	if err != nil {
		return a, err
	}
	if err := canvas.CheckSize(g.Config.Width, g.Config.Height, len(g.Image), 1); err != nil {
		return a, err
	}
	screen := image.NewNRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	draw.Draw(screen, screen.Bounds(), background(g, 0), image.Point{}, draw.Src)
	for i, img := range g.Image {
		rect := img.Bounds()
		var saved *image.NRGBA
		if g.Disposal[i] == gif.DisposalPrevious {
			saved = image.NewNRGBA(rect)
			draw.Draw(saved, rect, screen, rect.Min, draw.Src)
		}
		draw.Draw(screen, rect, img, rect.Min, draw.Over)
		d := time.Duration(g.Delay[i]) * tick
		if d == 0 {
			d = animation.DefaultDuration
		}
		a.Frames = append(a.Frames, animation.Frame{Canvas: canvas.FromImage(screen), Duration: d})
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(screen, rect, background(g, i), image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			draw.Draw(screen, rect, saved, rect.Min, draw.Src)
		}
	}
	return a, nil
}

func background(g *gif.GIF, i int) image.Image {
	for _, c := range g.Image[i].Palette {
		if _, _, _, a := c.RGBA(); a == 0 {
			return image.Transparent
		}
	}
	if p, ok := g.Config.ColorModel.(color.Palette); ok && int(g.BackgroundIndex) < len(p) {
		return image.NewUniform(p[g.BackgroundIndex])
	}
	return image.Transparent
}

func Encode(w io.Writer, a animation.Animation) error {
	return encode(w, a, paletted)
}

// EncodeShared trades per-frame colour accuracy for a stable palette
// across a continuous scene. Ordinary exports retain the exact palette
// of each frame whenever it fits.
func EncodeShared(w io.Writer, a animation.Animation) error {
	frames := make([]canvas.Canvas, len(a.Frames))
	for i, f := range a.Frames {
		frames[i] = f.Canvas
	}
	m := makeMap(frames)
	return encode(w, a, func(c canvas.Canvas) *image.Paletted {
		return m.apply(c, image.NewPaletted(c.Bounds(), nil))
	})
}

func encode(w io.Writer, a animation.Animation, convert func(canvas.Canvas) *image.Paletted) error {
	first := a.Frames[0].Canvas
	if first.Width > 65535 || first.Height > 65535 {
		return fmt.Errorf("GIF dimensions must fit in 16 bits")
	}
	g := &gif.GIF{Config: image.Config{Width: first.Width, Height: first.Height}}
	for i, f := range a.Frames {
		delay := max(1, f.Duration.Round(tick)/tick)
		if delay > 65535 {
			return fmt.Errorf("frame %d: GIF delay exceeds 655350 ms", i)
		}
		g.Image = append(g.Image, convert(f.Canvas))
		g.Delay = append(g.Delay, int(delay))
		// Each ekaki frame is independent, including transparent pixels.
		g.Disposal = append(g.Disposal, gif.DisposalBackground)
	}
	return gif.EncodeAll(w, g)
}

func binaryAlpha(p canvas.Pixel) canvas.Pixel {
	if p.A < 128 {
		return canvas.Pixel{}
	}
	p.A = 255
	return p
}

// Most pixel art fits exactly in a per-frame palette. Only quantize if needed.
func paletted(c canvas.Canvas) *image.Paletted {
	img := image.NewPaletted(c.Bounds(), nil)
	indices := make(map[canvas.Pixel]uint8)
	for i, p := range c.Pixels {
		p = binaryAlpha(p)
		idx, ok := indices[p]
		if !ok {
			if len(indices) == 256 {
				return quantize(c, img)
			}
			idx = uint8(len(indices))
			img.Palette = append(img.Palette, p)
			indices[p] = idx
		}
		img.Pix[i] = idx
	}
	return img
}
