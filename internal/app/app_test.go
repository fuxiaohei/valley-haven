package app

import (
	"image/png"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo" // register the NSGo test host for -target runs
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func startValley(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	var a *valleyApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return root(cx, Config{}, func(v *valleyApp) { a = v })
	}, opts...)
	if a == nil {
		t.Fatal("the app did not start")
	}
	if app.Exists("id:first-launch-continue") {
		app.Press("id:first-launch-continue")
		app.Advance(16 * time.Millisecond)
	}
	return app, a
}

func testSize(t *testing.T) nsgotest.Option {
	if os.Getenv("VALLEYHAVEN_SHOT") != "" {
		return nsgotest.Size(1280, 720)
	}
	return nsgotest.Size(320, 200)
}

func keyStep(app *nsgotest.App, key string) {
	app.KeyDown(key)
	// Hold the key across at least one 60 Hz loop update (16.67 ms) so the
	// press is never released before stepLoop polls KeysDown.
	app.Advance(32 * time.Millisecond)
	app.KeyUp(key)
	app.Advance(16 * time.Millisecond)
}

func TestValleyRenders(t *testing.T) {
	app, a := startValley(t, testSize(t))
	app.Find("id:valley-gpu")
	app.Find("id:hud-overlay")
	if os.Getenv("VALLEYHAVEN_SETTINGS") != "" {
		app.Press("id:open-settings")
		app.Advance(32 * time.Millisecond)
		app.Find("id:settings-menu")
		if n, _ := strconv.Atoi(os.Getenv("VALLEYHAVEN_SETTINGS_TAB")); n > 0 {
			for range n {
				keyStep(app, "]")
			}
		}
	}
	if os.Getenv("VALLEYHAVEN_DEMO_SITES") != "" {
		placeDemoSites(t, app, a)
	}
	if os.Getenv("VALLEYHAVEN_DEMO_HOVER") != "" {
		placeDemoHover(t, app, a)
	}
	app.Advance(32 * time.Millisecond)
	if st := app.Query("id:gpu-status"); st != nil {
		t.Fatalf("gpu status shown: %+v", st)
	}
	img, err := app.GPUReadPixels("id:valley-gpu")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w < 200 || h < 120 {
		t.Fatalf("image size = %v", img.Bounds())
	}
	if path := os.Getenv("VALLEYHAVEN_SHOT"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
	first := img.RGBAAt(w/2, h/2)
	distinct := 0
	for y := 0; y < h; y += max(h/24, 1) {
		for x := 0; x < w; x += max(w/32, 1) {
			if img.RGBAAt(x, y) != first {
				distinct++
			}
		}
	}
	if distinct < 24 {
		t.Fatalf("rendered frame looks flat: only %d distinct sampled pixels", distinct)
	}
}

func TestRandomSeedRegeneratesMap(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))
	seed0, rev0 := a.params.Seed, a.mapRev
	app.Press("id:random-seed")
	app.Advance(32 * time.Millisecond)
	if a.params.Seed == seed0 {
		t.Fatalf("random seed did not change the seed (still %d)", seed0)
	}
	if a.mapRev <= rev0 {
		t.Fatalf("map was not regenerated (rev %d -> %d)", rev0, a.mapRev)
	}
	app.Find("id:stat-trees")

	app.Press("id:choose-season")
	app.Advance(16 * time.Millisecond)
	app.Press("id:season-spring")
	app.Advance(32 * time.Millisecond)
	if a.params.Season != mapgen.SeasonSpring {
		t.Fatalf("season = %d, want spring", a.params.Season)
	}
	app.Press("id:choose-season")
	app.Advance(16 * time.Millisecond)
	app.Press("id:season-late")
	app.Advance(32 * time.Millisecond)
	if a.params.Season != mapgen.SeasonLate {
		t.Fatalf("season = %d, want late autumn", a.params.Season)
	}
	for _, want := range []struct {
		id     string
		season int
	}{
		{"season-early-winter", mapgen.SeasonEarlyWinter},
		{"season-deep-winter", mapgen.SeasonDeepWinter},
	} {
		app.Press("id:choose-season")
		app.Advance(16 * time.Millisecond)
		app.Press("id:" + want.id)
		app.Advance(32 * time.Millisecond)
		if a.params.Season != want.season {
			t.Fatalf("%s selected season = %d, want %d", want.id, a.params.Season, want.season)
		}
	}
}

