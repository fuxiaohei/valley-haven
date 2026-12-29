package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/preview"
)

func TestItemPreviewControlsSwitchAssetMountAndPause(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-cat-items")
	if app.Exists("id:preview-item-controls") {
		t.Fatalf("item controls shown before selecting items")
	}
	app.Press("id:preview-cat-items")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategoryItems {
		t.Fatalf("preview category = %q, want items", got)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "Tools") {
		t.Fatalf("items subtitle = %q", txt)
	}
	if c := a.previewCam; c.Dist < 2.4 || c.Dist > 14 {
		t.Fatalf("items preview camera = %+v", c)
	}
	for _, id := range []string{
		"preview-item-controls", "preview-item-group-row", "preview-item-group-tools", "preview-item-group-items",
		"preview-item-asset-row", "preview-item-action-row",
		"preview-asset-prev", "preview-asset-next", "preview-current-asset",
		"preview-item-current-action", "preview-state-auto", "preview-state-pause",
	} {
		app.Find("id:" + id)
	}
	if app.Exists("id:preview-resident-controls") || app.Exists("id:preview-sample-controls") {
		t.Fatalf("other category controls still mounted inside items")
	}
	// Default asset: crude axe, playing chop in the right hand. Tools have a
	// single mount, so the hand/back row is absent.
	if got := a.previewAssetValue(); got != "item-axe-crude" {
		t.Fatalf("default item asset = %q, want item-axe-crude", got)
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.item-axe-crude") {
		t.Fatalf("default item asset text = %q", got)
	}
	if got := a.previewAnimState(); got.Clip != previewClipAuto || got.Asset != "item-axe-crude" ||
		got.Mount != "hand" || got.Paused {
		t.Fatalf("default item anim state = %+v", got)
	}
	if got := app.Find("id:preview-item-current-action").Text; got != valleyCatalog.T("en", "preview.action.chop") {
		t.Fatalf("default item action text = %q", got)
	}
	if app.Exists("id:preview-mount-hand") || app.Exists("id:preview-mount-back") {
		t.Fatalf("single-mount axe exposed hand/back switch")
	}
	// The quick group switch reaches the first ordinary item directly without
	// stepping through all 24 tools first; the frozen list order is unchanged.
	app.Press("id:preview-item-group-items")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "item-stick" {
		t.Fatalf("item group jump asset = %q, want first item item-stick", got)
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.item-stick") {
		t.Fatalf("item group jump asset text = %q", got)
	}
	app.Find("id:preview-item-mount-row")
	if got := a.previewAnimState().Mount; got != "hand" {
		t.Fatalf("item group jump mount = %q, want hand", got)
	}
	if got := app.Find("id:preview-item-current-action").Text; got != valleyCatalog.T("en", "preview.mount.hand") {
		t.Fatalf("item group jump action text = %q", got)
	}
	app.Press("id:preview-item-group-tools")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "item-axe-crude" {
		t.Fatalf("tool group jump asset = %q, want first tool item-axe-crude", got)
	}

	// Previous wraps to the last item, clothes: it has both mounts and no
	// dedicated use action, so the current action label is the mount name.
	app.Press("id:preview-asset-prev")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "item-clothes" {
		t.Fatalf("wrapped item asset = %q, want item-clothes", got)
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.item-clothes") {
		t.Fatalf("clothes asset text = %q", got)
	}
	app.Find("id:preview-item-mount-row")
	app.Find("id:preview-mount-hand")
	app.Find("id:preview-mount-back")
	if got := a.previewAnimState().Mount; got != "hand" {
		t.Fatalf("clothes default mount = %q, want hand", got)
	}
	if got := app.Find("id:preview-item-current-action").Text; got != valleyCatalog.T("en", "preview.mount.hand") {
		t.Fatalf("clothes hand action text = %q", got)
	}
	app.Press("id:preview-mount-back")
	app.Advance(32 * time.Millisecond)
	if got := a.previewItemMountValue(); got != "back" {
		t.Fatalf("clothes mount after press = %q, want back", got)
	}
	if got := a.previewAnimState().Mount; got != "back" {
		t.Fatalf("clothes render mount = %q, want back", got)
	}
	if got := app.Find("id:preview-item-current-action").Text; got != valleyCatalog.T("en", "preview.mount.back") {
		t.Fatalf("clothes back action text = %q", got)
	}

	// Pause freezes both the UI clock and the renderer sample time.
	app.Press("id:preview-state-pause")
	app.Advance(16 * time.Millisecond)
	if !a.previewAnimState().Paused {
		t.Fatalf("item pause did not reach render state")
	}
	held := a.previewSeconds()
	app.Advance(160 * time.Millisecond)
	if got := a.previewSeconds(); got != held {
		t.Fatalf("paused item preview seconds = %v, want frozen %v", got, held)
	}
	if got := a.previewAnimState().SampleTime; got != held {
		t.Fatalf("paused item render sample time = %v, want %v", got, held)
	}
	app.Press("id:preview-state-pause")
	app.Advance(32 * time.Millisecond)
	if a.previewAnimState().Paused {
		t.Fatalf("item resume still paused")
	}
	if got := a.previewSeconds(); got < held {
		t.Fatalf("resumed item preview seconds = %v, want >= %v", got, held)
	}
	// Auto is always the display mode; pressing it restarts the clock.
	app.Press("id:preview-state-auto")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != previewClipAuto {
		t.Fatalf("item auto clip = %q, want auto", got)
	}
	if got := a.previewSeconds(); got > 0.1 {
		t.Fatalf("item auto did not restart preview clock: %v", got)
	}

	// Changing asset resets the mount to the new asset's default. Next from
	// the last item wraps to the first tool (axe), which has no switch.
	a.previewCam.Dist = a.previewCameraPreset().maxDist
	app.Press("id:preview-asset-next")
	app.Advance(32 * time.Millisecond)
	if got, want := a.previewCam.Dist, a.previewCameraPreset().dist; got != want {
		t.Fatalf("asset step camera distance %v, want %v", got, want)
	}
	if got := a.previewAssetValue(); got != "item-axe-crude" {
		t.Fatalf("wrapped item asset after next = %q, want item-axe-crude", got)
	}
	if got := a.previewAnimState().Mount; got != "hand" {
		t.Fatalf("mount after asset change = %q, want default hand", got)
	}
	if app.Exists("id:preview-mount-hand") {
		t.Fatalf("mount switch still shown for single-mount axe")
	}

	// A hand-held food item plays eat; moving it to the back drops the use
	// action to idle, while the attachment stays selected. Set the selection
	// directly so this test does not depend on the full asset list order.
	a.previewAsset.Set("item-berries")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != previewClipAuto {
		t.Fatalf("berries render clip = %q, want auto one-clip loop", got)
	}
	if got := a.previewItemClipValue(); got != "eat" {
		t.Fatalf("hand-held berries resolved clip = %q, want eat", got)
	}
	if got := app.Find("id:preview-item-current-action").Text; got != valleyCatalog.T("en", "preview.action.eat") {
		t.Fatalf("hand-held berries action text = %q", got)
	}
	app.Press("id:preview-mount-back")
	app.Advance(32 * time.Millisecond)
	if got := a.previewItemClipValue(); got != "idle" {
		t.Fatalf("back-carried berries resolved clip = %q, want idle", got)
	}
	if got := app.Find("id:preview-item-current-action").Text; got != valleyCatalog.T("en", "preview.mount.back") {
		t.Fatalf("back-carried berries action text = %q", got)
	}
	// A group jump resets the mount to the new asset's default (hand).
	app.Press("id:preview-item-group-items")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "item-stick" {
		t.Fatalf("group jump from back-carried berries = %q, want item-stick", got)
	}
	if got := a.previewAnimState().Mount; got != "hand" {
		t.Fatalf("group jump did not reset mount: %q", got)
	}

	// Category switch unmounts the item controls and resets selection/mount.
	app.Press("id:preview-cat-residents")
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:preview-item-controls") {
		t.Fatalf("item controls still mounted after leaving category")
	}
	if a.previewItemMountRawValue() != "" {
		t.Fatalf("item mount not cleared after category switch")
	}
	app.Press("id:preview-cat-items")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "item-axe-crude" {
		t.Fatalf("re-entered item asset = %q, want default item-axe-crude", got)
	}
	if got := a.previewAnimState().Mount; got != "hand" || a.previewAnimState().Paused {
		t.Fatalf("re-entered item state = %+v", a.previewAnimState())
	}
	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || a.previewItemMountRawValue() != "" || (a.previewAsset != nil && a.previewAsset.GetUntracked() != "") {
		t.Fatalf("leaving items preview did not reset state")
	}
}

