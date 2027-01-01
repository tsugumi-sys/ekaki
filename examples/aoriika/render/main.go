// Command render animates a bigfin reef squid hunting a horse mackerel
// or chasing a shrimp-shaped fishing jig.
// Run from the repository root. Keep the JSON at the native resolution
// and double each pixel for the README. FFmpeg stores only changed regions.
//
//	d=$(mktemp -d)
//	filter='split[in][p];[p]palettegen[pal];[in][pal]paletteuse=dither=none:diff_mode=rectangle'
//	go run ./examples/aoriika/render -scale 1 -out "$d"
//	go run ./examples/aoriika/render -original -scale 1 -out "$d"
//	go run ./examples/aoriika/render -egi -scale 1 -out "$d"
//	for name in aoriika aoriika-original aoriika-egi; do
//	    ffmpeg -i "$d/$name.gif" -filter_complex "$filter" -loop 0 "$d/$name-native.gif"
//	    go run ./cmd/ekaki import "$d/$name-native.gif" "examples/$name.json"
//	    ffmpeg -i "$d/$name.gif" -filter_complex "scale=iw*2:ih*2:flags=neighbor,$filter" -loop 0 "examples/$name.gif"
//	done
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/gif"
	"ekaki/internal/codec/json"
	"ekaki/internal/codec/png"
)

type scene struct {
	sea, fish, squid canvas.Canvas
	enter            bool
	realistic        bool
	egi              bool
}

func readScene(file string) (scene, error) {
	f, err := os.Open(file)
	if err != nil {
		return scene{}, err
	}
	defer f.Close()
	a, err := json.Decode(f)
	if err != nil {
		return scene{}, err
	}
	if len(a.Frames) != 3 || a.Frames[0].Canvas.Width != width || a.Frames[0].Canvas.Height != height {
		return scene{}, fmt.Errorf("expected three %dx%d studies", width, height)
	}
	ocean := a.Frames[0].Canvas
	// Extend the clear water through the animal's original position. Keep
	// the light shafts, reef and kelp stationary throughout the loop.
	for y := 10; y < 148; y++ {
		for x := 153; x < width; x++ {
			alpha := ease(153, 187, float64(x)) * ease(148, 123, float64(y)) * ease(10, 22, float64(y))
			c := colorAt(ocean, x, y)
			water := vec{1, 43, 84}.blend(vec{0, 55, 99}, float64(y)/130)
			ocean.Pixels[y*width+x] = pixel(c.blend(water, alpha))
		}
	}
	return scene{sea: ocean, fish: a.Frames[1].Canvas, squid: a.Frames[2].Canvas}, nil
}

func (r scene) water(t float64) canvas.Canvas {
	bg := canvas.New(width, height)
	copy(bg.Pixels, r.sea.Pixels)
	for y := 0; y < 110; y++ {
		for x := 0; x < 180; x++ {
			v := float64(x) - float64(y)*.75
			light := 1 + .098*math.Sin(v*.11+tau*3*t/period)*ease(104, 16, float64(y))
			if bg.Pixels[y*width+x].G > 94 {
				bg.Pixels[y*width+x] = pixel(colorAt(r.sea, x, y).mul(light))
			}
		}
	}
	for i := range 38 {
		phase := tau*t/period + float64(i)*5.74
		x := (i*149 + int(8*math.Cos(phase)) + width) % width
		y := (i*43 + int(12*math.Sin(phase)) + height) % height
		bg.Pixels[y*width+x] = pixel(colorAt(bg, x, y).blend(vec{125, 220, 221}, .35+.23*math.Cos(phase)))
	}
	return bg
}

func (r scene) frame(t float64) canvas.Canvas {
	if r.egi {
		return r.jigChase(t)
	}
	q := motion(t, r.enter)
	s := newScreen()
	if r.realistic {
		return r.dive(s, q)
	}
	s.body(q, r.squid)
	s.arms(q)
	s.mackerel(q, r.fish)
	s.tentacles(q)
	img := s.finish(r.water(t))
	notice(img, q)
	return img
}

