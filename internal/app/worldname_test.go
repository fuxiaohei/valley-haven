package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/app/worldname"
)

func testWorldNameTranslationsBilingual(t *testing.T) {
	seenZh := map[string]bool{}
	seenEn := map[string]bool{}
	for _, key := range worldname.Keys() {
		zh := valleyCatalog.T("zh-Hans", "worldNames."+key)
		en := valleyCatalog.T("en", "worldNames."+key)
		if zh == "" || zh == "worldNames."+key || en == "" || en == "worldNames."+key {
			t.Fatalf("world name %q missing translation: zh=%q en=%q", key, zh, en)
		}
		if !strings.Contains(zh, "谷") {
			t.Fatalf("Chinese world name for %q = %q, want a valley name", key, zh)
		}
		if !strings.HasSuffix(en, "Vale") {
			t.Fatalf("English world name for %q = %q, want a Vale name", key, en)
		}
		if seenZh[zh] || seenEn[en] {
			t.Fatalf("duplicate localized world name %q / %q", zh, en)
		}
		seenZh[zh] = true
		seenEn[en] = true
	}
	if got := valleyCatalog.T("zh-Hans", "worldNames.morningmist"); got != "晨雾谷" {
		t.Fatalf("morningmist zh = %q, want 晨雾谷", got)
	}
	if got := valleyCatalog.T("en", "worldNames.morningmist"); got != "Morningmist Vale" {
		t.Fatalf("morningmist en = %q, want Morningmist Vale", got)
	}
}

func testNewGameNameRandomCustomAndValidation(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Find("id:new-game-name-row")
	app.Find("id:new-game-name-input")
	app.Find("id:new-game-random-name")
	if a.NewGame.Name.Key == "" || !worldname.IsPresetKey(a.NewGame.Name.Key) {
		t.Fatalf("setup did not pick a preset world name: %+v", a.NewGame.Name)
	}
	firstName := a.NewGame.Name.Key
	if got, want := app.Find("id:new-game-name-input").Text, a.displayWorldName(a.NewGame.Name); got != want {
		t.Fatalf("name field = %q, want %q", got, want)
	}
	// Preset names follow the interface locale.
	a.locale.Set("zh-Hans")
	app.Advance(16 * time.Millisecond)
	if got := a.displayWorldName(a.NewGame.Name); !strings.Contains(got, "谷") {
		t.Fatalf("Chinese preset name = %q", got)
	}
	if got := app.Find("id:new-game-name-input").Text; got != valleyCatalog.T("zh-Hans", "worldNames."+firstName) {
		t.Fatalf("localized preset name field = %q", got)
	}
	a.locale.Set("en")
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:new-game-name-input").Text; got != valleyCatalog.T("en", "worldNames."+firstName) {
		t.Fatalf("English preset name field = %q", got)
	}

	// Random name changes without touching the seed.
	seed := a.NewGame.Seed
	app.Press("id:new-game-random-name")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Name.Key == firstName || a.NewGame.Name.Key == "" {
		t.Fatalf("random name did not change: %q -> %q", firstName, a.NewGame.Name.Key)
	}
	if a.NewGame.Seed != seed {
		t.Fatalf("random name changed the seed: %d -> %d", seed, a.NewGame.Seed)
	}
	// Random seed changes without touching the name.
	nameBefore := a.NewGame.Name
	app.Press("id:new-game-random-seed")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Name != nameBefore {
		t.Fatalf("random seed changed the name: %+v -> %+v", nameBefore, a.NewGame.Name)
	}
	if got, want := app.Find("id:new-game-name-input").Text, a.displayWorldName(a.NewGame.Name); got != want {
		t.Fatalf("name field after random seed = %q, want %q", got, want)
	}

	// Empty custom names are rejected inline and keep the setup open.
	app.Clear("id:new-game-name-input")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.NameText.GetUntracked() != "" || a.NewGame.Name.Custom != "" || a.NewGame.Name.Key != "" {
		t.Fatalf("clear name state = signal:%q name:%+v", a.NewGame.NameText.GetUntracked(), a.NewGame.Name)
	}
	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	if a.loadingActive || !a.NewGame.Open.GetUntracked() {
		t.Fatal("empty name should keep the setup open")
	}
	if got := app.Find("id:new-game-error").Text; got != valleyCatalog.T("en", "newGame.nameEmpty") {
		t.Fatalf("empty name error = %q", got)
	}

	// Overlong and control-character names are rejected too.
	app.Type("id:new-game-name-input", strings.Repeat("谷", worldname.MaxRunes+1))
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:new-game-error").Text; got != valleyCatalog.T("en", "newGame.nameTooLong") {
		t.Fatalf("long name error = %q", got)
	}
	a.NewGame.SetNameText("bad\nname")
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:new-game-error").Text; got != valleyCatalog.T("en", "newGame.nameInvalid") {
		t.Fatalf("invalid name error = %q", got)
	}

	// Typing clears the inline error and allows a custom Chinese name.
	app.Clear("id:new-game-name-input")
	app.Type("id:new-game-name-input", "云间小筑")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:new-game-error") {
		t.Fatal("typing a name did not clear the inline error")
	}
	if got := a.NewGame.NameText.GetUntracked(); got != "云间小筑" {
		t.Fatalf("custom name text = %q", got)
	}
}

