package app

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
)

func testLoadingOverlayMinimumDurationAndEntry(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-preset-lake")
	app.Advance(16 * time.Millisecond)
	seed := a.NewGame.Seed

	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	if !a.loadingActive || a.loadingFading || !a.onTitleScreen() {
		t.Fatalf("loading state = active:%v fading:%v title:%v", a.loadingActive, a.loadingFading, a.onTitleScreen())
	}
	app.Find("id:loading-screen")
	app.Find("id:loading-logo-image")
	app.Find("id:loading-logo")
	app.Find("id:loading-stage")
	app.Find("id:loading-progress")
	app.Find("id:loading-progress-fill")
	app.Find("id:loading-cancel")
	if app.Exists("id:title-wordmark") || app.Exists("id:loading-wordmark") {
		t.Fatal("loading overlay should show only the app icon logo, not the wordmark")
	}
	summary := app.Find("id:loading-summary").Text
	if !strings.Contains(summary, strconv.FormatUint(seed, 10)) || !strings.Contains(summary, "Lake Basin") {
		t.Fatalf("loading summary = %q, want seed and preset", summary)
	}
	if a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("autosave written before loading finished")
	}

	// Let the real background result arrive without advancing simulated time,
	// then consume it on the next loop tick while still under the 1s minimum.
	waitStarted := time.Now()
	deadline := waitStarted.Add(10 * time.Second)
	for len(a.loadingDone) == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if len(a.loadingDone) == 0 {
		t.Fatal("background generation did not finish")
	}
	t.Logf("[timing] loading background generation wait=%s", time.Since(waitStarted).Round(time.Millisecond))
	app.Advance(16 * time.Millisecond)
	if !a.loadingResultReady {
		t.Fatal("loading result was not consumed")
	}
	if !a.loadingActive || a.loadingFading || !a.onTitleScreen() {
		t.Fatalf("fast result should wait for minimum duration: active:%v fading:%v title:%v elapsed:%v",
			a.loadingActive, a.loadingFading, a.onTitleScreen(), a.elapsed-a.loadingStart)
	}
	if a.loadingStage != len(loadingStageKeys)-1 {
		t.Fatalf("stage after result = %d, want prepare stage %d", a.loadingStage, len(loadingStageKeys)-1)
	}
	if a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("autosave written while waiting for minimum display time")
	}

	// Advance to just below one second: overlay must still hold.
	rem := loadingMinDuration - (a.elapsed - a.loadingStart)
	if rem <= 150*time.Millisecond {
		t.Fatalf("test consumed too much simulated time: remaining %v", rem)
	}
	app.Advance(rem - 100*time.Millisecond)
	if !a.loadingActive || a.loadingFading || !a.onTitleScreen() {
		t.Fatalf("overlay left before 1s minimum: active:%v fading:%v title:%v elapsed:%v",
			a.loadingActive, a.loadingFading, a.onTitleScreen(), a.elapsed-a.loadingStart)
	}
	if a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("autosave written before 1s minimum elapsed")
	}

	// Cross one second: session installs and the overlay begins its short fade.
	app.Advance(200 * time.Millisecond)
	if !a.loadingActive || !a.loadingFading {
		t.Fatalf("expected fade at 1s: active:%v fading:%v elapsed:%v", a.loadingActive, a.loadingFading, a.elapsed-a.loadingStart)
	}
	if a.onTitleScreen() || a.mode != modeGame || a.params.Seed != seed || a.params.Season != mapgen.SeasonSpring {
		t.Fatalf("entry after fade start = title:%v mode:%v seed:%d season:%d", a.onTitleScreen(), a.mode, a.params.Seed, a.params.Season)
	}
	if a.loadingProgress != 1 {
		t.Fatalf("loading progress at fade = %v, want 1", a.loadingProgress)
	}
	app.Find("id:loading-screen")
	if !a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("new game autosave was not written at entry")
	}
	if app.Exists("id:choose-season") || !app.Exists("id:toggle-time-play") {
		t.Fatal("regular game should hide season switch while keeping the time toggle")
	}

	// Fade completes, overlay unmounts and normal HUD is ready.
	app.Advance(loadingFadeDuration + 50*time.Millisecond)
	if a.loadingActive || a.loadingFading {
		t.Fatalf("loading stayed active after fade: active:%v fading:%v", a.loadingActive, a.loadingFading)
	}
	if app.Exists("id:loading-screen") {
		t.Fatal("loading overlay remained after fade")
	}
	app.Find("id:hud-overlay")
}