// Three short rays above the eye, just before the arms line up. Draw on
// the native pixel grid so the one-pixel white border stays crisp.
func notice(img canvas.Canvas, q shot) {
	t := q.t - q.noticeAt
	grow := ease(0, .12, t) * ease(.52, .40, t)
	if grow == 0 {
		return
	}
	cx, cy := int(math.Round(q.squid.origin.x))-7, int(math.Round(q.squid.origin.y))-10
	for i, angle := range []float64{.32, .78, 1.24} {
		s, c := math.Sincos(angle)
		length := 15 * grow
		if i == 1 {
			length += 3 * grow
		}
		for y := 0; y <= 40; y++ {
			for x := 0; x <= 40; x++ {
				d := float64(x)*c + float64(y)*s - 17
				w := math.Abs(float64(y)*c - float64(x)*s)
				r := 1.1 + 1.6*unit(d/length)
				edge := math.Max(w-r, math.Max(-d, d-length))
				if edge > 1.25 {
					continue
				}
				color := vec{255, 254, 243}
				if edge <= 0 {
					color = vec{255, 214, 14}
				}
				img.Pixels[(cy-y)*width+cx-x] = pixel(color)
			}
		}
	}
}

func (r scene) sequence(count int) animation.Animation {
	a := animation.Animation{Frames: make([]animation.Frame, count)}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), 5) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				a.Frames[i] = animation.Frame{Canvas: r.frame(float64(i) / fps), Duration: time.Second / fps}
			}
		}()
	}
	for i := range count {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return a
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	studies := flag.String("studies", "examples/aoriika/chase/keyframes.json", "input color studies for -original")
	out := flag.String("out", "examples", "output directory")
	scale := flag.Int("scale", 2, "integer GIF scale")
	poses := flag.Bool("poses", false, "only write preview PNGs")
	enter := flag.Bool("enter", true, "let the fish appear before the squid enters from the upper right")
	original := flag.Bool("original", false, "render the previous version as aoriika-original.gif")
	egi := flag.Bool("egi", false, "render the squid chasing a darting jig as aoriika-egi.gif")
	assets := flag.Bool("assets", false, "write standalone sprites and background under OUT/assets")
	flag.Parse()
	if *egi && (*original || *assets) {
		log.Fatal("-egi cannot be combined with -original or -assets")
	}
	if *assets {
		r, err := readReef("examples/aoriika/realistic")
		must(err)
		must(r.writeAssets(filepath.Join(*out, "assets")))
		return
	}
	var r scene
	var err error
	name := "aoriika"
	if *original {
		name += "-original"
		r, err = readScene(*studies)
	} else {
		r, err = readReef("examples/aoriika/realistic")
	}
	must(err)
	count := frames
	if *egi {
		name += "-egi"
		r.egi = true
		count = jigFrames
	}
	r.enter = *enter
	must(os.MkdirAll(*out, 0755))
	if *poses {
		must(canvas.CheckSize(width, height, 1, *scale))
		stills := []int{0, 12, 16, 22, 33, 46, 52, 58, 70, 87, 89, 90, 91, 92, 93, 97, 108, count - 1}
		if r.egi {
			stills = []int{0, 11, 21, 32, 45, 70, 81, 93, 108, 125, 128, 130, 134, 140, 146, 152, 158, count - 1}
		}
		for _, i := range stills {
			f, err := os.Create(filepath.Join(*out, fmt.Sprintf("frame%03d.png", i)))
			must(err)
			must(png.Encode(f, r.frame(float64(i)/fps).Render(*scale, nil)))
			must(f.Close())
		}
		return
	}
	must(canvas.CheckSize(width, height, count, *scale))
	a := r.sequence(count)
	for i, f := range a.Frames {
		a.Frames[i].Canvas = f.Canvas.Render(*scale, nil)
	}
	f, err := os.Create(filepath.Join(*out, name+".gif"))
	must(err)
	must(gif.EncodeShared(f, a))
	must(f.Close())
	fmt.Printf("%d frames, %d fps, %.2fs\n", count, fps, float64(count)/fps)
}