func testNewGameCustomNameLoadingHUDAndSave(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1000, 700))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Clear("id:new-game-name-input")
	app.Type("id:new-game-name-input", "晨雾小筑")
	app.Advance(16 * time.Millisecond)
	seed := a.NewGame.Seed
	app.Press("id:new-game-start")
	app.Advance(16 * time.Millisecond)
	if !a.loadingActive {
		t.Fatal("loading did not start with a custom world name")
	}
	if got := app.Find("id:loading-summary").Text; !strings.Contains(got, "晨雾小筑") {
		t.Fatalf("loading summary = %q, want custom name", got)
	}
	waitForNewGameStarted(t, app, a)
	if a.worldName.Custom != "晨雾小筑" || a.params.Seed != seed {
		t.Fatalf("started world = name:%+v seed:%d", a.worldName, a.params.Seed)
	}
	// Game top bar shows only the world name, not the Valleyhaven wordmark or
	// the New Game mode label.
	app.Find("id:title-bar-world-name")
	app.Find("id:brand-logo")
	logo := app.Find("id:brand-logo").Bounds()
	name := app.Find("id:title-bar-world-name").Bounds()
	if logo.Size.Width <= 0 || logo.Origin.X+logo.Size.Width > name.Origin.X {
		t.Fatalf("app logo is not shown before the world name: logo=%+v name=%+v", logo, name)
	}
	if app.Exists("id:brand-name") {
		t.Fatal("HUD title bar still shows the Valleyhaven wordmark")
	}
	if got := app.Find("id:title-bar-world-name").Text; got != "晨雾小筑" {
		t.Fatalf("HUD world name = %q, want custom name", got)
	}
	if got := app.Find("id:brand").Text; strings.Contains(got, "Valleyhaven") || strings.Contains(got, "New Game") {
		t.Fatalf("HUD brand area = %q, want only the world name", got)
	}
	// Header and save payload carry the name; returning to title shows it.
	h := a.saveHeader()
	if h.NameCustom != "晨雾小筑" || h.NameKey != "" {
		t.Fatalf("save header name = %+v", h)
	}
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	if got := app.Find("id:title-continue-sub").Text; !strings.Contains(got, "晨雾小筑") {
		t.Fatalf("title continue summary = %q, want world name", got)
	}

	// Reloading from storage restores the same custom name on the HUD.
	entries := captureStorage(a)
	_, reloaded := startValleyWithArgs(t, []string{"--save=autosave"}, nsgotest.Storage(entries), nsgotest.Size(1000, 700))
	if reloaded.worldName.Custom != "晨雾小筑" || reloaded.params.Seed != seed {
		t.Fatalf("reloaded world name = %+v seed=%d", reloaded.worldName, reloaded.params.Seed)
	}
}

