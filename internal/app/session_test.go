package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
)

func startValleyWithArgs(t *testing.T, args []string, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	var a *valleyApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return root(cx, Config{Args: args, IconPNG: testIconPNG}, func(v *valleyApp) { a = v })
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
	if st := app.Query("id:gpu-status"); st != nil {
		// Headless logic tests disable the GPU view; only report unexpected
		// status cards when present.
		_ = st
	}
	return app, a
}

func TestParseLaunchArgs(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want launchOptions
	}{
		{"none", nil, launchOptions{}},
		{"sandbox", []string{"--sandbox"}, launchOptions{Mode: launchSandbox}},
		{"sandbox seed eq", []string{"--sandbox=427"}, launchOptions{Mode: launchSandbox, Seed: 427, SeedSet: true}},
		{"sandbox seed space", []string{"--sandbox", "427"}, launchOptions{Mode: launchSandbox, Seed: 427, SeedSet: true}},
		{"game", []string{"--game"}, launchOptions{Mode: launchGame}},
		{"game seed", []string{"--game=12345"}, launchOptions{Mode: launchGame, Seed: 12345, SeedSet: true}},
		{"game seed space", []string{"--game", "12345"}, launchOptions{Mode: launchGame, Seed: 12345, SeedSet: true}},
		{"separate seed", []string{"--seed", "99", "--sandbox"}, launchOptions{Mode: launchSandbox, Seed: 99, SeedSet: true}},
		{"save", []string{"--save=my-slot"}, launchOptions{Save: "my-slot"}},
		{"save and game", []string{"--game=5", "--save", "my-slot"}, launchOptions{Mode: launchGame, Seed: 5, SeedSet: true, Save: "my-slot"}},
		{"ignores engine flags", []string{"-test.run", "TestX", "--unknown", "--sandbox"}, launchOptions{Mode: launchSandbox}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseLaunchArgs(tc.args); got != tc.want {
				t.Fatalf("parseLaunchArgs(%v) = %+v, want %+v", tc.args, got, tc.want)
			}
		})
	}
}

