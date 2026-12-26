package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
)

func TestTitleAssetPreviewOpensAndReturns(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	if !a.onTitleScreen() || a.previewActive() {
		t.Fatalf("initial title/preview = %v/%v", a.onTitleScreen(), a.previewActive())
	}
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	if !a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("preview state = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	app.Find("id:preview-screen")
	app.Find("id:preview-title")
	app.Find("id:choose-season")
	app.Find("id:open-settings")
	for _, id := range []string{"fps-stat", "stats", "toggle-time-play", "help"} {
		if app.Exists("id:" + id) {
			t.Fatalf("preview top bar should not show game control %q", id)
		}
	}
	app.Find("id:preview-back")
	app.Find("id:preview-tabs")
	app.Find("id:preview-cat-mixed")
	app.Find("id:preview-cat-cottage")
	for _, cat := range []string{"broadleaf", "conifer", "shrub", "grass", "compare"} {
		if app.Exists("id:preview-cat-" + cat) {
			t.Fatalf("removed category tab %q is still shown", cat)
		}
	}
	app.Find("id:preview-random")
	if app.Exists("id:title-screen") {
		t.Fatal("title menu should be hidden while the asset preview is open")
	}

	if a.previewCam.Yaw != 0 {
		t.Fatalf("preview yaw = %v, want frontal view", a.previewCam.Yaw)
	}
	app.Find("id:preview-hint")
	// Shuffle advances the seed used for every randomized individual.
	seedBefore := a.previewSeed
	app.Press("id:preview-random")
	app.Advance(32 * time.Millisecond)
	if a.previewSeed != seedBefore+1 {
		t.Fatalf("preview seed = %d, want %d", a.previewSeed, seedBefore+1)
	}
	if !a.previewActive() {
		t.Fatal("shuffle closed the asset preview")
	}

	// Second tab shows the in-game cottage yard; its camera uses the cottage
	// framing and Shuffle still advances the seed.
	app.Press("id:preview-cat-cottage")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategoryCottage {
		t.Fatalf("preview category = %q, want cottage", got)
	}
	if c := a.previewCam; c.Dist < 9 || c.Dist > 75 {
		t.Fatalf("cottage preview camera dist = %v, want within [9,75]", c.Dist)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "Cottages") {
		t.Fatalf("cottage subtitle = %q", txt)
	}
	seedBefore = a.previewSeed
	app.Press("id:preview-random")
	app.Advance(32 * time.Millisecond)
	if a.previewSeed != seedBefore+1 {
		t.Fatalf("cottage shuffle seed = %d, want %d", a.previewSeed, seedBefore+1)
	}
	app.Press("id:preview-cat-mixed")
	app.Advance(32 * time.Millisecond)

	// Season picker uses the game HUD's season list and switches the preview
	// palette without leaving the preview screen.
	app.Press("id:choose-season")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-season-panel")
	app.Press("id:season-deep-winter")
	app.Advance(32 * time.Millisecond)
	if got := a.previewSeasonValue(); got != mapgen.SeasonDeepWinter {
		t.Fatalf("preview season = %d, want deep winter", got)
	}
	if txt := app.Find("id:preview-season-label").Text; !strings.Contains(txt, "Deep Winter") {
		t.Fatalf("top-bar season label = %q, want updated Deep Winter label", txt)
	}
	if app.Exists("id:preview-season-panel") {
		t.Fatal("season panel should close after choosing a season")
	}
	// Esc closes the season popover before leaving the preview.
	app.Press("id:choose-season")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-season-panel")
	keyStep(app, "escape")
	app.Advance(32 * time.Millisecond)
	if !a.previewActive() || a.previewSeasonOpen.GetUntracked() {
		t.Fatalf("escape on season panel closed the preview or left panel open")
	}

	// Settings button opens the normal settings overlay above the preview.
	app.Press("id:open-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	app.Press("id:close-settings")
	app.Advance(32 * time.Millisecond)
	if !a.previewActive() {
		t.Fatal("closing settings left the asset preview")
	}

	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("after back = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	app.Find("id:title-screen")

	// Escape closes the preview like the other title overlays.
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("after escape = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	app.Find("id:title-screen")
}

func TestPreviewCameraResetIsClamped(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	_, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	a.openAssetsPreview()
	c := a.previewCam
	if c == nil || c.Dist < 16 || c.Dist > 110 {
		t.Fatalf("mixed preview camera = %+v", c)
	}
	// Drawing input must not let the user pan away from the diorama or zoom
	// through it; the same clamp runs after every orbit/pan/zoom.
	c.TargetX, c.TargetZ, c.Dist, c.Pitch = 999, -999, 2, 3
	a.clampPreviewCamera()
	if c.TargetX < -12 || c.TargetX > 12 || c.TargetZ < -8 || c.TargetZ > 8 ||
		c.Dist < 16 || c.Dist > 110 || c.Pitch < 0.42 || c.Pitch > 1.32 {
		t.Fatalf("clamped mixed preview camera = %+v", c)
	}
	// Zoom must respect the preview distance range, not the game's 28 m
	// minimum (ZoomScale used by wheel/pinch routes through the same limit).
	c.ZoomScale(100)
	if c.Dist < 16 || c.Dist > 110 {
		t.Fatalf("zoomed-in preview camera dist = %v, want within [16,110]", c.Dist)
	}
	c.ZoomScale(0.001)
	if c.Dist > 110 {
		t.Fatalf("zoomed-out preview camera dist = %v, want <=110", c.Dist)
	}
	// The cottage tab has its own closer framing and pan bounds.
	a.setPreviewCategory(previewCategoryCottage)
	if c.Dist < 9 || c.Dist > 75 {
		t.Fatalf("cottage preview camera dist = %v, want within [9,75]", c.Dist)
	}
	c.TargetX, c.TargetZ, c.Dist = 999, -999, 2
	a.clampPreviewCamera()
	if c.TargetX < -9 || c.TargetX > 9 || c.TargetZ < -7 || c.TargetZ > 7 || c.Dist < 9 || c.Dist > 75 {
		t.Fatalf("clamped cottage preview camera = %+v", c)
	}
}