func TestDayNightFlowAndTopBarToggle(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	t.Setenv("VALLEYHAVEN_TIME", "6:00")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "1")
	app, a := startValley(t, nsgotest.Size(1000, 700))
	if math.Abs(float64(a.timeOfDay-0.25)) > 0.01 {
		t.Fatalf("initial time = %v, want ~0.25 (06:00)", a.timeOfDay)
	}
	app.Find("id:toggle-time-play")
	app.Find("id:time-clock")
	t0 := a.timeOfDay
	app.Advance(1200 * time.Millisecond)
	t1 := a.timeOfDay
	want := t0 + float32(1.2/render.DayLengthSeconds)
	if math.Abs(float64(t1-want)) > 0.002 {
		t.Fatalf("time after 1.2s = %v, want ~%v", t1, want)
	}

	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("top-bar toggle did not pause time")
	}
	paused := a.timeOfDay
	app.Advance(800 * time.Millisecond)
	if a.timeOfDay != paused {
		t.Fatalf("time moved while paused: %v -> %v", paused, a.timeOfDay)
	}
	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if !a.isTimePlaying() {
		t.Fatal("second toggle did not resume time")
	}
	app.Advance(400 * time.Millisecond)
	if a.timeOfDay <= paused {
		t.Fatalf("time did not resume: %v still <= %v", a.timeOfDay, paused)
	}
}

func TestTimeEnvDefaults(t *testing.T) {
	t.Setenv("VALLEYHAVEN_TIME", "")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	a := newValleyApp(Config{})
	if a.timeOfDay != render.DefaultTimeOfDay {
		t.Fatalf("default time = %v, want %v", a.timeOfDay, render.DefaultTimeOfDay)
	}
	if a.timePlayingDefault || a.isTimePlaying() {
		t.Fatal("VALLEYHAVEN_TIME_PLAY=0 should start paused")
	}
	t.Setenv("VALLEYHAVEN_TIME", "0.5")
	a = newValleyApp(Config{})
	if a.timeOfDay != 0.5 {
		t.Fatalf("env time = %v, want 0.5", a.timeOfDay)
	}
}

func TestFPSObservation(t *testing.T) {
	a := &valleyApp{fpsValue: -1}
	for i := 0; i < 49; i++ {
		a.observeFrameTime(20 * time.Millisecond)
	}
	if a.fpsValue != -1 {
		t.Fatalf("FPS refreshed before one second elapsed: %d", a.fpsValue)
	}
	a.observeFrameTime(20 * time.Millisecond)
	if a.fpsValue != 50 {
		t.Fatalf("FPS after 50fps second = %d, want 50", a.fpsValue)
	}
	a.fpsFrames = 0
	a.fpsElapsed = 0
	for i := 0; i < 25; i++ {
		a.observeFrameTime(40 * time.Millisecond)
	}
	if a.fpsValue != 25 {
		t.Fatalf("FPS after 25fps second = %d, want 25", a.fpsValue)
	}
}

func TestWinterSeasonEnvOverride(t *testing.T) {
	t.Setenv("VALLEYHAVEN_SEASON", "6")
	a := newValleyApp(Config{})
	if a.params.Season != mapgen.SeasonDeepWinter {
		t.Fatalf("env season = %d, want deep winter", a.params.Season)
	}
	if seasonName(a.params.Season) != "deep-winter" {
		t.Fatalf("seasonName = %q", seasonName(a.params.Season))
	}
	t.Setenv("VALLEYHAVEN_SEASON", "5")
	a = newValleyApp(Config{})
	if a.params.Season != mapgen.SeasonEarlyWinter || seasonName(a.params.Season) != "early-winter" {
		t.Fatalf("env season = %d (%q), want early winter", a.params.Season, seasonName(a.params.Season))
	}
}

