# Changelog

All notable changes to `spriteman` are documented in this file.

## [v1.1.0] - 2026-12-19

### Added
- **90° MaxRects sprite rotation (`--allow-rotation`)**: Evaluates upright and 90° clockwise orientations in MaxRects for tighter atlas packing, writes TexturePacker/PixiJS/Phaser-compatible `rotated: true` JSON metadata, and restores upright pixels on round-trip `spriteman slice`.
- **Godot 4 animation grouping (`--group-animations`, `--res-path`, `--fps`)**: Automatically groups numbered sprite frames (e.g. `hero_idle_1`, `hero_idle_2`, `hero_idle_10`) into named Godot `SpriteFrames` animations sorted in natural numeric frame order, with customizable `res://` texture paths and FPS.
- **Go benchmarks**: Added benchmarks for `packer`, `imaging`, and `atlas.Build` (`go test -bench=. -benchmem ./...`).

### Fixed
- **`spriteman.json` config precedence**: Fixed `spriteman pack --config` silently overwriting `format` and `algorithm` from the config file with default CLI flags.
- **`Slice()` path-traversal protection**: Rejected atlas frame names attempting to write outside the target output directory (e.g. `../`).
- **Case-insensitive `.PNG` sprite IDs**: Fixed uppercase `.PNG` filenames keeping `.PNG` in their exported sprite ID.
- **Corner extrusion bounds checking**: Bounds-checked corner extrusion writes in `imaging.DrawSpriteWithExtrude`.
- **Release version injection**: Changed `atlas.Version` from `const` to `var` and wired GoReleaser `ldflags -X` plus Go 1.24 in CI/Release workflows.

## [v1.0.0] - 2026-11-08

- Initial release with `pack`, `slice`, `crush`, `inspect`, `init`, and `demo` commands.