func TestItemPreviewAll53AssetsReachableByName(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-cat-items")
	app.Advance(32 * time.Millisecond)
	ids := a.previewItemAssetIDs()
	if len(ids) != 53 {
		t.Fatalf("item preview asset list = %d, want 53", len(ids))
	}
	tools, goods := 0, 0
	for _, id := range ids {
		switch preview.ItemAssetKind(id) {
		case preview.ItemKindTools:
			tools++
		case preview.ItemKindItems:
			goods++
		default:
			t.Fatalf("asset %q has unknown item-preview group", id)
		}
	}
	if tools != 24 || goods != 29 {
		t.Fatalf("item preview groups = %d tools + %d items, want 24 + 29", tools, goods)
	}
	for i, id := range ids {
		if i > 0 {
			app.Press("id:preview-asset-next")
			app.Advance(8 * time.Millisecond)
		}
		if got := a.previewAssetValue(); got != id {
			t.Fatalf("asset[%d] = %q, want %q when stepping Next", i, got, id)
		}
		asset, ok := a.themeKit().Items.Asset(id)
		if !ok {
			t.Fatalf("asset[%d] %q missing metadata", i, id)
		}
		if got, want := app.Find("id:preview-current-asset").Text, valleyCatalog.T("en", asset.NameKey); got != want {
			t.Fatalf("asset[%d] %q name text = %q, want %q", i, id, got, want)
		}
		if got := a.previewAnimState().Asset; got != id {
			t.Fatalf("asset[%d] render asset = %q, want %q", i, got, id)
		}
	}
	// Next wraps from the last ordinary item back to the first tool.
	app.Press("id:preview-asset-next")
	app.Advance(8 * time.Millisecond)
	if got := a.previewAssetValue(); got != ids[0] {
		t.Fatalf("next after last item = %q, want wrap to %q", got, ids[0])
	}
}
