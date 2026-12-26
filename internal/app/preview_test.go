package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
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
	app.Find("id:preview-back")
	app.Find("id:preview-tabs")
	for _, cat := range []string{"mixed", "broadleaf", "conifer", "shrub", "grass", "compare"} {
		app.Find("id:preview-cat-" + cat)
	}
	app.Find("id:preview-random")
	if app.Exists("id:title-screen") {
		t.Fatal("title menu should be hidden while the asset preview is open")
	}

	// Category tabs swap the diorama and keep the preview open.
	app.Press("id:preview-cat-conifer")
	app.Advance(32 * time.Millisecond)
	if got := a.currentPreviewCategory(); got != "conifer" {
		t.Fatalf("preview category = %q, want conifer", got)
	}
	app.Press("id:preview-cat-shrub")
	app.Advance(32 * time.Millisecond)
	if got := a.currentPreviewCategory(); got != "shrub" {
		t.Fatalf("preview category = %q, want shrub", got)
	}
	app.Press("id:preview-cat-compare")
	app.Advance(32 * time.Millisecond)
	if got := a.currentPreviewCategory(); got != "compare" {
		t.Fatalf("preview category = %q, want compare", got)
	}
	if a.previewCam.Yaw != 0 {
		t.Fatalf("compare preview yaw = %v, want frontal comparison", a.previewCam.Yaw)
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
	if c == nil || c.Dist < 16 || c.Dist > 120 {
		t.Fatalf("mixed preview camera = %+v", c)
	}
	// Drawing input must not let the user pan away from the diorama or zoom
	// through it; the same clamp runs after every orbit/pan/zoom.
	c.TargetX, c.TargetZ, c.Dist, c.Pitch = 999, -999, 2, 3
	a.clampPreviewCamera()
	if c.TargetX < -26 || c.TargetX > 26 || c.TargetZ < -11 || c.TargetZ > 11 ||
		c.Dist < 16 || c.Dist > 120 || c.Pitch < 0.42 || c.Pitch > 1.32 {
		t.Fatalf("clamped mixed preview camera = %+v", c)
	}
	// Close-up categories relax the orbit distance floor so shrubs and grass
	// can be inspected, while still keeping their own bounds.
	a.setPreviewCategory("grass")
	if c.Dist < 3.5 || c.Dist > 28 {
		t.Fatalf("grass preview camera dist = %v, want within [3.5,28]", c.Dist)
	}
	c.TargetX, c.TargetZ, c.Dist = 999, 999, 99
	a.clampPreviewCamera()
	if c.TargetX < -13 || c.TargetX > 13 || c.TargetZ < -4 || c.TargetZ > 4 || c.Dist > 28 {
		t.Fatalf("clamped grass preview camera = %+v", c)
	}
	// Close-up zoom must respect the preview distance range, not the game's
	// 28 m minimum (ZoomScale used by wheel/pinch routes through the same limit).
	a.setPreviewCategory("grass")
	c.ZoomScale(100)
	if c.Dist < 3.5 || c.Dist > 28 {
		t.Fatalf("grass zoomed-in camera dist = %v, want within [3.5,28]", c.Dist)
	}
	c.ZoomScale(0.001)
	if c.Dist > 28 {
		t.Fatalf("grass zoomed-out camera dist = %v, want <=28", c.Dist)
	}
	a.setPreviewCategory("shrub")
	if c.Dist < 7 || c.Dist > 45 {
		t.Fatalf("shrub preview camera dist = %v, want within [7,45]", c.Dist)
	}
}
