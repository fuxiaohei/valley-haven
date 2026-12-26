package app

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo" // register the NSGo test host for -target runs
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
)

var testIconPNG []byte

func readTestAsset(rel string) []byte {
	_, file, _, ok := runtime.Caller(0)
	if ok {
		if data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../..", rel)); err == nil {
			return data
		}
	}
	data, _ := os.ReadFile(rel)
	return data
}

func TestMain(m *testing.M) {
	registerTestFonts()
	testIconPNG = readTestAsset("assets/Icon.png")
	nsgotest.Main(m)
}

// registerTestFonts registers the bundled interface fonts with the target's
// native text engine for rasterized test frames. Production registers them
// through nsgo.Fonts in main.go; headless hosts have no text engine and
// validate nothing here.
func registerTestFonts() {
	for _, name := range []string{"MiSans-Regular.woff2", "MiSans-Semibold.woff2", "MiSans-Bold.woff2"} {
		if data := readTestAsset("resources/fonts/" + name); len(data) > 0 {
			_ = nsgotest.RegisterFont(data)
		}
	}
}

func startValley(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	var a *valleyApp
	cfg := Config{Args: []string{"--sandbox"}, IconPNG: testIconPNG}
	if os.Getenv("VALLEYHAVEN_TITLE") != "" {
		cfg.Args = nil
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return root(cx, cfg, func(v *valleyApp) { a = v })
	}, opts...)
	if a == nil {
		t.Fatal("the app did not start")
	}
	applyShadowLayersForTest(t, a)
	applySdanTuningForTest(t, a)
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

