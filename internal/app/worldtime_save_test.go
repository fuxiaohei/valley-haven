package app

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
)

// TestWorldClockMidnightSaveContinueResume walks 23:59 -> next-day 00:00 ->
// pause -> save -> Continue -> resume while verifying that the restored date,
// clock, pause state, structures and camera all survive.
func testWorldClockMidnightSaveContinueResume(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	if !a.isTimePlaying() {
		t.Fatal("new game should start playing")
	}

	// Start one game minute before midnight on day 0 and arm an earlier
	// debounced change so the midnight rollover must not reset its timer.
	a.clock.SetMicroseconds((environment.MinutesPerDay - 1) * environment.MicrosecondsPerMinute)
	a.refreshTimeTick()
	a.touchSave()
	dirtyAt := a.saveDirtyAt
	app.Advance(260 * time.Millisecond)
	if got := a.clock.DayIndex(); got != 1 {
		t.Fatalf("day after crossing midnight = %d, want 1", got)
	}
	if got := a.clock.MinuteOfDay(); got != 0 {
		t.Fatalf("minute after crossing midnight = %d, want 0", got)
	}
	if !a.saveDirty {
		t.Fatal("midnight rollover left no pending autosave")
	}
	if a.saveDirtyAt != dirtyAt {
		t.Fatalf("midnight rollover reset pending debounce: %s -> %s", dirtyAt, a.saveDirtyAt)
	}
	app.Advance(100 * time.Millisecond)
	if a.saveDirtyAt != dirtyAt {
		t.Fatalf("pending debounce moved while waiting: %s -> %s", dirtyAt, a.saveDirtyAt)
	}

	// Pause through the real HUD toggle, then add a structure and camera pose.
	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("time toggle did not pause")
	}
	bSite, _, found := findValidSites(a, false)
	if !found {
		t.Fatal("could not find a placeable cottage site")
	}
	if !a.placeStructureSite(bSite) {
		t.Fatal("could not place cottage before save")
	}
	a.cam.TargetX, a.cam.TargetZ, a.cam.Dist = 12.5, -7.25, 42
	if err := a.saveSession(); err != nil {
		t.Fatalf("saveSession: %v", err)
	}
	savedUS := a.clock.Microseconds()
	savedDay := a.clock.DayIndex()
	savedMinute := a.clock.MinuteOfDay()
	if savedDay != 1 || savedMinute != 0 {
		t.Fatalf("saved clock = day %d minute %d, want day 1 00:00", savedDay, savedMinute)
	}

	// Return to the title and Continue: the saves paused state must not be
	// overwritten by the fresh-game default of playing.
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Press("id:title-continue")
	app.Advance(32 * time.Millisecond)
	if a.onTitleScreen() || a.mode != modeGame {
		t.Fatalf("Continue state = title:%v mode:%v, want active game", a.onTitleScreen(), a.mode)
	}
	if got := a.clock.Microseconds(); got != savedUS {
		t.Fatalf("continued clock = %d, want %d", got, savedUS)
	}
	if got := a.clock.DayIndex(); got != 1 {
		t.Fatalf("continued day = %d, want 1 (only one day added)", got)
	}
	if got := a.clock.MinuteOfDay(); got != 0 {
		t.Fatalf("continued minute = %d, want 0", got)
	}
	if a.isTimePlaying() {
		t.Fatal("Continue did not preserve the saved paused state")
	}
	if got := len(structuresOf(a.mapData, build.StructureCottage)); got != 1 {
		t.Fatalf("continued cottages = %d, want 1", got)
	}
	if a.cam.TargetX != 12.5 || a.cam.TargetZ != -7.25 || a.cam.Dist != 42 {
		t.Fatalf("continued camera = (%.2f,%.2f,%.2f), want (12.5,-7.25,42)",
			a.cam.TargetX, a.cam.TargetZ, a.cam.Dist)
	}

	// Resume playback from the paused save.
	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if !a.isTimePlaying() {
		t.Fatal("resume toggle did not restart time playback")
	}
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() <= savedUS {
		t.Fatalf("clock did not resume advancing: %d <= %d", a.clock.Microseconds(), savedUS)
	}
	if got := a.clock.DayIndex(); got != 1 {
		t.Fatalf("resumed clock jumped to day %d, want 1", got)
	}
}

