package app

import (
	"log"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/render/camera"
)

func art019CamState(a *valleyApp) [5]float32 {
	return [5]float32{a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch}
}

func art019AssertLegacyCam(t *testing.T, a *valleyApp, why string) {
	t.Helper()
	old := camera.NewCamera()
	if a.cam.TargetX != old.TargetX || a.cam.TargetZ != old.TargetZ || a.cam.Dist != old.Dist || a.cam.Yaw != old.Yaw || a.cam.Pitch != old.Pitch {
		t.Fatalf("%s camera = %v, want legacy default %v", why, art019CamState(a), art019CamState(&valleyApp{cam: old}))
	}
}

func art019AssertGameCam(t *testing.T, a *valleyApp, why string) {
	t.Helper()
	tx, tz := camera.GameCameraTarget(a.mapData)
	if a.cam.TargetX != tx || a.cam.TargetZ != tz || a.cam.Dist != camera.GameCameraDistance || a.cam.Yaw != 0 || a.cam.Pitch != 0.80 {
		t.Fatalf("%s camera = %v, want operating target=(%.2f,%.2f) dist=%.0f yaw=0 pitch=0.80",
			why, art019CamState(a), tx, tz, camera.GameCameraDistance)
	}
}

func TestOperatingCameraModesResetAndSave(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	artLockEnv(t, "/tmp/art-019-camera.png")

	// Direct --game is a regular game: operating camera at startup.
	app, a := startValleyWithArgs(t, []string{"--game=427"}, nsgotest.Size(1440, 900))
	if a.mode != modeGame {
		t.Fatalf("direct --game mode = %v", a.mode)
	}
	art019AssertGameCam(t, a, "direct --game")
	if a.cam.Dist == camera.NewCamera().Dist {
		t.Fatal("regular game still uses the legacy 84m distance")
	}

	// Placement, time flow and a window/view-size update never move the camera.
	app.Post(func() {
		site, _, found := findValidSites(a, false)
		if !found || !a.placeStructureSite(site) {
			t.Errorf("camera placement fixture failed")
		}
	})
	app.Advance(16 * time.Millisecond)
	art019AssertGameCam(t, a, "after placement")
	before := art019CamState(a)
	app.Advance(2 * time.Second)
	if art019CamState(a) != before {
		t.Fatalf("time flow moved camera: %v -> %v", before, art019CamState(a))
	}
	app.Post(func() {
		a.viewW, a.viewH = 1280, 720
		a.cam.SetViewSize(1280, 720)
	})
	app.Advance(16 * time.Millisecond)
	if art019CamState(a) != before {
		t.Fatalf("view resize moved camera: %v -> %v", before, art019CamState(a))
	}

	// Player pan/rotate/zoom, then F resets to the operating camera.
	app.Post(func() {
		a.cam.Pan(80, 30)
		a.cam.Orbit(120, 20)
		a.cam.Zoom(100)
	})
	app.Advance(32 * time.Millisecond)
	if art019CamState(a) == before {
		t.Fatal("player camera input did not move the camera")
	}
	keyStep(app, "f")
	art019AssertGameCam(t, a, "after F reset")

	// Same reset through the HUD button.
	app.Post(func() {
		a.cam.Pan(80, 30)
		a.cam.Zoom(100)
	})
	app.Advance(32 * time.Millisecond)
	app.Press("id:reset-camera")
	app.Advance(32 * time.Millisecond)
	art019AssertGameCam(t, a, "after HUD reset")

	// Save with a custom camera, move away, then continue restores it exactly.
	custom := [5]float32{12.5, -7.25, 43.5, -0.35, 0.81}
	app.Post(func() {
		a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch = custom[0], custom[1], custom[2], custom[3], custom[4]
		if err := a.saveSession(); err != nil {
			t.Errorf("save custom camera: %v", err)
		}
	})
	app.Advance(32 * time.Millisecond)
	app.Post(func() {
		a.cam.Reset()
		if err := a.loadSave(defaultSaveSlot); err != nil {
			t.Errorf("load custom camera: %v", err)
		}
	})
	app.Advance(32 * time.Millisecond)
	if got := art019CamState(a); got != custom {
		t.Fatalf("saved camera not restored: got %v want %v", got, custom)
	}

	// Returning to title restores the old title backdrop framing; continuing
	// still restores the saved custom camera from disk.
	app.Post(func() { a.returnToTitle() })
	app.Advance(32 * time.Millisecond)
	art019AssertLegacyCam(t, a, "title backdrop")
	app.Post(func() {
		if err := a.loadSave(defaultSaveSlot); err != nil {
			t.Errorf("continue saved custom camera: %v", err)
		}
	})
	app.Advance(32 * time.Millisecond)
	if got := art019CamState(a); got != custom {
		t.Fatalf("continue after title camera = %v, want %v", got, custom)
	}

	// Old save without a camera field keeps the legacy default (not new game cam).
	app.Post(func() {
		var data saveGame
		if err := a.saveStore.Load(defaultSaveSlot, &data); err != nil {
			t.Errorf("load old-save source: %v", err)
			return
		}
		data.Camera = nil
		if err := a.saveStore.SaveWithHeader(defaultSaveSlot, a.saveHeader(), data); err != nil {
			t.Errorf("write old-save fixture: %v", err)
		}
		a.cam.ResetGame(a.mapData)
		if err := a.loadSave(defaultSaveSlot); err != nil {
			t.Errorf("load old save: %v", err)
		}
	})
	app.Advance(32 * time.Millisecond)
	art019AssertLegacyCam(t, a, "old save without camera")
	if n := len(structuresOf(a.mapData, build.StructureCottage)); n != 1 {
		t.Fatalf("old save rebuild lost structures: cottages=%d", n)
	}
	log.Printf("CAMERA019 old_save_rebuild mode=%s seed=%d structures=%d camera=(%.2f,%.2f,%.2f,%.2f,%.2f) target_source=legacy-no-camera",
		a.mode, a.params.Seed, len(a.mapData.Structures), a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch)

	// A fresh New Game session (installSessionMap path) uses the operating
	// camera; a fresh sandbox session keeps the legacy default.
	app.Post(func() { a.startNewSession(modeGame, 427, defaultSaveSlot, false) })
	app.Advance(32 * time.Millisecond)
	art019AssertGameCam(t, a, "new game session")
	app.Post(func() { a.startNewSession(modeSandbox, 427, "", false) })
	app.Advance(32 * time.Millisecond)
	art019AssertLegacyCam(t, a, "new sandbox session")

	// Sandbox keeps the legacy default and legacy reset.
	sbApp, sb := startValley(t, nsgotest.Size(1440, 900))
	art019AssertLegacyCam(t, sb, "sandbox start")
	sbApp.Post(func() {
		sb.cam.Pan(60, 20)
		sb.resetCamera()
	})
	sbApp.Advance(32 * time.Millisecond)
	art019AssertLegacyCam(t, sb, "sandbox reset")
	if math.Abs(float64(sb.cam.Dist-camera.NewCamera().Dist)) > 1e-4 {
		t.Fatalf("sandbox reset distance = %v, want original 84m framing", sb.cam.Dist)
	}
}

