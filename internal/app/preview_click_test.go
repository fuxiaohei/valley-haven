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
}
