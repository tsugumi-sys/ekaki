package png

import (
	"image/png"
	"io"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
)

func Decode(r io.ReadSeeker) (animation.Animation, error) {
	cfg, err := png.DecodeConfig(r)
	if err != nil {
		return animation.Animation{}, err
	}
	if err := canvas.CheckSize(cfg.Width, cfg.Height, 1, 1); err != nil {
		return animation.Animation{}, err
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return animation.Animation{}, err
	}
	img, err := png.Decode(r)
	if err != nil {
		return animation.Animation{}, err
	}
	return animation.Still(canvas.FromImage(img)), nil
}

func Encode(w io.Writer, c canvas.Canvas) error {
	return png.Encode(w, c)
}