func testNaturalDayRolloverAutosavesSecondsAndCompatibilityTime(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	if a.saveDirty {
		t.Fatal("fresh game should not have a pending autosave")
	}
	a.clock.SetMicroseconds((environment.MinutesPerDay - 1) * environment.MicrosecondsPerMinute)
	a.refreshTimeTick()
	app.Advance(260 * time.Millisecond)
	if got := a.clock.DayIndex(); got != 1 {
		t.Fatalf("day after natural rollover = %d, want 1", got)
	}
	if !a.saveDirty {
		t.Fatal("natural day rollover did not arm a debounced autosave")
	}
	dirtyAt := a.saveDirtyAt
	app.Advance(100 * time.Millisecond)
	if a.saveDirtyAt != dirtyAt {
		t.Fatalf("rollover debounce moved while waiting: %s -> %s", dirtyAt, a.saveDirtyAt)
	}
	app.Advance(650 * time.Millisecond)
	if a.saveDirty {
		t.Fatal("debounced rollover autosave did not clear dirty state")
	}
	var data saveGame
	if err := a.saveStore.Load(defaultSaveSlot, &data); err != nil {
		t.Fatalf("load autosave: %v", err)
	}
	if data.WorldTimeUS == nil || *data.WorldTimeUS < environment.MicrosecondsPerDay {
		t.Fatalf("saved accumulated world time = %v, want day >= 1", data.WorldTimeUS)
	}
	if data.TimeOfDay == nil {
		t.Fatal("saved legacy timeOfDay compatibility field is missing")
	}
	inDay := *data.WorldTimeUS % environment.MicrosecondsPerDay
	wantFraction := float32(inDay) / float32(environment.MicrosecondsPerDay)
	if math.Abs(float64(*data.TimeOfDay-wantFraction)) > 1e-6 {
		t.Fatalf("compat timeOfDay = %v, want %v from same snapshot", *data.TimeOfDay, wantFraction)
	}
}

func testEphemeralSandboxDoesNotAutosaveOnRollover(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(900, 640))
	if a.saveSlot != "" {
		t.Fatalf("sandbox test unexpectedly has slot %q", a.saveSlot)
	}
	a.clock.SetMicroseconds((environment.MinutesPerDay - 1) * environment.MicrosecondsPerMinute)
	a.refreshTimeTick()
	app.Advance(260 * time.Millisecond)
	if got := a.clock.DayIndex(); got != 1 {
		t.Fatalf("sandbox day after rollover = %d, want 1", got)
	}
	if a.saveDirty {
		t.Fatal("slotless sandbox should not arm an autosave on day rollover")
	}
}

func testLoadOldSaveTimeFieldsCompatibility(t *testing.T) {
	disableRender(t)
	_, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	var data saveGame
	if err := a.saveStore.Load(defaultSaveSlot, &data); err != nil {
		t.Fatalf("load fixture autosave: %v", err)
	}
	// Old save: only the legacy timeOfDay fraction exists, no worldTimeUS.
	data.WorldTimeUS = nil
	legacy := float32(0.25) // 06:00 on day 0
	data.TimeOfDay = &legacy
	data.TimePlaying = false
	if err := a.saveStore.SaveWithHeader(defaultSaveSlot, a.saveHeader(), data); err != nil {
		t.Fatalf("write old-save fixture: %v", err)
	}
	entries := captureStorage(a)
	_, reloaded := startValleyWithArgs(t, []string{"--save=autosave"}, nsgotest.Storage(entries), nsgotest.Size(900, 640))
	if reloaded.clock.DayIndex() != 0 || reloaded.clock.MinuteOfDay() != 6*60 {
		t.Fatalf("old save time = day %d minute %d, want day 0 06:00",
			reloaded.clock.DayIndex(), reloaded.clock.MinuteOfDay())
	}
	if reloaded.isTimePlaying() {
		t.Fatal("old save paused state was not restored")
	}
}

func TestWorldClockSaveFlows(t *testing.T) {
	t.Run("WorldClockMidnightSaveContinueResume", testWorldClockMidnightSaveContinueResume)
	t.Run("NaturalDayRolloverAutosavesSecondsAndCompatibilityTime", testNaturalDayRolloverAutosavesSecondsAndCompatibilityTime)
	t.Run("EphemeralSandboxDoesNotAutosaveOnRollover", testEphemeralSandboxDoesNotAutosaveOnRollover)
	t.Run("LoadOldSaveTimeFieldsCompatibility", testLoadOldSaveTimeFieldsCompatibility)
}