func TestTitleScreenAndSessionFlow(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1100, 760))
	if !a.onTitleScreen() {
		t.Fatal("default launch did not show the title screen")
	}
	app.Find("id:title-screen")
	app.Find("id:title-continue")
	app.Find("id:title-new-game")
	app.Find("id:title-sandbox")
	app.Find("id:title-settings")
	app.Find("id:title-quit")
	if app.Exists("id:hud-overlay") {
		t.Fatal("HUD should be hidden behind the title screen")
	}
	if app.Exists("id:title-bar") {
		t.Fatal("title bar should be hidden behind the title screen")
	}
	// No save yet: Continue is visibly disabled.
	if btn := app.Find("id:title-continue"); !btn.Props.Disabled {
		t.Fatal("Continue should be disabled without a save")
	}
	// Settings opens above the title screen and closes back to it.
	app.Press("id:title-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	app.Press("id:close-settings")
	app.Advance(16 * time.Millisecond)
	if !a.onTitleScreen() {
		t.Fatal("closing settings left the title screen")
	}

	// Sandbox starts the unrestricted ephemeral mode.
	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	if a.onTitleScreen() || a.mode != modeSandbox || a.saveSlot != "" {
		t.Fatalf("sandbox start = title:%v mode:%v slot:%q", a.onTitleScreen(), a.mode, a.saveSlot)
	}
	app.Find("id:hud-overlay")
	if app.Exists("id:title-screen") {
		t.Fatal("title screen remained after entering sandbox")
	}
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Find("id:title-screen")
	if _, _, ok := a.continueSlot(); ok {
		t.Fatal("ephemeral sandbox created a Continue slot")
	}

	// New Game opens the one-page world setup instead of entering directly.
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	if !a.onTitleScreen() {
		t.Fatal("new game setup closed the title screen")
	}
	app.Find("id:new-game-card")
	if app.Exists("id:new-game-overwrite") {
		t.Fatal("overwrite notice shown without an existing save")
	}
	seed := a.newGameSeed
	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	if a.onTitleScreen() || a.mode != modeGame || a.saveSlot != defaultSaveSlot {
		t.Fatalf("new game start = title:%v mode:%v slot:%q", a.onTitleScreen(), a.mode, a.saveSlot)
	}
	if a.params.Seed != seed || a.params.Season != mapgen.SeasonSpring {
		t.Fatalf("new game seed=%d season=%d, want seed=%d spring", a.params.Seed, a.params.Season, seed)
	}
	if !a.isTimePlaying() {
		t.Fatal("new game should start with time flowing")
	}
	if app.Exists("id:choose-season") || !app.Exists("id:toggle-time-play") {
		t.Fatal("regular game should hide season switch while keeping the time toggle")
	}
	if !a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("new game did not write its initial autosave")
	}
	bSite, _, found := findValidSites(a, false)
	if !found {
		t.Fatal("could not find a site for the save test")
	}
	if !a.placeStructureSite(bSite) {
		t.Fatal("placing cottage site failed")
	}
	wantStructures := len(a.mapData.Structures)
	if wantStructures != 1 {
		t.Fatalf("structures after placing = %d, want 1", wantStructures)
	}
	a.timeOfDay = 0.31
	a.cam.TargetX, a.cam.TargetZ, a.cam.Dist = 12.5, -7.25, 42
	a.touchSave()
	// Debounced autosave persists the placed site and time.
	app.Advance(750 * time.Millisecond)
	slot, header, ok := a.continueSlot()
	if !ok || slot != defaultSaveSlot || header.Structures != 1 || header.Mode != "game" || header.Seed != seed {
		t.Fatalf("autosave header = slot:%q ok:%v %+v", slot, ok, header)
	}

	// Back to title then Continue restores the same session.
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Find("id:title-screen")
	app.Press("id:title-continue")
	app.Advance(32 * time.Millisecond)
	if a.onTitleScreen() || a.mode != modeGame || a.params.Seed != seed {
		t.Fatalf("continue state = title:%v mode:%v seed:%d want %d", a.onTitleScreen(), a.mode, a.params.Seed, seed)
	}
	if len(a.mapData.Structures) != wantStructures {
		t.Fatalf("restored structures = %d, want %d", len(a.mapData.Structures), wantStructures)
	}
	if got := len(structuresOf(a.mapData, build.StructureCottage)); got != 1 {
		t.Fatalf("restored cottages = %d, want 1", got)
	}
	if a.params.Sites == nil || len(a.params.Sites.Structures) != 1 {
		t.Fatalf("restored Sites = %+v", a.params.Sites)
	}
	if a.timeOfDay < 0.30 || a.timeOfDay > 0.33 || !a.isTimePlaying() {
		t.Fatalf("restored time = %v playing=%v", a.timeOfDay, a.isTimePlaying())
	}
	if a.cam.TargetX != 12.5 || a.cam.TargetZ != -7.25 || a.cam.Dist != 42 {
		t.Fatalf("restored camera = (%v,%v,%v)", a.cam.TargetX, a.cam.TargetZ, a.cam.Dist)
	}
}

func captureStorage(a *valleyApp) map[string]string {
	out := map[string]string{}
	if a.storage == (core.Storage{}) {
		return out
	}
	for _, k := range a.storage.Keys() {
		if v, ok := a.storage.GetItem(k); ok {
			out[k] = v
		}
	}
	return out
}