func TestSeasonSwitchCrossfades(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))
	app.Press("id:choose-season")
	app.Advance(16 * time.Millisecond)
	app.Press("id:season-spring")
	app.Advance(16 * time.Millisecond)
	if a.params.Season != mapgen.SeasonSpring {
		t.Fatalf("season = %d, want spring", a.params.Season)
	}
	if !a.transitioning {
		t.Fatal("season switch did not start a transition")
	}
	if fade := a.seasonFade(); fade <= 0 || fade >= 1 {
		t.Fatalf("mid-transition fade = %v, want between 0 and 1", fade)
	}
	app.Advance(seasonTransitionTime + 50*time.Millisecond)
	if a.transitioning {
		t.Fatal("transition did not finish after seasonTransitionTime")
	}
	if fade := a.seasonFade(); fade != 1 {
		t.Fatalf("finished fade = %v, want 1", fade)
	}
}

func TestSeedFieldTypesAndApplies(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))
	app.Press("id:edit-terrain")
	app.Advance(16 * time.Millisecond)
	app.PressAt("id:seed-field", core.Point{X: 20, Y: 12})
	app.Advance(16 * time.Millisecond)
	for _, d := range []string{"4", "2", "7"} {
		keyStep(app, d)
	}
	keyStep(app, "enter")
	if a.params.Seed != 427 {
		t.Fatalf("seed = %d, want 427", a.params.Seed)
	}
	if got := app.Find("id:seed-text"); got == nil {
		t.Fatal("seed text missing after apply")
	}
}

func TestSliderDragUpdatesParamAndRegenerates(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(900, 700))
	app.Press("id:edit-terrain")
	app.Advance(16 * time.Millisecond)
	before := a.params.MountainHeight
	rev := a.mapRev
	app.DragAt("id:slider-track-mountain-height", core.Point{X: 30, Y: 12}, core.Point{X: 180, Y: 0})
	app.Advance(64 * time.Millisecond)
	if a.params.MountainHeight <= before {
		t.Fatalf("mountain height did not increase by dragging: %v -> %v", before, a.params.MountainHeight)
	}
	waitForMapRev(t, app, a, rev)
	if a.mapData.AlbedoResolution() != mapgen.AlbedoSize {
		t.Fatalf("released slider left a %dpx preview texture instead of full quality", a.mapData.AlbedoResolution())
	}
}

// findValidSites scans the current map for a flat dry cottage footprint and a
// separate fenced-farm rectangle that pass the placement validation.
func absF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func min32F(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// irregularBuildingCells is the L-shaped demonstration footprint (4x3 bbox,
// missing two cells) used by tests and screenshots.
func irregularBuildingCells() []mapgen.GridCell {
	return []mapgen.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 0, Z: 2},
	}
}

func siteBounds(site mapgen.BuildingSite) (minX, minZ, maxX, maxZ float32) {
	first := site.Cells[0]
	minX, minZ = float32(first.X)*mapgen.BuildingModule, float32(first.Z)*mapgen.BuildingModule
	maxX, maxZ = minX+mapgen.BuildingModule, minZ+mapgen.BuildingModule
	for _, c := range site.Cells[1:] {
		x0, z0 := float32(c.X)*mapgen.BuildingModule, float32(c.Z)*mapgen.BuildingModule
		if x0 < minX {
			minX = x0
		}
		if z0 < minZ {
			minZ = z0
		}
		if x0+mapgen.BuildingModule > maxX {
			maxX = x0 + mapgen.BuildingModule
		}
		if z0+mapgen.BuildingModule > maxZ {
			maxZ = z0 + mapgen.BuildingModule
		}
	}
	return
}

// paintWalk returns a 4-connected walk that visits every cell of the site,
// stepping only between adjacent cells (returning through visited cells when
// backtracking), so a single held-button drag paints exactly this footprint.
func paintWalk(site mapgen.BuildingSite) []mapgen.GridCell {
	set := make(map[mapgen.GridCell]struct{}, len(site.Cells))
	for _, c := range site.Cells {
		set[c] = struct{}{}
	}
	visited := make(map[mapgen.GridCell]struct{}, len(site.Cells))
	var walk []mapgen.GridCell
	var dfs func(c mapgen.GridCell)
	dfs = func(c mapgen.GridCell) {
		visited[c] = struct{}{}
		walk = append(walk, c)
		for _, d := range [...]mapgen.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			n := mapgen.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if _, ok := set[n]; !ok {
				continue
			}
			if _, done := visited[n]; done {
				continue
			}
			dfs(n)
			walk = append(walk, c)
		}
	}
	dfs(site.Cells[0])
	return walk
}

