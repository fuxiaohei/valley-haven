package app

import (
	"bytes"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/proof"
	"valleyhaven/internal/ui"
)

func testSwitchThemeRebuildsSameWorld(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(640, 480))
	seed := a.params.Seed
	rev := a.mapRev
	heights := append([]float32(nil), a.mapData.Heights...)
	treeCount := len(a.mapData.Trees)
	tuftCount := len(a.mapData.Tufts)
	albedo := append([]byte(nil), a.mapData.Albedo...)

	if err := a.switchTheme(theme.Proof); err != nil {
		t.Fatal(err)
	}
	if a.themeID != theme.Proof {
		t.Fatalf("theme = %q", a.themeID)
	}
	if a.mapData == nil || a.mapRev <= rev {
		t.Fatal("theme switch did not install a new map revision")
	}
	if a.params.Seed != seed || a.mapData.Params.Seed != seed {
		t.Fatal("theme switch changed the world seed")
	}
	if !slices.Equal(a.mapData.Heights, heights) || len(a.mapData.Trees) != treeCount || len(a.mapData.Tufts) != tuftCount {
		t.Fatal("theme switch changed generated geometry")
	}
	if bytes.Equal(a.mapData.Albedo, albedo) {
		t.Fatal("proof theme produced the valley albedo")
	}
	if got, _ := a.storage.GetItem(themeStorageKey); got != string(theme.Proof) {
		t.Fatalf("stored theme = %q", got)
	}
}

func testSwitchThemeBackRestoresValley(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(640, 480))
	baseline := append([]byte(nil), a.mapData.Albedo...)
	hash := a.mapData.PaletteHash
	if err := a.switchTheme(theme.Proof); err != nil {
		t.Fatal(err)
	}
	if err := a.switchTheme(theme.Valley); err != nil {
		t.Fatal(err)
	}
	if a.themeID != theme.Valley || a.mapData.PaletteHash != hash {
		t.Fatal("switch back did not restore valley")
	}
	if !bytes.Equal(a.mapData.Albedo, baseline) {
		t.Fatal("switch back did not restore the original albedo")
	}
	if got, _ := a.storage.GetItem(themeStorageKey); got != string(theme.Valley) {
		t.Fatalf("stored theme = %q", got)
	}
}

func testStoredThemeLoadsAtStartup(t *testing.T) {
	disableRender(t)
	saved := nsgotest.Storage(map[string]string{themeStorageKey: string(theme.Proof)})

	t.Run("ordinary launch ignores development theme", func(t *testing.T) {
		_, a := startValley(t, nsgotest.Size(640, 480), saved)
		if a.themeID != theme.Valley {
			t.Fatalf("startup theme = %q, want valley", a.themeID)
		}
		if a.mapData.PaletteHash != theme.ValleyPalette().Hash() {
			t.Fatal("ordinary launch did not use the valley palette")
		}
	})
	t.Run("development mode loads development theme", func(t *testing.T) {
		t.Setenv("VALLEYHAVEN_THEME_DEV", "1")
		_, a := startValley(t, nsgotest.Size(640, 480), saved)
		if a.themeID != theme.Proof {
			t.Fatalf("startup theme = %q, want proof", a.themeID)
		}
		if a.mapData.PaletteHash != proof.Bundle().Palette.Hash() {
			t.Fatal("startup map was not repainted with the stored theme")
		}
	})
}

func testThemeEnvLocksSwitch(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_THEME", string(theme.Proof))
	_, a := startValley(t, nsgotest.Size(640, 480))
	if a.themeID != theme.Proof || !a.themeEnvLocked {
		t.Fatalf("env theme = %q locked=%v", a.themeID, a.themeEnvLocked)
	}
	if err := a.switchTheme(theme.Valley); err == nil {
		t.Fatal("env-locked theme switch succeeded")
	}
	if a.themeID != theme.Proof {
		t.Fatal("failed locked switch changed theme")
	}
}

func testThemeNameKeysExist(t *testing.T) {
	for _, key := range []string{"theme.valley", "theme.proof", "settings.theme", "settings.theme.hint"} {
		for _, locale := range []string{"en", "zh-Hans"} {
			if got := valleyCatalog.T(locale, key); got == key || got == "" {
				t.Fatalf("missing localization string %q for %s", key, locale)
			}
		}
	}
}

func testSettingsThemeRowAppearsInDevMode(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_THEME_DEV", "1")
	app, a := startValley(t, nsgotest.Size(1200, 760))
	openTestSettings(t, app)
	app.Press("id:settings-tab-5")
	app.Advance(16 * time.Millisecond)
	app.Find("id:settings-theme-valley")
	app.Find("id:settings-theme-proof")
	app.Press("id:settings-theme-proof")
	app.Advance(16 * time.Millisecond)
	if a.themeSwitching == nil {
		t.Fatal("settings click did not start the background theme switch")
	}
	waitTheme(t, app, a, theme.Proof)
	if a.themeID != theme.Proof {
		t.Fatalf("theme after settings click = %q, want proof", a.themeID)
	}
}