func TestCLIModesAndNamedSaveRoundTrip(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()

	// --sandbox=SEED --save=SLOT creates a persistent named sandbox.
	app, a := startValleyWithArgs(t, []string{"--sandbox=427", "--save=named-slot"}, nsgotest.Size(900, 640))
	if a.onTitleScreen() || a.mode != modeSandbox || a.saveSlot != "named-slot" || a.params.Seed != 427 {
		t.Fatalf("cli sandbox = title:%v mode:%v slot:%q seed:%d", a.onTitleScreen(), a.mode, a.saveSlot, a.params.Seed)
	}
	if !a.saveStore.Exists("named-slot") {
		t.Fatal("named slot was not created")
	}
	bSite, _, found := findValidSites(a, false)
	if !found || !a.placeStructureSite(bSite) {
		t.Fatal("could not place a site for --save")
	}
	a.timePlaying.Set(false)
	a.timeOfDay = 0.44
	a.cam.TargetX, a.cam.Dist = -3.5, 55
	if err := a.saveSession(); err != nil {
		t.Fatalf("saveSession: %v", err)
	}
	entries := captureStorage(a)
	app.Advance(16 * time.Millisecond)
	_ = app

	// A second launch with --save=SLOT loads it directly, bypassing the title.
	_, reloaded := startValleyWithArgs(t, []string{"--save=named-slot"}, nsgotest.Storage(entries), nsgotest.Size(900, 640))
	if reloaded.onTitleScreen() {
		t.Fatal("--save did not enter the saved session directly")
	}
	if reloaded.mode != modeSandbox || reloaded.saveSlot != "named-slot" || reloaded.params.Seed != 427 {
		t.Fatalf("loaded session = mode:%v slot:%q seed:%d", reloaded.mode, reloaded.saveSlot, reloaded.params.Seed)
	}
	if len(reloaded.mapData.Structures) != 1 || len(structuresOf(reloaded.mapData, build.StructureCottage)) != 1 {
		t.Fatalf("loaded structures = %d", len(reloaded.mapData.Structures))
	}
	if reloaded.timeOfDay < 0.43 || reloaded.timeOfDay > 0.45 || reloaded.isTimePlaying() {
		t.Fatalf("loaded time = %v playing=%v", reloaded.timeOfDay, reloaded.isTimePlaying())
	}
	if reloaded.cam.TargetX != -3.5 || reloaded.cam.Dist != 55 {
		t.Fatalf("loaded camera target=%v dist=%v", reloaded.cam.TargetX, reloaded.cam.Dist)
	}

	// --game=SEED starts a new autosaved game directly in spring with time flowing.
	_, game := startValleyWithArgs(t, []string{"--game=12345"}, nsgotest.Size(900, 640))
	if game.onTitleScreen() || game.mode != modeGame || game.params.Seed != 12345 || game.saveSlot != defaultSaveSlot {
		t.Fatalf("cli game = title:%v mode:%v seed:%d slot:%q", game.onTitleScreen(), game.mode, game.params.Seed, game.saveSlot)
	}
	if game.params.Season != mapgen.SeasonSpring || !game.isTimePlaying() {
		t.Fatalf("cli game season=%d playing=%v, want spring and playing", game.params.Season, game.isTimePlaying())
	}
	if !game.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("--game did not write initial autosave")
	}

	// --game without a seed chooses a fresh nonzero seed.
	_, auto := startValleyWithArgs(t, []string{"--game"}, nsgotest.Size(900, 640))
	if auto.mode != modeGame || auto.params.Seed == 0 {
		t.Fatalf("--game seed = %d mode=%v", auto.params.Seed, auto.mode)
	}

	// --save for a missing slot falls back to the title with a notice.
	_, missing := startValleyWithArgs(t, []string{"--save=no-such-slot"}, nsgotest.Size(900, 640))
	if !missing.onTitleScreen() || missing.mapData == nil {
		t.Fatalf("missing save state title=%v map=%v", missing.onTitleScreen(), missing.mapData != nil)
	}
	if notice := missing.titleNotice.GetUntracked(); !strings.Contains(notice, "no-such-slot") {
		t.Fatalf("missing save notice = %q", notice)
	}
	if missing.mode != modeSandbox || missing.saveSlot != "" {
		t.Fatalf("missing save leaked state mode=%v slot=%q", missing.mode, missing.saveSlot)
	}
}