func testLoadingSlowGenerationDoesNotAddDelay(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-start")
	// Simulate a slow generation already past the minimum display window.
	a.loadingStart = a.elapsed - loadingMinDuration - 100*time.Millisecond
	waitStarted := time.Now()
	deadline := waitStarted.Add(10 * time.Second)
	for len(a.loadingDone) == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if len(a.loadingDone) == 0 {
		t.Fatal("background generation did not finish")
	}
	t.Logf("[timing] loading slow-generation wait=%s", time.Since(waitStarted).Round(time.Millisecond))
	app.Advance(16 * time.Millisecond)
	if !a.loadingFading || !a.loadingActive {
		t.Fatalf("slow generation should fade immediately when ready: active:%v fading:%v", a.loadingActive, a.loadingFading)
	}
	if a.onTitleScreen() || a.mode != modeGame {
		t.Fatalf("slow generation state = title:%v mode:%v", a.onTitleScreen(), a.mode)
	}
	app.Advance(loadingFadeDuration + 50*time.Millisecond)
	if a.loadingActive {
		t.Fatal("loading did not finish after fade")
	}
}

func testLoadingCancelPreservesSetupAndSave(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)

	app.Press("id:title-new-game")
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-preset-high")
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-level-forest-density-0")
	app.Advance(16 * time.Millisecond)
	seed := a.NewGame.Seed
	preset := a.NewGame.Preset
	levels := a.NewGame.Levels
	if levels[4] != 0 || preset != -1 {
		t.Fatalf("setup level override did not apply: preset=%d levels=%v", preset, levels)
	}

	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	app.Find("id:loading-screen")
	app.Press("id:loading-cancel")
	app.Advance(16 * time.Millisecond)
	if a.loadingActive {
		t.Fatal("cancel did not close loading")
	}
	if app.Exists("id:loading-screen") {
		t.Fatal("loading overlay remained after cancel")
	}
	app.Find("id:new-game-card")
	if !a.onTitleScreen() || !a.NewGame.Open.GetUntracked() {
		t.Fatalf("cancel state title:%v newGame:%v", a.onTitleScreen(), a.NewGame.Open.GetUntracked())
	}
	if a.NewGame.Seed != seed || a.NewGame.Preset != preset || a.NewGame.Levels != levels {
		t.Fatalf("cancel changed setup: seed:%d preset:%d levels:%v", a.NewGame.Seed, a.NewGame.Preset, a.NewGame.Levels)
	}
	if _, h, ok := a.continueSlot(); !ok || h.Seed != 427 {
		t.Fatalf("cancel changed existing save: ok:%v %+v", ok, h)
	}

	// Esc cancels too and still preserves the selected world setup.
	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	keyStep(app, "escape")
	if a.loadingActive || !a.NewGame.Open.GetUntracked() || a.NewGame.Seed != seed || a.NewGame.Levels != levels {
		t.Fatalf("Esc cancel state loading:%v newGame:%v seed:%d levels:%v", a.loadingActive, a.NewGame.Open.GetUntracked(), a.NewGame.Seed, a.NewGame.Levels)
	}
	app.Find("id:new-game-card")
	if _, h, ok := a.continueSlot(); !ok || h.Seed != 427 {
		t.Fatalf("Esc cancel changed existing save: ok:%v %+v", ok, h)
	}
}

func testLoadingFailureReturnsToSetup(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-preset-forest")
	app.Press("id:new-game-level-water-level-0")
	app.Advance(16 * time.Millisecond)
	seed := a.NewGame.Seed
	preset := a.NewGame.Preset
	levels := a.NewGame.Levels
	if preset != -1 {
		t.Fatalf("manual level edit should deselect preset, got %d", preset)
	}

	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	if !a.loadingActive {
		t.Fatal("loading did not start")
	}
	a.failLoading(errors.New("synthetic generation failure"))
	app.Advance(16 * time.Millisecond)
	if a.loadingActive {
		t.Fatal("failure did not close loading")
	}
	if app.Exists("id:loading-screen") {
		t.Fatal("loading overlay remained after failure")
	}
	app.Find("id:new-game-card")
	app.Find("id:new-game-error")
	if a.NewGame.Err == "" || !a.NewGame.Open.GetUntracked() || !a.onTitleScreen() {
		t.Fatalf("failure state error:%q newGame:%v title:%v", a.NewGame.Err, a.NewGame.Open.GetUntracked(), a.onTitleScreen())
	}
	if a.NewGame.Seed != seed || a.NewGame.Preset != preset || a.NewGame.Levels != levels {
		t.Fatalf("failure changed setup: seed:%d preset:%d levels:%v", a.NewGame.Seed, a.NewGame.Preset, a.NewGame.Levels)
	}
	if _, _, ok := a.continueSlot(); ok {
		t.Fatal("failure created a save")
	}
}

func TestLoadingTimingFlows(t *testing.T) {
	t.Run("LoadingOverlayMinimumDurationAndEntry", testLoadingOverlayMinimumDurationAndEntry)
	t.Run("LoadingSlowGenerationDoesNotAddDelay", testLoadingSlowGenerationDoesNotAddDelay)
}

func TestLoadingCancelAndFailureFlows(t *testing.T) {
	t.Run("LoadingCancelPreservesSetupAndSave", testLoadingCancelPreservesSetupAndSave)
	t.Run("LoadingFailureReturnsToSetup", testLoadingFailureReturnsToSetup)
}
