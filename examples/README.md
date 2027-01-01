# Animation examples

## Lager

![Pixel art of beer pouring into a glass](lager.gif)

[JSON frames](lager.json) · [Go renderer](lager/render/) · [MP4](lager.mp4)

## Aoriika

![A bigfin reef squid catching a Japanese horse mackerel](aoriika.gif)

[JSON frames](aoriika.json) · [Go renderer](aoriika/render/) · [Original GIF](aoriika-original.gif)

## Reusable ocean assets

The squid and fish swim in place. The animals and bubbles have transparent backgrounds. Use the JSON frames or PNG stills for partial transparency along the fins and edges. GIFs use binary transparency.

| Preview | Asset | Size | Loop | Files |
| --- | --- | --- | --- | --- |
| ![Squid at rest](assets/characters/aoriika/idle.gif) | Squid · idle | 192×160 | 2 s | [JSON](assets/characters/aoriika/idle.json) · [GIF](assets/characters/aoriika/idle.gif) · [PNG](assets/characters/aoriika/idle.png) |
| ![Swimming squid](assets/characters/aoriika/swim.gif) | Squid · swim | 192×160 | 1.2 s | [JSON](assets/characters/aoriika/swim.json) · [GIF](assets/characters/aoriika/swim.gif) · [PNG](assets/characters/aoriika/swim.png) |
| ![Squid extending its tentacles](assets/characters/aoriika/hunt.gif) | Squid · hunt | 288×192 | 1.6 s | [JSON](assets/characters/aoriika/hunt.json) · [GIF](assets/characters/aoriika/hunt.gif) · [PNG](assets/characters/aoriika/hunt.png) |
| ![Swimming horse mackerel](assets/characters/aji/swim.gif) | Horse mackerel · swim | 80×40 | 1 s | [JSON](assets/characters/aji/swim.json) · [GIF](assets/characters/aji/swim.gif) · [PNG](assets/characters/aji/swim.png) |
| ![Rising bubbles](assets/effects/bubbles.gif) | Bubbles | 80×144 | 2.4 s | [JSON](assets/effects/bubbles.json) · [GIF](assets/effects/bubbles.gif) · [PNG](assets/effects/bubbles.png) |
| ![Sunlight over a reef](assets/backgrounds/ocean.png) | Ocean | 384×256 | Still | [JSON](assets/backgrounds/ocean.json) · [PNG](assets/backgrounds/ocean.png) |

When switching from idle or swim to hunt, move the sprite's top-left corner 96 pixels left to keep the squid in place. The tentacles reach the target near (17, 174) on frame 16 (640 ms). The prey is a separate sprite.

Preview an action or regenerate the assets from the repository root.

```sh
ekaki play examples/assets/characters/aoriika/swim.json --loop --scale 2
go run ./examples/aoriika/render -assets
```

## License

The artwork and JSON frames are free to use under [CC0 1.0](LICENSE-CC0.txt). The Go renderers use the [MIT License](../LICENSE).
