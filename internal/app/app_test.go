package app

import (
	"image/png"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo" // register the NSGo test host for -target runs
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
	app.Advance(16 * time.Millisecond)
	app.KeyUp(key)
	app.Advance(16 * time.Millisecond)
}

func TestValleyRenders(t *testing.T) {
	app, _ := startValley(t, testSize(t))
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
