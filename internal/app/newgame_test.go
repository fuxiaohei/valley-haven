package app

import (
	"strconv"
	"testing"
	"time"
	"valleyhaven/internal/app/newgame"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
)

// waitForNewGameStarted pumps the app loop until the loading overlay has
// finished, the game session is installed and the title screen is gone.
func waitForNewGameStarted(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	started := time.Now()
	deadline := started.Add(10 * time.Second)
	steps := 0
	for time.Now().Before(deadline) {
		if !a.loadingActive && !a.onTitleScreen() && a.mode == modeGame {
			t.Logf("[timing] waitForNewGameStarted steps=%d elapsed=%s", steps, time.Since(started).Round(time.Millisecond))
			return
		}
		app.Advance(16 * time.Millisecond)
		time.Sleep(2 * time.Millisecond)
		steps++
	}
	t.Fatalf("new game did not finish loading after %s/%d steps: loading=%v fading=%v title=%v stage=%d progress=%.2f ready=%v",
		time.Since(started).Round(time.Millisecond), steps, a.loadingActive, a.loadingFading, a.onTitleScreen(), a.loadingStage, a.loadingProgress, a.loadingResultReady)
}

func testNewGameSetupDefaultsAndBack(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	if !a.onTitleScreen() {
		t.Fatal("default launch should show the title screen")
	}

	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	if !a.onTitleScreen() {
		t.Fatal("opening new game setup should keep the title backdrop")
	}
	card := app.Find("id:new-game-card")
	if b := card.Bounds(); b.Origin.X < 0 || b.Origin.Y < 0 || b.Origin.X+b.Size.Width > 900 || b.Origin.Y+b.Size.Height > 640 {
		t.Fatalf("new game card does not fit 900x640: %+v", b)
	}
	// New Game only creates a formal world; sandbox remains a separate title
	// menu entry and must not be offered inside the setup card.
	if app.Exists("id:title-sandbox") {
		t.Fatal("sandbox entry should not be visible inside new game setup")
	}
	for _, id := range []string{"slider-valley-size", "slider-mountain-height", "slider-water-level", "slider-valley-relief", "slider-forest-density"} {
		if app.Exists("id:" + id) {
			t.Fatalf("new game setup exposed continuous slider %s", id)
		}
	}
	if app.Exists("id:new-game-overwrite") {
		t.Fatal("overwrite notice shown without a save")
	}
	if a.NewGame.Preset != 0 {
		t.Fatalf("default preset = %d, want default valley", a.NewGame.Preset)
	}
	for i, lv := range a.NewGame.Levels {
		if lv != newgame.TerrainDefaultStep {
			t.Fatalf("default level[%d] = %d, want medium", i, lv)
		}
	}
	// Medium on every option must match mapgen.DefaultParams terrain values.
	want := mapgen.DefaultParams()
	got := newgame.Params(427, a.NewGame.Levels)
	if got.ValleySize != want.ValleySize || got.MountainHeight != want.MountainHeight ||
		got.WaterLevel != want.WaterLevel || got.ValleyRelief != want.ValleyRelief ||
		got.ForestDensity != want.ForestDensity {
		t.Fatalf("medium profile = %+v, want DefaultParams terrain %+v", got, want)
	}
	if got.Season != mapgen.SeasonSpring || got.Seed != 427 {
		t.Fatalf("new game profile season=%v seed=%d, want spring and 427", got.Season, got.Seed)
	}

	seed0 := a.NewGame.Seed
	app.Press("id:new-game-random-seed")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Seed == seed0 || a.NewGame.Seed == 0 {
		t.Fatalf("random seed did not change: %d -> %d", seed0, a.NewGame.Seed)
	}
	if text := app.Find("id:new-game-seed-text").Text; text != strconv.FormatUint(a.NewGame.Seed, 10) {
		t.Fatalf("seed text = %q, want %d", text, a.NewGame.Seed)
	}

	// Back returns to the title card and leaves saves untouched.
	app.Press("id:new-game-back")
	app.Advance(32 * time.Millisecond)
	if !a.onTitleScreen() {
		t.Fatal("back closed the title screen")
	}
	app.Find("id:title-card")
	if app.Exists("id:new-game-card") {
		t.Fatal("new game setup remained after Back")
	}
	if _, _, ok := a.continueSlot(); ok {
		t.Fatal("new game setup created a save before starting")
	}

	// Escape also backs out when the seed field is not focused.
	app.Press("id:title-new-game")
	app.Advance(16 * time.Millisecond)
	keyStep(app, "escape")
	app.Find("id:title-card")
	if a.NewGame.Open.GetUntracked() {
		t.Fatal("Escape did not close new game setup")
	}
}

