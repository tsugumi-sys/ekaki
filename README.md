# ekaki

<p align="center">
  <a href="examples/lager.gif"><img src="examples/lager.gif" width="49%" alt="Pixel art of beer pouring into a glass"></a>
  <a href="examples/aoriika.gif"><img src="examples/aoriika.gif" width="49%" alt="Pixel art of a bigfin reef squid catching a Japanese horse mackerel"></a>
</p>

Define pixel art and animations in JSON. Preview them in your terminal or export them as GIFs.

[View both animations at full size](examples/README.md)

## Install

```sh
brew install tsugumi-sys/tap/ekaki
```

To build from source with Go 1.22 or later, run `go build -o ekaki ./cmd/ekaki` and use `./ekaki` in the commands below.

## Define frames in JSON

Save this as `dot.json` to move a gold dot back and forth every 300 milliseconds.

```json
{
  "version": 1,
  "width": 3,
  "height": 1,
  "palette": ["#182131FF", "#FFB000FF"],
  "frames": [
    { "duration": 300, "pixels": [[1, 0, 0]] },
    { "duration": 300, "pixels": [[0, 0, 1]] }
  ]
}
```

Each frame sets its `duration` in milliseconds and lists rows of `pixels` from top to bottom. Each number is a zero-based index into the shared palette of `#RRGGBBAA` colors.

Preview the animation in your terminal. With `--watch`, playback restarts whenever you save changes. Press Ctrl+C to stop.

```sh
ekaki play dot.json --loop --watch --scale 8
```

Export the animation as a GIF or save the first frame as a PNG.

```sh
ekaki export dot.json dot.gif --scale 8
ekaki export dot.json dot.png --frame 0 --scale 8
```

## Other commands

| Command | What it does |
| --- | --- |
| `ekaki new art.json 16x16` | Create a blank 16×16 canvas. |
| `ekaki validate dot.json` | Check the JSON for errors. |
| `ekaki info dot.json` | Show dimensions, frame count, duration, and color count. |
| `ekaki view dot.json --frame 1 --scale 8` | Preview the second frame. |
| `ekaki play examples/lager.gif --loop` | Play the beer animation. [JSON frames](examples/lager.json) |
| `ekaki play examples/aoriika.gif --loop` | Play the squid animation. [JSON frames](examples/aoriika.json) |

## License

The source code, including the example renderers, is licensed under the [MIT License](LICENSE).

The GIF, PNG, MP4, and JSON files under [`examples/`](examples/) are released under [CC0 1.0](examples/LICENSE-CC0.txt). You can use, modify, and share them for free, even commercially. No attribution required.
