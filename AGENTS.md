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
                    shared YardGate opening, crop stage enum, road-facing rule and
                    grid brush/raster helpers
internal/mapgen/    pure Go generation core (no NSGo imports): params, noise,
                    heightfield/ecology/river/props, albedo & water maps; applies
                    build sites as map overlays (prop clearing, farm/road painting)
internal/mesh/      shared procedural mesh primitives, packing, linear color conversion
internal/assets/    natural procedural CPU meshes (trees, bushes, rocks, tufts, flowers,
                    stalks)
internal/buildmesh/ procedural building meshes (thatched cottages, wooden fences, yards,
                    four-stage wheat clump variants); YardStyle defaults to
                    plaster/timber facade + layered thatch + light single-rail fence
internal/environment/ time-of-day/season lighting model and clock helpers
internal/render/    GPU layer: WGSL shaders, renderer, terrain/water mesh build,
                    LOD/shadows/water flow; reads mapgen/build/environment/assets/
                    buildmesh/mesh and internal/render/camera
internal/render/camera/ pure CPU orbit camera, framing, pan limits, ground picking,
                    operating-camera target selection and water-fraction metrics;
                    reads geom/mapgen/math3d/scene3d only, no renderer/GPU imports
internal/ui/        reusable UI tokens/widgets/glyphs/artwork (paper theme, buttons, toggle,
                    slider, monochrome settings/action glyphs, toolbar/build, title flourish,
                    new-game ValleyCrest, preset landscape and ridge illustrations); must stay
                    free of app/render/mapgen dependencies
internal/app/       application wiring: NSGo view, loop, input, seed/slider flow,
                    placement tool UI, HUD/panel, settings, strings (embedded under strings/);
                    testbridge.go exposes the narrow internal TestApp bridge for external test packages
internal/app/launch/ pure standard-library CLI flag parser (Parse(args) Options, Title/
                    Sandbox/Game modes) + table tests; no NSGo/app imports
internal/app/worldname/ pure valley name value/validation/40-key preset pool, Keys()
                    copy, Fallback(seed) and Pick(seed, excludeKey); no NSGo/app imports
internal/app/newgame/ new-game setup controller/state, terrain presets/levels, seed/name
                    form validation and setup panel view; consumes app via Host interface
internal/app/settings/ settings controller/model, custom settings panel widgets/styles,
                    first-launch and captions state; consumes app via Host interface
internal/app/placement/ build-tool state machine, hover/paint selection, hint and overlay;
                    consumes app map/camera/view callbacks via Host interface
internal/app/session/ save schema (Mode/Header/Camera/SaveGame), mode parsing and header
                    world-name fallback; pure data/rules, storage orchestration stays in app
internal/app/generation/ background map generation worker, preview scheduling, cancellation/
                    token handoff and season crossfade transition state; app via Host
internal/app/hud/    in-game title bar, bottom dock/build menu, panel popovers and status card;
                    consumes app state/actions through Host
internal/artreview/ optional art-review scenes, screenshot/motion fixtures and TestValleyRenders;
                    owns shared fixtures.go harness; imports app only through testbridge.go
internal/perfcheck/ optional perf route/suite and incrementality benchmarks; imports app through
                    testbridge.go and artreview fixture facades
