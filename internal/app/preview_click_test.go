package app

import (
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// previewPoint returns a preview-screen-local point at the centre of id, so a
// PressAt goes through the same hit testing as a pointer click.
func previewPoint(t *testing.T, app *nsgotest.App, id string) core.Point {
	t.Helper()
	button := app.Find("id:" + id).Bounds()
	screen := app.Find("id:preview-screen").Bounds()
	return core.Point{
		X: button.Origin.X - screen.Origin.X + button.Size.Width/2,
		Y: button.Origin.Y - screen.Origin.Y + button.Size.Height/2,
	}
}

func clickPreviewControl(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	app.PressAt("id:preview-screen", previewPoint(t, app, id))
	app.Advance(32 * time.Millisecond)
}

// TestPreviewCategorySwitchKeepsHUDHoverWhilePointerInside guards the pointer
// state of the persistent preview HUD. NSGo does not emit OnMouseEnter again
// until the pointer leaves and re-enters the card, so clearing the hover flag
// while the pointer is still over it lets the next mouse down in the card
// start a camera orbit. (The separate sample-button click failure is covered
// by the button-identity test below.)
func TestPreviewCategorySwitchKeepsHUDHoverWhilePointerInside(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720), nsgotest.Locale("en-US"))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)

	// Move onto the sample tab and click it, as a player would. The category
	// change changes the card's contents but must not drop its hover state.
	tabAt := previewPoint(t, app, "preview-cat-sample")
	app.HoverAt("id:preview-screen", tabAt)
	app.Advance(16 * time.Millisecond)
	if !a.Hud.IsUIHovered() {
		t.Fatal("preview HUD did not become hovered while the pointer was over it")
	}
	app.PressAt("id:preview-screen", tabAt)
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategorySample {
		t.Fatalf("category = %q, want sample", got)
	}
	if !a.Hud.IsUIHovered() || !a.uiHover["preview-hud"] {
		t.Fatal("switching preview category dropped the persistent HUD hover flag")
	}

	// A mouse down on a control in that still-hovered card must not start an
	// orbit drag.
	carryAt := previewPoint(t, app, "preview-state-carry")
	app.HoverAt("id:preview-screen", carryAt)
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:preview-screen", carryAt, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	if a.dragging {
		t.Fatal("mouse down on a preview control started camera dragging")
	}
	app.MouseUpAt("id:preview-screen", carryAt, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)

	// The three controls called out from the sample preview must take effect.
	clickPreviewControl(t, app, "preview-state-carry")
	if got := a.previewClipValue(); got != previewClipCarry {
		t.Fatalf("carry click: clip = %q, want %q", got, previewClipCarry)
	}
	if got, want := app.Find("id:preview-current-action").Text, "Carry Walk"; got != want {
		t.Fatalf("carry click: current action = %q, want %q", got, want)
	}
	clickPreviewControl(t, app, "preview-state-done")
	if got := a.previewBuildingModeValue(); got != previewAnimDone {
		t.Fatalf("done click: building = %q, want %q", got, previewAnimDone)
	}
	if got, want := app.Find("id:preview-current-building").Text, "Finished"; got != want {
		t.Fatalf("done click: current building = %q, want %q", got, want)
	}
	clickPreviewControl(t, app, "preview-focus-resident")
	if got := a.previewCam.Dist; got > 6 {
		t.Fatalf("resident closeup click: camera dist = %v, want closeup", got)
	}
}

