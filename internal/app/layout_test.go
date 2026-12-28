package app

import (
	"testing"
	"valleyhaven/internal/app/newgame"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
)

func testNewWorldUsesExpandedLayout(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(1440, 900))
	if a.params.LayoutVersion != mapgen.Layout480 {
		t.Fatalf("default app layout = %d, want %d", a.params.LayoutVersion, mapgen.Layout480)
	}
	if a.mapData == nil || len(a.mapData.Heights) != 513*513 {
		t.Fatalf("default app map is not the 480 m layout")
	}
	if a.mapData.AlbedoResolution() != 4096 || a.mapData.WaterMapResolution() != 2048 {
		t.Fatalf("default app textures = %d/%d", a.mapData.AlbedoResolution(), a.mapData.WaterMapResolution())
	}
	if a.cam.Yaw != 0 {
		t.Fatalf("default camera yaw = %v, want front-facing 0", a.cam.Yaw)
	}
	legacyCam := camera.NewCamera()
	if a.cam.TargetX != legacyCam.TargetX || a.cam.TargetZ != legacyCam.TargetZ || a.cam.Dist != legacyCam.Dist {
		t.Fatalf("opening camera = %v, want original close framing", art019CamState(a))
	}
	// New Game setup params must also select the expanded layout.
	if p := newgame.Params(427, a.NewGame.Levels); p.LayoutVersion != mapgen.Layout480 {
		t.Fatalf("new game params layout = %d, want %d", p.LayoutVersion, mapgen.Layout480)
	}
}

func testOldLayoutSaveRebuildsLegacyMapAndKeepsVersion(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(1440, 900))
	slot := "layout-legacy-save"
	a.saveSlot = slot
	if err := a.saveSession(); err != nil {
		t.Fatalf("save expanded fixture: %v", err)
	}
	var data saveGame
	if err := a.saveStore.Load(slot, &data); err != nil {
		t.Fatalf("load expanded fixture: %v", err)
	}
	// Simulate a pre-0.1.11 save: missing layout version and camera.
	data.Params.LayoutVersion = 0
	data.Camera = nil
	if err := a.saveStore.SaveWithHeader(slot, a.saveHeader(), data); err != nil {
		t.Fatalf("write legacy fixture: %v", err)
	}
	if err := a.loadSave(slot); err != nil {
		t.Fatalf("load legacy save: %v", err)
	}
	if a.mapData.Params.LayoutVersion != mapgen.LayoutLegacy {
		t.Fatalf("legacy save layout = %d, want legacy", a.mapData.Params.LayoutVersion)
	}
	if len(a.mapData.Heights) != 257*257 || a.mapData.AlbedoResolution() != 3072 || a.mapData.WaterMapResolution() != 1024 {
		t.Fatalf("legacy save rebuilt expanded map: heights=%d albedo=%d water=%d",
			len(a.mapData.Heights), a.mapData.AlbedoResolution(), a.mapData.WaterMapResolution())
	}
	want := camera.NewCamera()
	if a.cam.TargetX != want.TargetX || a.cam.TargetZ != want.TargetZ || a.cam.Dist != want.Dist || a.cam.Yaw != want.Yaw {
		t.Fatalf("legacy save camera = %v, want legacy default", art019CamState(a))
	}
	// Re-saving the old layout must keep its version instead of upgrading it.
	if err := a.saveSession(); err != nil {
		t.Fatalf("re-save legacy world: %v", err)
	}
	var after saveGame
	if err := a.saveStore.Load(slot, &after); err != nil {
		t.Fatalf("reload legacy save: %v", err)
	}
	if after.Params.LayoutVersion != mapgen.LayoutLegacy {
		t.Fatalf("re-saved legacy world upgraded layout to %d", after.Params.LayoutVersion)
	}
}

func testUnknownLayoutVersionIsRejectedOnLoad(t *testing.T) {
	disableRender(t)
	_, a := startValley(t, nsgotest.Size(1440, 900))
	slot := "layout-unknown-save"
	a.saveSlot = slot
	if err := a.saveSession(); err != nil {
		t.Fatalf("save fixture: %v", err)
	}
	var data saveGame
	if err := a.saveStore.Load(slot, &data); err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	data.Params.LayoutVersion = 99
	if err := a.saveStore.SaveWithHeader(slot, a.saveHeader(), data); err != nil {
		t.Fatalf("write unknown-layout fixture: %v", err)
	}
	if err := a.loadSave(slot); err == nil {
		t.Fatal("unknown layout version was silently accepted")
	}
	if a.params.LayoutVersion != mapgen.Layout480 {
		t.Fatal("failed load overwrote the live session")
	}
}

func TestWorldLayoutLoadingFlows(t *testing.T) {
	t.Run("NewWorldUsesExpandedLayout", testNewWorldUsesExpandedLayout)
	t.Run("OldLayoutSaveRebuildsLegacyMapAndKeepsVersion", testOldLayoutSaveRebuildsLegacyMapAndKeepsVersion)
	t.Run("UnknownLayoutVersionIsRejectedOnLoad", testUnknownLayoutVersionIsRejectedOnLoad)
}