// findValidSites scans the current map for a dry, in-bounds irregular L-shaped
// cottage footprint and a separate dry fenced-farm rectangle.
func findValidSites(a *valleyApp) (mapgen.BuildingSite, mapgen.FarmSite, bool) {
	cellDry := func(c mapgen.GridCell) bool {
		x0, z0 := float32(c.X)*mapgen.BuildingModule, float32(c.Z)*mapgen.BuildingModule
		for _, off := range [][2]float32{{0.1, 0.1}, {mapgen.BuildingModule - 0.1, 0.1}, {mapgen.BuildingModule - 0.1, mapgen.BuildingModule - 0.1}, {0.1, mapgen.BuildingModule - 0.1}, {mapgen.BuildingModule * 0.5, mapgen.BuildingModule * 0.5}} {
			x, z := x0+off[0], z0+off[1]
			if a.mapData.HeightAt(x, z) < a.mapData.WaterAt(x, z)+0.06 {
				return false
			}
		}
		return true
	}
	rel := irregularBuildingCells()
	for r := float32(0); r < 65; r += 3 {
		for ang := 0.0; ang < 2*math.Pi; ang += math.Pi / 10 {
			cx := r * float32(math.Cos(ang))
			cz := r * float32(math.Sin(ang))
			anchor := mapgen.BuildingCellAt(cx, cz)
			cells := make([]mapgen.GridCell, len(rel))
			for i, rc := range rel {
				cells[i] = mapgen.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			bs, ok := mapgen.NewBuildingSite(cells)
			if !ok || !a.mapData.CanPlaceBuilding(bs) {
				continue
			}
			dry := true
			for _, c := range bs.Cells {
				if !cellDry(c) {
					dry = false
					break
				}
			}
			if !dry {
				continue
			}
			bx0, bz0, bx1, bz1 := siteBounds(bs)
			bcx, bcz := (bx0+bx1)*0.5, (bz0+bz1)*0.5
			for fr := float32(14); fr < 70; fr += 6 {
				for fa := 0.0; fa < 2*math.Pi; fa += math.Pi / 8 {
					fx := bcx + fr*float32(math.Cos(fa))
					fz := bcz + fr*float32(math.Sin(fa))
					fs, ok := mapgen.MakeFarmSite(fx-4.0, fz-3.0, fx+4.0, fz+3.0)
					if !ok || !a.mapData.CanPlaceFarm(fs) {
						continue
					}
					if math.Abs(float64(fs.X-bcx)) < float64((bx1-bx0)*0.5+fs.HalfW+0.5) &&
						math.Abs(float64(fs.Z-bcz)) < float64((bz1-bz0)*0.5+fs.HalfH+0.5) {
						continue
					}
					return bs, fs, true
				}
			}
		}
	}
	return mapgen.BuildingSite{}, mapgen.FarmSite{}, false
}

func screenWorld(a *valleyApp, x, z float32) (core.Point, bool) {
	cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
	y := a.mapData.HeightAt(x, z)
	if w := a.mapData.WaterAt(x, z); w > y {
		y = w
	}
	p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.viewW, a.viewH)
	if !vis {
		return core.Point{}, false
	}
	return core.Point{X: core.Points(p.X), Y: core.Points(p.Y)}, true
}

func cellScreenPoint(a *valleyApp, c mapgen.GridCell) (core.Point, bool) {
	x, z := mapgen.BuildingCellCenter(c)
	return screenWorld(a, x, z)
}

// paintSiteWithInput drives the real toolbar building tool with mouse input:
// press tool, hold left button at the first cell and drag through the paint
// walk, then release to build. Runs input on the app goroutine (required by
// -target macos) instead of mutating reactive state directly.
func paintSiteWithInput(t *testing.T, app *nsgotest.App, a *valleyApp, site mapgen.BuildingSite) bool {
	t.Helper()
	bx0, bz0, bx1, bz1 := siteBounds(site)
	a.cam.TargetX, a.cam.TargetZ = (bx0+bx1)*0.5, (bz0+bz1)*0.5
	a.cam.Dist = 24
	a.cam.Pitch = 0.74
	a.cam.Clamp()
	app.Advance(32 * time.Millisecond)
	app.Press("id:place-building")
	app.Advance(16 * time.Millisecond)
	if a.placeTool != placeBuilding {
		return false
	}
	walk := paintWalk(site)
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			return false
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	return len(a.mapData.Buildings) == 1 && a.params.Sites != nil && len(a.params.Sites.Buildings) == 1
}

