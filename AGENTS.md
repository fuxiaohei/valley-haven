# Valleyhaven agent guide

Valleyhaven is an NSGo 0.7.0 procedural valley map generator. Keep the flat
project root minimal (NSGo project files + entry) and grow features inside
`internal/`.

## Layout and layering

```text
main.go / project.go / game.yaml / nsgo.yaml   NSGo entry + project metadata
internal/geom/      shared Vec2/Vec3 value types (no dependencies)
internal/build/     construction domain (no mapgen/render/NSGo): grid cells, sites,
                    structure kinds, boundary polygons, placement rules, yard layout,
                    crop stage enum, road-facing rule and grid brush/raster helpers
internal/mapgen/    pure Go generation core (no NSGo imports): params, noise,
                    heightfield/ecology/river/props, albedo & water maps; applies
                    build sites as map overlays (prop clearing, farm/road painting)
internal/mesh/      shared procedural mesh primitives, packing, linear color conversion
internal/assets/    natural procedural CPU meshes (trees, bushes, rocks, tufts, flowers,
                    stalks)
internal/buildmesh/ procedural building meshes (thatched cottages, wooden fences, yards,
                    four-stage wheat clump variants)
internal/environment/ time-of-day/season lighting model and clock helpers
internal/render/    GPU layer: WGSL shaders, renderer, terrain/water mesh build,
                    orbit camera; reads mapgen/build/environment/assets/buildmesh/mesh
internal/ui/        reusable UI tokens/widgets/glyphs/artwork (paper theme, buttons, toggle,
                    slider, monochrome settings/action glyphs, toolbar/build, title flourish,
                    new-game ValleyCrest, preset landscape and ridge illustrations); must stay
                    free of app/render/mapgen dependencies
internal/app/       application wiring: NSGo view, loop, input, seed/slider flow,
                    placement tool UI, HUD/panel, settings, strings (embedded under strings/)
docs/               PLAN.md, refs/ (mood-board images, never shipped), screenshots/
```

Rules:

