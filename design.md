# ekaki

## Concept

移植性を重視した、ターミナルネイティブなドット絵・アニメーションツール。

最初のゴールは、キンキンに冷えたビールをグラスに注ぐ、リアルなドット絵のGIFアニメーションを作成すること。

汎用画像エディタではなく、ドット絵の表示、再生、検証、変換に特化する。

**Compose with existing tools, rather than replacing them.**

## Basic Requirements

- インターフェースはCLIとする。
- Goで実装する。
- ANSI True Color + Unicode半ブロックを使用してレンダリングする。
- データフォーマットにはJSONを採用し、人間とAIの双方から編集可能にする。
- 内部のピクセル表現には32bit RGBAを使用する。
- 静止画は単一フレームのアニメーションとして扱う。
- エディタ、レイヤー、Undo/Redoなどの高度な編集機能は提供しない。
- PNG、GIFのインポート・エクスポートに対応する。
- ファイル変更を監視し、自動で再描画・再生する機能を提供する。

## Non-functional Requirements

### Portability

- OS固有の画像描画機能に依存しない。
- Kitty Graphics ProtocolやSixelなどの特殊な画像表示プロトコルに依存しない。
- 可能な限りGoの標準ライブラリを使用する。
- シングルバイナリで動作する。

### Performance

Unicode半ブロックを使用し、1文字で上下2ピクセルを表現する。64×64ピクセルの画像であれば、64×32文字でレンダリングできる。

- 前フレームから変化したセルのみ更新する。
- 同じ色が連続する場合はANSIエスケープシーケンスを省略する。
- フレームの描画内容をバッファリングし、一括出力する。
- 再生中はカーソルを非表示にし、終了時に復元する。

## Project Structure

```text
cmd/
└── ekaki/
internal/
├── canvas/
├── animation/
├── codec/
│   ├── json/
│   ├── png/
│   └── gif/
└── renderer/
    └── ansi/
examples/
```

## Basic Model

```go
type Pixel struct {
    R, G, B, A uint8
}

type Canvas struct {
    Width  int
    Height int
    Pixels []Pixel
}

type Frame struct {
    Canvas   Canvas
    Duration time.Duration
}

type Animation struct {
    Frames []Frame
}
```

## File Format

JSONを使用する。ファイル全体で共通のカラーパレットを持ち、各フレームはパレットのインデックスによってピクセルを表現する。

- カラーは `#RRGGBBAA` 形式とする。
- フレームの表示時間はミリ秒単位とする。
- 全フレームで同一の解像度を使用する。
- 各フレームは独立した完全なピクセルデータを保持する。
- ファイルフォーマット自体には出力先固有の制約を設けない。

```json
{
  "version": 1,
  "width": 4,
  "height": 4,
  "palette": [
    "#00000000",
    "#E6A01BFF",
    "#FFF2D0FF",
    "#FFFFFF80"
  ],
  "frames": [
    {
      "duration": 100,
      "pixels": [
        [0, 0, 0, 0],
        [3, 0, 0, 3],
        [3, 0, 0, 3],
        [3, 3, 3, 3]
      ]
    },
    {
      "duration": 100,
      "pixels": [
        [0, 0, 0, 0],
        [3, 0, 0, 3],
        [3, 1, 1, 3],
        [3, 3, 3, 3]
      ]
    },
    {
      "duration": 800,
      "pixels": [
        [0, 0, 0, 0],
        [3, 2, 2, 3],
        [3, 1, 1, 3],
        [3, 3, 3, 3]
      ]
    }
  ]
}
```

## CLI Interface

| Command | Description | Example |
|---|---|---|
| `new` | JSONファイルの初期化 | `ekaki new lager.json 64x64` |
| `view` | 指定フレームの表示 | `ekaki view lager.json --frame 0` |
| `play` | アニメーションの再生 | `ekaki play lager.json --loop` |
| `info` | メタデータの表示 | `ekaki info lager.json` |
| `validate` | ファイルの妥当性検証 | `ekaki validate lager.json` |
| `import` | PNG・GIFからJSONへの変換 | `ekaki import lager.gif lager.json` |
| `export` | JSONからPNG・GIF・ANSIへの変換 | `ekaki export lager.json lager.gif` |

### Options

| Option | Description |
|---|---|
| `--frame` | 対象フレームの指定 |
| `--watch` | ファイル変更時の自動再描画・再生 |
| `--loop` | ループ再生 |
| `--speed` | 再生速度の指定 |
| `--scale` | 出力時の拡大倍率 |
| `--background` | 透明・半透明ピクセルの合成先背景色 |
| `--color-mode` | True Color、256色、16色、モノクロの切り替え |

## Initial Goal

`examples/lager.json` としてビールを注ぐアニメーションを作成し、以下の操作を実現する。

```bash
ekaki play examples/lager.json --loop
ekaki play examples/lager.json --watch
ekaki export examples/lager.json lager.gif
```