// placeDemoHover frames a dry spot, activates the building tool and drags an
// irregular paint selection (without releasing yet) for overlay screenshots.
func placeDemoHover(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	bs, _, ok := findValidSites(a)
	if !ok {
		t.Fatal("could not find hover demo site")
	}
	bx0, bz0, bx1, bz1 := siteBounds(bs)
	a.cam.TargetX, a.cam.TargetZ = (bx0+bx1)*0.5, (bz0+bz1)*0.5
	a.cam.Dist = 25
	a.cam.Pitch = 0.74
	a.cam.Clamp()
	app.Advance(32 * time.Millisecond)
	app.Press("id:place-building")
	app.Advance(16 * time.Millisecond)
	walk := paintWalk(bs)
	// Paint a partial L so the tile blocks and red/empty gaps are visible while
	// the mouse is still held (no release, so no building is placed yet).
	// Walk the first row and the first column of the L; the DFS walk visits the
	// top row first and then returns to the corner before descending.
	pts := make([]core.Point, 0, len(walk))
	for _, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			t.Fatal("hover demo cell not visible")
		}
		pts = append(pts, p)
	}
	// Pick a subset ending after the last cell of the L (full footprint).
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.Advance(32 * time.Millisecond)
	if !a.paintActive || len(a.paintCells) != len(bs.Cells) {
		t.Fatalf("hover demo painted %d/%d cells (active=%v)", len(a.paintCells), len(bs.Cells), a.paintActive)
	}
}

// placeDemoSites injects one fenced wheat farm through normal generation and
// then paints an irregular cottage footprint incrementally with real input
// events, matching in-game placement. It frames the camera for screenshots.
func placeDemoSites(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	bs, fs, ok := findValidSites(a)
	if !ok {
		t.Fatal("could not find demo sites")
	}
	a.params.Sites = (&mapgen.Sites{}).WithFarm(fs)
	rev := a.mapRev
	a.commitSliderGeneration()
	waitForMapRev(t, app, a, rev)
	if !paintSiteWithInput(t, app, a, bs) {
		t.Fatalf("incremental demo building rejected at cells=%d", len(bs.Cells))
	}
	if len(a.mapData.Buildings) == 0 {
		t.Fatal("demo building was not added to map")
	}
	if os.Getenv("VALLEYHAVEN_DEMO_CAM") == "building" {
		bx0, bz0, bx1, bz1 := siteBounds(mapgen.BuildingSite{Cells: a.mapData.Buildings[0].Cells})
		a.cam.TargetX, a.cam.TargetZ = (bx0+bx1)*0.5, (bz0+bz1)*0.5
		a.cam.Dist = 22
		a.cam.Pitch = 0.72
	} else if os.Getenv("VALLEYHAVEN_DEMO_CAM") == "farm" {
		a.cam.TargetX, a.cam.TargetZ = fs.X, fs.Z
		a.cam.Dist = 24
		a.cam.Pitch = 0.76
	} else {
		bx0, bz0, bx1, bz1 := siteBounds(mapgen.BuildingSite{Cells: a.mapData.Buildings[0].Cells})
		bcx, bcz := (bx0+bx1)*0.5, (bz0+bz1)*0.5
		a.cam.TargetX = (bcx + fs.X) * 0.5
		a.cam.TargetZ = (bcz + fs.Z) * 0.5
		sep := float32(math.Hypot(float64(bcx-fs.X), float64(bcz-fs.Z)))
		a.cam.Dist = min32F(76, 32+sep*0.85)
	}
	a.cam.Clamp()
	app.Advance(80 * time.Millisecond)
}

