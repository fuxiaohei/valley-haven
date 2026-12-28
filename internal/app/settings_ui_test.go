package app

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"valleyhaven/internal/app/settings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func openTestSettings(t *testing.T, app *nsgotest.App) {
	t.Helper()
	app.Press("id:open-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	app.Find("id:settings-card")
}

func testSettingsScreenLayoutAndTabs(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(1200, 760))
	openTestSettings(t, app)

	for _, id := range []string{
		"settings-badge", "settings-title", "settings-subtitle", "settings-tabs",
		"settings-sidebar-header-disabled", "settings-panel", "settings-panel-title",
		"settings-apply", "settings-save", "settings-back", "settings-home", "close-settings",
	} {
		if id == "settings-sidebar-header-disabled" {
			if app.Exists("id:" + id) {
				t.Fatalf("unexpected preview/legacy element %s", id)
			}
			continue
		}
		app.Find("id:" + id)
	}
	card := app.Find("id:settings-card").Bounds()
	if card.Origin.X < 0 || card.Origin.Y < 0 || card.Origin.X+card.Size.Width > 1200 || card.Origin.Y+card.Size.Height > 760 {
		t.Fatalf("settings card does not fit 1200x760: %+v", card)
	}
	if app.Find("id:settings-title").Text != a.t("settings.title") {
		t.Fatalf("settings title = %q", app.Find("id:settings-title").Text)
	}
	if a.Settings.Tab != settings.TabAudio || app.Find("id:settings-panel-title").Text != a.t("settings.tab.audio") {
		t.Fatalf("default settings tab = %d title=%q", a.Settings.Tab, app.Find("id:settings-panel-title").Text)
	}

	tabs := []struct {
		tab settings.Tab
		id  string
	}{
		{settings.TabAudio, "settings-audio-mute"},
		{settings.TabVideo, "settings-row-settings-video-window"},
		{settings.TabControls, "settings-binding-" + actionRegenerate},
		{settings.TabLanguage, "settings-language-system"},
		{settings.TabAccessibility, "settings-a11y-captions"},
		{settings.TabOther, "settings-reset"},
	}
	for _, tc := range tabs {
		app.Press(fmt.Sprintf("id:settings-tab-%d", tc.tab))
		app.Advance(16 * time.Millisecond)
		if a.Settings.Tab != tc.tab {
			t.Fatalf("clicking tab %d left active tab %d", tc.tab, a.Settings.Tab)
		}
		if got, want := app.Find("id:settings-panel-title").Text, a.t(settings.Tabs[tc.tab].Key); got != want {
			t.Fatalf("tab %d title = %q, want %q", tc.tab, got, want)
		}
		app.Find("id:" + tc.id)
		// The home/close actions stay available on every page.
		app.Find("id:settings-home")
		app.Find("id:close-settings")
	}

	// Bracket keys cycle tabs and Escape closes the panel.
	app.Press("id:settings-tab-0")
	app.Advance(16 * time.Millisecond)
	keyStep(app, "]")
	if a.Settings.Tab != settings.TabVideo {
		t.Fatalf("] left active tab %d, want video", a.Settings.Tab)
	}
	keyStep(app, "[")
	if a.Settings.Tab != settings.TabAudio {
		t.Fatalf("[ left active tab %d, want audio", a.Settings.Tab)
	}
	keyStep(app, "escape")
	if app.Exists("id:settings-menu") {
		t.Fatal("Escape did not close the settings panel")
	}
}

