package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func timeBarCameraState(a *valleyApp) [5]float32 {
	return [5]float32{a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch}
}

func testTimeBarRealEventsSandboxScrubAndSave(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "1")
	app, a := startValleyWithArgs(t, []string{"--sandbox=427", "--save=timebar-slot"}, nsgotest.Size(1000, 700))
	if !a.isTimePlaying() {
		t.Fatal("sandbox should start playing")
	}
	bar := app.Find("id:time-bar")
	bb := bar.Bounds()
	if bb.Size.Width <= 0 || bb.Size.Height <= 0 {
		t.Fatalf("time bar has empty bounds: %+v", bb)
	}
	app.Find("id:time-clock")
	app.Find("id:toggle-time-play")
	camBefore := timeBarCameraState(a)

	// Press at 25% immediately jumps to 06:00 without toggling pause or
	// leaking the press to the camera/dock.
	app.MouseDownAt("id:time-bar", core.Point{X: bb.Size.Width * 0.25, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 6*60 {
		t.Fatalf("bar press minute = %d, want 360", got)
	}
	if !a.timeScrubbing {
		t.Fatal("bar press did not begin scrub state")
	}
	if !a.isTimePlaying() {
		t.Fatal("bar press toggled pause")
	}
	if got := app.Find("id:time-clock").Text; got != "06:00" {
		t.Fatalf("clock after bar press = %q, want 06:00", got)
	}
	if got := timeBarCameraState(a); got != camBefore {
		t.Fatalf("bar press moved camera: %v -> %v", camBefore, got)
	}
	toggleID := app.Find("id:toggle-time-play").ID

	// Long-press across several normal game minutes keeps natural time frozen.
	animBefore := a.animationTime
	app.Advance(800 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 6*60 {
		t.Fatalf("long press natural time advanced: minute %d", got)
	}
	if a.animationTime <= animBefore {
		t.Fatal("animation time stopped during scrub")
	}
	if !a.isTimePlaying() {
		t.Fatal("long press changed playback state")
	}
	if app.Find("id:toggle-time-play").ID != toggleID {
		t.Fatal("time toggle remounted during scrub")
	}

	// Drag while held updates the minute and still does not pan the camera.
	app.HoverAt("id:time-bar", core.Point{X: bb.Size.Width * 0.75, Y: bb.Size.Height * 0.5})
	app.Advance(16 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 18*60 {
		t.Fatalf("bar drag minute = %d, want 1080", got)
	}
	if got := timeBarCameraState(a); got != camBefore {
		t.Fatalf("bar drag moved camera: %v -> %v", camBefore, got)
	}
	if a.saveDirty {
		t.Fatal("drag marked save dirty before release")
	}

	// Release far outside the right edge clamps to 23:59, ends capture and
	// marks the debounced save exactly once.
	app.MouseUpAt("id:time-bar", core.Point{X: bb.Size.Width * 1.6, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 23*60+59 {
		t.Fatalf("release outside minute = %d, want 1439", got)
	}
	if a.timeScrubbing {
		t.Fatal("release did not clear time scrub state")
	}
	if !a.isTimePlaying() {
		t.Fatal("release changed playback state")
	}
	if !a.saveDirty {
		t.Fatal("release did not mark save dirty")
	}
	if got := timeBarCameraState(a); got != camBefore {
		t.Fatalf("bar release moved camera: %v -> %v", camBefore, got)
	}

	// Resume natural playback after release.
	releasedUS := a.clock.Microseconds()
	if a.clock.DayIndex() != 0 {
		t.Fatalf("release changed day to %d", a.clock.DayIndex())
	}
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() <= releasedUS {
		t.Fatalf("clock did not resume after release: %d <= %d", a.clock.Microseconds(), releasedUS)
	}

	// Drag while paused must keep the game paused.
	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("pause toggle failed")
	}
	pausedUS := a.clock.Microseconds()
	app.MouseDownAt("id:time-bar", core.Point{X: bb.Size.Width * 0.5, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 12*60 {
		t.Fatalf("paused drag press minute = %d, want 720", got)
	}
	app.Advance(500 * time.Millisecond)
	app.MouseUpAt("id:time-bar", core.Point{X: bb.Size.Width * 0.5, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("paused drag resumed playback")
	}
	if a.timeScrubbing {
		t.Fatal("paused release did not clear time scrub state")
	}
	if a.clock.MinuteOfDay() != 12*60 {
		t.Fatalf("paused drag minute = %d, want 720", a.clock.MinuteOfDay())
	}
	if a.clock.Microseconds() == pausedUS {
		// The drag intentionally jumped to 12:00; ensure it then stays frozen.
		t.Fatal("paused drag did not jump time")
	}
	frozenUS := a.clock.Microseconds()
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() != frozenUS {
		t.Fatalf("paused drag resumed natural time: %d -> %d", frozenUS, a.clock.Microseconds())
	}
}

func testTimeBarFormalGameReadOnlyAndNarrowHUD(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(1000, 700))
	if a.mode != modeGame || !a.isTimePlaying() {
		t.Fatalf("formal game start = mode:%v playing:%v", a.mode, a.isTimePlaying())
	}
	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("formal game pause toggle failed")
	}
	bar := app.Find("id:time-bar")
	bb := bar.Bounds()
	app.MouseDownAt("id:time-bar", core.Point{X: bb.Size.Width * 0.25, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.HoverAt("id:time-bar", core.Point{X: bb.Size.Width * 0.75, Y: bb.Size.Height * 0.5})
	app.MouseUpAt("id:time-bar", core.Point{X: bb.Size.Width * 0.75, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 10*60+5 {
		t.Fatalf("formal game time bar changed minute to %d", got)
	}
	if a.isTimePlaying() || a.timeScrubbing {
		t.Fatalf("formal game time bar interactive: playing=%v scrubbing=%v",
			a.isTimePlaying(), a.timeScrubbing)
	}
	// Direct callbacks also reject formal games.
	a.beginTimeScrub()
	a.setTimeMinute(720)
	a.endTimeScrub()
	if a.clock.MinuteOfDay() != 10*60+5 || a.timeScrubbing {
		t.Fatalf("formal game callback changed time: minute=%d scrubbing=%v", a.clock.MinuteOfDay(), a.timeScrubbing)
	}

	// Narrow windows drop the bar first but keep the clock digits and pause
	// button visible.
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	app.Resize(480, 480)
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:time-bar") {
		t.Fatal("narrow window kept the time bar instead of prioritizing clock/pause")
	}
	app.Find("id:time-clock")
	app.Find("id:toggle-time-play")
}

func testTimeBarFocusLossCancelsScrubInApp(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "1")
	app, a := startValleyWithArgs(t, []string{"--sandbox=427"}, nsgotest.Size(1000, 700))
	bar := app.Find("id:time-bar")
	bb := bar.Bounds()
	app.MouseDownAt("id:time-bar", core.Point{X: bb.Size.Width * 0.25, Y: bb.Size.Height * 0.5}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if got := a.clock.MinuteOfDay(); got != 6*60 || !a.timeScrubbing {
		t.Fatalf("press state = minute:%d scrubbing:%v", got, a.timeScrubbing)
	}
	app.BlurWindow()
	app.Advance(16 * time.Millisecond)
	if a.timeScrubbing {
		t.Fatal("window focus loss did not clear time scrub capture")
	}
	if got := a.clock.MinuteOfDay(); got != 6*60 {
		t.Fatalf("focus-loss cancel moved minute to %d, want 360", got)
	}
	if !a.isTimePlaying() {
		t.Fatal("focus-loss cancel changed playback state")
	}
	before := a.clock.Microseconds()
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() <= before {
		t.Fatal("clock did not resume after focus-loss cancel")
	}
}

func TestTimeBarFlows(t *testing.T) {
	t.Run("TimeBarRealEventsSandboxScrubAndSave", testTimeBarRealEventsSandboxScrubAndSave)
	t.Run("TimeBarFormalGameReadOnlyAndNarrowHUD", testTimeBarFormalGameReadOnlyAndNarrowHUD)
	t.Run("TimeBarFocusLossCancelsScrubInApp", testTimeBarFocusLossCancelsScrubInApp)
}
