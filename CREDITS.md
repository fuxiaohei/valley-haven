# Credits

Valleyhaven has no third-party runtime assets. Every 3D mesh (terrain,
water, trees, bushes, rocks, grass tufts, flowers), terrain texture and water
map is generated procedurally in Go at runtime from the project's own code:

- `internal/mapgen` — heightfield, ecology, prop placement and painted
  terrain/water maps.
- `internal/assets` — original low-poly meshes for trees, shrubs, rocks and meadow plants.
- `internal/render/shaders.go` — custom WGSL terrain, water and prop shaders.

The desktop/app icon `assets/Icon.png` is original artwork generated from the
project's own Valleyhaven mountain-and-sun badge palette and geometry; no
third-party icon assets are used.

The project uses [NSGo](https://github.com/nsgo-dev/nsgo) and
[nsgo-game](https://github.com/nsgo-dev/nsgo-game) `v0.7.0` under their
Apache-2.0 license.

## Reference images

The `lk-*.webp` and `foundation-*.webp` images in `docs/refs/` are references supplied
by the project owner. They are not embedded in the game or shipped in
release builds; they only guide the visual direction.

## Fonts

Interface text uses **MiSans** (Regular, Semibold and Bold WOFF2 files
under `resources/fonts/`), © Xiaomi Inc., used unmodified under the MiSans
Font Intellectual Property License included at
`resources/fonts/MiSans-LICENSE.txt`. The fonts are registered with
`nsgo.Fonts` at startup; missing characters fall back to the platform's
`sans-serif`.

The Valleyhaven wordmarks in `internal/app/wordmark.svg` and
`internal/app/wordmark-light.svg` are original hand-drawn vector artwork
created for this project, not font glyphs.