// applyShadowLayersForTest applies the art-review ablation layer selection
// from VALLEYHAVEN_SHADOW_LAYERS inside test fixtures only. Production code
// never reads this env var and defaults to all layers on (r01 R3 / L0).
func applyShadowLayersForTest(t *testing.T, a *valleyApp) {
	t.Helper()
	layers, err := render.ParseShadowLayers(os.Getenv("VALLEYHAVEN_SHADOW_LAYERS"))
	if err != nil {
		t.Fatalf("VALLEYHAVEN_SHADOW_LAYERS: %v", err)
	}
	a.render.SetShadowLayers(layers)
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
	if len(a.cfg.IconPNG) == 0 {
		t.Fatal("test application icon did not load")
	}
	app.Find("id:valley-gpu")
	if os.Getenv("VALLEYHAVEN_TITLE") != "" {
		app.Find("id:title-screen")
		if os.Getenv("VALLEYHAVEN_PREVIEW") != "" {
			app.Press("id:title-preview")
			app.Advance(160 * time.Millisecond)
			app.Find("id:preview-screen")
			if cat := os.Getenv("VALLEYHAVEN_PREVIEW_CAT"); cat != "" {
				app.Press("id:preview-cat-" + cat)
				app.Advance(180 * time.Millisecond)
				app.Find("id:preview-screen")
			}
		}
		if os.Getenv("VALLEYHAVEN_NEW_GAME") != "" {
			app.Press("id:title-new-game")
			app.Advance(120 * time.Millisecond)
			app.Find("id:new-game-card")
			if os.Getenv("VALLEYHAVEN_LOADING") != "" {
				app.Press("id:new-game-start")
				app.Advance(32 * time.Millisecond)
				app.Find("id:loading-screen")
			}
		}
		app.Advance(120 * time.Millisecond)
	} else {
		app.Find("id:hud-overlay")
		if os.Getenv("VALLEYHAVEN_SETTINGS") != "" {
			app.Press("id:open-settings")
			app.Advance(32 * time.Millisecond)
			app.Find("id:settings-menu")
			if n, _ := strconv.Atoi(os.Getenv("VALLEYHAVEN_SETTINGS_TAB")); n > 0 && n < settingsTabCount {
				app.Press("id:settings-tab-" + strconv.Itoa(n))
				app.Advance(32 * time.Millisecond)
			}
		}
		if os.Getenv("VALLEYHAVEN_PANEL") == "terrain" {
			app.Press("id:edit-terrain")
			app.Advance(120 * time.Millisecond)
		}
		if os.Getenv("VALLEYHAVEN_BUILD_MENU") != "" {
			if tool := os.Getenv("VALLEYHAVEN_BUILD_TOOL"); tool != "" {
				app.Press("id:open-build-menu")
				app.Advance(16 * time.Millisecond)
				app.Press("id:place-" + tool)
				app.Advance(16 * time.Millisecond)
			}
			app.Press("id:open-build-menu")
			app.Advance(32 * time.Millisecond)
			app.Find("id:build-menu")
		}
		if os.Getenv("VALLEYHAVEN_DEMO_SITES") != "" {
			placeDemoSites(t, app, a)
		}
		if os.Getenv("VALLEYHAVEN_DEMO_ROAD") != "" {
			placeDemoRoad(t, app, a)
		}
		if os.Getenv("VALLEYHAVEN_DEMO_HOVER") != "" {
			placeDemoHover(t, app, a)
		}
		// Optional reproducible camera framing for documentation screenshots:
		// VALLEYHAVEN_CAM="targetX,targetZ,dist,yaw,pitch".
		if v := os.Getenv("VALLEYHAVEN_CAM"); v != "" {
			parts := strings.Split(v, ",")
			if len(parts) != 5 {
				t.Fatalf("VALLEYHAVEN_CAM needs 5 comma-separated values, got %q", v)
			}
			var vals [5]float32
			for i, part := range parts {
				f, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
				if err != nil {
					t.Fatalf("VALLEYHAVEN_CAM[%d]: %v", i, err)
				}
				vals[i] = float32(f)
			}
			a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch = vals[0], vals[1], vals[2], vals[3], vals[4]
			a.cam.Clamp()
			app.Advance(120 * time.Millisecond)
		}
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
	if os.Getenv("VALLEYHAVEN_TITLE") == "" {
		coverage, worldDistinct := valleyWorldCoverage(*img)
		if coverage < 0.35 || worldDistinct < 24 {
			t.Fatalf("pure world area looks blank: coverage=%.2f distinct=%d (HUD-only capture?)", coverage, worldDistinct)
		}
	}
}

// valleyWorldCoverage samples the pure world area between the top bar and the
// bottom dock and reports how much of it differs from the dominant background
// colour plus the number of distinct colours. A HUD-only blank frame has very
// low coverage even though the full image contains many HUD colours.
func valleyWorldCoverage(img image.RGBA) (coverage float64, distinct int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	x0, x1 := b.Min.X+w*5/100, b.Min.X+w*95/100
	y0, y1 := b.Min.Y+h*13/100, b.Min.Y+h*82/100
	if x1 <= x0 || y1 <= y0 {
		return 0, 0
	}
	// Dominant background is the most frequent coarse colour bucket.
	counts := map[[3]byte]int{}
	type sample struct{ r, g, bl byte }
	var samples []sample
	stepX := maxIntArt((x1-x0)/120, 1)
	stepY := maxIntArt((y1-y0)/90, 1)
	for y := y0; y < y1; y += stepY {
		for x := x0; x < x1; x += stepX {
			r, g, bl, _ := img.At(x, y).RGBA()
			s := sample{byte(r >> 8), byte(g >> 8), byte(bl >> 8)}
			samples = append(samples, s)
			counts[[3]byte{s.r, s.g, s.bl}]++
		}
	}
	if len(samples) == 0 {
		return 0, 0
	}
	var bg [3]byte
	best := 0
	for k, n := range counts {
		if n > best {
			best, bg = n, k
		}
	}
	far := 0
	coarse := map[[3]byte]struct{}{}
	for _, s := range samples {
		dr := int(s.r) - int(bg[0])
		dg := int(s.g) - int(bg[1])
		db := int(s.bl) - int(bg[2])
		if dr < 0 {
			dr = -dr
		}
		if dg < 0 {
			dg = -dg
		}
		if db < 0 {
			db = -db
		}
		if dr+dg+db > 24 {
			far++
		}
		coarse[[3]byte{s.r >> 4, s.g >> 4, s.bl >> 4}] = struct{}{}
	}
	return float64(far) / float64(len(samples)), len(coarse)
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
	want := t0 + float32(1.2/environment.DayLengthSeconds)
	if math.Abs(float64(t1-want)) > 0.002 {
		t.Fatalf("time after 1.2s = %v, want ~%v", t1, want)
	}
	// The clock updates every game minute (~83 ms), but the toggle button
	// itself must stay mounted so a press spanning a clock tick still fires.
	id, clock := app.Find("id:toggle-time-play").ID, app.Find("id:time-clock").Text
	app.Advance(200 * time.Millisecond)
	if got := app.Find("id:toggle-time-play").ID; got != id {
		t.Fatalf("time toggle remounted on clock tick: node %d -> %d", id, got)
	}
	if got := app.Find("id:time-clock").Text; got == clock {
		t.Fatalf("clock text did not update after clock tick: %q", got)
	}

	// Pressing any part of the clock pill (sun, clock digits, padding or the
	// play/pause glyph) toggles time, not just the small state icon.
	bb := app.Find("id:toggle-time-play").Bounds()
	for _, frac := range []float32{0.06, 0.42, 0.68, 0.94} {
		before := a.isTimePlaying()
		at := core.Point{X: bb.Size.Width * core.Points(frac), Y: bb.Size.Height * 0.5}
		app.PressAt("id:toggle-time-play", at)
		app.Advance(16 * time.Millisecond)
		if a.isTimePlaying() == before {
			t.Fatalf("pressing clock pill at %.0f%% did not toggle time", frac*100)
		}
	}
	if !a.isTimePlaying() {
		t.Fatal("even pill toggles should restore playing state")
	}
	app.PressAt("id:time-clock", core.Point{X: 8, Y: 8})
	app.Advance(32 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("pressing the clock digits did not pause time")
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
	if a.timeOfDay != environment.DefaultTimeOfDay {
		t.Fatalf("default time = %v, want %v", a.timeOfDay, environment.DefaultTimeOfDay)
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
		t.Fatal("season switch did not enter the pending transition state")
	}
	// Generation runs on the background worker; wait for the new-season map
	// to arrive before sampling the crossfade itself.
	deadline := time.Now().Add(5 * time.Second)
	for a.mapData.Params.Season != mapgen.SeasonSpring && time.Now().Before(deadline) {
		app.Advance(16 * time.Millisecond)
	}
	if a.mapData == nil || a.mapData.Params.Season != mapgen.SeasonSpring {
		t.Fatalf("background season map did not arrive: map season=%v", a.mapData != nil)
	}
	app.Advance(seasonTransitionTime / 2)
	if fade := a.seasonFade(); fade <= 0 || fade >= 1 {
		t.Fatalf("mid-transition fade = %v, want between 0 and 1", fade)
	}
	app.Advance(seasonTransitionTime/2 + 50*time.Millisecond)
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

func TestValleyReliefSliderUpdatesParamAndClearsSites(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(900, 700))
	app.Press("id:edit-terrain")
	app.Advance(16 * time.Millisecond)
	before := a.params.ValleyRelief
	a.params.Sites = &build.Sites{}
	rev := a.mapRev
	app.DragAt("id:slider-track-valley-relief", core.Point{X: 30, Y: 12}, core.Point{X: 140, Y: 0})
	app.Advance(64 * time.Millisecond)
	if a.params.ValleyRelief <= before {
		t.Fatalf("valley relief did not increase by dragging: %v -> %v", before, a.params.ValleyRelief)
	}
	if a.params.Sites != nil {
		t.Fatal("valley relief change did not clear hand-placed sites")
	}
	waitForMapRev(t, app, a, rev)
	if a.mapData.AlbedoResolution() != a.params.Layout().AlbedoSize {
		t.Fatalf("released relief slider left a %dpx preview texture instead of full quality", a.mapData.AlbedoResolution())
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
	if a.mapData.AlbedoResolution() != a.params.Layout().AlbedoSize {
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

// Demo shapes specify brush anchors, not individual modules.
func irregularBuildingCells() []build.GridCell {
	return []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 0, Z: 2},
	}
}

// Farm brush path with a notched bottom-right corner.
func irregularFarmCells() []build.GridCell {
	return []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 1, Z: 1}, {X: 2, Z: 1}, {X: 3, Z: 1},
		{X: 0, Z: 2}, {X: 1, Z: 2}, {X: 2, Z: 2},
	}
}

func cellsBounds(cells []build.GridCell) (minX, minZ, maxX, maxZ float32) {
	first := cells[0]
	minX, minZ = float32(first.X)*build.BuildingModule, float32(first.Z)*build.BuildingModule
	maxX, maxZ = minX+build.BuildingModule, minZ+build.BuildingModule
	for _, c := range cells[1:] {
		x0, z0 := float32(c.X)*build.BuildingModule, float32(c.Z)*build.BuildingModule
		if x0 < minX {
			minX = x0
		}
		if z0 < minZ {
			minZ = z0
		}
		if x0+build.BuildingModule > maxX {
			maxX = x0 + build.BuildingModule
		}
		if z0+build.BuildingModule > maxZ {
			maxZ = z0 + build.BuildingModule
		}
	}
	return
}

// Walk the brush anchors whose entire stamp fits the requested footprint.
func paintWalk(cells []build.GridCell) []build.GridCell {
	full := make(map[build.GridCell]bool)
	for _, c := range cells {
		full[c] = true
	}
	set := make(map[build.GridCell]struct{}, len(cells))
	for _, c := range cells {
		v := build.BrushCells(c)
		if full[v[1]] && full[v[2]] && full[v[3]] {
			set[c] = struct{}{}
		}
	}
	visited := make(map[build.GridCell]struct{}, len(cells))
	var walk []build.GridCell
	var dfs func(c build.GridCell)
	dfs = func(c build.GridCell) {
		visited[c] = struct{}{}
		walk = append(walk, c)
		for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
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
	dfs(cells[0])
	// Exercise interpolated strokes in the screenshot driver.
	if len(cells) < 20 {
		return walk
	}
	var turns []build.GridCell
	for i, c := range walk {
		if i > 0 && i+1 < len(walk) && walk[i-1].X+walk[i+1].X == 2*c.X && walk[i-1].Z+walk[i+1].Z == 2*c.Z {
			continue
		}
		turns = append(turns, c)
	}
	return turns
}

func structuresOf(m *mapgen.Map, kind build.StructureKind) []*build.Structure {
	var out []*build.Structure
	for i := range m.Structures {
		if m.Structures[i].Kind == kind {
			out = append(out, &m.Structures[i])
		}
	}
	return out
}

func siteStructures(s *build.Sites, kind build.StructureKind) []build.StructureSite {
	if s == nil {
		return nil
	}
	var out []build.StructureSite
	for _, st := range s.Structures {
		if st.Kind == kind {
			out = append(out, st)
		}
	}
	return out
}

func stampedCells(anchors []build.GridCell) []build.GridCell {
	var cells []build.GridCell
	for _, c := range anchors {
		v := build.BrushCells(c)
		cells = append(cells, v[:]...)
	}
	return cells
}

// Scan for a dry irregular L footprint and a separate clear farm.
func findValidSites(a *valleyApp, demo bool) (build.StructureSite, build.StructureSite, bool) {
	bRel := stampedCells(irregularBuildingCells())
	fRel := stampedCells(irregularFarmCells())
	if demo {
		// A larger yard with two wings, a broad shared court and a notch.
		var anchors []build.GridCell
		for z := 0; z < 4; z++ {
			for x := 0; x < 7; x++ {
				if z < 2 || x < 3 || x > 4 {
					anchors = append(anchors, build.GridCell{X: x, Z: z})
				}
			}
		}
		bRel = stampedCells(anchors)
	}
	var bSite build.StructureSite
	foundB := false
	for r := float32(0); r < 75 && !foundB; r += 3 {
		for ang := 0.0; ang < 2*math.Pi; ang += math.Pi / 10 {
			cx := r * float32(math.Cos(ang))
			cz := r * float32(math.Sin(ang))
			anchor := build.BuildingCellAt(cx, cz)
			if demo && a.params.Seed == 427 && r == 0 {
				anchor = build.GridCell{X: -10, Z: 10} // showcase clearing
			}
			cells := make([]build.GridCell, len(bRel))
			for i, rc := range bRel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			bs, ok := build.NewStructureSite(build.StructureCottage, cells)
			if !ok || !a.mapData.CanPlaceStructure(bs) {
				continue
			}
			allOK := true
			for _, c := range bs.Cells {
				if !a.mapData.CellPlaceable(c, build.StructureCottage) {
					allOK = false
					break
				}
			}
			if allOK {
				bSite, foundB = bs, true
				break
			}
		}
	}
	if !foundB {
		return build.StructureSite{}, build.StructureSite{}, false
	}
	bx0, bz0, bx1, bz1 := cellsBounds(bSite.Cells)
	bcx, bcz := (bx0+bx1)*0.5, (bz0+bz1)*0.5
	for fr := float32(10); fr < 70; fr += 4 {
		for fa := 0.0; fa < 2*math.Pi; fa += math.Pi / 10 {
			anchor := build.BuildingCellAt(bcx+fr*float32(math.Cos(fa)), bcz+fr*float32(math.Sin(fa)))
			if demo && a.params.Seed == 427 && fr == 10 && fa == 0 {
				anchor = build.GridCell{X: 0, Z: 10}
			}
			cells := make([]build.GridCell, len(fRel))
			for i, rc := range fRel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			fs, ok := build.NewStructureSite(build.StructureFarm, cells)
			if !ok || !a.mapData.CanPlaceStructure(fs) {
				continue
			}
			fx0, fz0, fx1, fz1 := cellsBounds(fs.Cells)
			// Keep the farm clear of the building footprint with a little gap.
			if fx0 < bx1+1.5 && fx1 > bx0-1.5 && fz0 < bz1+1.5 && fz1 > bz0-1.5 {
				continue
			}
			allOK := true
			for _, c := range fs.Cells {
				if !a.mapData.CellPlaceable(c, build.StructureFarm) {
					allOK = false
					break
				}
			}
			if allOK {
				return bSite, fs, true
			}
		}
	}
	return build.StructureSite{}, build.StructureSite{}, false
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

func cellScreenPoint(a *valleyApp, c build.GridCell) (core.Point, bool) {
	return screenWorld(a, float32(c.X+1)*build.BuildingModule, float32(c.Z+1)*build.BuildingModule)
}

func albedoPixel(m *mapgen.Map, x, z float32) [3]byte {
	size := m.AlbedoResolution()
	l := m.Params.Layout()
	px := int((x + l.Half) / l.Span() * float32(size))
	pz := int((z + l.Half) / l.Span() * float32(size))
	if px < 0 {
		px = 0
	}
	if pz < 0 {
		pz = 0
	}
	if px >= size {
		px = size - 1
	}
	if pz >= size {
		pz = size - 1
	}
	i := (pz*size + px) * 4
	return [3]byte{m.Albedo[i], m.Albedo[i+1], m.Albedo[i+2]}
}

// pressBuildTool opens the toolbar build picker when needed and clicks the
// requested tool card (place-building, place-farm or place-road).
func pressBuildTool(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	if !app.Exists("id:" + id) {
		app.Press("id:open-build-menu")
		app.Advance(16 * time.Millisecond)
		app.Find("id:build-menu")
	}
	app.Press("id:" + id)
	app.Advance(16 * time.Millisecond)
}

// paintCellsWithInput drives the real toolbar tool with mouse input on the app
// goroutine: press the tool button, hold left at the first cell, drag through
// the connected paint walk, then release to build/plant.
func paintCellsWithInput(t *testing.T, app *nsgotest.App, a *valleyApp, buttonID string, cells []build.GridCell) bool {
	t.Helper()
	minX, minZ, maxX, maxZ := cellsBounds(cells)
	a.cam.TargetX, a.cam.TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.cam.Dist = 25
	a.cam.Pitch = 0.74
	a.cam.Clamp()
	app.Advance(32 * time.Millisecond)
	pressBuildTool(t, app, buttonID)
	wantKind := build.StructureCottage
	if buttonID == "place-farm" {
		wantKind = build.StructureFarm
	}
	if !a.placeActive || a.placeKind != wantKind {
		return false
	}
	walk := paintWalk(cells)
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
	return true
}

// placeDemoHover frames a dry spot, activates the building or farm tool and
// drags an irregular paint selection (without releasing yet) for overlay
// screenshots. Set VALLEYHAVEN_DEMO_HOVER=farm to preview the farm overlay.
func placeDemoHover(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	bs, fs, ok := findValidSites(a, true)
	if !ok {
		t.Fatal("could not find hover demo site")
	}
	button := "place-building"
	cells := bs.Cells
	if os.Getenv("VALLEYHAVEN_DEMO_HOVER") == "farm" {
		button = "place-farm"
		cells = fs.Cells
	}
	minX, minZ, maxX, maxZ := cellsBounds(cells)
	a.cam.TargetX, a.cam.TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.cam.Dist = 25
	a.cam.Pitch = 0.74
	a.cam.Clamp()
	app.Advance(32 * time.Millisecond)
	pressBuildTool(t, app, button)
	walk := paintWalk(cells)
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			t.Fatal("hover demo cell not visible")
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
	app.Advance(32 * time.Millisecond)
	if !a.paintActive || len(a.paintCells) != len(cells) {
		t.Fatalf("hover demo painted %d/%d cells (active=%v)", len(a.paintCells), len(cells), a.paintActive)
	}
}

// placeDemoSites paints an irregular farm and a notched yard
// incrementally with real input events, matching in-game placement, then
// frames the camera for screenshot verification.
func placeDemoSites(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	bs, fs, ok := findValidSites(a, true)
	if !ok {
		t.Fatal("could not find demo sites")
	}
	farmsBefore := len(structuresOf(a.mapData, build.StructureFarm))
	if !paintCellsWithInput(t, app, a, "place-farm", fs.Cells) {
		t.Fatalf("demo farm paint rejected at cells=%d", len(fs.Cells))
	}
	if len(structuresOf(a.mapData, build.StructureFarm)) != farmsBefore+1 {
		t.Fatalf("demo farm was not added incrementally: farms=%d", len(structuresOf(a.mapData, build.StructureFarm)))
	}
	if !paintCellsWithInput(t, app, a, "place-building", bs.Cells) {
		t.Fatalf("demo building paint rejected at cells=%d", len(bs.Cells))
	}
	cottages := structuresOf(a.mapData, build.StructureCottage)
	if len(cottages) == 0 {
		t.Fatal("demo building was not added to map")
	}
	bx0, bz0, bx1, bz1 := cellsBounds(cottages[0].Cells)
	bcx, bcz := (bx0+bx1)*0.5, (bz0+bz1)*0.5
	farms := structuresOf(a.mapData, build.StructureFarm)
	farm := farms[len(farms)-1]
	fx0, fz0, fx1, fz1 := cellsBounds(farm.Cells)
	fcx, fcz := (fx0+fx1)*0.5, (fz0+fz1)*0.5
	a.cam.Yaw = -0.62
	if os.Getenv("VALLEYHAVEN_DEMO_CAM") == "building" {
		a.cam.TargetX, a.cam.TargetZ = bcx, bcz
		a.cam.Dist = 22
		a.cam.Pitch = 0.72
	} else if os.Getenv("VALLEYHAVEN_DEMO_CAM") == "farm" {
		a.cam.TargetX, a.cam.TargetZ = fcx, fcz
		a.cam.Dist = 24
		a.cam.Pitch = 0.76
	} else {
		a.cam.TargetX, a.cam.TargetZ = (bcx+fcx)*0.5, (bcz+fcz)*0.5
		sep := float32(math.Hypot(float64(bcx-fcx), float64(bcz-fcz)))
		a.cam.Dist = min32F(76, 32+sep*0.85)
		a.cam.Pitch = 0.78
	}
	a.cam.Clamp()
	app.Advance(80 * time.Millisecond)
}

// placeDemoRoad paints a real dirt road from the demo cottage yard to the
// demo farm through the road tool and real mouse drag input, then frames all
// three structures for the "road" regression screenshot.
func placeDemoRoad(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	cottages := structuresOf(a.mapData, build.StructureCottage)
	farms := structuresOf(a.mapData, build.StructureFarm)
	if len(cottages) == 0 || len(farms) == 0 {
		t.Fatal("road demo needs a placed cottage and farm")
	}
	cottage, farm := cottages[0], farms[len(farms)-1]
	// Start the demo road in the open meadow south-west of the yard so the
	// trail crosses visible ground before reaching the farm instead of hiding
	// in the narrow gap between the two fenced plots.
	ccx0, ccz0 := cottage.Cells[0].X, cottage.Cells[0].Z
	for _, c := range cottage.Cells {
		if c.X < ccx0 {
			ccx0 = c.X
		}
		if c.Z > ccz0 {
			ccz0 = c.Z
		}
	}
	path := demoRoadPath(t, a, build.GridCell{X: ccx0 - 4, Z: ccz0 + 8}, cottage.Cells, farm.Cells)
	if len(path) < 8 {
		t.Fatalf("demo road path too short: %d cells", len(path))
	}
	all := append([]build.GridCell{}, cottage.Cells...)
	all = append(all, farm.Cells...)
	all = append(all, path...)
	minX, minZ, maxX, maxZ := cellsBounds(all)
	a.cam.TargetX, a.cam.TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	span := max32F(maxX-minX, maxZ-minZ)
	a.cam.Dist = min32F(74, 28+span*0.78)
	a.cam.Pitch = 0.78
	a.cam.Clamp()
	app.Advance(32 * time.Millisecond)

	pressBuildTool(t, app, "place-road")
	if !a.placeActive || a.placeKind != build.StructureRoad {
		t.Fatal("road tool did not activate")
	}
	pts := make([]core.Point, len(path))
	for i, c := range path {
		p, ok := cellCenterScreenPoint(a, c)
		if !ok {
			t.Fatalf("road demo cell %+v not visible", c)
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
	if len(structuresOf(a.mapData, build.StructureRoad)) != 1 {
		t.Fatalf("demo road was not placed: roads=%d", len(structuresOf(a.mapData, build.StructureRoad)))
	}
	a.cam.TargetX, a.cam.TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.cam.Dist = min32F(74, 28+span*0.78)
	a.cam.Yaw = -0.62
	a.cam.Pitch = 0.78
	a.cam.Clamp()
	app.Advance(80 * time.Millisecond)
}

func cellCenterScreenPoint(a *valleyApp, c build.GridCell) (core.Point, bool) {
	return screenWorld(a, (float32(c.X)+0.5)*build.BuildingModule, (float32(c.Z)+0.5)*build.BuildingModule)
}

func max32F(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// demoRoadPath runs a small BFS from the roadable cell nearest desired to a
// roadable cell adjacent to the farm, winding around water and existing plots.
func demoRoadPath(t *testing.T, a *valleyApp, desired build.GridCell, cottage, farm []build.GridCell) []build.GridCell {
	t.Helper()
	blocked := map[build.GridCell]bool{}
	for _, c := range cottage {
		blocked[c] = true
	}
	for _, c := range farm {
		blocked[c] = true
	}
	adjacent := func(cells []build.GridCell) []build.GridCell {
		seen := map[build.GridCell]bool{}
		var out []build.GridCell
		for _, c := range cells {
			for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
				n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
				if blocked[n] || seen[n] || !a.mapData.CellRoadable(n) {
					continue
				}
				seen[n] = true
				out = append(out, n)
			}
		}
		return out
	}
	target := map[build.GridCell]bool{}
	for _, c := range adjacent(farm) {
		target[c] = true
	}
	if len(target) == 0 {
		return nil
	}
	// Find the dry start cell closest to the desired meadow point.
	var start build.GridCell
	bestDist := int(1e9)
	foundStart := false
	for r := 0; r <= 10 && !foundStart; r++ {
		for dz := -r; dz <= r; dz++ {
			for dx := -r; dx <= r; dx++ {
				if absInt(dx) != r && absInt(dz) != r {
					continue
				}
				c := build.GridCell{X: desired.X + dx, Z: desired.Z + dz}
				if blocked[c] || !a.mapData.CellRoadable(c) {
					continue
				}
				d := absInt(dx) + absInt(dz)
				if d < bestDist {
					bestDist, start, foundStart = d, c, true
				}
			}
		}
	}
	if !foundStart {
		return nil
	}
	loX, loZ, hiX, hiZ := start.X, start.Z, start.X, start.Z
	for src := range target {
		if src.X < loX {
			loX = src.X
		}
		if src.X > hiX {
			hiX = src.X
		}
		if src.Z < loZ {
			loZ = src.Z
		}
		if src.Z > hiZ {
			hiZ = src.Z
		}
	}
	loX -= 8
	loZ -= 8
	hiX += 8
	hiZ += 8
	parent := map[build.GridCell]build.GridCell{}
	seen := map[build.GridCell]bool{start: true}
	queue := []build.GridCell{start}
	var end build.GridCell
	found := false
	for len(queue) > 0 && !found {
		c := queue[0]
		queue = queue[1:]
		if target[c] {
			end, found = c, true
			break
		}
		for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if n.X < loX || n.X > hiX || n.Z < loZ || n.Z > hiZ || seen[n] || blocked[n] || !a.mapData.CellRoadable(n) {
				continue
			}
			seen[n] = true
			parent[n] = c
			queue = append(queue, n)
		}
	}
	if !found {
		return nil
	}
	var rev []build.GridCell
	for c := end; ; {
		rev = append(rev, c)
		prev, ok := parent[c]
		if !ok {
			break
		}
		c = prev
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// pointInPolyForTest mirrors mapgen's point-in-polygon rule for asserting that
// a placed yard contains no surviving natural props.
func pointInPolyForTest(x, z float32, poly []geom.Vec2) bool {
	inside := false
	j := len(poly) - 1
	for i := range poly {
		a, b := poly[i], poly[j]
		if (a.Z > z) != (b.Z > z) && x < (b.X-a.X)*(z-a.Z)/(b.Z-a.Z)+a.X {
			inside = !inside
		}
		j = i
	}
	return inside
}

func yardPropCounts(m *mapgen.Map, poly []geom.Vec2) (trees, bushes, rocks, flowers, weeds int) {
	for _, p := range m.Trees {
		if pointInPolyForTest(p.Pos.X, p.Pos.Z, poly) {
			trees++
		}
	}
	for _, p := range m.Bushes {
		if pointInPolyForTest(p.Pos.X, p.Pos.Z, poly) {
			bushes++
		}
	}
	for _, p := range m.Rocks {
		if pointInPolyForTest(p.Pos.X, p.Pos.Z, poly) {
			rocks++
		}
	}
	for _, p := range m.Tufts {
		if pointInPolyForTest(p.Pos.X, p.Pos.Z, poly) {
			if p.Kind == 1 {
				flowers++
			} else {
				weeds++
			}
		}
	}
	return
}

func TestPlaceBuildingAndFarm(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(1000, 760))

	bSite, fSite, found := findValidSites(a, false)
	if !found {
		t.Fatal("could not find buildable sites on the default valley")
	}
	app.Press("id:open-build-menu")
	app.Advance(16 * time.Millisecond)
	app.Find("id:build-menu")
	app.Find("id:place-building")
	app.Find("id:place-farm")
	app.Find("id:place-road")
	app.Press("id:build-menu-close")
	app.Advance(16 * time.Millisecond)

	// ---- Paint an irregular L-shaped (14-cell, 5x4 bbox) cottage footprint.
	rev := a.mapRev
	mapBefore := a.mapData
	treesBefore := mapBefore.Stats.Trees
	bushesBeforeBuild := mapBefore.Stats.Bushes
	rocksBeforeBuild := mapBefore.Stats.Rocks
	tuftsBeforeBuild := mapBefore.Stats.Tufts
	fieldsBefore := mapBefore.Stats.Fields
	yardPoly := build.StructurePolygonForCells(bSite.Cells, bSite.Boundary)
	yardTrees, yardBushes, yardRocks, yardFlowers, yardWeeds := yardPropCounts(mapBefore, yardPoly)
	if yardTrees+yardBushes+yardRocks+yardFlowers+yardWeeds == 0 {
		t.Fatal("test yard had no natural props to filter")
	}
	if yardWeeds < 8 {
		t.Fatalf("test yard has too few weeds (%d) to verify half-thinning", yardWeeds)
	}
	seqBefore := a.genSeq.Load()
	pressBuildTool(t, app, "place-building")
	if !a.placeActive || a.placeKind != build.StructureCottage {
		t.Fatalf("building tool = active:%v kind:%v, want cottage active", a.placeActive, a.placeKind)
	}
	app.Find("id:place-hint")
	walk := paintWalk(bSite.Cells)
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			t.Fatalf("cell %+v not visible", c)
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	if !a.hoverCellActive || a.hoverCellBlocked || a.hoverCell != walk[0] {
		t.Fatalf("hover cursor = active:%v blocked:%v cell:%+v, want %+v", a.hoverCellActive, a.hoverCellBlocked, a.hoverCell, walk[0])
	}
	app.Find("id:place-overlay")
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if !a.paintActive || len(a.paintCells) != 4 {
		t.Fatalf("paint start = active:%v cells:%d", a.paintActive, len(a.paintCells))
	}
	seenMax := 4
	for i, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
		if len(a.paintCells) > seenMax {
			seenMax = len(a.paintCells)
		}
		if i == 0 && len(a.paintCells) != 6 {
			t.Fatalf("dragging did not grow selection: %d cell(s)", len(a.paintCells))
		}
	}
	if seenMax != len(bSite.Cells) || len(a.paintCells) != len(bSite.Cells) {
		t.Fatalf("painted %d cells (max %d), want %d irregular cells", len(a.paintCells), seenMax, len(bSite.Cells))
	}
	app.Find("id:place-overlay")
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)

	cottageSites := siteStructures(a.params.Sites, build.StructureCottage)
	if len(cottageSites) != 1 {
		t.Fatalf("sites cottages = %d, want one", len(cottageSites))
	}
	site := cottageSites[0]
	if len(site.Cells) != len(bSite.Cells) || len(site.Cells) == 20 {
		t.Fatalf("building cells = %d, want irregular %d cells", len(site.Cells), len(bSite.Cells))
	}
	if len(site.Cells) != 14 {
		t.Fatalf("L footprint cells = %d, want 14", len(site.Cells))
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
	cottages := structuresOf(a.mapData, build.StructureCottage)
	if len(cottages) != 1 || a.mapData.Stats.Buildings != 1 {
		t.Fatalf("map cottages = %d stats=%d", len(cottages), a.mapData.Stats.Buildings)
	}
	b := cottages[0]
	if len(b.Cells) != 14 || b.Width != 7.5 || b.Depth != 6 {
		t.Fatalf("resolved building = cells:%d bbox:%vx%v", len(b.Cells), b.Width, b.Depth)
	}
	leftTrees, leftBushes, leftRocks, leftFlowers, leftWeeds := yardPropCounts(a.mapData, b.Poly)
	if leftTrees+leftBushes+leftRocks+leftFlowers != 0 {
		t.Fatalf("placed yard still contains cleared classes: trees=%d bushes=%d rocks=%d flowers=%d", leftTrees, leftBushes, leftRocks, leftFlowers)
	}
	if leftWeeds == 0 || leftWeeds*3 < yardWeeds || leftWeeds*3 > 2*yardWeeds {
		t.Fatalf("yard weeds should survive at about half: %d -> %d", yardWeeds, leftWeeds)
	}
	remainingTufts := tuftsBeforeBuild - yardFlowers - (yardWeeds - leftWeeds)
	if a.mapData.Stats.Trees != treesBefore-yardTrees || a.mapData.Stats.Bushes != bushesBeforeBuild-yardBushes ||
		a.mapData.Stats.Rocks != rocksBeforeBuild-yardRocks || a.mapData.Stats.Tufts != remainingTufts {
		t.Fatalf("building yard stats mismatch: trees %d->%d (in %d) bushes %d->%d (in %d) rocks %d->%d (in %d) tufts %d->%d (weeds %d flowers %d kept %d)",
			treesBefore, a.mapData.Stats.Trees, yardTrees, bushesBeforeBuild, a.mapData.Stats.Bushes, yardBushes,
			rocksBeforeBuild, a.mapData.Stats.Rocks, yardRocks, tuftsBeforeBuild, a.mapData.Stats.Tufts, yardWeeds, yardFlowers, leftWeeds)
	}
	if a.mapData.Stats.Fields != fieldsBefore {
		t.Fatalf("building placement changed fields: %d->%d", fieldsBefore, a.mapData.Stats.Fields)
	}
	postBuildingTrees := treesBefore - yardTrees
	app.Advance(120 * time.Millisecond)
	if a.mapData != mapBefore || a.mapRev != rev+1 || a.genSeq.Load() != seqBefore || a.mapData.Stats.Trees != postBuildingTrees {
		t.Fatal("building placement caused a later map refresh")
	}
	if !a.placeActive || a.placeKind != build.StructureCottage {
		t.Fatalf("building tool exited after placement: active=%v kind=%v", a.placeActive, a.placeKind)
	}

	// Both single stamps and longer strokes reject overlaps.
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	app.MouseUpAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if len(structuresOf(a.mapData, build.StructureCottage)) != 1 || a.placeError == "" {
		t.Fatalf("overlapping stamp not rejected cleanly: err=%q", a.placeError)
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(8 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(8 * time.Millisecond)
	app.HoverAt("id:valley-root", pts[1])
	app.Advance(8 * time.Millisecond)
	app.MouseUpAt("id:valley-root", pts[1], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if len(structuresOf(a.mapData, build.StructureCottage)) != 1 || a.placeError == "" {
		t.Fatalf("overlapping footprint not rejected cleanly: err=%q", a.placeError)
	}

	// ---- Paint an irregular farm with the same rounded tile overlay.
	treesBefore = a.mapData.Stats.Trees
	bushesBefore := a.mapData.Stats.Bushes
	rocksBefore := a.mapData.Stats.Rocks
	tuftsBefore := a.mapData.Stats.Tufts
	fieldsBefore = a.mapData.Stats.Fields
	farmPoly := build.StructurePolygonForCells(fSite.Cells, fSite.Boundary)
	farmTrees, farmBushes, farmRocks, farmFlowers, farmWeeds := yardPropCounts(a.mapData, farmPoly)
	if farmTrees+farmBushes+farmRocks+farmFlowers+farmWeeds == 0 {
		t.Fatal("test farm had no natural props to replace")
	}
	fx, fz := mathgenCellCenter(fSite.Cells[0])
	albedoBefore := albedoPixel(a.mapData, fx, fz)
	rev = a.mapRev
	seqBefore = a.genSeq.Load()
	pressBuildTool(t, app, "place-farm")
	if !a.placeActive || a.placeKind != build.StructureFarm {
		t.Fatalf("farm tool = active:%v kind:%v, want farm active", a.placeActive, a.placeKind)
	}
	farmWalk := paintWalk(fSite.Cells)
	farmPts := make([]core.Point, len(farmWalk))
	for i, c := range farmWalk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			t.Fatalf("farm cell %+v not visible", c)
		}
		farmPts[i] = p
	}
	app.HoverAt("id:valley-root", farmPts[0])
	app.Advance(16 * time.Millisecond)
	if !a.hoverCellActive || a.hoverCellBlocked {
		t.Fatalf("farm hover blocked unexpectedly at %+v", farmWalk[0])
	}
	app.Find("id:place-overlay")
	app.MouseDownAt("id:valley-root", farmPts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if !a.paintActive || len(a.paintCells) != 4 {
		t.Fatalf("farm paint start = active:%v cells:%d", a.paintActive, len(a.paintCells))
	}
	for i, p := range farmPts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
		if i == 0 && len(a.paintCells) != 6 {
			t.Fatalf("farm drag did not grow selection: %d", len(a.paintCells))
		}
	}
	if len(a.paintCells) != len(fSite.Cells) {
		t.Fatalf("painted farm cells = %d, want %d", len(a.paintCells), len(fSite.Cells))
	}
	app.Find("id:place-overlay")
	app.MouseUpAt("id:valley-root", farmPts[len(farmPts)-1], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)

	if len(siteStructures(a.params.Sites, build.StructureFarm)) != 1 {
		t.Fatalf("site farms = %d, want one", len(siteStructures(a.params.Sites, build.StructureFarm)))
	}
	if a.mapData != mapBefore {
		t.Fatal("farm placement replaced the generated map")
	}
	if a.mapRev != rev+1 {
		t.Fatalf("farm mapRev = %d, want one render bump after %d", a.mapRev, rev)
	}
	if a.genSeq.Load() != seqBefore {
		t.Fatal("farm placement queued a background map regeneration")
	}
	if a.mapData.Stats.Fields != fieldsBefore+1 {
		t.Fatalf("fields = %d, want %d", a.mapData.Stats.Fields, fieldsBefore+1)
	}
	leftFarmTrees, leftFarmBushes, leftFarmRocks, leftFarmFlowers, leftFarmWeeds := yardPropCounts(a.mapData, farmPoly)
	if leftFarmTrees+leftFarmBushes+leftFarmRocks+leftFarmFlowers+leftFarmWeeds != 0 {
		t.Fatalf("placed farm still contains natural props: trees=%d bushes=%d rocks=%d flowers=%d weeds=%d",
			leftFarmTrees, leftFarmBushes, leftFarmRocks, leftFarmFlowers, leftFarmWeeds)
	}
	remainingFarmTufts := tuftsBefore - farmFlowers - farmWeeds
	if a.mapData.Stats.Trees != treesBefore-farmTrees || a.mapData.Stats.Bushes != bushesBefore-farmBushes ||
		a.mapData.Stats.Rocks != rocksBefore-farmRocks || a.mapData.Stats.Tufts != remainingFarmTufts {
		t.Fatalf("farm yard stats mismatch: trees %d->%d (in %d) bushes %d->%d (in %d) rocks %d->%d (in %d) tufts %d->%d (in %d)",
			treesBefore, a.mapData.Stats.Trees, farmTrees, bushesBefore, a.mapData.Stats.Bushes, farmBushes,
			rocksBefore, a.mapData.Stats.Rocks, farmRocks, tuftsBefore, a.mapData.Stats.Tufts, farmFlowers+farmWeeds)
	}
	postFarmTrees := treesBefore - farmTrees
	if len(structuresOf(a.mapData, build.StructureCottage)) != 1 {
		t.Fatalf("farm placement dropped the cottage: %d", len(structuresOf(a.mapData, build.StructureCottage)))
	}
	farms := structuresOf(a.mapData, build.StructureFarm)
	if len(farms) != 1 {
		t.Fatalf("farm structures = %d, want one", len(farms))
	}
	last := farms[0]
	if last.Kind != build.StructureFarm || len(last.Cells) != len(fSite.Cells) || len(last.Poly) < 4 {
		t.Fatalf("farm structure missing irregular cell/polygon data: %+v", last)
	}
	if albedoPixel(a.mapData, fx, fz) == albedoBefore {
		t.Fatal("farm placement did not paint wheat albedo")
	}
	// Hovering the placed farm now reports blocked (existing field).
	app.HoverAt("id:valley-root", farmPts[0])
	app.Advance(16 * time.Millisecond)
	if !a.hoverCellBlocked {
		t.Fatal("placed farm cell should be blocked for another farm")
	}
	app.Advance(120 * time.Millisecond)
	if a.mapData != mapBefore || a.mapRev != rev+1 || a.genSeq.Load() != seqBefore || a.mapData.Stats.Trees != postFarmTrees {
		t.Fatal("farm placement caused a later map refresh")
	}

	// Escape exits the placement tool and closes the hint/overlay.
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	if a.placeActive {
		t.Fatalf("escape did not exit placement tool: kind=%v", a.placeKind)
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
	if len(structuresOf(a.mapData, build.StructureCottage)) != 0 || a.mapData.Stats.Buildings != 0 {
		t.Fatalf("map still has cottages after terrain change: %d", len(structuresOf(a.mapData, build.StructureCottage)))
	}
	if len(structuresOf(a.mapData, build.StructureFarm)) != 0 {
		t.Fatal("map still has a farm after terrain change")
	}
}

func mathgenCellCenter(c build.GridCell) (float32, float32) {
	return build.BuildingCellCenter(c)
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
	if a.mapData.AlbedoResolution() != a.params.Layout().PreviewAlbedoSize {
		t.Fatalf("preview map texture = %dpx, want %dpx", a.mapData.AlbedoResolution(), a.params.Layout().PreviewAlbedoSize)
	}
	previewRev := a.mapRev
	a.commitSliderGeneration()
	waitForMapRev(t, app, a, previewRev)
	if a.mapData.AlbedoResolution() != a.params.Layout().AlbedoSize {
		t.Fatalf("full map texture = %dpx, want %dpx", a.mapData.AlbedoResolution(), a.params.Layout().AlbedoSize)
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
	baseDist := a.cam.Dist

	app.Wheel("id:valley-root", core.Point{Y: 40}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	afterForward := a.cam.Dist
	if afterForward <= baseDist {
		t.Fatalf("wheel down did not zoom out: %v -> %v", baseDist, afterForward)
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

// TestSeasonSwitchAsyncCancel checks the background season request can be
// switched back to the still-live map season without regenerating or leaving a
// pending transition behind.
func TestSeasonSwitchAsyncCancel(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))
	origSeason := a.params.Season
	origMap := a.mapData
	other := mapgen.SeasonSummer
	if other == origSeason {
		other = mapgen.SeasonSpring
	}
	app.Post(func() {
		a.switchSeason(other)
		a.switchSeason(origSeason)
	})
	app.Advance(16 * time.Millisecond)
	if a.params.Season != origSeason {
		t.Fatalf("season after cancel = %d, want %d", a.params.Season, origSeason)
	}
	if a.mapData != origMap {
		t.Fatal("cancel back to the live season replaced the map")
	}
	if a.transitioning || a.seasonPending {
		t.Fatalf("cancel back left transition state: transitioning=%v pending=%v", a.transitioning, a.seasonPending)
	}
	app.Advance(120 * time.Millisecond)
	if a.mapData != origMap || a.transitioning || a.seasonPending {
		t.Fatal("canceled background season job applied later")
	}
}

// TestSeasonSwitchPlacementDuringPending guards the P0 review finding: a
// placement made while the new-season map is still generating must keep the
// pending transition, resubmit the target season with the updated Sites
// snapshot, and end with params/map season and structures in sync.
func TestSeasonSwitchPlacementDuringPending(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(640, 480))
	origSeason := a.params.Season
	other := mapgen.SeasonSummer
	if other == origSeason {
		other = mapgen.SeasonSpring
	}
	site, _, ok := findValidSites(a, false)
	if !ok {
		t.Fatal("fixture could not find a valid cottage site")
	}
	origMap := a.mapData
	placed := false
	app.Post(func() {
		a.switchSeason(other)
		if !a.seasonPending {
			return
		}
		placed = a.placeStructureSite(site)
	})
	app.Advance(16 * time.Millisecond)
	if !placed {
		t.Fatal("placement during pending season switch was rejected")
	}
	if !a.seasonPending || a.params.Season != other {
		t.Fatalf("pending state lost after placement: pending=%v paramsSeason=%d want=%d", a.seasonPending, a.params.Season, other)
	}
	if a.mapData != origMap || a.mapData.Params.Season != origSeason || len(structuresOf(a.mapData, build.StructureCottage)) != 1 {
		t.Fatalf("live map did not keep the pending placement: sameMap=%v season=%d cottages=%d",
			a.mapData == origMap, a.mapData.Params.Season, len(structuresOf(a.mapData, build.StructureCottage)))
	}
	deadline := time.Now().Add(8 * time.Second)
	for (a.seasonPending || a.transitioning || a.mapData.Params.Season != other) && time.Now().Before(deadline) {
		app.Advance(32 * time.Millisecond)
	}
	if a.seasonPending || a.transitioning {
		t.Fatalf("season transition did not finish: pending=%v transitioning=%v", a.seasonPending, a.transitioning)
	}
	if a.mapData == origMap || a.mapData.Params.Season != other || a.params.Season != other {
		t.Fatalf("target season map not installed: newMap=%v mapSeason=%d paramsSeason=%d",
			a.mapData != origMap, a.mapData.Params.Season, a.params.Season)
	}
	if len(structuresOf(a.mapData, build.StructureCottage)) != 1 {
		t.Fatalf("target season map lost placement: cottages=%d", len(structuresOf(a.mapData, build.StructureCottage)))
	}
	if len(siteStructures(a.params.Sites, build.StructureCottage)) != 1 || len(siteStructures(a.mapData.Params.Sites, build.StructureCottage)) != 1 {
		t.Fatal("placement Sites snapshot not carried into the target season map")
	}
}
