# Credits

Valleyhaven has no third-party runtime assets. Every 3D mesh (terrain,
water, trees, bushes, rocks, grass tufts, flowers), terrain texture and water
map is generated procedurally in Go at runtime from the project's own code:

- `internal/mapgen` — heightfield, ecology, prop placement and painted
  terrain/water maps.
- `meshgen.go` — original low-poly prop meshes built in code.
- `shaders.go` — custom WGSL terrain, water and prop shaders.

The project uses [NSGo](https://github.com/nsgo-dev/nsgo) and
[nsgo-game](https://github.com/nsgo-dev/nsgo-game) `v0.7.0` under their
Apache-2.0 license.

## Reference images

`docs/refs/lk-1.jpg` … `docs/refs/lk-5.jpg` are mood-board references supplied
by the project owner. They are not embedded in the game or shipped in
release builds; they only guide the visual direction.

## Fonts

UI text uses the NSGo platform font stack (including system CJK fallback).
