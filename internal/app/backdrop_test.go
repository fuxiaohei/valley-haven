package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func testStartupBackdropVeilWaitsForFirstFrameThenFades(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	if !a.onTitleScreen() {
		t.Fatal("default launch should show the title screen")
	}
	if !a.startupVeil {
		t.Fatal("a title launch should arm the startup backdrop veil")
	}
	if op := a.backdropOpacity(); op != 1 {
		t.Fatalf("veil opacity before first frame = %v, want 1", op)
	}
	// Time passing without a drawn frame must not reveal the live backdrop.
	app.Advance(64 * time.Millisecond)
	if a.backdropRevealing || a.backdropRevealed {
		t.Fatal("veil started fading before the GPU view reported a frame")
	}
	if op := a.backdropOpacity(); op != 1 {
		t.Fatalf("veil opacity before first frame = %v, want 1", op)
	}

	// The first completed frame starts the short fade.
	a.backdropReady.Store(true)
	app.Advance(16 * time.Millisecond)
	if !a.backdropRevealing || a.backdropRevealed {
		t.Fatalf("veil reveal = revealing:%v revealed:%v, want mid-fade", a.backdropRevealing, a.backdropRevealed)
	}
	if op := a.backdropOpacity(); op <= 0 || op >= 1 {
		t.Fatalf("veil opacity mid-fade = %v, want between 0 and 1", op)
	}

	// Once the fade duration has elapsed the veil is gone and stays unmounted.
	app.Advance(backdropFadeDuration + 100*time.Millisecond)
	if !a.backdropRevealed || a.backdropOpacity() != 0 {
		t.Fatalf("veil after fade = revealed:%v opacity:%v, want fully hidden", a.backdropRevealed, a.backdropOpacity())
	}
	if app.Exists("id:backdrop-veil") {
		t.Fatal("veil node remained mounted after the fade")
	}
}

func testStartupBackdropVeilIsTitleOnly(t *testing.T) {
	disableRender(t)
	_, a := startValleyWithArgs(t, []string{"--sandbox"}, nsgotest.Size(1280, 720))
	if a.startupVeil {
		t.Fatal("direct sandbox launch should not arm the startup backdrop veil")
	}
	if op := a.backdropOpacity(); op != 0 {
		t.Fatalf("veil opacity on direct launch = %v, want 0", op)
	}
}

func TestStartupBackdropFlows(t *testing.T) {
	t.Run("StartupBackdropVeilWaitsForFirstFrameThenFades", testStartupBackdropVeilWaitsForFirstFrameThenFades)
	t.Run("StartupBackdropVeilIsTitleOnly", testStartupBackdropVeilIsTitleOnly)
}