func testNewGameSeedEditingAndValidation(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)

	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(16 * time.Millisecond)
	if !a.NewGame.SeedFocused.GetUntracked() {
		t.Fatal("clicking the seed field did not focus it")
	}
	for _, d := range []string{"1", "2", "3", "4", "5"} {
		keyStep(app, d)
	}
	if got := app.Find("id:new-game-seed-text").Text; got != "12345|" {
		t.Fatalf("seed text while editing = %q, want 12345|", got)
	}
	keyStep(app, "enter")
	if a.NewGame.SeedFocused.GetUntracked() || a.NewGame.Seed != 12345 || a.NewGame.SeedInput.GetUntracked() != "12345" {
		t.Fatalf("seed after Enter = focused:%v seed:%d text:%q", a.NewGame.SeedFocused.GetUntracked(), a.NewGame.Seed, a.NewGame.SeedInput.GetUntracked())
	}

	// Escape while editing restores the committed seed without leaving setup.
	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(16 * time.Millisecond)
	keyStep(app, "9")
	keyStep(app, "escape")
	if a.NewGame.SeedFocused.GetUntracked() || a.NewGame.Seed != 12345 || a.NewGame.SeedInput.GetUntracked() != "12345" {
		t.Fatalf("seed after edit Escape = focused:%v seed:%d text:%q", a.NewGame.SeedFocused.GetUntracked(), a.NewGame.Seed, a.NewGame.SeedInput.GetUntracked())
	}
	if !a.NewGame.Open.GetUntracked() {
		t.Fatal("Escape while editing closed the setup")
	}

	// A zero seed is rejected inline and the setup stays open.
	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(16 * time.Millisecond)
	keyStep(app, "0")
	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	app.Find("id:new-game-error")
	if !a.NewGame.Open.GetUntracked() || !a.onTitleScreen() {
		t.Fatal("invalid seed unexpectedly started a game")
	}
	// Typing replaces the invalid zero; then start succeeds.
	keyStep(app, "8")
	keyStep(app, "8")
	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	if a.onTitleScreen() || a.mode != modeGame || a.params.Seed != 88 {
		t.Fatalf("start after editing = title:%v mode:%v seed:%d", a.onTitleScreen(), a.mode, a.params.Seed)
	}
}

