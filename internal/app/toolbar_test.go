package app

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
)

func testToolbarDesignAndBuildMenu(t *testing.T) {
	disableRender(t)
	app, a := startValley(t, nsgotest.Size(1280, 760))
	// The dock keeps its classic action IDs and collapses build tools under
	// the new Build button.
	app.Find("id:dock")
	app.Find("id:edit-terrain")
	app.Find("id:open-build-menu")
	app.Find("id:random-seed")
	app.Find("id:reset-camera")
	app.Find("id:toggle-hud")
	if app.Exists("id:place-building") || app.Exists("id:place-farm") || app.Exists("id:place-road") {
		t.Fatal("build tools should be tucked into the build picker, not shown in the toolbar")
	}
	if app.Exists("id:build-menu") {
		t.Fatal("build picker should start closed")
	}

	app.Press("id:open-build-menu")
	app.Advance(16 * time.Millisecond)
	app.Find("id:build-menu")
	app.Find("id:build-menu-title")
	app.Find("id:build-menu-close")
	app.Find("id:place-building")
	app.Find("id:place-farm")
	app.Find("id:place-road")
	if got := app.Find("id:build-menu-title").Text; got != a.t("buildMenu.title") {
		t.Fatalf("build menu title = %q", got)
	}
	card := app.Find("id:build-menu").Bounds()
	dock := app.Find("id:dock").Bounds()
	if card.Origin.X < 0 || card.Origin.X+card.Size.Width > 1280 || card.Origin.Y < 0 {
		t.Fatalf("build menu outside window: %+v", card)
	}
	if card.Origin.Y+card.Size.Height > dock.Origin.Y+1 {
		t.Fatalf("build menu should sit above the dock: menu=%+v dock=%+v", card, dock)
	}
	if card.Size.Width > dock.Size.Width*0.75 {
		t.Fatalf("build menu is too wide relative to the dock: menu=%.0f dock=%.0f", card.Size.Width, dock.Size.Width)
	}
	menuBtn := app.Find("id:open-build-menu")
	if !menuBtn.Props.Selected {
		t.Fatal("build button should be selected while the picker is open")
	}
	btnBounds := menuBtn.Bounds()
	btnMid := float64(btnBounds.Origin.X) + float64(btnBounds.Size.Width)/2
	// The picker is anchored at Left:50% of the Build button slot and shifted
	// left by half its width, so its layout origin equals the button center.
	anchor := app.Find("id:build-menu-anchor").Bounds()
	if math.Abs(float64(anchor.Origin.X)-btnMid) > 1.5 {
		t.Fatalf("build picker anchor should align with the Build button: buttonMid=%.1f anchorX=%.1f", btnMid, anchor.Origin.X)
	}

	// Close X closes only the picker.
	app.Press("id:build-menu-close")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:build-menu") || a.Place.Active {
		t.Fatal("closing the build picker should leave no tool active")
	}

	// Picking a card activates the tool and dismisses the picker.
	app.Press("id:open-build-menu")
	app.Advance(16 * time.Millisecond)
	app.Press("id:place-farm")
	app.Advance(16 * time.Millisecond)
	if a.Place.Active != true || a.Place.Kind != build.StructureFarm {
		t.Fatalf("farm selection = active:%v kind:%v", a.Place.Active, a.Place.Kind)
	}
	if app.Exists("id:build-menu") {
		t.Fatal("picking a build type did not close the picker")
	}
	app.Find("id:place-hint")
	if btn := app.Find("id:open-build-menu"); !btn.Props.Selected {
		t.Fatal("build button should stay selected while a build tool is active")
	}

	// Reopening shows the active card highlighted; Escape closes the picker
	// first and keeps the tool active.
	app.Press("id:open-build-menu")
	app.Advance(16 * time.Millisecond)
	if !app.Find("id:place-farm").Props.Selected {
		t.Fatal("active farm card should be selected when reopening the picker")
	}
	if app.Find("id:place-building").Props.Selected {
		t.Fatal("inactive building card should not be selected")
	}
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:build-menu") {
		t.Fatal("Escape should close the build picker")
	}
	if !a.Place.Active || a.Place.Kind != build.StructureFarm {
		t.Fatalf("Escape on the picker should keep the active tool: active=%v kind=%v", a.Place.Active, a.Place.Kind)
	}

	// A second Escape cancels the tool itself.
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	if a.Place.Active {
		t.Fatalf("Escape should cancel the active build tool: active=%v", a.Place.Active)
	}
	if app.Exists("id:build-menu") {
		t.Fatal("build menu should remain closed after cancelling the tool")
	}

	// Opening the terrain panel closes the build picker.
	app.Press("id:open-build-menu")
	app.Advance(16 * time.Millisecond)
	app.Press("id:edit-terrain")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:build-menu") {
		t.Fatal("opening the terrain panel should close the build picker")
	}
	app.Find("id:tool-panel")
}

func testBuildMenuFitsSmallWindow(t *testing.T) {
	disableRender(t)
	app, _ := startValley(t, nsgotest.Size(640, 480))
	app.Press("id:open-build-menu")
	app.Advance(16 * time.Millisecond)
	card := app.Find("id:build-menu").Bounds()
	if card.Origin.X < 0 || card.Origin.Y < 0 || card.Origin.X+card.Size.Width > 640 || card.Origin.Y+card.Size.Height > 480 {
		t.Fatalf("build menu overflows 640x480: %+v", card)
	}
	for _, id := range []string{"place-building", "place-farm", "place-road"} {
		b := app.Find("id:" + id).Bounds()
		if b.Size.Width <= 0 || b.Size.Height <= 0 || b.Origin.X < 0 || b.Origin.X+b.Size.Width > 640 {
			t.Fatalf("%s card outside small window: %+v", id, b)
		}
	}
	app.Press("id:build-menu-close")
	app.Advance(16 * time.Millisecond)
	if app.Exists("id:build-menu") {
		t.Fatal("small-window build menu did not close")
	}
}

func TestToolbarAndBuildMenuFlows(t *testing.T) {
	t.Run("ToolbarDesignAndBuildMenu", testToolbarDesignAndBuildMenu)
	t.Run("BuildMenuFitsSmallWindow", testBuildMenuFitsSmallWindow)
}
