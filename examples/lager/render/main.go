// Command render draws the MecchaBeer animation and optional storyboard.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"ekaki/internal/animation"
	"ekaki/internal/canvas"
	"ekaki/internal/codec/gif"
	"ekaki/internal/codec/json"
)

//go:embed assets/material.png
var materialPNG []byte

//go:embed assets/label.png
var labelPNG []byte

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func texture(data []byte) canvas.Canvas {
	img, err := png.Decode(bytes.NewReader(data))
	must(err)
	return canvas.FromImage(img)
}

func main() {
	out := flag.String("out", "", "directory for lager.gif and lager.json")
	video := flag.Bool("video", false, "write 1536x1024 RGB24 video at 60 fps to stdout instead")
	poses := flag.Bool("poses", false, "render only the six storyboard PNGs under lager/")
	flag.Parse()
	if *out == "" && !*video {
		log.Fatal("specify -out DIR")
	}
	r := renderer{texture(materialPNG), texture(labelPNG).Fit(512, 512)}
	if *video {
		r.video()
		return
	}
	must(os.MkdirAll(*out, 0755))
	if *poses {
		folder := filepath.Join(*out, "lager")
		must(os.MkdirAll(folder, 0755))
		for _, k := range keys {
			img := r.frame(build(k))
			f, err := os.Create(filepath.Join(folder, k.name+".png"))
			must(err)
			must(png.Encode(f, img))
			must(f.Close())
		}
		return
	}

	var anim animation.Animation
	r.sequence(fps, func(frame canvas.Canvas) {
		anim.Frames = append(anim.Frames, animation.Frame{Canvas: frame.Fit(768, 512), Duration: time.Second / fps})
	})
	f, err := os.Create(filepath.Join(*out, "lager.gif"))
	must(err)
	must(gif.EncodeShared(f, anim))
	must(f.Close())

	// Keep the editable, full-frame JSON manageable while retaining
	// all the motion and timing. Reduce before quantizing the colours.
	for i, f := range anim.Frames {
		anim.Frames[i].Canvas = f.Canvas.Fit(480, 320)
	}
	var buf bytes.Buffer
	must(gif.EncodeShared(&buf, anim))
	decoded, err := gif.Decode(bytes.NewReader(buf.Bytes()))
	must(err)
	f, err = os.Create(filepath.Join(*out, "lager.json"))
	must(err)
	must(json.Encode(f, decoded))
	must(f.Close())
	fmt.Printf("%d frames, %d fps, %d s\n", len(anim.Frames), fps, seconds)
}

// Bound the working set to one small batch of full-sized frames, in
// playback order even when the threads finish rendering out of order.
func (r renderer) sequence(rate int, emit func(canvas.Canvas)) {
	p := newPour()
	batch := make([]canvas.Canvas, min(6, runtime.GOMAXPROCS(0)))
	for first := 0; first < seconds*rate; first += len(batch) {
		group := batch[:min(len(batch), seconds*rate-first)]
		var wg sync.WaitGroup
		for i := range group {
			wg.Add(1)
			go func() {
				defer wg.Done()
				group[i] = r.frame(p.frame(float64(first+i) / float64(rate)))
			}()
		}
		wg.Wait()
		for _, img := range group {
			emit(img)
		}
	}
}

func (r renderer) video() {
	var data []byte
	r.sequence(60, func(frame canvas.Canvas) {
		data = data[:0]
		for _, p := range frame.Pixels {
			data = append(data, p.R, p.G, p.B)
		}
		_, err := os.Stdout.Write(data)
		must(err)
	})
}
