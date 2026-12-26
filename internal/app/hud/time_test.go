package hud

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
)

type fakeTimeHost struct {
	Host
	game      bool
	minute    int
	playing   bool
	mapSeason int
	mapNil    bool
	scrubs    int
	endScrubs int
	sets      []int
}

func (f *fakeTimeHost) IsGameMode() bool                     { return f.game }
func (f *fakeTimeHost) TimeMinute() int                      { return f.minute }
func (f *fakeTimeHost) TimeTickSignal() *core.Signal[uint64] { return nil }
func (f *fakeTimeHost) MapTickSignal() *core.Signal[uint64]  { return nil }
func (f *fakeTimeHost) BeginTimeScrub()                      { f.scrubs++ }
func (f *fakeTimeHost) EndTimeScrub()                        { f.endScrubs++ }
func (f *fakeTimeHost) SetTimeMinute(m int) {
	f.minute = m
	f.sets = append(f.sets, m)
}
func (f *fakeTimeHost) Map() *mapgen.Map {
	if f.mapNil {
		return nil
	}
	return &mapgen.Map{Params: mapgen.Params{Season: f.mapSeason}}
}

func newTestTimeBar(t *testing.T, host *fakeTimeHost, width core.Points) (core.View, *Controller) {
	t.Helper()
	c := NewController(host)
	node := c.timeBar(width)
	v, ok := node.(core.View)
	if !ok {
		t.Fatalf("timeBar returned %T, want core.View", node)
	}
	if v.OnLayout != nil {
		v.OnLayout(core.Bounds{Size: core.Size{Width: width, Height: timeBarHeight}})
	}
	return v, c
}

func TestTimeBarMinuteMapping(t *testing.T) {
	cases := []struct {
		x, width float32
		want     int
		ok       bool
	}{
		{0, 120, 0, true},
		{0.5, 120, 6, true}, // floor(0.5/120*1440)=6
		{30, 120, 360, true},
		{60, 120, 720, true},
		{110, 120, 1320, true},
		{119.99, 120, 1439, true},
		{120, 120, 1439, true}, // right edge clamps to 23:59
		{240, 120, 1439, true}, // drag past right edge
		{-30, 120, 0, true},    // drag past left edge
		{10, 0, 0, false},      // zero width ignored
		{10, -4, 0, false},     // invalid width ignored
	}
	for _, tc := range cases {
		got, ok := timeBarMinute(tc.x, tc.width)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Fatalf("timeBarMinute(%.2f, %.2f) = (%d,%v), want (%d,%v)",
				tc.x, tc.width, got, ok, tc.want, tc.ok)
		}
	}
}

func TestTimeBarSandboxMouseDragAndClamp(t *testing.T) {
	host := &fakeTimeHost{mapSeason: mapgen.SeasonSpring, playing: true}
	v, c := newTestTimeBar(t, host, 120)
	if c.timeBarWidth != 120 {
		t.Fatalf("timeBarWidth = %v, want 120", c.timeBarWidth)
	}

	// Press immediately positions and starts a scrub without touching pause.
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 30, Y: 16}, Button: core.MouseButtonLeft, Clicks: 1})
	if host.scrubs != 1 || host.endScrubs != 0 || !c.timeDrag.active || c.timeDrag.source != timeDragMouse {
		t.Fatalf("press drag state = scrubs:%d ends:%d active:%v source:%v", host.scrubs, host.endScrubs, c.timeDrag.active, c.timeDrag.source)
	}
	if host.minute != 360 {
		t.Fatalf("press minute = %d, want 360", host.minute)
	}
	if !host.playing {
		t.Fatal("press changed playback state")
	}

	// Dragging outside both edges clamps; leaving while held keeps capture and
	// clamps to the nearest edge.
	v.OnMouseMove(core.MouseEvent{Position: core.Point{X: 60, Y: 16}, PressedButton: core.MouseButtonLeft})
	if host.minute != 720 {
		t.Fatalf("drag minute = %d, want 720", host.minute)
	}
	v.OnMouseMove(core.MouseEvent{Position: core.Point{X: 400, Y: 16}, PressedButton: core.MouseButtonLeft})
	if host.minute != 1439 {
		t.Fatalf("drag past right minute = %d, want 1439", host.minute)
	}
	v.OnMouseLeave(core.MouseEvent{Position: core.Point{X: -50, Y: 16}, PressedButton: core.MouseButtonLeft})
	if host.minute != 0 {
		t.Fatalf("leave past left minute = %d, want 0", host.minute)
	}
	if !c.timeDrag.active || host.endScrubs != 0 {
		t.Fatal("leaving with button held cleared capture")
	}

	// Release outside still clamps and finishes once.
	v.OnMouseUp(core.MouseButtonEvent{Position: core.Point{X: 500, Y: 16}, Button: core.MouseButtonLeft, Clicks: 1})
	if host.minute != 1439 || host.endScrubs != 1 || c.timeDrag.active {
		t.Fatalf("release state = minute:%d ends:%d active:%v", host.minute, host.endScrubs, c.timeDrag.active)
	}
	if !host.playing {
		t.Fatal("release changed playback state")
	}
	count := len(host.sets)
	v.OnMouseMove(core.MouseEvent{Position: core.Point{X: 10, Y: 16}, PressedButton: core.MouseButtonLeft})
	if len(host.sets) != count {
		t.Fatal("move after release still moved time")
	}
}