func testSettingsPanelControlsPersistAndReset(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(1280, 800))
	openTestSettings(t, app)

	// Toggle setting persists immediately.
	app.Press("id:settings-audio-mute")
	app.Advance(16 * time.Millisecond)
	if !a.Settings.Menu.Settings().Audio.Muted {
		t.Fatal("mute toggle did not update settings")
	}
	loaded, err := a.Settings.Store.Load()
	if err != nil || !loaded.Audio.Muted {
		t.Fatalf("mute toggle not persisted: err=%v muted=%v", err, loaded.Audio.Muted)
	}
	app.Press("id:settings-audio-mute")
	app.Advance(16 * time.Millisecond)
	if a.Settings.Menu.Settings().Audio.Muted {
		t.Fatal("second mute toggle did not unmute")
	}

	// Slider click updates the value, label and store without remounting mid-press.
	app.PressAt("id:settings-slider-track-master", core.Point{X: 80, Y: 11})
	app.Advance(16 * time.Millisecond)
	master := a.Settings.Menu.Settings().Audio.Master
	if master <= 0 || master >= 1 {
		t.Fatalf("master slider value after track click = %v, want between 0 and 1", master)
	}
	if got := app.Find("id:settings-slider-value-master").Text; got == "100%" || got == "0%" {
		t.Fatalf("master slider readout did not update: %q", got)
	}
	loaded, _ = a.Settings.Store.Load()
	if loaded.Audio.Master != master {
		t.Fatalf("slider value not persisted: store=%v menu=%v", loaded.Audio.Master, master)
	}

	// Display choices work.
	app.Press("id:settings-tab-1")
	app.Advance(16 * time.Millisecond)
	app.Press("id:settings-video-quality-high")
	app.Advance(16 * time.Millisecond)
	if got := a.Settings.Menu.Settings().Display.Quality; got != "high" {
		t.Fatalf("quality choice = %q, want high", got)
	}
	app.Press("id:settings-video-scale-fill")
	app.Advance(16 * time.Millisecond)
	if got := a.Settings.Menu.Settings().Display.ScaleMode; got != "fill" {
		t.Fatalf("scale mode = %q, want fill", got)
	}
	app.Press("id:settings-video-framecap-60")
	app.Advance(16 * time.Millisecond)
	if got := a.Settings.Menu.Settings().Display.FrameCap; got != 60 {
		t.Fatalf("frame cap = %d, want 60", got)
	}

	// Controls: click an action then press a key to rebind it.
	app.Press("id:settings-tab-2")
	app.Advance(16 * time.Millisecond)
	app.Press("id:settings-binding-" + actionRegenerate)
	app.Advance(16 * time.Millisecond)
	if got := a.Settings.Menu.CapturingAction(); got != actionRegenerate {
		t.Fatalf("capturing action = %q, want %q", got, actionRegenerate)
	}
	keyStep(app, "t")
	if got := a.Settings.Menu.Settings().Bindings[actionRegenerate]; len(got) == 0 || !strings.Contains(strings.Join(got, ","), "key:t") {
		t.Fatalf("regenerate bindings after capture = %v, want key:t", got)
	}

	// Language switching rebuilds the labels in place.
	app.Press("id:settings-tab-3")
	app.Advance(16 * time.Millisecond)
	app.Press("id:settings-language-zh-Hans")
	app.Advance(32 * time.Millisecond)
	if got := a.locale.GetUntracked(); got != "zh-Hans" {
		t.Fatalf("locale after switching to Chinese = %q", got)
	}
	if got := app.Find("id:settings-title").Text; got != "设置" {
		t.Fatalf("settings title after locale switch = %q, want 设置", got)
	}
	app.Press("id:settings-language-en")
	app.Advance(32 * time.Millisecond)
	if got := app.Find("id:settings-title").Text; got != "Settings" {
		t.Fatalf("settings title after switching to English = %q", got)
	}

	// Accessibility toggles and choices.
	app.Press("id:settings-tab-4")
	app.Advance(16 * time.Millisecond)
	app.Press("id:settings-a11y-high-contrast")
	app.Advance(16 * time.Millisecond)
	if !a.Settings.Menu.Settings().Accessibility.HighContrast {
		t.Fatal("high contrast toggle did not update")
	}
	app.Press("id:settings-a11y-high-contrast")
	app.Advance(16 * time.Millisecond)
	if a.Settings.Menu.Settings().Accessibility.HighContrast {
		t.Fatal("high contrast toggle did not turn off")
	}
	app.Press("id:settings-a11y-size-large")
	app.Advance(16 * time.Millisecond)
	if got := a.Settings.Menu.Settings().Accessibility.Caption.Size; got != "large" {
		t.Fatalf("caption size = %q, want large", got)
	}

	// Explicit apply/save statuses and reset defaults on the Other page.
	app.Press("id:settings-save")
	app.Advance(16 * time.Millisecond)
	if got, want := app.Find("id:settings-status").Text, a.t("settings.status.saved"); got != want {
		t.Fatalf("save status = %q, want %q", got, want)
	}
	app.Press("id:settings-apply")
	app.Advance(16 * time.Millisecond)
	if got, want := app.Find("id:settings-status").Text, a.t("settings.status.applied"); got != want {
		t.Fatalf("apply status = %q, want %q", got, want)
	}
	app.Press("id:settings-tab-5")
	app.Advance(16 * time.Millisecond)
	app.Find("id:settings-game-info")
	app.Find("id:settings-about-version")
	app.Press("id:settings-reset")
	app.Advance(32 * time.Millisecond)
	reset := a.Settings.Menu.Settings()
	if reset.Audio.Master != 1 || reset.Display.Quality != "auto" || reset.Display.FrameCap != 0 || reset.Accessibility.Caption.Size != "medium" {
		t.Fatalf("settings reset did not restore defaults: audio=%+v display=%+v caption=%+v", reset.Audio, reset.Display, reset.Accessibility.Caption)
	}
	if got, want := app.Find("id:settings-status").Text, a.t("settings.status.reset"); got != want {
		t.Fatalf("reset status = %q, want %q", got, want)
	}

	// Closing and reopening keeps the saved settings page reachable.
	app.Press("id:close-settings")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:settings-menu") {
		t.Fatal("close button did not dismiss the redesigned settings")
	}
}

