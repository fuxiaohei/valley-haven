# Valleyhaven agent guide

Valleyhaven is an NSGo 0.7.0 procedural valley map generator. Keep the flat
project root minimal (NSGo project files + entry) and grow features inside
`internal/`.

## Layout and layering

```text
main.go / project.go / game.yaml / nsgo.yaml   NSGo entry + project metadata
internal/mapgen/    pure Go generation core (no NSGo imports): params, noise,
                    heightfield/ecology/paths/fields/props, albedo & water maps
internal/assets/    procedural CPU meshes (trees, bushes, rocks, tufts, flowers,
                    player-placed thatched cottages and wooden fences) with
                    vertex packing and palette conversion
internal/render/    GPU layer: WGSL shaders, renderer, terrain/water mesh build,
                    orbit camera; imports mapgen + assets
internal/ui/        reusable UI tokens/widgets (paper theme, buttons, toggle,
                    slider); must stay free of app/render/mapgen dependencies
internal/app/       application wiring: NSGo view, loop, input, seed/slider flow,
                    HUD/panel, settings, strings (embedded under strings/)
docs/               PLAN.md, refs/ (mood-board images, never shipped), screenshots/
```

Rules:

- `internal/mapgen` stays deterministic and pure: the same normalized `Params` produces identical heights, props, textures and player sites. Do not import NSGo there. Player placement snapshots live in `Params.Sites *Sites` (immutable, pointer-comparable); cottages (`StructureCottage`) and farms (`StructureFarm`) share the unified `StructureSite/Structure` model and `Map.PlaceStructure` incremental overlay path; they never enter `GeometryKey` and never regenerate the map. A placed cottage yard clears trees, bushes, rocks and flowers inside its fence and thins non-flower weeds (grass clumps and tall stalks) to about half; ground colours and all props outside stay unchanged. A farm similarly clears every natural tree, bush, rock and ground-cover clump inside its fence and fills the area with crops; natural props no longer block farm placement (only water, steepness and existing structures do). Roads (`StructureRoad`) use an ordered 1×1 stamped stroke (4-connected, no enclosed fill), clear natural props inside their cells, keep water and cottage/farm cells blocked, and paint a ragged, intermittent dirt track directly into the albedo (no extra mesh batch). Each exposes its own `hashStructureSites` in `PropKey`/cache guards and preserves outside props. When a new cottage is resolved/placed, roads that already exist within 15 m of a hut rotate its doors toward the closest road side only when a valid roof orientation exists inside the unchanged yard polygon; otherwise the existing layout is preserved. Built cottages are immutable and never rotate when roads are added later; future 'road required to build' rules belong to gameplay/placement, not rendering. `StructureKey(StructureCottage)` hashes hut orientation as part of the built structure. Keep that split if you add more structure kinds.
- `internal/render` reads `*mapgen.Map` and `internal/assets`; it never reaches into `internal/app`.
- `internal/ui` widgets take callbacks/values; they do not import app state or mapgen.
- `internal/app` is the only package that touches NSGo lifecycle, settings, storage and input device plumbing.
- Keep `game.yaml` canonical and synced (`go tool game project fmt && go tool game project sync`).
- Runtime art is procedurally generated; if third-party assets are ever added, register them in `CREDITS.md`.

## Commands

- Run dev: `go tool nsgo dev` (or `-target web`).
- Check: `go tool nsgo check`, `go tool game check`, `go tool game project check`.
- Tests: `go tool nsgo test ./...` (headless `TestValleyRenders` uses the software rasterizer and runs ~10s; logic tests disable the GPU view via `disableRenderForTest`).
- Reproducible screenshot: `VALLEYHAVEN_SEED=427 VALLEYHAVEN_SEASON=3 VALLEYHAVEN_SHOT=/tmp/out.png go tool nsgo test -target macos -run TestValleyRenders ./internal/app`
- Environment overrides: `VALLEYHAVEN_SEED`, `VALLEYHAVEN_SEASON` (1 summer, 2 early autumn, 3 deep autumn).
- Screenshots: `scripts/shots.sh [name ...]` renders demo captures into the git-ignored `.shots/` directory. Keep `docs/screenshots/` to the curated core set (currently 6 hero images) and refresh it only for intentional visual/UI changes—do not commit throwaway screenshots on every change.
- Commit messages: `type: 一句话描述`; do not push unless asked.
