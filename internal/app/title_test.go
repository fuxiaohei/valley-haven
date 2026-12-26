package app

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTitleScreenLayoutFollowsStartupReference(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	if !a.onTitleScreen() {
		t.Fatal("default launch should show the title screen")
	}
	for _, id := range []string{"title-screen", "title-brand", "title-logo-image", "title-wordmark", "title-subtitle-row", "title-tagline", "title-card", "title-preview", "title-quit"} {
		app.Find("id:" + id)
	}

	wordmark := app.Find("id:title-wordmark").Bounds()
	if center := wordmark.Origin.X + wordmark.Size.Width/2; center < 637 || center > 643 {
		t.Fatalf("title wordmark center x = %.1f, want centered at 640", center)
	}
	subtitle := app.Find("id:title-subtitle-row").Bounds()
	if center := subtitle.Origin.X + subtitle.Size.Width/2; center < 637 || center > 643 {
		t.Fatalf("title subtitle row center x = %.1f, want centered at 640", center)
	}

	panel := app.Find("id:title-card").Bounds()
	if panel.Origin.X < 92 || panel.Origin.X > 102 || panel.Size.Width < 330 || panel.Size.Width > 340 {
		t.Fatalf("title menu panel = %+v, want ~335 wide at the left margin", panel)
	}
	if panel.Origin.Y < 358 || panel.Origin.Y > 378 || panel.Origin.Y+panel.Size.Height < 636 || panel.Origin.Y+panel.Size.Height > 650 {
		t.Fatalf("title menu panel vertical bounds = %+v, want lower-left reference position", panel)
	}
	if wordmark.Origin.Y+wordmark.Size.Height > panel.Origin.Y {
		t.Fatalf("title wordmark (%+v) overlaps the menu panel (%+v) vertically", wordmark, panel)
	}

	quit := app.Find("id:title-quit").Bounds()
	if quit.Origin.X < 1160 || quit.Origin.X+quit.Size.Width > 1262 || quit.Origin.Y < 655 || quit.Origin.Y+quit.Size.Height > 700 {
		t.Fatalf("title quit = %+v, want bottom-right corner", quit)
	}
	preview := app.Find("id:title-preview").Bounds()
	if preview.Origin.X < 1090 || preview.Origin.X+preview.Size.Width > 1262 {
		t.Fatalf("title preview = %+v, want bottom-right above quit", preview)
	}
	if preview.Origin.Y+preview.Size.Height > quit.Origin.Y || preview.Origin.Y < 600 {
		t.Fatalf("title preview = %+v, quit = %+v, want preview directly above quit", preview, quit)
	}
}
