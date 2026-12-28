package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func testWindowedHUD(t *testing.T) {
	disableRender(t)
	env := core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "en", TitleBar: core.Edges{Top: TitleBarHeight, Left: 92}}
	app, _ := startValley(t, nsgotest.Size(1440, 900), nsgotest.Environment(env))
	if app.Exists("id:tool-panel") {
		t.Fatal("terrain panel should start closed")
	}
	bar, actions := app.Find("id:title-bar"), app.Find("id:title-actions")
	if bar.Props.WindowDrag != core.WindowDragOn || actions.Props.WindowDrag != core.WindowDragOff {
		t.Fatal("title bar should drag the window except over controls")
	}
	if b := bar.Bounds(); b.Origin.Y != 0 || b.Size.Height < env.TitleBar.Top {
		t.Fatalf("native controls not backed by the bar: %+v", b)
	}
	app.Find("id:fps-stat")
	app.Find("id:fps-value")
	if fps, season := app.Find("id:fps-stat").Bounds(), app.Find("id:choose-season").Bounds(); fps.Origin.X+fps.Size.Width > season.Origin.X {
		t.Fatalf("fps readout is not before the season selector: fps=%+v season=%+v", fps, season)
	}
	for _, w := range []core.Points{1440, 1142, 1057, 920, 767, 640, 480, 320} {
		app.Resize(w, 480)
		app.Advance(32 * time.Millisecond)
		brand := app.Find("id:brand").Bounds()
		right := app.Find("id:title-actions").Bounds()
		if (nsgotest.Target() == "" && brand.Origin.X < env.TitleBar.Left) || right.Origin.X+right.Size.Width > w {
			t.Errorf("width %.0f: controls outside title bar safe area: %+v %+v", w, brand, right)
		}
		if app.Exists("id:stats") {
			b := app.Find("id:stats").Bounds()
			if b.Origin.X < brand.Origin.X+brand.Size.Width || b.Origin.X+b.Size.Width > right.Origin.X {
				t.Errorf("width %.0f: statistics overlap the title or controls", w)
			}
		}
		dock := app.Find("id:dock").Bounds()
		if dock.Origin.X < 0 || dock.Origin.X+dock.Size.Width > w {
			t.Errorf("width %.0f: dock clipped: %+v", w, dock)
		}
	}
	app.Press("id:toggle-hud")
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:dock") {
		t.Fatal("dock still visible")
	}
	// Target hosts keep the real OS window state; only the headless host
	// accepts synthetic TitleBar and FullScreen values via SetEnvironment.
	if nsgotest.Target() != "" {
		if app.Exists("id:title-bar") {
			app.Press("id:restore-hud")
		} else {
			keyStep(app, "h")
		}
		app.Advance(32 * time.Millisecond)
		app.Find("id:dock")
		return
	}
	app.Find("id:title-bar")
	app.Find("id:restore-hud")
	env.FullScreen = true
	env.TitleBar = core.Edges{}
	app.SetEnvironment(env)
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:title-bar") {
		t.Fatal("hidden HUD should leave no strip in full screen")
	}
	keyStep(app, "h")
	if app.Find("id:brand").Bounds().Origin.X >= 92 {
		t.Fatal("traffic-light gap persisted in full screen")
	}
}

func testSandboxTools(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(900, 600))
	press := func(id string) { app.Press("id:" + id); app.Advance(32 * time.Millisecond) }
	press("edit-terrain")
	app.Find("id:seed-field")
	press("help")
	if app.Exists("id:seed-field") {
		t.Fatal("multiple panels open")
	}
	press("close-panel")
	press("edit-terrain")
	app.PressAt("id:seed-field", core.Point{X: 20, Y: 12})
	keyStep(app, "1")
	keyStep(app, "escape")
	app.Find("id:seed-field")
	keyStep(app, "escape")
	if app.Exists("id:tool-panel") || a.mapRev != 1 {
		t.Fatal("Esc should dismiss without regenerating")
	}
}

func TestHudShellFlows(t *testing.T) {
	t.Run("WindowedHUD", testWindowedHUD)
	t.Run("SandboxTools", testSandboxTools)
}
