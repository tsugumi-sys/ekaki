# ekaki

![Pixel art animation of a beer being poured into a glass](examples/lager.gif)

Play GIFs and create pixel animations in your terminal.

## Install

```sh
brew install tsugumi-sys/tap/ekaki
```

To build from source with Go 1.22 or later, run `go build -o ekaki ./cmd/ekaki` and use `./ekaki` in the commands below.

## Basic commands

```sh
ekaki play examples/lager.gif --loop
ekaki view examples/lager.gif --frame 55
ekaki new art.json 16x16
ekaki validate art.json
ekaki info art.json
ekaki export art.json art.png --scale 4
```

Frame numbers start at zero. Press Ctrl+C to stop playback.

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

```sh
ekaki play dot.json --loop --watch --scale 8
ekaki export dot.json dot.gif --scale 8
```

With `--watch`, playback restarts whenever you save changes.