func TestPlaceBuildingAndFarm(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(1000, 760))

	bSite, fSite, found := findValidSites(a)
	if !found {
		t.Fatal("could not find buildable sites on the default valley")
	}
	screenOf := func(x, z float32) core.Point {
		p, ok := screenWorld(a, x, z)
		if !ok {
			t.Fatalf("world point (%v,%v) not visible", x, z)
		}
		return p
	}
	dragFarm := func(x0, z0, x1, z1 float32) {
		t.Helper()
		p0, p1 := screenOf(x0, z0), screenOf(x1, z1)
		app.HoverAt("id:valley-root", p0)
		app.MouseDownAt("id:valley-root", p0, core.MouseButtonLeft)
		app.Advance(32 * time.Millisecond)
		if !a.selectionActive {
			t.Fatalf("pointer down at (%v,%v) did not start a farm selection", p0.X, p0.Y)
		}
		app.Find("id:place-overlay")
		app.HoverAt("id:valley-root", p1)
		app.Advance(16 * time.Millisecond)
		app.MouseUpAt("id:valley-root", p1, core.MouseButtonLeft)
		app.Advance(16 * time.Millisecond)
	}

	app.Find("id:place-building")
	app.Find("id:place-farm")

	// Paint an irregular L-shaped (6-cell, 4x3 bbox) cottage footprint.
	rev := a.mapRev
	mapBefore := a.mapData
	treesBefore := mapBefore.Stats.Trees
	fieldsBefore := mapBefore.Stats.Fields
	seqBefore := a.genSeq.Load()
	app.Press("id:place-building")
	app.Advance(16 * time.Millisecond)
	if a.placeTool != placeBuilding {
		t.Fatalf("building tool = %v, want active", a.placeTool)
	}
	app.Find("id:place-hint")
	walk := paintWalk(bSite)
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			t.Fatalf("cell %+v not visible", c)
		}
		pts[i] = p
	}
	// Hovering before drag shows the single tile cursor.
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	if !a.hoverCellActive || a.hoverCellBlocked || a.hoverCell != walk[0] {
		t.Fatalf("hover cursor = active:%v blocked:%v cell:%+v, want %+v", a.hoverCellActive, a.hoverCellBlocked, a.hoverCell, walk[0])
	}
	app.Find("id:place-overlay")

	// Hold left button and drag through the connected cells: selection grows
	// gradually and stays irregular (6 cells, not a full 4x3 rectangle).
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if !a.paintActive || len(a.paintCells) != 1 {
		t.Fatalf("paint start = active:%v cells:%d", a.paintActive, len(a.paintCells))
	}
	seenMax := 1
	for i, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
		if len(a.paintCells) > seenMax {
			seenMax = len(a.paintCells)
		}
		if i == 0 && len(a.paintCells) < 2 {
			t.Fatalf("dragging did not grow selection: %d cell(s)", len(a.paintCells))
		}
	}
	if seenMax != len(bSite.Cells) || len(a.paintCells) != len(bSite.Cells) {
		t.Fatalf("painted %d cells (max %d), want %d irregular cells", len(a.paintCells), seenMax, len(bSite.Cells))
	}
	app.Find("id:place-overlay")
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)

	if a.params.Sites == nil || len(a.params.Sites.Buildings) != 1 {
		t.Fatalf("sites buildings = %+v, want one", a.params.Sites)
	}
	site := a.params.Sites.Buildings[0]
	if len(site.Cells) != len(bSite.Cells) || len(site.Cells) == 12 {
		t.Fatalf("building cells = %d, want irregular %d cells", len(site.Cells), len(bSite.Cells))
	}
	if len(a.params.Sites.Buildings[0].Cells) != 6 {
		t.Fatalf("L footprint cells = %d, want 6", len(a.params.Sites.Buildings[0].Cells))
	}
	if a.mapData != mapBefore {
		t.Fatal("building placement replaced the generated map")
	}
	if a.mapRev != rev+1 {
		t.Fatalf("mapRev = %d, want one render-only bump after %d", a.mapRev, rev)
	}
	if a.genSeq.Load() != seqBefore {
		t.Fatal("building placement queued a background map regeneration")
	}
	if len(a.mapData.Buildings) != 1 || a.mapData.Stats.Buildings != 1 {
		t.Fatalf("map buildings = %d stats=%d", len(a.mapData.Buildings), a.mapData.Stats.Buildings)
	}
	b := a.mapData.Buildings[0]
	if len(b.Cells) != 6 || b.Width != 6 || b.Depth != 4.5 {
		t.Fatalf("resolved building = cells:%d bbox:%vx%v", len(b.Cells), b.Width, b.Depth)
	}
	if a.mapData.Stats.Trees != treesBefore || a.mapData.Stats.Fields != fieldsBefore {
		t.Fatalf("building placement refreshed map contents: trees %d->%d fields %d->%d",
			treesBefore, a.mapData.Stats.Trees, fieldsBefore, a.mapData.Stats.Fields)
	}
	app.Advance(120 * time.Millisecond)
	if a.mapData != mapBefore || a.mapRev != rev+1 || a.genSeq.Load() != seqBefore || a.mapData.Stats.Trees != treesBefore {
		t.Fatal("building placement caused a later map refresh")
	}
	if a.placeTool != placeBuilding {
		t.Fatalf("building tool exited after placement: %v", a.placeTool)
	}

	// A second drag overlapping the placed cells is rejected; a single tile
	// reports the minimum footprint message.
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	app.MouseUpAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if len(a.mapData.Buildings) != 1 || a.placeError == "" {
		t.Fatalf("single-tile footprint not rejected cleanly: buildings=%d err=%q", len(a.mapData.Buildings), a.placeError)
	}
	// Two adjacent tiles inside the existing building trigger overlap error.
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(8 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(8 * time.Millisecond)
	app.HoverAt("id:valley-root", pts[1])
	app.Advance(8 * time.Millisecond)
	app.MouseUpAt("id:valley-root", pts[1], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if len(a.mapData.Buildings) != 1 || a.placeError == "" {
		t.Fatalf("overlapping footprint not rejected cleanly: buildings=%d err=%q", len(a.mapData.Buildings), a.placeError)
	}

	// Switch to the farm brush and draw an irregular field.
	fieldsBefore = a.mapData.Stats.Fields
	rev = a.mapRev
	app.Press("id:place-farm")
	app.Advance(16 * time.Millisecond)
	if a.placeTool != placeFarm {
		t.Fatalf("farm tool = %v, want active", a.placeTool)
	}
	dragFarm(fSite.X-fSite.HalfW, fSite.Z-fSite.HalfH, fSite.X+fSite.HalfW, fSite.Z+fSite.HalfH)
	waitForMapRev(t, app, a, rev)
	if a.params.Sites == nil || len(a.params.Sites.Farms) != 1 {
		t.Fatalf("sites farms = %+v, want one", a.params.Sites)
	}
	if a.mapData.Stats.Fields != fieldsBefore+1 {
		t.Fatalf("fields = %d, want %d", a.mapData.Stats.Fields, fieldsBefore+1)
	}
	last := a.mapData.Fields[len(a.mapData.Fields)-1]
	if len(last.Poly) < 8 || last.Kind != 0 {
		t.Fatalf("farm field missing irregular wheat polygon: %+v", last)
	}
	if len(a.mapData.Buildings) != 1 {
		t.Fatalf("farm placement dropped the building: %d", len(a.mapData.Buildings))
	}

	// Escape exits the placement tool and closes the hint/overlay.
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	if a.placeTool != placeNone {
		t.Fatalf("escape did not exit placement tool: %v", a.placeTool)
	}
	if app.Query("id:place-hint") != nil {
		t.Fatal("placement hint remained after leaving the tool")
	}
	if app.Query("id:place-overlay") != nil {
		t.Fatal("placement overlay remained after leaving the tool")
	}

	// A terrain-defining slider change clears hand-placed sites so structures
	// never float over reshaped ground.
	rev = a.mapRev
	a.setParam(func(p *mapgen.Params) { p.MountainHeight = 31 })
	if a.params.Sites != nil {
		t.Fatalf("sites not cleared by terrain change: %+v", a.params.Sites)
	}
	a.commitSliderGeneration()
	waitForMapRev(t, app, a, rev)
	if len(a.mapData.Buildings) != 0 || a.mapData.Stats.Buildings != 0 {
		t.Fatalf("map still has buildings after terrain change: %d", len(a.mapData.Buildings))
	}
}

// waitForMapRev pumps the app loop until a background generated map arrives.
func waitForMapRev(t *testing.T, app *nsgotest.App, a *valleyApp, after uint64) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for a.mapRev <= after && time.Now().Before(deadline) {
		app.Advance(32 * time.Millisecond)
		time.Sleep(4 * time.Millisecond)
	}
	if a.mapRev <= after {
		t.Fatalf("background map generation did not finish (rev still %d)", a.mapRev)
	}
}

