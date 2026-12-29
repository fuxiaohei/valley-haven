package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/theme/kit"
)

func TestValleyItemAssetNameKeysAreLocalized(t *testing.T) {
	b := kit.ValleyBundle()
	for _, id := range b.Items.IDs {
		asset, ok := b.Items.Asset(id)
		if !ok || asset.NameKey == "" {
			t.Fatalf("item asset %q missing metadata/name key", id)
		}
		for _, locale := range []string{"en", "zh-Hans"} {
			if got := valleyCatalog.T(locale, asset.NameKey); got == "" || got == asset.NameKey {
				t.Fatalf("missing localization string %q for %s", asset.NameKey, locale)
			}
		}
	}
}

func TestResidentPreviewControlsSwitchAssetActionAndPause(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-cat-residents")
	if app.Exists("id:preview-resident-controls") {
		t.Fatalf("resident controls shown before selecting residents")
	}
	app.Press("id:preview-cat-residents")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategoryResidents {
		t.Fatalf("preview category = %q, want residents", got)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "Resident variants") {
		t.Fatalf("resident subtitle = %q", txt)
	}
	if c := a.previewCam; c.Dist < 2.4 || c.Dist > 14 {
		t.Fatalf("resident preview camera = %+v", c)
	}
	for _, id := range []string{
		"preview-resident-controls", "preview-resident-asset-row", "preview-resident-action-row",
		"preview-asset-prev", "preview-asset-next", "preview-current-asset",
		"preview-state-prev", "preview-state-next", "preview-resident-current-action",
		"preview-state-auto", "preview-state-pause",
	} {
		app.Find("id:" + id)
	}
	if app.Exists("id:preview-sample-controls") || app.Exists("id:preview-current-action") {
		t.Fatalf("sample controls still mounted inside residents category")
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.resident-start-a") {
		t.Fatalf("default resident asset text = %q", got)
	}
	if got := app.Find("id:preview-resident-current-action").Text; got != valleyCatalog.T("en", "preview.action.idle") {
		t.Fatalf("default resident action text = %q", got)
	}
	state := a.previewAnimState()
	if state.Clip != previewClipAuto || state.Asset != "resident-start-a" || state.Paused || !state.UseSampleTime {
		t.Fatalf("default resident render state = %+v", state)
	}

	// Asset stepper changes the selected variant and rebuilds the render key.
	a.previewCam.Dist = a.previewCameraPreset().maxDist
	app.Press("id:preview-asset-next")
	app.Advance(32 * time.Millisecond)
	if got, want := a.previewCam.Dist, a.previewCameraPreset().dist; got != want {
		t.Fatalf("asset step camera distance %v, want %v", got, want)
	}
	if got := a.previewAssetValue(); got != "resident-start-b" {
		t.Fatalf("next asset = %q, want resident-start-b", got)
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.resident-start-b") {
		t.Fatalf("next asset text = %q", got)
	}
	if state := a.previewAnimState(); state.Asset != "resident-start-b" || state.Clip != previewClipAuto {
		t.Fatalf("next asset render state = %+v", state)
	}
	app.Press("id:preview-asset-prev")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "resident-start-a" {
		t.Fatalf("prev asset = %q, want resident-start-a", got)
	}

	// Action stepper: auto -> idle -> walk; labels and render clip follow.
	app.Press("id:preview-state-next")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "idle" {
		t.Fatalf("first stepped action = %q, want idle", got)
	}
	if got := app.Find("id:preview-resident-current-action").Text; got != valleyCatalog.T("en", "preview.action.idle") {
		t.Fatalf("idle action text = %q", got)
	}
	app.Press("id:preview-state-next")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "walk" {
		t.Fatalf("second stepped action = %q, want walk", got)
	}
	if got := app.Find("id:preview-resident-current-action").Text; got != valleyCatalog.T("en", "preview.action.walk") {
		t.Fatalf("walk action text = %q", got)
	}

	// Pause freezes both the UI clock and the renderer state sample time.
	app.Press("id:preview-state-pause")
	app.Advance(16 * time.Millisecond)
	if !a.previewAnimState().Paused {
		t.Fatalf("pause did not reach render state")
	}
	held := a.previewSeconds()
	app.Advance(160 * time.Millisecond)
	if got := a.previewSeconds(); got != held {
		t.Fatalf("paused preview seconds = %v, want frozen %v", got, held)
	}
	if got := a.previewAnimState().SampleTime; got != held {
		t.Fatalf("paused render sample time = %v, want %v", got, held)
	}
	app.Press("id:preview-state-pause")
	app.Advance(32 * time.Millisecond)
	if a.previewAnimState().Paused {
		t.Fatalf("resume still paused")
	}
	if got := a.previewSeconds(); got < held {
		t.Fatalf("resume preview seconds = %v, want >= %v", got, held)
	}

	// Auto resets the clock to the first clip; prev from auto wraps to the last.
	app.Press("id:preview-state-auto")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != previewClipAuto {
		t.Fatalf("auto action = %q, want auto", got)
	}
	if got := app.Find("id:preview-resident-current-action").Text; got != valleyCatalog.T("en", "preview.action.idle") {
		t.Fatalf("auto action text = %q", got)
	}
	app.Press("id:preview-state-prev")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "leave" {
		t.Fatalf("prev from auto = %q, want leave", got)
	}
	if got := app.Find("id:preview-resident-current-action").Text; got != valleyCatalog.T("en", "preview.action.leave") {
		t.Fatalf("leave action text = %q", got)
	}

	// Category switch unmounts controls and resets selections.
	app.Press("id:preview-cat-sample")
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:preview-resident-controls") {
		t.Fatalf("resident controls still mounted after leaving category")
	}
	if got := a.previewAnimState().Asset; got != "" {
		t.Fatalf("sample render state leaked resident asset %q", got)
	}
	app.Press("id:preview-cat-residents")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "resident-start-a" {
		t.Fatalf("re-entered resident asset = %q", got)
	}
	if state := a.previewAnimState(); state.Clip != previewClipAuto || state.Asset != "resident-start-a" || state.Paused {
		t.Fatalf("re-entered resident state = %+v", state)
	}
	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || a.previewPausedValue() || a.previewResidentActionValue() != previewClipAuto {
		t.Fatalf("leaving resident preview did not reset state")
	}
}