func TestTimeBarFocusLossAndCancelCleanup(t *testing.T) {
	host := &fakeTimeHost{mapSeason: mapgen.SeasonSpring, playing: true}
	v, c := newTestTimeBar(t, host, 100)

	// Focus loss surfaces as MouseUp with Clicks == 0: cancel without moving
	// to the release coordinate, clear capture, and preserve playback.
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 50}, Button: core.MouseButtonLeft, Clicks: 1})
	if host.minute != 720 {
		t.Fatalf("press minute = %d, want 720", host.minute)
	}
	before := len(host.sets)
	v.OnMouseUp(core.MouseButtonEvent{Position: core.Point{X: 0}, Button: core.MouseButtonLeft, Clicks: 0})
	if len(host.sets) != before || host.minute != 720 {
		t.Fatalf("focus-loss cancel moved minute: got %d sets=%d", host.minute, len(host.sets))
	}
	if host.endScrubs != 1 || c.timeDrag.active || !host.playing {
		t.Fatalf("focus-loss cleanup = ends:%d active:%v playing:%v", host.endScrubs, c.timeDrag.active, host.playing)
	}

	// Mouse leave without a held button while dragging also cancels cleanup.
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 25}, Button: core.MouseButtonLeft, Clicks: 1})
	before = len(host.sets)
	v.OnMouseLeave(core.MouseEvent{Position: core.Point{X: 200}, PressedButton: core.MouseButtonNone})
	if len(host.sets) != before || host.endScrubs != 2 || c.timeDrag.active {
		t.Fatalf("leave cancel = sets:%d->%d ends:%d active:%v", before, len(host.sets), host.endScrubs, c.timeDrag.active)
	}

	// Unmount cleanup uses the same cancel path.
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 75}, Button: core.MouseButtonLeft, Clicks: 1})
	c.cancelTimeDrag()
	if host.endScrubs != 3 || c.timeDrag.active {
		t.Fatalf("unmount cleanup = ends:%d active:%v", host.endScrubs, c.timeDrag.active)
	}
}

func TestTimeBarPausedDragKeepsPausedState(t *testing.T) {
	host := &fakeTimeHost{mapSeason: mapgen.SeasonSpring, playing: false}
	v, _ := newTestTimeBar(t, host, 100)
	// Fake Host embeds a nil Host; any ToggleTimePlay or IsTimePlaying call
	// would panic, so this also proves a paused drag never toggles playback.
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 50}, Button: core.MouseButtonLeft, Clicks: 1})
	v.OnMouseMove(core.MouseEvent{Position: core.Point{X: 75}, PressedButton: core.MouseButtonLeft})
	v.OnMouseUp(core.MouseButtonEvent{Position: core.Point{X: 75}, Button: core.MouseButtonLeft, Clicks: 1})
	if host.scrubs != 1 || host.endScrubs != 1 || host.minute != 1080 || host.playing {
		t.Fatalf("paused drag = scrubs:%d ends:%d minute:%d playing:%v", host.scrubs, host.endScrubs, host.minute, host.playing)
	}
}

func TestTimeBarTouchPressAndPan(t *testing.T) {
	host := &fakeTimeHost{mapSeason: mapgen.SeasonSpring, playing: true}
	v, c := newTestTimeBar(t, host, 120)
	v.OnPressDown(core.PressEvent{Position: core.Point{X: 60, Y: 16}})
	if host.scrubs != 1 || host.minute != 720 || !c.timeDrag.active {
		t.Fatalf("press down = scrubs:%d minute:%d active:%v", host.scrubs, host.minute, c.timeDrag.active)
	}
	v.OnPan(core.PanEvent{Phase: core.GestureBegan, Position: core.Point{X: 60, Y: 16}})
	v.OnPan(core.PanEvent{Phase: core.GestureChanged, Position: core.Point{X: 30, Y: 16}})
	if host.minute != 360 {
		t.Fatalf("pan changed minute = %d, want 360", host.minute)
	}
	v.OnPan(core.PanEvent{Phase: core.GestureEnded, Position: core.Point{X: 90, Y: 16}})
	if host.minute != 1080 || host.endScrubs != 1 || c.timeDrag.active || host.scrubs != 1 {
		t.Fatalf("pan end = minute:%d scrubs:%d ends:%d active:%v", host.minute, host.scrubs, host.endScrubs, c.timeDrag.active)
	}
	// Cancelled pan cleans capture without moving to the cancel point.
	v.OnPressDown(core.PressEvent{Position: core.Point{X: 60, Y: 16}})
	before := len(host.sets)
	v.OnPan(core.PanEvent{Phase: core.GestureCancelled, Position: core.Point{X: 0, Y: 16}})
	if len(host.sets) != before || host.endScrubs != 2 || c.timeDrag.active || !host.playing {
		t.Fatalf("pan cancel = sets:%d->%d ends:%d active:%v playing:%v", before, len(host.sets), host.endScrubs, c.timeDrag.active, host.playing)
	}
}