func waitTheme(t *testing.T, app *nsgotest.App, a *valleyApp, want theme.ID) {
	t.Helper()
	started := time.Now()
	deadline := started.Add(10 * time.Second)
	steps := 0
	for time.Now().Before(deadline) {
		if a.themeID == want && a.themeSwitching == nil {
			t.Logf("[timing] waitTheme want=%s steps=%d elapsed=%s", want, steps, time.Since(started).Round(time.Millisecond))
			return
		}
		app.Advance(16 * time.Millisecond)
		time.Sleep(10 * time.Millisecond)
		steps++
	}
	t.Fatalf("theme %q did not finish after %s/%d steps; current %q pending=%v", want, time.Since(started).Round(time.Millisecond), steps, a.themeID, a.themeSwitching != nil)
}

func testAsyncThemeSwitchCancelsAndReplaces(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(640, 480))
	if err := a.startThemeSwitch(theme.Proof); err != nil {
		t.Fatal(err)
	}
	if a.themeSwitching == nil {
		t.Fatal("async switch did not enter the pending state")
	}
	a.cancelThemeSwitch()
	if a.themeSwitching != nil {
		t.Fatal("cancel did not clear pending state")
	}
	app.Advance(16 * time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	if a.themeID != theme.Valley {
		t.Fatalf("cancelled switch changed theme to %q", a.themeID)
	}
	if err := a.startThemeSwitch(theme.Proof); err != nil {
		t.Fatal(err)
	}
	waitTheme(t, app, a, theme.Proof)
}

func testThemeRowHiddenInPlayerMode(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(1200, 760))
	openTestSettings(t, app)
	app.Press("id:settings-tab-5")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:settings-theme-valley") || app.Exists("id:settings-theme-proof") {
		t.Fatal("theme row is visible without a development theme")
	}
	if a.themeID != theme.Valley {
		t.Fatalf("default theme = %q", a.themeID)
	}
}

func testSwitchThemeAppliesUISkin(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(640, 480))
	if ui.Accent != theme.ValleyUISkin().Accent || ui.Paper != theme.ValleyUISkin().Paper {
		t.Fatal("startup UI skin is not valley")
	}
	if err := a.switchTheme(theme.Proof); err != nil {
		t.Fatal(err)
	}
	want := proof.Bundle().UI
	if ui.Accent != want.Accent || ui.Paper != want.Paper || ui.SettingPanel != want.SettingPanel || ui.NGTitle != want.NGTitle {
		t.Fatalf("proof UI skin not applied: accent=%#x paper=%#x", ui.Accent, ui.Paper)
	}
	if err := a.switchTheme(theme.Valley); err != nil {
		t.Fatal(err)
	}
	if ui.Accent != theme.ValleyUISkin().Accent {
		t.Fatal("UI skin did not restore valley after switch back")
	}
}

func testAsyncThemePersistFailureClearsLoadingAndAllowsRetry(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(640, 480))
	oldMap, oldTheme := a.mapData, a.themeID
	tickBefore := a.mapTick.GetUntracked()
	themePersistFailure = func(theme.ID) error { return errors.New("disk full") }
	defer func() { themePersistFailure = nil }()

	if err := a.startThemeSwitch(theme.Proof); err != nil {
		t.Fatal(err)
	}
	waitStarted := time.Now()
	deadline := waitStarted.Add(10 * time.Second)
	for time.Now().Before(deadline) && (a.themeSwitching != nil || !a.themeSwitchFailed) {
		app.Advance(16 * time.Millisecond)
		time.Sleep(10 * time.Millisecond)
	}
	t.Logf("[timing] theme failure wait=%s", time.Since(waitStarted).Round(time.Millisecond))
	if a.themeSwitching != nil || !a.themeSwitchFailed {
		t.Fatalf("async failure state: switching=%v failed=%v", a.themeSwitching != nil, a.themeSwitchFailed)
	}
	if a.themeID != oldTheme || a.mapData != oldMap || ui.Accent != theme.ValleyUISkin().Accent {
		t.Fatal("failed async switch changed the committed world or UI")
	}
	if got, _ := a.storage.GetItem(themeStorageKey); got != "" {
		t.Fatalf("failed async switch wrote theme %q", got)
	}
	if a.mapTick.GetUntracked() <= tickBefore {
		t.Fatal("failure did not bump the map/view signal")
	}
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:theme-switch-overlay") {
		t.Fatal("blocking loading overlay is still visible after failure")
	}
	if !app.Exists("id:theme-switch-failure") {
		t.Fatal("failure notice is missing")
	}
	keyStep(app, "escape")
	if a.themeSwitchFailed || app.Exists("id:theme-switch-failure") {
		t.Fatal("failure notice did not dismiss on Escape")
	}

	themePersistFailure = nil
	if err := a.startThemeSwitch(theme.Proof); err != nil {
		t.Fatal(err)
	}
	waitTheme(t, app, a, theme.Proof)
}