// practiceTypeSeed opens New Game setup and enters a fixed seed with real
// seed-field input, so formal-practice runs are deterministic across seeds.
func practiceTypeSeed(t *testing.T, app *nsgotest.App, seed string) {
	t.Helper()
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Find("id:new-game-card")
	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(16 * time.Millisecond)
	for _, ch := range seed {
		keyStep(app, string(ch))
	}
	keyStep(app, "enter")
	if txt := app.Find("id:new-game-seed-text").Text; !strings.Contains(txt, seed) {
		t.Fatalf("new game seed field = %q, want %s", txt, seed)
	}
}

// practicePanToCell moves the selected structure cell into the usable centre
// of the viewport using real left-button drag input (production onMouseMove ->
// Camera.Pan), never by assigning cam fields directly. It returns true once
// the cell centre is comfortably on screen.
func practicePanToCell(t *testing.T, app *nsgotest.App, a *valleyApp, cell build.GridCell) bool {
	t.Helper()
	center := core.Point{X: 720, Y: 450}
	const safeW, safeH = 360.0, 260.0
	// Project without discarding off-screen points: WorldToScreen still returns
	// usable extrapolated coordinates for points in front of the camera, which
	// lets the pan drag head toward a site that starts outside the viewport.
	project := func() (core.Point, bool) {
		cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
		x := float32(cell.X+1) * build.BuildingModule
		z := float32(cell.Z+1) * build.BuildingModule
		y := a.mapData.HeightAt(x, z)
		if w := a.mapData.WaterAt(x, z); w > y {
			y = w
		}
		p, _, inView := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.viewW, a.viewH)
		return core.Point{X: core.Points(p.X), Y: core.Points(p.Y)}, inView
	}
	inSafe := func(p core.Point, inView bool) bool {
		return inView && p.X > 720-safeW && p.X < 720+safeW && p.Y > 450-safeH && p.Y < 450+safeH
	}
	for iter := 0; iter < 24; iter++ {
		p, inView := project()
		if inSafe(p, inView) {
			return true
		}
		dx := float64(720 - p.X)
		dy := float64(450 - p.Y)
		if math.IsNaN(dx) || math.IsNaN(dy) || math.Abs(dx) > 2000 || math.Abs(dy) > 2000 {
			dx, dy = 220, 140
		}
		if math.Abs(dx) < 1 && math.Abs(dy) < 1 {
			dx, dy = 80, 0
		}
		const maxDragX, maxDragY = 260.0, 180.0
		dx = math.Max(-maxDragX, math.Min(maxDragX, dx))
		dy = math.Max(-maxDragY, math.Min(maxDragY, dy))
		end := core.Point{X: center.X + core.Points(dx), Y: center.Y + core.Points(dy)}
		app.HoverAt("id:valley-root", center)
		app.Advance(16 * time.Millisecond)
		app.MouseDownAt("id:valley-root", center, core.MouseButtonLeft)
		app.Advance(16 * time.Millisecond)
		app.HoverAt("id:valley-root", end)
		app.Advance(16 * time.Millisecond)
		app.MouseUpAt("id:valley-root", end, core.MouseButtonLeft)
		app.Advance(16 * time.Millisecond)
	}
	p, inView := project()
	return inSafe(p, inView)
}

