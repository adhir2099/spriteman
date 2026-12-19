<p align="center">
  <img src="assets/banner.png" alt="spriteman 2D Asset Packer CLI" width="700" />
</p>

# Spriteman

[![Go Reference](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![CI](https://github.com/adhir2099/spriteman/actions/workflows/ci.yml/badge.svg)](https://github.com/adhir2099/spriteman/actions)
[![Release](https://img.shields.io/github/v/release/adhir2099/spriteman?color=7c3aed)](https://github.com/adhir2099/spriteman/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-amber.svg)](LICENSE)

**Zero-dependency 2D sprite sheet & texture atlas packer CLI written in Go.**

`spriteman` packs directories of loose `.png` sprites into optimized texture atlases with coordinate metadata for **Godot 4**, **PixiJS**, **Phaser 3**, **TexturePacker**, and **Web CSS**.

## What It Does

Instead of loading dozens or hundreds of individual `.png` files at runtime (causing extra HTTP requests, GPU texture switches, and wasted transparent padding), `spriteman` trims alpha margins, deduplicates identical frames, packs unique sprites into a single texture atlas, and exports engine-ready metadata:

```text
  spriteman v1.1.0 — 2D Sprite Sheet & Asset Packer
  ──────────────────────────────────────────────────────
  Atlas Output:  examples/dist/rpg_atlas.png (132x139 px)
  Metadata:      examples/dist/rpg_atlas.json (json-hash)
  Algorithm:     maxrects
  Sprites:       10 total (9 packed, 1 deduplicated, 10 alpha-trimmed)
  Efficiency:    59.8% density
  Bundle Size:   2.5 KB -> 637 B (completed in 3.67ms)
```

<p align="center">
  <img src="assets/rpg-atlas-2x.png" alt="Packed RPG Sprite Sheet Output" width="268" />
  <br />
  <sub><b>Output from <code>spriteman demo</code>:</b> 10 loose sprites packed into a single indexed PNG</sub>
</p>

## Features

- **Standard-Library Only:** Built purely on Go's standard library (`image`, `image/png`, `image/draw`, `crypto/sha256`). Compiles to a single static binary on Linux, macOS, and Windows.
- **MaxRects, Shelf, and Grid Packers (`--alg`):** Supports MaxRects (Best Short Side Fit), Shelf (FFDH), and uniform Grid packing, plus Power-of-Two (`--pot`) and square (`--square`) texture constraints.
- **90° Sprite Rotation (`--allow-rotation`):** Optionally rotates non-square sprites 90° clockwise in MaxRects for tighter packing with `json-hash` / `json-array` metadata and full upright restoration in `spriteman slice`.
- **Automatic Alpha Trimming (`--trim`):** Strips transparent borders while recording `spriteSourceSize` and `sourceSize` offsets.
- **SHA-256 Frame Deduplication (`--dedupe`):** Detects identical pixel buffers, packs them once, and aliases duplicate frame names to the same atlas coordinates.
- **Edge Extrusion (`--extrude`):** Duplicates border pixels outward to prevent texture seam bleeding under bilinear filtering or mipmapping.
- **8-bit PNG Quantization (`--optimize` / `spriteman crush`):** Converts RGBA atlases into 256-color indexed PNGs (lossless exact palette when ≤ 256 colors; histogram quantization above 256).
- **Multi-Engine Exporters (`--format`):**
  - `json-hash` — PixiJS, Phaser 3, TexturePacker Hash JSON
  - `json-array` — TexturePacker Array JSON
  - `godot` — Godot 4 `.tres` `SpriteFrames` / `AtlasTexture` resource with optional `--group-animations`, `--res-path`, and `--fps`
  - `css` — Web CSS sprite classes with `background-position`
- **Round-Trip Slicer (`spriteman slice`):** Unpacks a sprite sheet + JSON back into individual PNG frames (restoring original un-trimmed dimensions and un-rotating rotated frames, with path-traversal protection).

## Installation

### Prebuilt Binaries

Download the latest archive for Linux, macOS, or Windows from [GitHub Releases](https://github.com/adhir2099/spriteman/releases/latest) and place `spriteman` in your `PATH`.

### Via `go install`

```bash
go install github.com/adhir2099/spriteman/cmd/spriteman@latest
```

### Build from Source

```bash
git clone https://github.com/adhir2099/spriteman.git
cd spriteman
go build -o spriteman ./cmd/spriteman
```

## Usage

```bash
# Generate 10 sample RPG sprites and pack them
spriteman demo

# Pack for PixiJS / Phaser with 2px padding, 1px extrusion, 90° rotation, and 8-bit quantization
spriteman pack ./assets/sprites -o ./dist/characters.png --padding 2 --extrude 1 --allow-rotation --optimize

# Pack for Godot 4 with automatic animation grouping (hero_idle_1, hero_idle_2 -> "hero_idle")
spriteman pack ./assets/hero -o ./godot/hero_atlas.png \
  --format godot --res-path res://assets/hero --group-animations --fps 12 --pot

# Pack UI icons into a CSS sprite sheet
spriteman pack ./public/icons -o ./public/sprites.png --format css

# Slice an atlas back into individual PNG frames
spriteman slice ./dist/characters.png --meta ./dist/characters.json -o ./unpacked_frames

# Quantize / recompress existing PNGs in-place
spriteman crush ./assets/ui --quantize

# Inspect atlas occupancy and deduplication stats
spriteman inspect ./dist/characters.json
```

## CLI Flags (`spriteman pack`)

| Flag | Default | Description |
| :--- | :---: | :--- |
| `-i`, `--input <dir>` | `.` | Input directory containing `.png` sprites |
| `-o`, `--output <file>` | `spritesheet.png` | Output sprite sheet `.png` path |
| `--meta <file>` | `<output>.<ext>` | Output metadata file path |
| `-f`, `--format <fmt>` | `json-hash` | `json-hash`, `json-array`, `godot`, or `css` |
| `--alg <name>` | `maxrects` | Packing algorithm: `maxrects`, `shelf`, or `grid` |
| `--padding <px>` | `2` | Transparent spacing between packed sprites |
| `--extrude <px>` | `0` | Edge pixel extrusion count to prevent WebGL bleed |
| `--trim` | `true` | Strip transparent margins and preserve `sourceSize` |
| `--dedupe` | `true` | Alias identical frames to the same atlas coordinates |
| `--allow-rotation` | `false` | Allow 90° CW sprite rotation in MaxRects (`json-hash` / `json-array`) |
| `--pot` | `false` | Force Power-of-Two dimensions (`128`, `256`, `512`, `1024`...) |
| `--square` | `false` | Force square dimensions (`width == height`) |
| `--optimize` | `false` | Quantize to 8-bit 256-color indexed PNG |
| `--res-path <path>` | `res://` | Godot `res://` texture directory prefix (`--format godot`) |
| `--group-animations` | `false` | Group numbered frames into named Godot `SpriteFrames` animations |
| `--fps <num>` | `10` | Godot animation speed in FPS |
| `--max-width <px>` | `4096` | Maximum allowed atlas width |
| `--max-height <px>` | `4096` | Maximum allowed atlas height |
| `--config <file>` | — | Load settings from a `spriteman.json` file (explicit CLI flags override) |
| `--preview` | `true` | Render ASCII layout visualization in terminal |
| `--json` | `false` | Output machine-readable JSON build report for CI |

## Configuration File (`spriteman.json`)

Generate a starter config with `spriteman init`, customize it, and run `spriteman pack --config spriteman.json`:

```json
{
  "input": "./sprites",
  "output": "./dist/spritesheet.png",
  "meta": "./dist/spritesheet.json",
  "format": "json-hash",
  "algorithm": "maxrects",
  "maxWidth": 4096,
  "maxHeight": 4096,
  "padding": 2,
  "extrude": 1,
  "trim": true,
  "dedupe": true,
  "allowRotation": false,
  "powerOfTwo": false,
  "square": false,
  "optimize": true,
  "recursive": true
}
```

## Benchmarks

Measured via `go test -bench=. -benchmem -run='^$' ./...` on Windows (`amd64`, Intel Core i5-11400H):

| Benchmark | Time / op | Memory / op | Allocs / op |
| :--- | ---: | ---: | ---: |
| `BenchmarkPackShelf100Sprites` | ~135 µs | 100 KB | 110 |
| `BenchmarkPackMaxRects100Sprites` | ~8.0 ms | 4.9 MB | 6,045 |
| `BenchmarkPackMaxRects100SpritesRotated` | ~11.0 ms | 6.1 MB | 6,529 |
| `BenchmarkBuildAtlas20Sprites` *(full disk PNG build + quantize)* | ~3.9 ms | 3.0 MB | 1,548 |
| `BenchmarkQuantizeToPaletted256x256` *(high-color histogram)* | ~53 ms | 5.6 MB | 66,572 |

## Running Tests

```bash
go vet ./...
go test -v ./...
go test -bench=. -benchmem -run='^$' ./...
```

## Changelog

See [CHANGELOG.md](CHANGELOG.md).

## License

Released under the [MIT License](LICENSE) by [adhir2099](https://github.com/adhir2099).