// TestPreviewSampleControlsKeepButtonIdentityAcrossFrames guards against
// rebuilding the sample buttons every frame while AUTO is active. A rebuilt
// button loses a press that spans a frame update, so a real click never reaches
// OnPress. The frame-bound auto label must update only its own text node.
func TestPreviewSampleControlsKeepButtonIdentityAcrossFrames(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720), nsgotest.Locale("en-US"))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-cat-sample")
	app.Advance(32 * time.Millisecond)
	if got := a.previewClipValue(); got != previewClipAuto {
		t.Fatalf("sample default clip = %q, want auto", got)
	}
	// Keep the action label indeed advancing from AUTO so the frame signal
	// stays subscribed while this identity check runs.
	a.previewClockStart = a.elapsed - 2600*time.Millisecond
	a.frame.Update(func(n uint64) uint64 { return n + 1 })
	app.Advance(16 * time.Millisecond)
	if got, want := app.Find("id:preview-current-action").Text, "Walk"; got != want {
		t.Fatalf("auto action label = %q, want %q", got, want)
	}
	controlID := app.Find("id:preview-state-carry").ID
	randomID := app.Find("id:preview-random").ID
	a.frame.Update(func(n uint64) uint64 { return n + 1 })
	app.Advance(64 * time.Millisecond)
	if got := app.Find("id:preview-state-carry").ID; got != controlID {
		t.Fatalf("AUTO rebuilt the sample action button (id %d -> %d)", controlID, got)
	}
	if got := app.Find("id:preview-random").ID; got != randomID {
		t.Fatalf("AUTO rebuilt the control outside the sample block (id %d -> %d)", randomID, got)
	}
	if got, want := app.Find("id:preview-current-action").Text, "Walk"; got != want {
		t.Fatalf("auto action label after frame advance = %q, want %q", got, want)
	}
}

// TestPreviewNodeControlsKeepButtonIdentityAcrossFrames guards the nodes
// category's state/action auto labels: only leaf texts subscribe to the frame
// clock, so the state stepper, Auto/Pause and prey action buttons keep their
// NodeIDs and a press spanning frames still reaches OnPress.
func TestPreviewNodeControlsKeepButtonIdentityAcrossFrames(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720), nsgotest.Locale("en-US"))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-cat-nodes")
	app.Advance(32 * time.Millisecond)

	// Stockpile state auto: the current-state leaf follows the sampled state,
	// while state/asset/group controls stay mounted.
	app.Press("id:preview-group-stockpiles")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-state-auto")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAnimState().State; got != previewStateAuto {
		t.Fatalf("stockpile auto state = %q", got)
	}
	ids := map[string]uint32{}
	for _, id := range []string{
		"preview-group-resources", "preview-group-stockpiles",
		"preview-asset-prev", "preview-asset-next", "preview-current-asset",
		"preview-state-prev", "preview-state-next", "preview-state-auto", "preview-state-pause",
		"preview-node-current-state",
	} {
		ids[id] = uint32(app.Find("id:" + id).ID)
	}
	a.previewClockStart = a.elapsed - 900*time.Millisecond
	a.frame.Update(func(n uint64) uint64 { return n + 1 })
	app.Advance(64 * time.Millisecond)
	for id, want := range ids {
		if got := uint32(app.Find("id:" + id).ID); got != want {
			t.Fatalf("state AUTO rebuilt %s (id %d -> %d)", id, want, got)
		}
	}
	if got := app.Find("id:preview-node-current-state").Text; got == "" {
		t.Fatal("stockpile auto state label is empty")
	}

	// Prey action auto: navigate to the last resource (boar) with the asset
	// stepper; its current-action leaf follows Auto idle→startle→run, while the
	// action buttons and motion row keep their identities.
	app.Press("id:preview-group-resources")
	app.Advance(32 * time.Millisecond)
	for i := 0; i < 10; i++ {
		app.Press("id:preview-asset-next")
		app.Advance(16 * time.Millisecond)
	}
	if got := a.previewAssetValue(); got != "resource-game-boar" {
		t.Fatalf("boar asset after stepping = %q", got)
	}
	app.Find("id:preview-node-action-row")
	actionIDs := map[string]uint32{}
	for _, id := range []string{
		"preview-state-idle", "preview-state-startle", "preview-state-run",
		"preview-node-action-auto", "preview-node-current-action",
		"preview-motion-row", "preview-motion-inplace", "preview-motion-move",
	} {
		actionIDs[id] = uint32(app.Find("id:" + id).ID)
	}
	a.previewClockStart = a.elapsed - 1800*time.Millisecond
	a.frame.Update(func(n uint64) uint64 { return n + 1 })
	app.Advance(64 * time.Millisecond)
	for id, want := range actionIDs {
		if got := uint32(app.Find("id:" + id).ID); got != want {
			t.Fatalf("action AUTO rebuilt %s (id %d -> %d)", id, want, got)
		}
	}
	// A real headless press on a node control still reaches OnPress after the
	// automatic label updates.
	app.Press("id:preview-state-run")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "run" {
		t.Fatalf("run press after frame updates = %q", got)
	}
}