docs/               PLAN.md, refs/ (mood-board images, never shipped), screenshots/
```

Rules:

- `internal/mapgen` stays deterministic and pure: the same normalized `Params` produces identical heights, props, textures and player sites. Do not import NSGo there. Construction rules, geometry, validation, yard layout, road-facing and brush helpers live in `internal/build`; mapgen imports build only to store `Params.Sites *build.Sites` / `Map.Structures []build.Structure` and apply sites as overlays. Player placement snapshots are immutable and pointer-comparable; cottages (`build.StructureCottage`), farms (`build.StructureFarm`) and roads (`build.StructureRoad`) share the unified `build.StructureSite`/`build.Structure` model and `Map.PlaceStructure` incremental overlay path; they never enter `GeometryKey` and never regenerate the map. A placed cottage yard clears trees, bushes, rocks and flowers inside its fence and applies the confirmed 0.1.7 rule C to non-flower weeds: at most the old half-share survives, no tall stalks by doors or along the short path or away from the fence, no grass on the path, and sparse grass remains near the fence; props outside keep their order, coordinates and colours. The yard ground paints a low-contrast worn colour, soil collars at wall bases, door trample and a pale short path from the main door to just inside the shared `build.YardGate` (never through the fence); paints stay inside the polygon. A farm similarly clears every natural tree, bush, rock and ground-cover clump inside its fence and fills the area with crops; its spring tilled soil is warm brown with furrows and seedling rows aligned to a seed-derived shared row direction, and natural props no longer block farm placement (only water, steepness and existing structures do). Roads use an ordered 1×1 stamped stroke (4-connected, no enclosed fill), clear natural props inside their cells, keep water and cottage/farm cells blocked, and paint a ragged, intermittent dirt track directly into the albedo (no extra mesh batch); only when an existing road cell tightly touches a yard gate is a worn threshold aligned with that gate added inside those existing cells, never as a new cell or a parallel path. Full generation and incremental repaint share one order: base ground → yard/farm overlays → remaining tuft contact shadows → roads and gate seams. Each structure exposes its own `build.HashStructureSites` fingerprint in `PropKey`/cache guards and preserves outside props. When a new cottage is resolved/placed, roads that already exist within 15 m of a hut rotate its doors toward the closest road side only when a valid roof orientation exists inside the unchanged yard polygon; otherwise the existing layout is preserved. Built cottages are immutable and never rotate when roads are added later; future 'road required to build' rules belong to gameplay/placement, not rendering. `StructureKey(build.StructureCottage)` hashes hut orientation as part of the built structure. Keep that split if you add more structure kinds.
- 0.1.8 建筑造型契约：`internal/buildmesh` 的默认 `YardStyle`（零值）为 `FacadePlaster`（C 局部米白灰泥+露木框，`matPlaster=0.28`、`matWood=0.20`、`matPane=0.36`，`propsWGSL` 仅在 `in.yard>0.5` 绘制灰泥/弱化院内草丝木纹石斑）、`RoofLayered`（保留弯脊/厚檐/三层搭接/alpha 茅草编码的减段茅草）、`FenceLight`（浅木单根略粗横梁、1.56/0.86m 柱距）；`FacadeOriginal`/`FacadePaleWood`/`RoofOriginal`/`FenceOriginal` 只用于评审对照与回归。院门中心/端点/净宽/朝向、`FencePostPositionsStyled`、接触影/柱影/屋顶投影/农田围栏必须与栅栏样式同步，不得改变 0.1.7 的 `build.YardGate`/短径/路缝契约；生活道具不新增（既有侧棚/长凳/花槽/花箱/百叶窗已覆盖可见前/侧面）。95/72px 建筑 LOD 阈值、批次、阴影参数与 `internal/build`/`mapgen`/`environment` 保持不动。
- `internal/app/launch` and `internal/app/worldname` are pure Go (stdlib only; no NSGo/app/UI imports). `launch.Parse` returns `launch.Options` with `Title`/`Sandbox`/`Game` modes; the app maps startup intent to sessions in `savegame.go` and keeps launch mode separate from `gameMode`. `worldname.Name{Key, Custom}`, validation, `Keys()` (defensive copy), `Fallback(seed)` and `Pick(seed, excludeKey)` own name rules; app tests may import them but UI/input/save persistence remain in `internal/app`.
- `internal/build` is pure Go and must not import mapgen/render/assets/NSGo; `internal/mapgen` imports build/geom and owns overlay mutation/painting only. Farm crop stages live in `build.CropStage` (growing/full/harvest/withered); mapgen maps seasons to stages (`WheatStageForSeason`), paints the field ground (`farmLookForSeason`), and scatters stage density/variant instances (`Map.FarmWheat`); `internal/buildmesh.WheatVariants(stage)` owns the three procedural clump meshes per stage. Keep stage mapping and mesh variants in sync when adding seasons or crop looks.
- `internal/assets` imports `internal/mesh` only (natural props); `internal/buildmesh` imports `build`/`geom`/`mesh` (built structures); `internal/environment` owns time/season lighting and imports only mapgen season constants.
- `internal/render` reads `*mapgen.Map`, `internal/build`, `internal/environment`, `internal/assets`, `internal/buildmesh`, `internal/mesh` and `internal/render/camera`; it never reaches into `internal/app`. `internal/render/camera` stays pure Go/CPU (geom/mapgen/math3d/scene3d only) and must not import `internal/render` or GPU/renderer packages; camera unit tests run without generating maps. `render/lod.go` and incremental natural-prop updates stay in `internal/render`.
- `internal/ui` widgets take callbacks/values; they do not import app state or mapgen. `internal/ui/glyphs.go` holds the monochrome line glyphs used by the dark settings sidebar/rows/buttons, and `internal/ui/artwork.go` holds the 128-grid procedural toolbar/build-card, title-screen flourish, new-game ValleyCrest, preset-landscape and ridge illustrations. The bottom dock in `hud.go` is a dark-green gold-trimmed pill whose `open-build-menu` button opens the build picker in `buildmenu.go` (three cards keep IDs `place-building`/`place-farm`/`place-road`; active tool/highlight, `Esc` closes picker first, map click/panel/settings/random-seed close it; placement hint hides while the picker is open).
- `internal/app` is the only package that touches NSGo lifecycle, settings, storage and input device plumbing. Startup/session/save live in `launch.go` (`internal/app/launch` CLI flags), `title.go` (main menu drawn as the startup reference layout from `docs/refs/jm-4-open.png`: centered transparent crest logo from embedded `title-logo.svg` (the `assets/Icon.svg` / `Icon.png` landscape motif with the paper tile removed and a cream + pale-sage sticker outline + soft shadow) and the redrawn cream/gold wordmark from `wordmark-title.svg` (gold rim, dark edge, soft shadow and mirrored gold leaf sprays flanking both sides), ornamental gold subtitle and tagline, lower-left translucent teal gold-bordered menu panel with icon tiles and a gold-highlighted primary row, and bottom-right Quit, authored at 1280x720 and scaled) and `savegame.go` (mode, slots, autosave): no args shows the title screen; `--sandbox[=SEED]`, `--game[=SEED]`, `--seed=SEED` and `--save=SLOT` skip it. New Game opens the one-page world setup in `newgame.go` (world name, seed, terrain presets and five-step terrain choices; no sandbox option), drawn as the centered dark-teal gold-bordered startup panel from `docs/refs/jm-3-startup.png` (gold ValleyCrest header, greige inner form with grid-icon random buttons, illustrated preset chips, cream terrain inset, centered Back/Generate footer and ridge flourish; authored at 1280x720 and uniformly scaled), and only creates `modeGame` worlds; the world name is either a localized preset from the 40-name bilingual pool in `internal/app/worldname` (random default/reroll via `worldname.Pick`, skips the current name) or literal custom text validated by `worldname.ValidateText` (trimmed, 1-20 Unicode runes, no line breaks/control chars), stored in both `saveGame` and `saveHeader` (`NameKey`/`NameCustom`) and localized on display (`app/worldname.go` owns UI display/input state); old formal saves without a name get a deterministic seed-based preset written back. The in-game title bar shows the small app logo badge followed by only the current world name (sandbox falls back to its sandbox label, long names ellipsize) with no Valleyhaven wordmark or mode badge; the settings panel is the custom dark-green reference-matched layout in `settings_ui.go`/`settings_widgets.go` (centered crest/header over a vertical tab strip + sage content card, no right-side preview) while `gameui.SettingsMenu` stays as the headless persistence/apply/rebinding/first-launch backend; confirming it shows the app-icon loading overlay in `loading.go` (real generator stages, minimum 1s display, 200ms fade, cancel/failure preserves setup and saves, session/autosave only installed at fade start). A regular game always starts in spring at the default morning time with the clock flowing, hides/locks manual season switching and the season panel, keeps the top-bar clock with a working pause toggle (the paused state is saved and resumed), hides sandbox terrain statistics and the dock's terrain-shaping/random-valley actions, and autosaves to `autosave`; continuing a game resumes the saved clock and play state. Sandbox stays a separate title entry (and CLI mode) that keeps manual season/time controls and is ephemeral unless `--save=SLOT` is given. Saves store mode, normalized `Params`, player `Sites`, time of day/play state and camera; terrain is regenerated from the seed. CLI flags are developer/launcher-facing and must not be shown in player-facing UI.
- Keep `game.yaml` canonical and synced (`go tool game project fmt && go tool game project sync`).
- 0.1.11 地图布局：`Params.LayoutVersion`（零值 = 旧 240 m / 256 格，`Layout480` = 新 480 m / 512 格）通过 `Params.Layout()` 返回不可变 `Layout`（Half/Cells/AlbedoSize/WaterMapSize/预览尺寸）；`DefaultParams` 仍是旧版基线，新局/沙盒用 `NewWorldParams`。`GeometryKey` 仅在新版混入版本。`mapgen` 所有网格/贴图/叠加/增量重绘与 `render` 的地形/水面网格、高度纹理、边雾与高度采样、阴影范围、镜头边界/远裁面/拾取、植被分块和 shade 映射都必须读取该布局，不得依赖包级常量；旧图生成顺序与旧档重建保持稳定。新版水系见 `internal/mapgen/lakes.go` 与 `river.go`：主湖+小湖、主溪+次溪，共用 `WaterSurface` 逐条 `applyRiver`，`Map.River` 为主溪、`AllRivers()` 遍历全部；水面顶点 `normal.xz` 携带所属溪流方向（`terrain.go:waterPlaneMesh` + `waterWGSL`），湖面回退主溪方向；`Params.LayoutVersion` 随存档保存，老存档缺字段按旧布局重建。`internal/render/camera` 的 `GameCameraTarget`/`VisibleWaterFraction` 使用地图布局；默认镜头 Yaw=0，经营新局 `ResetGame` 用 `GameCameraDistance` 与 `GameCameraTarget`，沙盒/标题 `Reset` 在所有布局保持原来的 84 m 近景取景（不自动看全图；扩展布局可拉远到最大 360 m；平移边界按当前视口投影计算，保证画面中心 60% 始终保持在地图内，边缘最多留 20% 背景留白）。`render/lod.go` 对投影过小（低于 `naturalCullPx`）的远景自然物做屏幕尺寸剔除，避免大图全景绘制全部草簇。
- Runtime art is procedurally generated; if third-party assets are ever added, register them in `CREDITS.md`. Interface text uses the bundled MiSans WOFF2 files in `resources/fonts/`: register them with `nsgo.Fonts` in `main.go`, set `ui.FontFamily` on the root view and the settings theme, and register them in `TestMain` (`registerTestFonts`) so macos screenshot tests render the same font. Do not subset or modify the MiSans files. Brand wordmarks are hand-drawn SVGs embedded from `internal/app/wordmark*.svg`, not text.

## Commands

- Run dev: `go tool nsgo dev` (or `-target web`).
- Check: `go tool nsgo check`, `go tool game check`, `go tool game project check`.
- Tests: `go tool nsgo test ./...`; ordinary logic tests (`internal/app`, pure subpackages, `mapgen`, `render`) are separate from heavy optional art/perf packages. `internal/artreview` hosts `TestValleyRenders` (software rasterizer/host screenshot fixtures) and art-review scenarios, with asset/perf scenario tests keeping their env gating; `internal/perfcheck` hosts perf route/suite/incrementality scenarios. Logic tests use `disableRenderForTest` via the narrow `internal/app/testbridge.go` bridge when run outside `app`.
- Reproducible screenshot: `VALLEYHAVEN_SEED=427 VALLEYHAVEN_SEASON=3 VALLEYHAVEN_SHOT=/tmp/out.png go tool nsgo test -target macos -run TestValleyRenders ./internal/artreview`
- Environment overrides: `VALLEYHAVEN_SEED`, `VALLEYHAVEN_SEASON` (1 summer, 2 early autumn, 3 deep autumn).
- Screenshots: `scripts/shots.sh [name ...]` renders demo captures into the git-ignored `.shots/` directory. Keep `docs/screenshots/` to the curated core set (currently 6 hero images) and refresh it only for intentional visual/UI changes—do not commit throwaway screenshots on every change.
- Commit messages: `type: 一句话描述`; do not push unless asked.