func testNewGamePresetsTerrainLevelsAndFlow(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	seed := a.NewGame.Seed

	app.Press("id:new-game-preset-high")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Preset != 2 || a.NewGame.Levels != [newgame.TerrainLevelCount]int{2, 4, 2, 3, 2} {
		t.Fatalf("high preset = %d levels=%v", a.NewGame.Preset, a.NewGame.Levels)
	}
	// Editing one level deselects the preset; the map is not generated yet.
	rev := a.mapRev
	app.Press("id:new-game-level-forest-density-0")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Preset != -1 || a.NewGame.Levels[4] != 0 {
		t.Fatalf("manual level = preset:%d levels:%v", a.NewGame.Preset, a.NewGame.Levels)
	}
	if a.mapRev != rev {
		t.Fatal("new game setup regenerated the backdrop map before starting")
	}
	app.Press("id:new-game-preset-open")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Levels != [newgame.TerrainLevelCount]int{4, 1, 2, 1, 2} {
		t.Fatalf("open preset levels = %v", a.NewGame.Levels)
	}
	app.Press("id:new-game-level-water-level-4")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Levels[2] != 4 || a.NewGame.Preset != -1 {
		t.Fatalf("water level override = levels:%v preset:%d", a.NewGame.Levels, a.NewGame.Preset)
	}

	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	if a.onTitleScreen() || a.mode != modeGame || a.params.Seed != seed || a.params.Season != mapgen.SeasonSpring {
		t.Fatalf("started game = title:%v mode:%v seed:%d season:%d", a.onTitleScreen(), a.mode, a.params.Seed, a.params.Season)
	}
	if a.params.ValleySize != 1.30 || a.params.MountainHeight != 22 ||
		a.params.WaterLevel != 0.85 || a.params.ValleyRelief != 0.70 ||
		a.params.ForestDensity != 0.50 {
		t.Fatalf("started params = %+v, want selected terrain levels", a.params)
	}
	if !a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("started new game did not write the autosave")
	}
	if app.Exists("id:choose-season") {
		t.Fatal("regular game should hide the season switch")
	}
	app.Find("id:toggle-time-play")
	if app.Exists("id:stats") {
		t.Fatal("regular game should hide terrain statistics")
	}
	for _, id := range []string{"edit-terrain", "random-seed"} {
		if app.Exists("id:" + id) {
			t.Fatalf("regular game should hide sandbox control %s", id)
		}
	}
	for _, id := range []string{"open-build-menu", "reset-camera", "toggle-hud"} {
		app.Find("id:" + id)
	}

	// Time flows on its own and can be paused/resumed in game mode, while
	// manual season switching stays locked.
	t0 := a.clock.Microseconds()
	app.Advance(time.Second)
	if a.clock.Microseconds() <= t0 {
		t.Fatalf("game time did not advance: %d -> %d", t0, a.clock.Microseconds())
	}
	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("regular game time toggle did not pause")
	}
	pausedAt := a.clock.Microseconds()
	app.Advance(time.Second)
	if a.clock.Microseconds() != pausedAt {
		t.Fatalf("paused regular game time advanced: %d -> %d", pausedAt, a.clock.Microseconds())
	}
	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if !a.isTimePlaying() {
		t.Fatal("regular game time toggle did not resume")
	}
	a.Gen.SwitchSeason(mapgen.SeasonSummer)
	if a.params.Season != mapgen.SeasonSpring {
		t.Fatalf("regular game allowed season switch to %d", a.params.Season)
	}
	a.Hud.ShowPanel(panelSeason)
	if a.panel.GetUntracked() != panelNone {
		t.Fatal("regular game opened the season panel")
	}
	a.Hud.ShowPanel(panelTerrain)
	if a.panel.GetUntracked() != panelNone {
		t.Fatal("regular game opened the terrain panel")
	}

	// Sandbox keeps the manual season/time controls and terrain tools.
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	app.Find("id:choose-season")
	app.Find("id:toggle-time-play")
	app.Find("id:edit-terrain")
	app.Find("id:random-seed")
	app.Find("id:stats")
	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("sandbox time toggle did not pause")
	}
	a.Gen.SwitchSeason(mapgen.SeasonSummer)
	if a.params.Season != mapgen.SeasonSummer {
		t.Fatalf("sandbox season switch = %d, want summer", a.params.Season)
	}
}