func testNewGamePresetNameLocalizesInHUDAndSandboxLabel(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1000, 700))
	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	// Sandbox is not a formal world: HUD shows the app logo and the sandbox label only.
	app.Find("id:brand-logo")
	if got := app.Find("id:title-bar-world-name").Text; got != valleyCatalog.T("en", "subtitle") {
		t.Fatalf("sandbox HUD title = %q, want Sandbox", got)
	}
	if app.Exists("id:brand-name") {
		t.Fatal("sandbox HUD title bar still shows the Valleyhaven wordmark")
	}
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	key := a.NewGame.Name.Key
	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	if got, want := app.Find("id:title-bar-world-name").Text, valleyCatalog.T("en", "worldNames."+key); got != want {
		t.Fatalf("HUD preset name (en) = %q, want %q", got, want)
	}
	a.locale.Set("zh-Hans")
	app.Advance(32 * time.Millisecond)
	if got, want := app.Find("id:title-bar-world-name").Text, valleyCatalog.T("zh-Hans", "worldNames."+key); got != want {
		t.Fatalf("HUD preset name (zh) = %q, want %q", got, want)
	}
}

func testWorldNameErrorSaveSummaryAndLongHUDFit(t *testing.T) {
	disableRender(t)
	long := strings.Repeat("长", worldname.MaxRunes)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1000, 700))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Clear("id:new-game-name-input")
	app.Type("id:new-game-name-input", long)
	app.Advance(16 * time.Millisecond)
	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	for _, width := range []core.Points{1440, 1024, 768, 640, 480, 320} {
		app.Resize(width, 560)
		app.Advance(32 * time.Millisecond)
		name := app.Find("id:title-bar-world-name")
		if name.Text != long {
			t.Fatalf("width %.0f: HUD name = %q, want full name", width, name.Text)
		}
		brand := app.Find("id:brand").Bounds()
		actions := app.Find("id:title-actions").Bounds()
		if brand.Origin.X < 0 || brand.Origin.X+brand.Size.Width > actions.Origin.X+0.5 {
			t.Fatalf("width %.0f: long HUD name overlaps controls: brand=%+v actions=%+v", width, brand, actions)
		}
	}
	// Ensure the overwrite notice includes the generated world name.
	a.returnToTitle()
	app.Advance(32 * time.Millisecond)
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Find("id:new-game-overwrite")
	if got := app.Find("id:new-game-overwrite-text").Text; !strings.Contains(got, a.NewGame.CurrentNameDisplay()) {
		t.Fatalf("overwrite notice = %q, want current world name %q", got, a.NewGame.CurrentNameDisplay())
	}
}

func testOldSaveWithoutWorldNameGetsSeedFallback(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(900, 640))
	if a.worldName.Key == "" {
		t.Fatal("CLI game did not assign a fallback world name")
	}
	app.Advance(32 * time.Millisecond)
	entries := captureStorage(a)
	mutated := map[string]string{}
	stripped := false
	for k, v := range entries {
		if !strings.Contains(k, saveStorePrefix) || strings.Contains(k, ".bak.") {
			mutated[k] = v
			continue
		}
		var env map[string]json.RawMessage
		if err := json.Unmarshal([]byte(v), &env); err != nil {
			t.Fatalf("decode save envelope %q: %v", k, err)
		}
		for _, field := range []string{"header", "data"} {
			raw, ok := env[field]
			if !ok {
				continue
			}
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(raw, &obj); err != nil {
				t.Fatalf("decode %s: %v", field, err)
			}
			if _, has := obj["nameKey"]; has || true {
				if _, hasCustom := obj["nameCustom"]; hasCustom || field == "data" || field == "header" {
					delete(obj, "nameKey")
					delete(obj, "nameCustom")
					stripped = true
					next, _ := json.Marshal(obj)
					env[field] = next
				}
			}
		}
		next, _ := json.Marshal(env)
		mutated[k] = string(next)
	}
	if !stripped {
		t.Fatal("could not strip name fields from the captured save")
	}
	// Old-style header without a name still summarizes with the seed fallback.
	_, old := startValleyWithArgs(t, []string{"--save=autosave"}, nsgotest.Storage(mutated), nsgotest.Size(900, 640))
	wantName := worldname.Fallback(427).Key
	if old.mode != modeGame || old.worldName.Key != wantName || old.worldName.Custom != "" {
		t.Fatalf("migrated name = %+v (key), want %q", old.worldName, wantName)
	}
	if h := old.saveHeader(); h.NameKey != wantName {
		t.Fatalf("migrated header name = %+v, want key %q", h, wantName)
	}
}