// practicePaintCells drives the real toolbar tool and mouse events for any
// structure kind using the CURRENT camera (the site must already be framed via
// real pan/zoom input). It verifies the structure count actually increased.
func practicePaintCells(t *testing.T, app *nsgotest.App, a *valleyApp, buttonID string, cells []build.GridCell, wantKind build.StructureKind) bool {
	t.Helper()
	before := len(a.mapData.Structures)
	app.Advance(32 * time.Millisecond)
	pressBuildTool(t, app, buttonID)
	if !a.Place.Active || a.Place.Kind != wantKind {
		return false
	}
	walk := paintWalk(cells)
	if len(walk) == 0 {
		walk = cells
	}
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok || p.X < 24 || p.X > 1416 || p.Y < 80 || p.Y > 820 {
			return false
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	return len(a.mapData.Structures) > before
}

// practicePanZoomInput sends a real left drag (pan) and wheel notch (zoom) so
// the practice fixture never writes Camera fields directly.
func practicePanZoomInput(app *nsgotest.App) {
	center := core.Point{X: 720, Y: 450}
	app.HoverAt("id:valley-root", center)
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", center, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	app.HoverAt("id:valley-root", core.Point{X: 820, Y: 500})
	app.Advance(16 * time.Millisecond)
	app.MouseUpAt("id:valley-root", core.Point{X: 820, Y: 500}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	app.Wheel("id:valley-root", core.Point{Y: -40}, core.Modifiers{})
	app.Advance(32 * time.Millisecond)
}

// TestFormalGamePracticeFlow exercises the 0.1.9 formal-game route through
// real UI input: title New Game -> operating camera -> road/cottage/farm ->
// pan/zoom -> reset -> pause/resume -> hide HUD -> return/continue. It is a
// logic (headless) companion to the screenshot motion fixtures.
func TestFormalGamePracticeFlow(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	artLockEnv(t, "/tmp/art-019-practice.png")
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1440, 900))
	if !a.onTitleScreen() {
		t.Fatal("default launch should show title")
	}
	practiceTypeSeed(t, app, "427")
	app.Press("id:new-game-start")
	waitForNewGameStarted(t, app, a)
	if a.onTitleScreen() || a.mode != modeGame {
		t.Fatalf("new game startup: title=%v mode=%v", a.onTitleScreen(), a.mode)
	}
	art019AssertGameCam(t, a, "formal new game")
	if !a.isTimePlaying() {
		t.Fatal("formal game should start with the clock playing")
	}
	bSite, fSite, ok := findValidSites(a, false)
	if !ok {
		t.Fatal("could not find buildable sites on new formal game")
	}
	// Find one dry free cell near the buildable sites for the road (never
	// overlapping the cottage/farm footprint), then paint it before building.
	used := map[build.GridCell]bool{}
	for _, c := range bSite.Cells {
		used[c] = true
	}
	for _, c := range fSite.Cells {
		used[c] = true
	}
	roadCell := build.GridCell{}
	foundRoad := false
	base := bSite.Cells[0]
	for r := 1; r <= 8 && !foundRoad; r++ {
		for dz := -r; dz <= r && !foundRoad; dz++ {
			for dx := -r; dx <= r && !foundRoad; dx++ {
				c := build.GridCell{X: base.X + dx, Z: base.Z + dz}
				if used[c] {
					continue
				}
				site, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{c})
				if ok && a.mapData.CanPlaceStructure(site) {
					roadCell, foundRoad = c, true
				}
			}
		}
	}
	if !foundRoad {
		t.Fatal("could not find a free road cell near the sites")
	}
	// Real player pan to each site before painting; placement itself must not
	// move the camera.
	if !practicePanToCell(t, app, a, roadCell) {
		t.Fatal("real pan could not bring road cell into view")
	}
	before := art019CamState(a)
	if !practicePaintCells(t, app, a, "place-road", []build.GridCell{roadCell}, build.StructureRoad) {
		t.Fatal("road tool could not paint a road")
	}
	if art019CamState(a) != before {
		t.Fatalf("road placement moved camera: %v -> %v", before, art019CamState(a))
	}
	// Refresh buildable sites after the road exists, then pan/paint cottage/farm.
	bSite, fSite, ok = findValidSites(a, false)
	if !ok {
		t.Fatal("no buildable sites after road")
	}
	if !practicePanToCell(t, app, a, bSite.Cells[0]) {
		t.Fatal("real pan could not bring cottage site into view")
	}
	before = art019CamState(a)
	if !practicePaintCells(t, app, a, "place-building", bSite.Cells, build.StructureCottage) {
		t.Fatal("building tool could not paint the cottage")
	}
	if art019CamState(a) != before {
		t.Fatalf("cottage placement moved camera: %v -> %v", before, art019CamState(a))
	}
	if !practicePanToCell(t, app, a, fSite.Cells[0]) {
		t.Fatal("real pan could not bring farm site into view")
	}
	before = art019CamState(a)
	if !practicePaintCells(t, app, a, "place-farm", fSite.Cells, build.StructureFarm) {
		t.Fatal("farm tool could not paint the farm")
	}
	if art019CamState(a) != before {
		t.Fatalf("farm placement moved camera: %v -> %v", before, art019CamState(a))
	}
	cottages := len(structuresOf(a.mapData, build.StructureCottage))
	farms := len(structuresOf(a.mapData, build.StructureFarm))
	roads := len(structuresOf(a.mapData, build.StructureRoad))
	if cottages != 1 || farms != 1 || roads < 1 {
		t.Fatalf("formal practice structures = cottages:%d farms:%d roads:%d, want 1/1/>=1", cottages, farms, roads)
	}
	// Real player pan/zoom input changes the camera; reset restores operating framing.
	practicePanZoomInput(app)
	if art019CamState(a) == art019CamState(&valleyApp{cam: camera.NewCamera()}) {
		t.Fatal("practice camera did not respond to pan/zoom")
	}
	keyStep(app, "f")
	art019AssertGameCam(t, a, "formal practice reset")
	// Pause / resume via the real HUD button.
	beforePlay := a.isTimePlaying()
	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if a.isTimePlaying() == beforePlay {
		t.Fatal("pause button did not toggle time")
	}
	app.Press("id:toggle-time-play")
	app.Advance(32 * time.Millisecond)
	if a.isTimePlaying() != beforePlay {
		t.Fatal("resume button did not restore time playing")
	}
	// Hide/show HUD via key binding h.
	app.Find("id:hud-overlay")
	keyStep(app, "h")
	app.Advance(32 * time.Millisecond)
	if a.hudVisible.GetUntracked() {
		t.Fatal("h did not hide HUD")
	}
	keyStep(app, "h")
	app.Advance(32 * time.Millisecond)
	if !a.hudVisible.GetUntracked() {
		t.Fatal("h did not restore HUD")
	}
	// Return to title auto-saves; Continue restores mode, structures and camera.
	camBefore := art019CamState(a)
	app.Post(func() { a.returnToTitle() })
	app.Advance(32 * time.Millisecond)
	if !a.onTitleScreen() {
		t.Fatal("returnToTitle did not show title")
	}
	art019AssertLegacyCam(t, a, "formal title backdrop")
	app.Press("id:title-continue")
	app.Advance(64 * time.Millisecond)
	if a.onTitleScreen() || a.mode != modeGame {
		t.Fatalf("continue state: title=%v mode=%v", a.onTitleScreen(), a.mode)
	}
	if got := art019CamState(a); got != camBefore {
		t.Fatalf("continue camera = %v, want saved %v", got, camBefore)
	}
	if len(structuresOf(a.mapData, build.StructureCottage)) != 1 || len(structuresOf(a.mapData, build.StructureFarm)) != 1 {
		t.Fatal("continue did not restore formal structures")
	}
}
