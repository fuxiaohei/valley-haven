package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/theme/kit"
)

func TestValleyLivestockNameKeysAreLocalized(t *testing.T) {
	b := kit.ValleyBundle()
	for _, id := range []string{"animal-cow", "animal-beef", "animal-sheep", "animal-pig", "animal-chicken", "animal-rooster"} {
		model, ok := b.Characters.Find(id)
		if !ok || model == nil {
			t.Fatalf("ValleyBundle missing livestock %q", id)
		}
		if model.NameKey != "preview.asset."+id || model.PreviewGroup != "livestock" {
			t.Fatalf("livestock %q metadata = %q/%q", id, model.NameKey, model.PreviewGroup)
		}
		for _, locale := range []string{"en", "zh-Hans"} {
			if got := valleyCatalog.T(locale, model.NameKey); got == "" || got == model.NameKey {
				t.Fatalf("missing localization string %q for %s", model.NameKey, locale)
			}
		}
	}
	for _, clip := range []animation.ClipID{character.ClipGraze, character.ClipPeck, character.ClipStartle, character.ClipRest} {
		key := "preview.action." + string(clip)
		for _, locale := range []string{"en", "zh-Hans"} {
			if got := valleyCatalog.T(locale, key); got == "" || got == key {
				t.Fatalf("missing livestock action localization %q for %s", key, locale)
			}
		}
	}
}