func testNewGameFocusedInputsDoNotRemountEveryFrame(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)

	// Focus the custom-drawn seed field: idle loop ticks must not bump the
	// setup tick or replace the card's nodes, otherwise presses are lost.
	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(32 * time.Millisecond)
	if !a.NewGame.SeedFocused.GetUntracked() {
		t.Fatal("clicking seed field did not focus it")
	}
	tick := a.NewGame.Tick.GetUntracked()
	presetID := app.Find("id:new-game-preset-high").ID
	startID := app.Find("id:new-game-start").ID
	app.Advance(200 * time.Millisecond)
	if got := a.NewGame.Tick.GetUntracked(); got != tick {
		t.Fatalf("focused seed field rebuilt setup while idle: tick %d -> %d", tick, got)
	}
	if got := app.Find("id:new-game-preset-high").ID; got != presetID {
		t.Fatalf("preset button remounted while input focused: id %d -> %d", presetID, got)
	}
	if got := app.Find("id:new-game-start").ID; got != startID {
		t.Fatalf("start button remounted while input focused: id %d -> %d", startID, got)
	}
	app.Press("id:new-game-preset-high")
	app.Advance(16 * time.Millisecond)
	if a.NewGame.Preset != 2 {
		t.Fatalf("clicking preset while seed field focused failed: preset=%d", a.NewGame.Preset)
	}

	// The native world-name input must also leave the rest of the card
	// clickable and mounted while it has focus.
	app.Focus("id:new-game-name-input")
	app.Type("id:new-game-name-input", "云间小筑")
	app.Advance(32 * time.Millisecond)
	nameBefore := app.Find("id:new-game-name-input")
	randomID := app.Find("id:new-game-random-name").ID
	app.Advance(200 * time.Millisecond)
	if got := app.Find("id:new-game-random-name").ID; got != randomID {
		t.Fatalf("random name button remounted while name input focused: id %d -> %d", randomID, got)
	}
	if app.Find("id:new-game-name-input").ID != nameBefore.ID {
		t.Fatal("name input remounted while focused")
	}
	app.Press("id:new-game-random-name")
	app.Advance(32 * time.Millisecond)
	if a.NewGame.Name.Key == "" {
		t.Fatalf("random name button did not respond while name input was focused: %+v", a.NewGame.Name)
	}
}

func testNewGameSeedFieldStillTypesWhileFocused(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(16 * time.Millisecond)
	for _, d := range []string{"4", "2", "7"} {
		keyStep(app, d)
	}
	if got := app.Find("id:new-game-seed-text").Text; got != "427|" {
		t.Fatalf("seed text while typing = %q, want 427|", got)
	}
	// Pausing between keystrokes must not churn the setup card.
	tick := a.NewGame.Tick.GetUntracked()
	app.Advance(200 * time.Millisecond)
	if got := a.NewGame.Tick.GetUntracked(); got != tick {
		t.Fatalf("seed field kept bumping setup tick while idle: %d -> %d", tick, got)
	}
	keyStep(app, "enter")
	if a.NewGame.Seed != 427 || a.NewGame.SeedFocused.GetUntracked() {
		t.Fatalf("seed after Enter = %d focused=%v", a.NewGame.Seed, a.NewGame.SeedFocused.GetUntracked())
	}
}

func TestNewGameNameFlows(t *testing.T) {
	t.Run("NewGameNameRandomCustomAndValidation", testNewGameNameRandomCustomAndValidation)
	t.Run("NewGameCustomNameLoadingHUDAndSave", testNewGameCustomNameLoadingHUDAndSave)
}

func TestWorldNameLocaleAndHUD(t *testing.T) {
	t.Run("WorldNameTranslationsBilingual", testWorldNameTranslationsBilingual)
	t.Run("NewGamePresetNameLocalizesInHUDAndSandboxLabel", testNewGamePresetNameLocalizesInHUDAndSandboxLabel)
	t.Run("WorldNameErrorSaveSummaryAndLongHUDFit", testWorldNameErrorSaveSummaryAndLongHUDFit)
}

func TestWorldNameLegacyAndFocus(t *testing.T) {
	t.Run("OldSaveWithoutWorldNameGetsSeedFallback", testOldSaveWithoutWorldNameGetsSeedFallback)
	t.Run("NewGameFocusedInputsDoNotRemountEveryFrame", testNewGameFocusedInputsDoNotRemountEveryFrame)
	t.Run("NewGameSeedFieldStillTypesWhileFocused", testNewGameSeedFieldStillTypesWhileFocused)
}