func TestTimeBarFormalGameIsReadOnly(t *testing.T) {
	host := &fakeTimeHost{game: true, mapSeason: mapgen.SeasonSpring, minute: 300, playing: true}
	v, c := newTestTimeBar(t, host, 120)
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 30}, Button: core.MouseButtonLeft, Clicks: 1})
	v.OnMouseMove(core.MouseEvent{Position: core.Point{X: 90}, PressedButton: core.MouseButtonLeft})
	v.OnMouseUp(core.MouseButtonEvent{Position: core.Point{X: 90}, Button: core.MouseButtonLeft, Clicks: 1})
	v.OnPressDown(core.PressEvent{Position: core.Point{X: 60}})
	v.OnPan(core.PanEvent{Phase: core.GestureBegan, Position: core.Point{X: 60}})
	v.OnPan(core.PanEvent{Phase: core.GestureChanged, Position: core.Point{X: 90}})
	v.OnPan(core.PanEvent{Phase: core.GestureEnded, Position: core.Point{X: 90}})
	v.OnPressUp(core.PressEvent{Position: core.Point{X: 90}})
	if len(host.sets) != 0 || host.scrubs != 0 || host.endScrubs != 0 || c.timeDrag.active {
		t.Fatalf("formal game time bar was interactive: sets=%v scrubs=%d ends=%d active=%v",
			host.sets, host.scrubs, host.endScrubs, c.timeDrag.active)
	}
	if host.minute != 300 || !host.playing {
		t.Fatalf("formal game time bar changed state: minute=%d playing=%v", host.minute, host.playing)
	}
	// Right click in sandbox must not start scrubbing either.
	host.game = false
	v.OnMouseDown(core.MouseButtonEvent{Position: core.Point{X: 30}, Button: core.MouseButtonRight, Clicks: 1})
	if host.scrubs != 0 || c.timeDrag.active {
		t.Fatal("right mouse down started a time scrub")
	}
}

func TestTimeBarDaylightIntervalAndCursorUseDisplayedMapSeason(t *testing.T) {
	host := &fakeTimeHost{mapSeason: mapgen.SeasonSummer, minute: 10 * 60}
	v, _ := newTestTimeBar(t, host, 120)
	track, ok := v.Children[0].(core.View)
	if !ok || len(track.Children) != 4 {
		t.Fatalf("time bar track missing a stable child setup: %T children=%d", v.Children[0], len(track.Children))
	}
	style := func(i int) core.Style {
		child, ok := track.Children[i].(core.View)
		if !ok || child.StyleFunc == nil {
			t.Fatalf("time bar child %d has no StyleFunc", i)
		}
		return child.StyleFunc()
	}
	// Summer daylight window is 05:00-19:00, noon cursor at 10:00.
	if got, want := style(0).Left, timeBarPercent(5*60); got != want {
		t.Fatalf("daylight left = %v, want %v", got, want)
	}
	if got, want := style(0).Width, timeBarSpanPercent(5*60, 19*60); got != want {
		t.Fatalf("daylight width = %v, want %v", got, want)
	}
	if got, want := style(1).Left, timeBarPercent(5*60); got != want {
		t.Fatalf("sunrise marker left = %v, want %v", got, want)
	}
	if got, want := style(2).Left, timeBarPercent(19*60); got != want {
		t.Fatalf("sunset marker left = %v, want %v", got, want)
	}
	if got, want := style(3).Left, timeBarPercent(10*60); got != want {
		t.Fatalf("cursor left = %v, want %v", got, want)
	}

	// A nil map falls back to spring (06:00-18:00), still without touching
	// params/preview season.
	host.mapNil = true
	if got, want := style(1).Left, timeBarPercent(6*60); got != want {
		t.Fatalf("fallback sunrise left = %v, want %v", got, want)
	}
	if got, want := style(2).Left, timeBarPercent(18*60); got != want {
		t.Fatalf("fallback sunset left = %v, want %v", got, want)
	}
}