func testNewGameOverwriteWarningAndResumePlaying(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	if a.params.Seed != 427 {
		t.Fatalf("initial game seed = %d", a.params.Seed)
	}
	if _, h, ok := a.continueSlot(); !ok || h.Season != mapgen.SeasonSpring {
		t.Fatalf("game autosave header = ok:%v %+v", ok, h)
	}
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)

	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Find("id:new-game-overwrite")
	app.Press("id:new-game-back")
	app.Advance(32 * time.Millisecond)
	slot, header, ok := a.continueSlot()
	if !ok || slot != defaultSaveSlot || header.Seed != 427 || header.Mode != "game" {
		t.Fatalf("back from overwrite changed save: slot=%q ok=%v %+v", slot, ok, header)
	}

	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Find("id:new-game-overwrite")
	app.Press("id:new-game-random-seed")
	app.Advance(16 * time.Millisecond)
	newSeed := a.NewGame.Seed
	if newSeed == 427 {
		t.Fatal("random seed did not change from saved seed")
	}
	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	if a.onTitleScreen() || a.params.Seed != newSeed || a.mode != modeGame {
		t.Fatalf("overwrite start = title:%v mode:%v seed:%d", a.onTitleScreen(), a.mode, a.params.Seed)
	}
	if _, h, ok := a.continueSlot(); !ok || h.Seed != newSeed || h.Season != mapgen.SeasonSpring {
		t.Fatalf("save after overwrite = ok:%v %+v", ok, h)
	}

	// A game save with a paused clock resumes paused when continued, matching
	// the pause toggle in the regular game HUD.
	a.timePlaying.Set(false)
	a.clock.SetMinute(432) // 07:12 = 0.30
	a.touchSave()
	app.Advance(750 * time.Millisecond)
	entries := captureStorage(a)
	_, reloaded := startValleyWithArgs(t, []string{"--save=autosave"}, nsgotest.Storage(entries), nsgotest.Size(900, 640))
	if reloaded.mode != modeGame || reloaded.isTimePlaying() {
		t.Fatalf("resumed game = mode:%v playing:%v, want game and paused", reloaded.mode, reloaded.isTimePlaying())
	}
	if got := reloaded.clock.Fraction(); got < 0.29 || got > 0.34 {
		t.Fatalf("resumed game time = %v, want near 0.30", got)
	}
	reloaded.toggleTimePlay()
	if !reloaded.isTimePlaying() {
		t.Fatal("resumed paused game could not resume time")
	}
}

func testNewGamePanelLayoutFollowsStartupReference(t *testing.T) {
	disableRender(t)
	app, _ := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)

	for _, id := range []string{"new-game-header", "new-game-title", "new-game-subtitle", "new-game-form-panel", "new-game-terrain-options", "new-game-footer"} {
		app.Find("id:" + id)
	}
	card := app.Find("id:new-game-card").Bounds()
	if card.Size.Width < 590 || card.Size.Width > 602 {
		t.Fatalf("new game card width = %.1f, want reference-scaled 596", card.Size.Width)
	}
	if card.Size.Height < 605 || card.Size.Height > 645 {
		t.Fatalf("new game card height = %.1f, want roughly 620", card.Size.Height)
	}
	center := card.Origin.X + card.Size.Width/2
	if center < 637 || center > 643 {
		t.Fatalf("new game card center x = %.1f, want centered at 640", center)
	}
	header := app.Find("id:new-game-header").Bounds()
	panel := app.Find("id:new-game-form-panel").Bounds()
	footer := app.Find("id:new-game-footer").Bounds()
	if !(card.Origin.Y <= header.Origin.Y && header.Origin.Y+header.Size.Height <= panel.Origin.Y &&
		panel.Origin.Y+panel.Size.Height <= footer.Origin.Y && footer.Origin.Y+footer.Size.Height <= card.Origin.Y+card.Size.Height) {
		t.Fatalf("new game sections are not stacked inside the card: card=%+v header=%+v panel=%+v footer=%+v", card, header, panel, footer)
	}
}

func TestNewGameSetupAndSeedFlows(t *testing.T) {
	t.Run("NewGameSetupDefaultsAndBack", testNewGameSetupDefaultsAndBack)
	t.Run("NewGameSeedEditingAndValidation", testNewGameSeedEditingAndValidation)
	t.Run("NewGamePanelLayoutFollowsStartupReference", testNewGamePanelLayoutFollowsStartupReference)
}

func TestNewGamePresetAndOverwriteFlows(t *testing.T) {
	t.Run("NewGamePresetsTerrainLevelsAndFlow", testNewGamePresetsTerrainLevelsAndFlow)
	t.Run("NewGameOverwriteWarningAndResumePlaying", testNewGameOverwriteWarningAndResumePlaying)
}