- `internal/mapgen` stays deterministic and pure: the same normalized `Params` produces identical heights, props, textures and player sites. Do not import NSGo there. Construction rules, geometry, validation, yard layout, road-facing and brush helpers live in `internal/build`; mapgen imports build only to store `Params.Sites *build.Sites` / `Map.Structures []build.Structure` and apply sites as overlays. Player placement snapshots are immutable and pointer-comparable; cottages (`build.StructureCottage`), farms (`build.StructureFarm`) and roads (`build.StructureRoad`) share the unified `build.StructureSite`/`build.Structure` model and `Map.PlaceStructure` incremental overlay path; they never enter `GeometryKey` and never regenerate the map. A placed cottage yard clears trees, bushes, rocks and flowers inside its fence and thins non-flower weeds (grass clumps and tall stalks) to about half; ground colours and all props outside stay unchanged. A farm similarly clears every natural tree, bush, rock and ground-cover clump inside its fence and fills the area with crops; natural props no longer block farm placement (only water, steepness and existing structures do). Roads use an ordered 1×1 stamped stroke (4-connected, no enclosed fill), clear natural props inside their cells, keep water and cottage/farm cells blocked, and paint a ragged, intermittent dirt track directly into the albedo (no extra mesh batch). Each exposes its own `build.HashStructureSites` fingerprint in `PropKey`/cache guards and preserves outside props. When a new cottage is resolved/placed, roads that already exist within 15 m of a hut rotate its doors toward the closest road side only when a valid roof orientation exists inside the unchanged yard polygon; otherwise the existing layout is preserved. Built cottages are immutable and never rotate when roads are added later; future 'road required to build' rules belong to gameplay/placement, not rendering. `StructureKey(build.StructureCottage)` hashes hut orientation as part of the built structure. Keep that split if you add more structure kinds.
- `internal/build` is pure Go and must not import mapgen/render/assets/NSGo; `internal/mapgen` imports build/geom and owns overlay mutation/painting only. Farm crop stages live in `build.CropStage` (growing/full/harvest/withered); mapgen maps seasons to stages (`WheatStageForSeason`), paints the field ground (`farmLookForSeason`), and scatters stage density/variant instances (`Map.FarmWheat`); `internal/buildmesh.WheatVariants(stage)` owns the three procedural clump meshes per stage. Keep stage mapping and mesh variants in sync when adding seasons or crop looks.
- `internal/assets` imports `internal/mesh` only (natural props); `internal/buildmesh` imports `build`/`geom`/`mesh` (built structures); `internal/environment` owns time/season lighting and imports only mapgen season constants.
- `internal/render` reads `*mapgen.Map`, `internal/build`, `internal/environment`, `internal/assets`, `internal/buildmesh` and `internal/mesh`; it never reaches into `internal/app`.
- `internal/ui` widgets take callbacks/values; they do not import app state or mapgen. `internal/ui/glyphs.go` holds the monochrome line glyphs used by the dark settings sidebar/rows/buttons, and `internal/ui/artwork.go` holds the 128-grid procedural toolbar/build-card, title-screen flourish, new-game ValleyCrest, preset-landscape and ridge illustrations. The bottom dock in `hud.go` is a dark-green gold-trimmed pill whose `open-build-menu` button opens the build picker in `buildmenu.go` (three cards keep IDs `place-building`/`place-farm`/`place-road`; active tool/highlight, `Esc` closes picker first, map click/panel/settings/random-seed close it; placement hint hides while the picker is open).
- `internal/app` is the only package that touches NSGo lifecycle, settings, storage and input device plumbing. Startup/session/save live in `launch.go` (CLI flags), `title.go` (main menu drawn as the startup reference layout from `docs/refs/jm-4-open.png`: centered transparent crest logo from embedded `title-logo.svg` (the `assets/Icon.svg` / `Icon.png` landscape motif with the paper tile removed and a cream + pale-sage sticker outline + soft shadow) and the redrawn cream/gold wordmark from `wordmark-title.svg` (gold rim, dark edge, soft shadow and mirrored gold leaf sprays flanking both sides), ornamental gold subtitle and tagline, lower-left translucent teal gold-bordered menu panel with icon tiles and a gold-highlighted primary row, and bottom-right Quit, authored at 1280x720 and scaled) and `savegame.go` (mode, slots, autosave): no args shows the title screen; `--sandbox[=SEED]`, `--game[=SEED]`, `--seed=SEED` and `--save=SLOT` skip it. New Game opens the one-page world setup in `newgame.go` (world name, seed, terrain presets and five-step terrain choices; no sandbox option), drawn as the centered dark-teal gold-bordered startup panel from `docs/refs/jm-3-startup.png` (gold ValleyCrest header, greige inner form with grid-icon random buttons, illustrated preset chips, cream terrain inset, centered Back/Generate footer and ridge flourish; authored at 1280x720 and uniformly scaled), and only creates `modeGame` worlds; the world name is either a localized preset from the 40-name bilingual pool in `worldname.go` (random default/reroll, skips the current name) or literal custom text (trimmed, 1-20 Unicode runes, no line breaks/control chars), stored in both `saveGame` and `saveHeader` (`NameKey`/`NameCustom`) and localized on display; old formal saves without a name get a deterministic seed-based preset written back. The in-game title bar shows the small app logo badge followed by only the current world name (sandbox falls back to its sandbox label, long names ellipsize) with no Valleyhaven wordmark or mode badge; the settings panel is the custom dark-green reference-matched layout in `settings_ui.go`/`settings_widgets.go` (centered crest/header over a vertical tab strip + sage content card, no right-side preview) while `gameui.SettingsMenu` stays as the headless persistence/apply/rebinding/first-launch backend; confirming it shows the app-icon loading overlay in `loading.go` (real generator stages, minimum 1s display, 200ms fade, cancel/failure preserves setup and saves, session/autosave only installed at fade start). A regular game always starts in spring at the default morning time with the clock flowing, hides/locks manual season switching and the season panel, keeps the top-bar clock with a working pause toggle (the paused state is saved and resumed), hides sandbox terrain statistics and the dock's terrain-shaping/random-valley actions, and autosaves to `autosave`; continuing a game resumes the saved clock and play state. Sandbox stays a separate title entry (and CLI mode) that keeps manual season/time controls and is ephemeral unless `--save=SLOT` is given. Saves store mode, normalized `Params`, player `Sites`, time of day/play state and camera; terrain is regenerated from the seed. CLI flags are developer/launcher-facing and must not be shown in player-facing UI.
- Keep `game.yaml` canonical and synced (`go tool game project fmt && go tool game project sync`).
- Runtime art is procedurally generated; if third-party assets are ever added, register them in `CREDITS.md`. Interface text uses the bundled MiSans WOFF2 files in `resources/fonts/`: register them with `nsgo.Fonts` in `main.go`, set `ui.FontFamily` on the root view and the settings theme, and register them in `TestMain` (`registerTestFonts`) so macos screenshot tests render the same font. Do not subset or modify the MiSans files. Brand wordmarks are hand-drawn SVGs embedded from `internal/app/wordmark*.svg`, not text.

## Commands

- Run dev: `go tool nsgo dev` (or `-target web`).
- Check: `go tool nsgo check`, `go tool game check`, `go tool game project check`.
- Tests: `go tool nsgo test ./...` (headless `TestValleyRenders` uses the software rasterizer and runs ~10s; logic tests disable the GPU view via `disableRenderForTest`).
- Reproducible screenshot: `VALLEYHAVEN_SEED=427 VALLEYHAVEN_SEASON=3 VALLEYHAVEN_SHOT=/tmp/out.png go tool nsgo test -target macos -run TestValleyRenders ./internal/app`
- Environment overrides: `VALLEYHAVEN_SEED`, `VALLEYHAVEN_SEASON` (1 summer, 2 early autumn, 3 deep autumn).
- Screenshots: `scripts/shots.sh [name ...]` renders demo captures into the git-ignored `.shots/` directory. Keep `docs/screenshots/` to the curated core set (currently 6 hero images) and refresh it only for intentional visual/UI changes—do not commit throwaway screenshots on every change.
- Commit messages: `type: 一句话描述`; do not push unless asked.