func TestSandboxTitleStartsDefaultSeedAndKeepsNoSave(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	if a.params.Seed != mapgen.DefaultParams().Seed {
		t.Fatalf("title sandbox seed = %d, want default %d", a.params.Seed, mapgen.DefaultParams().Seed)
	}
	if a.saveSlot != "" || len(a.storage.Keys()) > 0 && func() bool {
		for _, k := range a.storage.Keys() {
			if strings.Contains(k, saveStorePrefix) {
				return true
			}
		}
		return false
	}() {
		t.Fatalf("title sandbox should stay ephemeral: slot=%q keys=%v", a.saveSlot, a.storage.Keys())
	}
}

func TestSettingsReturnHome(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	if a.onTitleScreen() {
		t.Fatal("--game should start in the valley")
	}
	app.Press("id:open-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	app.Find("id:settings-home")
	app.Press("id:settings-home")
	app.Advance(32 * time.Millisecond)
	if !a.onTitleScreen() {
		t.Fatal("settings home button did not return to the title screen")
	}
	if app.Query("id:settings-menu") != nil {
		t.Fatal("settings modal stayed open after returning home")
	}
	app.Find("id:title-screen")
	if !a.saveStore.Exists(defaultSaveSlot) {
		t.Fatal("returning home did not preserve the autosave")
	}
	if slot, _, ok := a.continueSlot(); !ok || slot != defaultSaveSlot {
		t.Fatalf("continue slot after returning home = %q ok:%v", slot, ok)
	}
	// Opening settings from the title and choosing the home button just closes it.
	app.Press("id:title-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	app.Press("id:settings-home")
	app.Advance(32 * time.Millisecond)
	if !a.onTitleScreen() || app.Query("id:settings-menu") != nil {
		t.Fatal("settings home from title did not close settings and stay on title")
	}
}

func TestHoverStateClearsWhenLeavingTitle(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	if !a.onTitleScreen() {
		t.Fatal("expected title screen")
	}
	app.Hover("id:title-card")
	app.Advance(16 * time.Millisecond)
	if !a.isUIHovered() {
		t.Fatal("hovering the title card did not register UI hover")
	}
	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	if a.onTitleScreen() {
		t.Fatal("sandbox did not start from the title card")
	}
	if a.isUIHovered() {
		t.Fatalf("stale UI hover after leaving title: %v", a.uiHover)
	}

	// Left-drag must pan the map again.
	x0, z0 := a.cam.TargetX, a.cam.TargetZ
	app.HoverAt("id:valley-root", core.Point{X: 450, Y: 320})
	app.Advance(8 * time.Millisecond)
	app.MouseDownAt("id:valley-root", core.Point{X: 450, Y: 320}, core.MouseButtonLeft)
	app.Advance(8 * time.Millisecond)
	app.HoverAt("id:valley-root", core.Point{X: 520, Y: 360})
	app.Advance(8 * time.Millisecond)
	app.MouseUpAt("id:valley-root", core.Point{X: 520, Y: 360}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if a.cam.TargetX == x0 && a.cam.TargetZ == z0 {
		t.Fatal("map drag did not pan after closing the title screen")
	}

	// Wheel and trackpad pinch must zoom again.
	dist := a.cam.Dist
	app.Wheel("id:valley-root", core.Point{Y: 40}, core.Modifiers{})
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist <= dist {
		t.Fatalf("wheel zoom did not work after closing title: %v -> %v", dist, a.cam.Dist)
	}
	dist = a.cam.Dist
	app.Pinch("id:valley-root", 1, 1.5)
	app.Advance(16 * time.Millisecond)
	if a.cam.Dist >= dist {
		t.Fatalf("pinch zoom did not work after closing title: %v -> %v", dist, a.cam.Dist)
	}

	// Opening and closing settings from the valley must not leave hover
	// flags behind either.
	app.Press("id:open-settings")
	app.Advance(32 * time.Millisecond)
	app.Press("id:close-settings")
	app.Advance(32 * time.Millisecond)
	if a.isUIHovered() {
		t.Fatalf("stale UI hover after closing settings: %v", a.uiHover)
	}
}