func TestLivestockPreviewControlsSwitchSpeciesActionAndPause(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-cat-livestock")
	if app.Exists("id:preview-livestock-controls") {
		t.Fatalf("livestock controls shown before selecting livestock")
	}
	app.Press("id:preview-cat-livestock")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategoryLivestock {
		t.Fatalf("preview category = %q, want livestock", got)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "Livestock") {
		t.Fatalf("livestock subtitle = %q", txt)
	}
	if c := a.previewCam; c.Dist < 2.4 || c.Dist > 14 {
		t.Fatalf("livestock preview camera = %+v", c)
	}
	for _, id := range []string{
		"preview-livestock-controls", "preview-livestock-asset-row", "preview-livestock-action-row",
		"preview-asset-prev", "preview-asset-next", "preview-current-asset",
		"preview-state-prev", "preview-state-next", "preview-livestock-current-action",
		"preview-state-auto", "preview-state-pause",
	} {
		app.Find("id:" + id)
	}
	if app.Exists("id:preview-resident-controls") || app.Exists("id:preview-item-controls") || app.Exists("id:preview-sample-controls") {
		t.Fatalf("other category controls mounted inside livestock category")
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.animal-cow") {
		t.Fatalf("default livestock asset text = %q", got)
	}
	if got := app.Find("id:preview-livestock-current-action").Text; got != valleyCatalog.T("en", "preview.action.idle") {
		t.Fatalf("default livestock action text = %q", got)
	}
	state := a.previewAnimState()
	if state.Clip != previewClipAuto || state.Asset != "animal-cow" || state.Paused || !state.UseSampleTime {
		t.Fatalf("default livestock render state = %+v", state)
	}

	// Asset stepper: dairy -> beef -> sheep -> pig -> hen -> rooster -> cow.
	wantAssets := []string{"animal-beef", "animal-sheep", "animal-pig", "animal-chicken", "animal-rooster", "animal-cow"}
	for _, want := range wantAssets {
		app.Press("id:preview-asset-next")
		app.Advance(16 * time.Millisecond)
		if got := a.previewAssetValue(); got != want {
			t.Fatalf("next livestock asset = %q, want %q", got, want)
		}
		if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset."+want) {
			t.Fatalf("livestock asset text = %q, want %q", got, want)
		}
		if got := a.previewAnimState().Asset; got != want {
			t.Fatalf("livestock render asset = %q, want %q", got, want)
		}
	}
	app.Press("id:preview-asset-prev")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAssetValue(); got != "animal-rooster" {
		t.Fatalf("prev livestock asset = %q, want rooster", got)
	}
	if c := a.previewCam; c.Dist < 1.2 || c.Dist >= 2.5 {
		t.Fatalf("rooster preview camera dist = %v, want the closer species framing", c.Dist)
	}

	// Chicken action set: idle, walk, peck, startle, rest.
	for _, want := range []string{"idle", "walk", "peck", "startle", "rest"} {
		app.Press("id:preview-state-next")
		app.Advance(16 * time.Millisecond)
		if got := a.previewAnimState().Clip; got != want {
			t.Fatalf("stepped rooster action = %q, want %q", got, want)
		}
		if got := app.Find("id:preview-livestock-current-action").Text; got != valleyCatalog.T("en", "preview.action."+want) {
			t.Fatalf("livestock action text = %q, want %q", got, want)
		}
	}
	// Step wraps from rest back to the first action (idle).
	app.Press("id:preview-state-next")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "idle" {
		t.Fatalf("step after last livestock action = %q, want idle", got)
	}
	// Chicken-only peck must not leak onto the cow when stepping species.
	app.Press("id:preview-state-next") // walk
	app.Advance(16 * time.Millisecond)
	app.Press("id:preview-state-next") // peck
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "peck" {
		t.Fatalf("rooster peck selection = %q", got)
	}
	app.Press("id:preview-asset-next") // rooster -> cow
	app.Advance(16 * time.Millisecond)
	if got := a.previewAssetValue(); got != "animal-cow" {
		t.Fatalf("rooster -> cow asset = %q", got)
	}
	if state := a.previewAnimState(); state.Clip != previewClipAuto || state.Asset != "animal-cow" {
		t.Fatalf("peck leaked across species switch: %+v", state)
	}
	app.Press("id:preview-asset-prev") // cow -> rooster
	app.Advance(16 * time.Millisecond)
	if got := a.previewAssetValue(); got != "animal-rooster" {
		t.Fatalf("cow -> rooster asset = %q", got)
	}
	if state := a.previewAnimState(); state.Clip != previewClipAuto || state.Asset != "animal-rooster" {
		t.Fatalf("auto state after returning to rooster = %+v", state)
	}

	// Pause freezes the shared preview clock for livestock too.
	app.Press("id:preview-state-pause")
	app.Advance(16 * time.Millisecond)
	if !a.previewAnimState().Paused {
		t.Fatalf("pause did not reach livestock render state")
	}
	held := a.previewSeconds()
	app.Advance(160 * time.Millisecond)
	if got := a.previewSeconds(); got != held {
		t.Fatalf("paused livestock seconds = %v, want frozen %v", got, held)
	}
	if got := a.previewAnimState().SampleTime; got != held {
		t.Fatalf("paused livestock render sample time = %v, want %v", got, held)
	}
	app.Press("id:preview-state-pause")
	app.Advance(32 * time.Millisecond)
	if a.previewAnimState().Paused || a.previewSeconds() < held {
		t.Fatalf("livestock resume failed: state=%+v seconds=%v", a.previewAnimState(), a.previewSeconds())
	}

	// Prev from auto wraps to the last livestock clip.
	app.Press("id:preview-state-auto")
	app.Advance(16 * time.Millisecond)
	app.Press("id:preview-state-prev")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "rest" {
		t.Fatalf("prev from auto = %q, want rest", got)
	}

	// Leaving the category unmounts controls and clears the asset selection.
	app.Press("id:preview-cat-residents")
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:preview-livestock-controls") {
		t.Fatalf("livestock controls still mounted after leaving category")
	}
	app.Find("id:preview-resident-controls")
	app.Press("id:preview-cat-livestock")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "animal-cow" {
		t.Fatalf("re-entered livestock asset = %q", got)
	}
	if state := a.previewAnimState(); state.Clip != previewClipAuto || state.Asset != "animal-cow" || state.Paused {
		t.Fatalf("re-entered livestock state = %+v", state)
	}
	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || a.previewPausedValue() || a.previewResidentActionValue() != previewClipAuto {
		t.Fatalf("leaving preview did not reset livestock state")
	}
}