// TestPreviewNativeMouseClicksTakeEffect exercises real pointer press/release
// events that span frames. It is opt-in because the default headless engine
// cannot turn raw mouse down/up into the platform's press sequence. Run it
// with a native target:
//
//	VALLEYHAVEN_PREVIEW_NATIVE_CLICK=1 go tool nsgo test -target macos -run TestPreviewNativeMouseClicksTakeEffect ./internal/app
func TestPreviewNativeMouseClicksTakeEffect(t *testing.T) {
	if os.Getenv("VALLEYHAVEN_PREVIEW_NATIVE_CLICK") == "" {
		t.Skip("set VALLEYHAVEN_PREVIEW_NATIVE_CLICK=1 on a native target")
	}
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1024, 768), nsgotest.Locale("en-US"))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)

	rawClick := func(id string) {
		at := previewPoint(t, app, id)
		app.HoverAt("id:preview-screen", at)
		app.Advance(16 * time.Millisecond)
		app.MouseDownAt("id:preview-screen", at, core.MouseButtonLeft)
		app.Advance(16 * time.Millisecond)
		app.MouseUpAt("id:preview-screen", at, core.MouseButtonLeft)
		app.Advance(32 * time.Millisecond)
	}

	rawClick("preview-cat-sample")
	if !app.Exists("id:preview-sample-controls") {
		t.Fatal("raw click did not switch to sample category")
	}
	rawClick("preview-state-carry")
	if got, want := app.Find("id:preview-current-action").Text, "Carry Walk"; got != want {
		t.Fatalf("raw click on carry: current action = %q, want %q", got, want)
	}
	rawClick("preview-state-done")
	if got, want := app.Find("id:preview-current-building").Text, "Finished"; got != want {
		t.Fatalf("raw click on done: current building = %q, want %q", got, want)
	}
	rawClick("preview-focus-resident")
	if got := a.previewCam.Dist; got > 6 {
		t.Fatalf("raw click on resident closeup: camera dist = %v, want closeup", got)
	}

	// Nodes/stockpiles category: group, state and asset controls must also
	// accept native cross-frame mouse clicks.
	rawClick("preview-cat-nodes")
	if !app.Exists("id:preview-node-controls") {
		t.Fatal("raw click did not switch to nodes category")
	}
	rawClick("preview-group-stockpiles")
	if got := a.previewAssetValue(); got != "stock-log-pile" {
		t.Fatalf("raw group click asset = %q, want stock-log-pile", got)
	}
	rawClick("preview-state-auto")
	if got := a.previewAnimState().State; got != previewStateAuto {
		t.Fatalf("raw state auto click = %q", got)
	}
	rawClick("preview-asset-next")
	if got := a.previewAssetValue(); got != "stock-plank-pile" {
		t.Fatalf("raw asset next click = %q, want stock-plank-pile", got)
	}
	rawClick("preview-group-resources")
	rawClick("preview-asset-next")
	if got := a.previewAssetValue(); got != "resource-berry-bush" {
		t.Fatalf("raw resource asset next click = %q, want resource-berry-bush", got)
	}
	rawClick("preview-state-next")
	if got := a.previewAnimState().State; got != "depleted" {
		t.Fatalf("raw node state next click = %q, want depleted", got)
	}
}
