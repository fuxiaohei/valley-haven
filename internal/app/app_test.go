package app

import (
	"image/png"
	"os"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo" // register the NSGo test host for -target runs
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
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
	app.Press("id:season-late")
	app.Advance(32 * time.Millisecond)
	if a.params.Season != mapgen.SeasonLate {
		t.Fatalf("season = %d, want late autumn", a.params.Season)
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
	if a.mapRev <= rev {
		t.Fatal("dragging a slider release did not regenerate the map")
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