func testThemeSwitchBlockedDuringSeasonChange(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(640, 480))
	origSeason := a.params.Season
	other := mapgen.SeasonSummer
	if other == origSeason {
		other = mapgen.SeasonSpring
	}
	origMap, origTheme := a.mapData, a.themeID
	app.Post(func() { a.Gen.SwitchSeason(other) })
	app.Advance(16 * time.Millisecond)
	if !a.Gen.SeasonPending || a.params.Season != other {
		t.Fatalf("season fixture not pending: pending=%v params=%d", a.Gen.SeasonPending, a.params.Season)
	}
	if err := a.startThemeSwitch(theme.Proof); err == nil {
		t.Fatal("theme switch started during a pending season change")
	}
	if a.themeSwitching != nil || a.themeID != origTheme || a.mapData != origMap || !a.Gen.SeasonPending || a.params.Season != other {
		t.Fatal("blocked theme switch disturbed the pending season change")
	}
	app.Post(func() { a.Gen.SwitchSeason(origSeason) })
	app.Advance(16 * time.Millisecond)
	if a.params.Season != origSeason {
		t.Fatalf("season after cancel = %d, want %d", a.params.Season, origSeason)
	}
}

func testThemeSwitchBlockedByPreviewPaintAndParamMismatch(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(640, 480))
	a.Gen.PreviewDirty = true
	if err := a.startThemeSwitch(theme.Proof); err == nil {
		t.Fatal("theme switch started while a terrain preview was dirty")
	}
	a.Gen.PreviewDirty = false
	a.Place.PaintActive = true
	if err := a.startThemeSwitch(theme.Proof); err == nil {
		t.Fatal("theme switch started during a brush stroke")
	}
	a.Place.PaintActive = false
	old := a.params.MountainHeight
	a.setParam(func(p *mapgen.Params) { p.MountainHeight = old + 1 })
	if err := a.startThemeSwitch(theme.Proof); err == nil {
		t.Fatal("theme switch started while params and the live map differed")
	}
	a.setParam(func(p *mapgen.Params) { p.MountainHeight = old })
	if a.themeSwitching != nil {
		t.Fatal("blocked theme switch left pending state")
	}
}

func testThemePrepareFailureBeforePersistKeepsCommitedTheme(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(640, 480))
	oldMap, oldRev, oldTheme := a.mapData, a.mapRev, a.themeID
	themePrepareFailure = func() error { return errors.New("candidate resource upload failed") }
	if err := a.switchTheme(theme.Proof); err == nil {
		t.Fatal("switch succeeded despite candidate preparation failure")
	}
	themePrepareFailure = nil
	if a.themeID != oldTheme || a.mapData != oldMap || a.mapRev != oldRev {
		t.Fatal("prepare failure changed the committed theme or map")
	}
	if got, _ := a.storage.GetItem(themeStorageKey); got != "" {
		t.Fatalf("prepare failure persisted theme %q", got)
	}
	if err := a.switchTheme(theme.Proof); err != nil {
		t.Fatalf("retry after prepare failure: %v", err)
	}
	if a.themeID != theme.Proof {
		t.Fatalf("theme after retry = %q", a.themeID)
	}
}

func TestThemeSwitchAndStartupFlows(t *testing.T) {
	t.Run("SwitchThemeRebuildsSameWorld", testSwitchThemeRebuildsSameWorld)
	t.Run("SwitchThemeBackRestoresValley", testSwitchThemeBackRestoresValley)
	t.Run("StoredThemeLoadsAtStartup", testStoredThemeLoadsAtStartup)
	t.Run("ThemeEnvLocksSwitch", testThemeEnvLocksSwitch)
	t.Run("SwitchThemeAppliesUISkin", testSwitchThemeAppliesUISkin)
}

func TestThemeSettingsAndKeys(t *testing.T) {
	t.Run("ThemeNameKeysExist", testThemeNameKeysExist)
	t.Run("SettingsThemeRowAppearsInDevMode", testSettingsThemeRowAppearsInDevMode)
	t.Run("ThemeRowHiddenInPlayerMode", testThemeRowHiddenInPlayerMode)
}

func TestThemeAsyncAndFailurePaths(t *testing.T) {
	t.Run("AsyncThemeSwitchCancelsAndReplaces", testAsyncThemeSwitchCancelsAndReplaces)
	t.Run("AsyncThemePersistFailureClearsLoadingAndAllowsRetry", testAsyncThemePersistFailureClearsLoadingAndAllowsRetry)
	t.Run("ThemePrepareFailureBeforePersistKeepsCommitedTheme", testThemePrepareFailureBeforePersistKeepsCommitedTheme)
}

func TestThemeSwitchBlockGuards(t *testing.T) {
	t.Run("ThemeSwitchBlockedDuringSeasonChange", testThemeSwitchBlockedDuringSeasonChange)
	t.Run("ThemeSwitchBlockedByPreviewPaintAndParamMismatch", testThemeSwitchBlockedByPreviewPaintAndParamMismatch)
}
