package session

import (
	"encoding/json"
	"testing"

	"valleyhaven/internal/app/worldname"
)

func TestModeParseAndString(t *testing.T) {
	if Sandbox.String() != "sandbox" || Game.String() != "game" {
		t.Fatalf("mode strings = %q/%q", Sandbox.String(), Game.String())
	}
	if ParseMode("game") != Game || ParseMode(" GAME ") != Game {
		t.Fatal("game mode parse failed")
	}
	if ParseMode("") != Sandbox || ParseMode("unknown") != Sandbox {
		t.Fatal("unknown mode should fall back to sandbox")
	}
}

func TestHeaderWorldNameFallbackAndRoundTrip(t *testing.T) {
	if got := HeaderWorldName(Header{Seed: 427}); got.Key != "autumnleaf" {
		t.Fatalf("fallback header name = %+v, want autumnleaf", got)
	}
	if got := HeaderWorldName(Header{NameCustom: "  云间小筑 "}); got.Custom != "云间小筑" {
		t.Fatalf("custom header name = %+v", got)
	}
	if got := HeaderWorldName(Header{NameKey: "morningmist"}); got != (worldname.Name{Key: "morningmist"}) {
		t.Fatalf("preset header name = %+v", got)
	}
	raw, err := json.Marshal(SaveGame{Mode: "game", NameCustom: "云间小筑", TimeOfDay: 0.25, TimePlaying: true, Camera: &Camera{Dist: 60}})
	if err != nil {
		t.Fatal(err)
	}
	var round SaveGame
	if err := json.Unmarshal(raw, &round); err != nil {
		t.Fatal(err)
	}
	if round.Mode != "game" || round.NameCustom != "云间小筑" || round.Camera == nil || round.Camera.Dist != 60 {
		t.Fatalf("save round trip = %+v", round)
	}
}