func TestSliderPreviewUpgradesToFullQuality(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(900, 700))
	rev0 := a.mapRev
	a.setParam(func(p *mapgen.Params) { p.MountainHeight = 32 })
	a.schedulePreview()
	// Advance past the preview debounce so pumpGeneration enqueues preview.
	app.Advance(120 * time.Millisecond)
	waitForMapRev(t, app, a, rev0)
	if a.mapData.AlbedoResolution() != mapgen.PreviewAlbedoSize {
		t.Fatalf("preview map texture = %dpx, want %dpx", a.mapData.AlbedoResolution(), mapgen.PreviewAlbedoSize)
	}
	previewRev := a.mapRev
	a.commitSliderGeneration()
	waitForMapRev(t, app, a, previewRev)
	if a.mapData.AlbedoResolution() != mapgen.AlbedoSize {
		t.Fatalf("full map texture = %dpx, want %dpx", a.mapData.AlbedoResolution(), mapgen.AlbedoSize)
	}
	if a.params.MountainHeight != 32 {
		t.Fatalf("mountain height changed after upgrade: %v", a.params.MountainHeight)
	}
}

func TestHudToggleAndSettings(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, _ := startValley(t, nsgotest.Size(640, 480))
	keyStep(app, "h")
	if app.Query("id:hud-overlay") != nil {
		t.Fatal("H did not hide the HUD")
	}
	keyStep(app, "h")
	app.Find("id:hud-overlay")
	app.Press("id:open-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	card := app.Find("id:settings-card")
	if b := card.Bounds(); b.Size.Width >= 640 || b.Size.Height >= 480 {
		t.Fatalf("settings card is not a centered modal: %+v", b)
	}
	app.Find("id:close-settings")
	app.Press("id:close-settings")
	app.Advance(16 * time.Millisecond)
	if app.Query("id:settings-menu") != nil {
		t.Fatal("close button did not dismiss the settings modal")
	}
}

func TestRootTitlesTheWindow(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	want := "Valleyhaven Test Window"
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return root(cx, Config{Title: want}, nil) })
	if app.Title != want {
		t.Fatalf("window title = %q, want %q", app.Title, want)
	}
}