func testSettingsScreenSmallWindowAndScrolling(t *testing.T) {
	disableRender(t)
	app, _ := startValley(t, nsgotest.Size(640, 480))
	openTestSettings(t, app)
	card := app.Find("id:settings-card").Bounds()
	if card.Size.Width >= 640 || card.Size.Height >= 480 {
		t.Fatalf("small-window settings card is not inset: %+v", card)
	}
	if card.Origin.X < 0 || card.Origin.Y < 0 || card.Origin.X+card.Size.Width > 640 || card.Origin.Y+card.Size.Height > 480 {
		t.Fatalf("small-window settings card overflows: %+v", card)
	}
	app.Find("id:settings-tab-0")
	app.Find("id:settings-apply")
	app.Find("id:settings-save")
	app.Find("id:settings-back")
	app.Find("id:close-settings")
	app.Press("id:settings-tab-4")
	app.Advance(16 * time.Millisecond)
	app.Find("id:settings-a11y-captions")
	app.Press("id:close-settings")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:settings-menu") {
		t.Fatal("small-window close button did not work")
	}

	// At normal size the long Accessibility/Controls pages scroll to their
	// lower rows and remain interactive.
	app2, _ := startValley(t, nsgotest.Size(1280, 720))
	openTestSettings(t, app2)
	app2.Press("id:settings-tab-4")
	app2.Advance(16 * time.Millisecond)
	app2.Find("id:settings-scroll")
	app2.Scroll("id:settings-scroll", 400)
	app2.Advance(32 * time.Millisecond)
	app2.Find("id:settings-row-colorblind-severity")
}

func TestSettingsScreenFlows(t *testing.T) {
	t.Run("SettingsScreenLayoutAndTabs", testSettingsScreenLayoutAndTabs)
	t.Run("SettingsPanelControlsPersistAndReset", testSettingsPanelControlsPersistAndReset)
	t.Run("SettingsScreenSmallWindowAndScrolling", testSettingsScreenSmallWindowAndScrolling)
}