func TestWheelAndPinchZoom(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))

	base := a.cam.Dist
	app.Wheel("id:valley-root", core.Point{Y: 40}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist <= base {
		t.Fatalf("wheel down did not zoom out: %v -> %v", base, a.cam.Dist)
	}
	if a.cam.Dist > base*1.2 {
		t.Fatalf("wheel zoom too sensitive: %v -> %v", base, a.cam.Dist)
	}

	beforePinch := a.cam.Dist
	app.Pinch("id:valley-root", 1, 1.5)
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist >= beforePinch {
		t.Fatalf("pinch out did not zoom in: %v -> %v", beforePinch, a.cam.Dist)
	}
}

func TestWheelZoomIgnoresReleaseBounce(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))

	app.Wheel("id:valley-root", core.Point{Y: 40}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	afterForward := a.cam.Dist
	if afterForward <= 96 {
		t.Fatalf("wheel down did not zoom out: %v", afterForward)
	}

	// A small opposite turn right after release is the wheel settling back.
	app.Wheel("id:valley-root", core.Point{Y: -8}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist != afterForward {
		t.Fatalf("release bounce changed zoom: %v -> %v", afterForward, a.cam.Dist)
	}

	// A full opposite notch is intentional and still reverses direction.
	app.Wheel("id:valley-root", core.Point{Y: -40}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist >= afterForward {
		t.Fatalf("deliberate reverse scroll was blocked: %v -> %v", afterForward, a.cam.Dist)
	}

	// After a pause even a small reverse scroll counts.
	app.Advance(400 * time.Millisecond)
	before := a.cam.Dist
	app.Wheel("id:valley-root", core.Point{Y: 8}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist == before {
		t.Fatalf("small reverse scroll after pause was blocked: %v", before)
	}
}
