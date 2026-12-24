package app

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
)

// Fixed 0.1.4 art review framing. These scenes are deliberately small and
// deterministic: the same seed, season, clock, placement order, camera and
// animation phase must produce identical PNGs across color passes.
const (
	artSeed          = 427
	artSeason        = mapgen.SeasonSpring
	artTime          = 0.4201389 // 10:05 on the 24h clock
	artFixedElapsed  = 12 * time.Second
	artWindowW       = 1440
	artWindowH       = 900
	artVillageAnchor = -1
)

type artScene struct {
	name        string
	targetX     float32
	targetZ     float32
	dist        float32
	yaw         float32
	pitch       float32
	withVillage bool
}

var artScenes = map[string]artScene{
	"village": {name: "art-village", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78, withVillage: true},
	"wide":    {name: "art-wide", targetX: -2.0, targetZ: 19.0, dist: 84, yaw: -0.62, pitch: 0.78, withVillage: true},
	"yard":    {name: "art-yard", targetX: -5.5, targetZ: 19.5, dist: 30, yaw: -0.62, pitch: 0.72, withVillage: true},
	"forest":  {name: "art-forest", targetX: -48, targetZ: 22, dist: 44, yaw: -0.62, pitch: 0.86},
	"bank":    {name: "art-bank", targetX: -4, targetZ: -14, dist: 78, yaw: -0.62, pitch: 1.12},
}

// artPresetScenes are fixed cameras for real terrain preset spot checks
// (seed 512). They are separate from the five 0.1.4 art-* entries.
var artPresetScenes = map[string]artScene{
	"forest": {name: "preset-forest", targetX: -48, targetZ: 22, dist: 44, yaw: -0.62, pitch: 0.86},
	"open":   {name: "preset-open", targetX: -4, targetZ: 8, dist: 64, yaw: -0.62, pitch: 0.92},
}

// Fixed ordered structure sites for the 0.1.4 village scenes. They are the
// exact cells found on seed 427 spring during framing; the fixture never
// searches for alternatives. A changed map that invalidates a site fails the
// shot instead of silently reframing.
func artBrushCells(anchors []build.GridCell, ax, az int) []build.GridCell {
	var cells []build.GridCell
	for _, an := range anchors {
		for _, c := range build.BrushCells(an) {
			cells = append(cells, build.GridCell{X: ax + c.X, Z: az + c.Z})
		}
	}
	return cells
}

func artBigCottageAnchors() []build.GridCell {
	var anchors []build.GridCell
	for z := 0; z < 4; z++ {
		for x := 0; x < 7; x++ {
			if z < 2 || x < 3 || x > 4 {
				anchors = append(anchors, build.GridCell{X: x, Z: z})
			}
		}
	}
	return anchors
}

func artSmallCottageAnchors() []build.GridCell {
	return []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 0, Z: 1}}
}

func artFarmAnchors() []build.GridCell {
	return []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 1, Z: 1}, {X: 2, Z: 1}, {X: 3, Z: 1},
		{X: 0, Z: 2}, {X: 1, Z: 2}, {X: 2, Z: 2},
	}
}

// artRoadCells is the fixed winding lane: from the south meadow up past the
// south-west cottage, east between the big cottage and the farm, then north
// past the farm to the east cottage.
var artRoadCells = []build.GridCell{
	{X: -9, Z: 21}, {X: -9, Z: 20}, {X: -9, Z: 19}, {X: -9, Z: 18}, {X: -9, Z: 17}, {X: -9, Z: 16}, {X: -9, Z: 15},
	{X: -8, Z: 15}, {X: -7, Z: 15}, {X: -6, Z: 15}, {X: -5, Z: 15}, {X: -4, Z: 15}, {X: -3, Z: 15}, {X: -2, Z: 15},
	{X: -1, Z: 15}, {X: 0, Z: 15}, {X: 1, Z: 15}, {X: 2, Z: 15}, {X: 3, Z: 15}, {X: 4, Z: 15}, {X: 5, Z: 15},
	{X: 5, Z: 14}, {X: 5, Z: 13}, {X: 5, Z: 12}, {X: 5, Z: 11}, {X: 5, Z: 10}, {X: 5, Z: 9}, {X: 4, Z: 9}, {X: 3, Z: 9}, {X: 2, Z: 9},
}

type artStructureSpec struct {
	kind  build.StructureKind
	cells []build.GridCell
}

func artVillageSpecs() []artStructureSpec {
	return []artStructureSpec{
		{build.StructureCottage, artBrushCells(artBigCottageAnchors(), -10, 10)},
		{build.StructureFarm, artBrushCells(artFarmAnchors(), 0, 10)},
		{build.StructureCottage, artBrushCells(artSmallCottageAnchors(), 2, 6)},
		{build.StructureCottage, artBrushCells(irregularBuildingCells(), -7, 16)},
		{build.StructureRoad, artRoadCells},
	}
}

// artEnvCleared lists every environment override that can alter startup,
// loading, terrain, site placement or shell framing. Art fixtures neutralize
// them with test-scoped t.Setenv instead of mutating bare process state.
var artEnvCleared = []string{
	"VALLEYHAVEN_TITLE", "VALLEYHAVEN_NEW_GAME", "VALLEYHAVEN_LOADING", "VALLEYHAVEN_SETTINGS",
	"VALLEYHAVEN_SETTINGS_TAB", "VALLEYHAVEN_PANEL", "VALLEYHAVEN_BUILD_MENU", "VALLEYHAVEN_BUILD_TOOL",
	"VALLEYHAVEN_DEMO_SITES", "VALLEYHAVEN_DEMO_ROAD", "VALLEYHAVEN_DEMO_HOVER", "VALLEYHAVEN_CAM",
	"VALLEYHAVEN_RELIEF", "VALLEYHAVEN_LOADING_PREVIEW",
}

// artLockEnv pins the fixed 0.1.4 scene inputs (seed, season, clock, pause and
// output path) and blanks every other host override for this test's lifetime.
func artLockEnv(t *testing.T, shotPath string) {
	t.Helper()
	for _, k := range artEnvCleared {
		t.Setenv(k, "")
	}
	t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(artSeed))
	t.Setenv("VALLEYHAVEN_SEASON", fmt.Sprint(artSeason))
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	t.Setenv("VALLEYHAVEN_SHOT", shotPath)
}

// artTerrainError reports whether generated params deviate from the fixed
// 0.1.4 art fixture (seed, season and the five terrain sliders).
func artTerrainError(p mapgen.Params) error {
	if p.Seed != artSeed || p.Season != artSeason ||
		math.Abs(float64(p.ValleySize-1.0)) > 1e-4 ||
		math.Abs(float64(p.MountainHeight-28.0)) > 1e-4 ||
		math.Abs(float64(p.WaterLevel-0.5)) > 1e-4 ||
		math.Abs(float64(p.ValleyRelief-1.0)) > 1e-4 ||
		math.Abs(float64(p.ForestDensity-0.5)) > 1e-4 {
		return fmt.Errorf("art terrain lock failed: seed=%d season=%d size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f",
			p.Seed, p.Season, p.ValleySize, p.MountainHeight, p.WaterLevel, p.ValleyRelief, p.ForestDensity)
	}
	return nil
}

// artCheckTerrain verifies the five generated terrain parameters actually used
// by the map, independent of how the host environment was configured.
func artCheckTerrain(t *testing.T, a *valleyApp) mapgen.Params {
	t.Helper()
	p := a.mapData.Params
	if err := artTerrainError(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func artCountWithin(m *mapgen.Map, x0, z0, x1, z1 float32) (trees, bushes, rocks, tufts int) {
	for i := range m.Trees {
		p := m.Trees[i].Pos
		if p.X >= x0 && p.X <= x1 && p.Z >= z0 && p.Z <= z1 {
			trees++
		}
	}
	for i := range m.Bushes {
		p := m.Bushes[i].Pos
		if p.X >= x0 && p.X <= x1 && p.Z >= z0 && p.Z <= z1 {
			bushes++
		}
	}
	for i := range m.Rocks {
		p := m.Rocks[i].Pos
		if p.X >= x0 && p.X <= x1 && p.Z >= z0 && p.Z <= z1 {
			rocks++
		}
	}
	for i := range m.Tufts {
		p := m.Tufts[i].Pos
		if p.X >= x0 && p.X <= x1 && p.Z >= z0 && p.Z <= z1 {
			tufts++
		}
	}
	return
}

// artCheckSceneAnchors validates non-village scenes with colour-independent
// anchors: terrain probes, water/land depth, screen visibility and minimum
// feature counts inside the shot region. It guards against bad terrain inputs
// or reframing that richer colour statistics alone would not catch.
func artCheckSceneAnchors(t *testing.T, a *valleyApp, scene artScene) {
	t.Helper()
	m := a.mapData
	switch scene.name {
	case "art-forest":
		const x, z = -48.0, 22.0
		h := m.HeightAt(x, z)
		if math.Abs(float64(h-1.421)) > 0.05 || h <= m.WaterAt(x, z)+0.2 {
			t.Fatalf("art-forest terrain anchor changed: height=%.3f water=%.3f", h, m.WaterAt(x, z))
		}
		for _, pt := range [][2]float32{{-60, 22}, {-35, 22}, {-48, 5}} {
			px, py, vis := artScreen(a, pt[0], pt[1])
			if !vis || px < 24 || px > a.viewW-24 || py < 70 || py > a.viewH-90 {
				t.Fatalf("art-forest anchor (%.0f,%.0f) out of frame at (%.0f,%.0f) visible=%v", pt[0], pt[1], px, py, vis)
			}
		}
		trees, bushes, rocks, tufts := artCountWithin(m, -75, -35, -20, 80)
		if trees < 80 || bushes < 30 || rocks < 4 || tufts < 2000 {
			t.Fatalf("art-forest scene features too sparse: trees=%d bushes=%d rocks=%d tufts=%d", trees, bushes, rocks, tufts)
		}
		t.Logf("art-forest anchors: height=%.3f trees=%d bushes=%d rocks=%d tufts=%d", h, trees, bushes, rocks, tufts)
	case "art-bank":
		const wx, wz = -4.0, -14.0
		wh := m.HeightAt(wx, wz)
		ww := m.WaterAt(wx, wz)
		if ww-wh < 0.3 {
			t.Fatalf("art-bank water anchor changed: height=%.3f water=%.3f", wh, ww)
		}
		const lx, lz = -20.0, -14.0
		lh := m.HeightAt(lx, lz)
		if lh <= m.WaterAt(lx, lz)+0.2 {
			t.Fatalf("art-bank land anchor changed: height=%.3f water=%.3f", lh, m.WaterAt(lx, lz))
		}
		for _, pt := range [][2]float32{{-4, -14}, {-20, -14}} {
			px, py, vis := artScreen(a, pt[0], pt[1])
			if !vis || px < 24 || px > a.viewW-24 || py < 70 || py > a.viewH-90 {
				t.Fatalf("art-bank anchor (%.0f,%.0f) out of frame at (%.0f,%.0f) visible=%v", pt[0], pt[1], px, py, vis)
			}
		}
		trees, bushes, rocks, tufts := artCountWithin(m, -35, -60, 40, 30)
		if trees < 40 || bushes < 30 || rocks < 10 || tufts < 2000 {
			t.Fatalf("art-bank scene features too sparse: trees=%d bushes=%d rocks=%d tufts=%d", trees, bushes, rocks, tufts)
		}
		t.Logf("art-bank anchors: center height=%.3f water=%.3f land=%.3f trees=%d bushes=%d rocks=%d tufts=%d", wh, ww, lh, trees, bushes, rocks, tufts)
	}
}

// TestArtRenders captures the fixed 0.1.4 review scenes (art-village,
// art-wide, art-yard, art-forest, art-bank) as lossless 1440x900 window PNGs.
// Seed, season, clock, paused state, site order and animation phase are locked
// here; the window size is always 1440x900 (2x surface PNG on macOS).
var errArtNotRequested = fmt.Errorf("VALLEYHAVEN_ART is not set")

// resolveArtRequest validates the fixed art scene + PNG output request.
func resolveArtRequest(getenv func(string) string) (artScene, string, error) {
	sceneKey := strings.TrimSpace(getenv("VALLEYHAVEN_ART"))
	if sceneKey == "" {
		return artScene{}, "", errArtNotRequested
	}
	scene, ok := artScenes[sceneKey]
	if !ok {
		return artScene{}, "", fmt.Errorf("VALLEYHAVEN_ART must be one of village|wide|yard|forest|bank, got %q", sceneKey)
	}
	shotPath := strings.TrimSpace(getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		return artScene{}, "", errors.New("VALLEYHAVEN_SHOT is required for TestArtRenders")
	}
	if filepath.Base(shotPath) != scene.name+".png" {
		return artScene{}, "", fmt.Errorf("art shot output must be %s.png, got %s", scene.name, filepath.Base(shotPath))
	}
	return scene, shotPath, nil
}

// artPlaceVillage applies the fixed ordered village sites through the real
// incremental overlay path (never regenerating terrain) and verifies counts.
func artPlaceVillage(t *testing.T, app *nsgotest.App, a *valleyApp) []build.Structure {
	t.Helper()
	var placed []build.Structure
	var placeErr error
	app.Post(func() {
		for i, spec := range artVillageSpecs() {
			site, ok := build.NewStructureSite(spec.kind, spec.cells)
			if !ok {
				placeErr = fmt.Errorf("art site %d invalid for kind %v", i, spec.kind)
				return
			}
			if !a.placeStructureSite(site) {
				placeErr = fmt.Errorf("art site %d rejected for kind %v (target=%+v)", i, spec.kind, site)
				return
			}
			placed = append(placed, a.mapData.Structures[len(a.mapData.Structures)-1])
		}
	})
	app.Advance(16 * time.Millisecond)
	if placeErr != nil {
		t.Fatal(placeErr)
	}
	cottages := structuresOf(a.mapData, build.StructureCottage)
	farms := structuresOf(a.mapData, build.StructureFarm)
	roads := structuresOf(a.mapData, build.StructureRoad)
	if len(cottages) < 3 || len(farms) != 1 || len(roads) != 1 {
		t.Fatalf("art village fixture incomplete: cottages=%d farms=%d roads=%d", len(cottages), len(farms), len(roads))
	}
	return placed
}

func TestArtRenders(t *testing.T) {
	scene, shotPath, err := resolveArtRequest(os.Getenv)
	if errors.Is(err, errArtNotRequested) {
		t.Skip("set VALLEYHAVEN_ART (village|wide|yard|forest|bank) and VALLEYHAVEN_SHOT to render an art frame")
	}
	if err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, shotPath)

	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("art scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if math.Abs(float64(a.timeOfDay-artTime)) > 0.002 {
		t.Fatalf("art clock = %v, want ~10:05 (%v)", a.timeOfDay, artTime)
	}
	if a.timePlayingDefault {
		t.Fatal("art scenes must start paused")
	}

	var placed []build.Structure
	if scene.withVillage {
		placed = artPlaceVillage(t, app, a)
	}

	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	a.cam.Clamp()
	// Let the GPU pick up the placed structures and new albedo tiles first.
	app.Advance(120 * time.Millisecond)
	// Lock the wind/water animation phase to the same moment as other passes:
	// the final advance below adds 32 ms, landing the captured frame on
	// artFixedElapsed.
	a.elapsed = artFixedElapsed - 32*time.Millisecond
	app.Advance(32 * time.Millisecond)

	if scene.withVillage {
		artCheckFraming(t, a, scene)
	} else {
		artCheckSceneAnchors(t, a, scene)
	}
	img, err := app.GPUReadPixels("id:valley-gpu")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w < 1200 || h < 700 {
		t.Fatalf("art shot too small: %dx%d", w, h)
	}
	app.Find("id:hud-overlay")
	if err := artCheckWorldPixels(img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(shotPath), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(shotPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	structDesc := "none"
	if len(placed) > 0 {
		var b strings.Builder
		for i, st := range placed {
			if i > 0 {
				b.WriteString(";")
			}
			fmt.Fprintf(&b, "%s cells=%d pos=(%.2f,%.2f)", st.Kind, len(st.Cells), st.Pos.X, st.Pos.Z)
		}
		structDesc = b.String()
	}
	log.Printf("art shot: name=%s seed=%d season=%d time=%.4f playing=%v terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) features=(trees=%d bushes=%d rocks=%d tufts=%d) window=%dx%d pixels=%dx%d cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs structures=[%s] shot=%s",
		scene.name, terrain.Seed, terrain.Season, a.timeOfDay, a.timePlayingDefault,
		terrain.ValleySize, terrain.MountainHeight, terrain.WaterLevel, terrain.ValleyRelief, terrain.ForestDensity,
		len(a.mapData.Trees), len(a.mapData.Bushes), len(a.mapData.Rocks), len(a.mapData.Tufts),
		artWindowW, artWindowH, w, h,
		a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, a.elapsed.Seconds(), structDesc, shotPath)
	t.Logf("art shot %s: window=%dx%d pixels=%dx%d cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs structures=[%s]",
		scene.name, artWindowW, artWindowH, w, h, a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, a.elapsed.Seconds(), structDesc)
}

func artScreen(a *valleyApp, x, z float32) (float32, float32, bool) {
	cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
	y := a.mapData.HeightAt(x, z)
	if w := a.mapData.WaterAt(x, z); w > y {
		y = w
	}
	p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.viewW, a.viewH)
	return p.X, p.Y, vis
}

func artCheckFraming(t *testing.T, a *valleyApp, scene artScene) {
	t.Helper()
	cottages := structuresOf(a.mapData, build.StructureCottage)
	farms := structuresOf(a.mapData, build.StructureFarm)
	roads := structuresOf(a.mapData, build.StructureRoad)
	if len(cottages) < 3 || len(farms) < 1 || len(roads) < 1 {
		t.Fatalf("art framing incomplete: cottages=%d farms=%d roads=%d", len(cottages), len(farms), len(roads))
	}
	for _, item := range []struct {
		name string
		st   *build.Structure
	}{
		{"cottage-1", cottages[0]}, {"cottage-2", cottages[1]}, {"cottage-3", cottages[2]}, {"farm", farms[0]}, {"road", roads[0]},
	} {
		x, z := item.st.Pos.X, item.st.Pos.Z
		if item.name == "road" {
			c := item.st.Cells[len(item.st.Cells)/2]
			x, z = (float32(c.X)+0.5)*build.BuildingModule, (float32(c.Z)+0.5)*build.BuildingModule
		}
		px, py, vis := artScreen(a, x, z)
		if !vis || px < 40 || px > a.viewW-40 || py < 70 || py > a.viewH-90 {
			t.Fatalf("%s %s center out of usable frame at (%.0f,%.0f) visible=%v", scene.name, item.name, px, py, vis)
		}
	}
	if scene.name == "art-village" {
		// Main house width target is 8-11% of frame width; keep a guard band so
		// accidental reframing fails instead of silently slipping through.
		var main *build.Cottage
		for i := range cottages {
			for j := range cottages[i].Huts {
				h := &cottages[i].Huts[j]
				if main == nil || h.Width > main.Width {
					main = h
				}
			}
		}
		if main == nil {
			t.Fatal("art village has no cottage hut")
		}
		// Project the whole roof footprint (width along Right, depth across)
		// to measure the on-screen silhouette width, not one roof edge.
		cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
		const overhang = 0.0
		hw, hd := main.Width*0.5+overhang, main.Depth*0.5+overhang
		rx, rz := main.Right.X, main.Right.Z
		fx, fz := -rz, rx
		minX, maxX := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		okCorners := true
		for _, su := range []float32{-1, 1} {
			for _, sv := range []float32{-1, 1} {
				pt := math3d.Vec3{
					X: main.Pos.X + rx*hw*su + fx*hd*sv,
					Y: main.Pos.Y + 1.0,
					Z: main.Pos.Z + rz*hw*su + fz*hd*sv,
				}
				p, _, vis := cam.WorldToScreen(pt, a.viewW, a.viewH)
				if !vis {
					okCorners = false
					continue
				}
				if p.X < minX {
					minX = p.X
				}
				if p.X > maxX {
					maxX = p.X
				}
			}
		}
		if !okCorners {
			t.Fatal("art-village main house roof not fully visible")
		}
		pct := float32(math.Abs(float64(maxX-minX))) / a.viewW * 100
		t.Logf("art-village main house width = %.2f%% of frame", pct)
		if pct < 8 || pct > 11 {
			t.Fatalf("art-village main house width = %.2f%% of frame, target 8-11%%", pct)
		}
	}
}

func artCheckWorldPixels(img *image.RGBA) error {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	// Sample the central world area away from the HUD bars. A blank world or
	// a HUD-only frame has almost no colour/spatial variety here.
	seen := make(map[[3]byte]int)
	var samples int
	for y := h * 14 / 100; y < h*86/100; y += maxIntArt(h/120, 1) {
		for x := w * 6 / 100; x < w*94/100; x += maxIntArt(w/160, 1) {
			r, g, bl, _ := img.At(x, y).RGBA()
			key := [3]byte{byte(r >> 8), byte(g >> 8), byte(bl >> 8)}
			seen[key]++
			samples++
		}
	}
	if samples < 400 || len(seen) < 80 {
		return fmt.Errorf("art shot world layer looks blank: samples=%d distinct=%d", samples, len(seen))
	}
	return nil
}

func maxIntArt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func TestArtRequestValidation(t *testing.T) {
	env := func(kv map[string]string) func(string) string {
		return func(k string) string { return kv[k] }
	}
	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"unset", map[string]string{}, "not set"},
		{"unknown scene", map[string]string{"VALLEYHAVEN_ART": "lake", "VALLEYHAVEN_SHOT": "/tmp/art-lake.png"}, "must be one of"},
		{"missing shot", map[string]string{"VALLEYHAVEN_ART": "village"}, "VALLEYHAVEN_SHOT is required"},
		{"wrong basename", map[string]string{"VALLEYHAVEN_ART": "village", "VALLEYHAVEN_SHOT": "/tmp/other.png"}, "must be art-village.png"},
		{"wrong dir is fine", map[string]string{"VALLEYHAVEN_ART": "bank", "VALLEYHAVEN_SHOT": "/tmp/deep/art-bank.png"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scene, shot, err := resolveArtRequest(env(tc.env))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if scene.name == "" || shot == "" {
					t.Fatalf("resolved empty request: %+v %q", scene, shot)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestArtEnvLockClearsHostOverrides(t *testing.T) {
	for _, k := range []string{
		"VALLEYHAVEN_RELIEF", "VALLEYHAVEN_SEED", "VALLEYHAVEN_SEASON", "VALLEYHAVEN_TIME",
		"VALLEYHAVEN_TIME_PLAY", "VALLEYHAVEN_CAM", "VALLEYHAVEN_DEMO_SITES", "VALLEYHAVEN_TITLE",
		"VALLEYHAVEN_LOADING_PREVIEW",
	} {
		t.Setenv(k, "hostile")
	}
	t.Setenv("VALLEYHAVEN_RELIEF", "0.2")
	artLockEnv(t, "/tmp/art-village.png")
	for _, k := range artEnvCleared {
		if got := os.Getenv(k); got != "" {
			t.Fatalf("artLockEnv left %s=%q", k, got)
		}
	}
	for k, want := range map[string]string{
		"VALLEYHAVEN_SEED":      fmt.Sprint(artSeed),
		"VALLEYHAVEN_SEASON":    fmt.Sprint(artSeason),
		"VALLEYHAVEN_TIME":      "10:05",
		"VALLEYHAVEN_TIME_PLAY": "0",
		"VALLEYHAVEN_SHOT":      "/tmp/art-village.png",
	} {
		if got := os.Getenv(k); got != want {
			t.Fatalf("artLockEnv %s=%q, want %q", k, got, want)
		}
	}
}

// TestArtPresetRenders captures a real in-game terrain preset (not just a
// camera name) for the second-seed spot check. VALLEYHAVEN_ART_PRESET=forest|open
// uses terrainPresets levels at seed 512 and records its actual parameters.
func TestArtPresetRenders(t *testing.T) {
	preset := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART_PRESET"))
	if preset == "" {
		t.Skip("set VALLEYHAVEN_ART_PRESET=forest and VALLEYHAVEN_SHOT to render a preset frame")
	}
	idx := -1
	for i, p := range terrainPresets {
		if strings.TrimSpace(preset) == strings.TrimPrefix(p.id, "new-game-preset-") {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("unsupported VALLEYHAVEN_ART_PRESET %q (want forest)", preset)
	}
	shotPath := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" || filepath.Base(shotPath) != "preset-"+preset+".png" {
		t.Fatalf("preset shot output must be preset-%s.png, got %q", preset, filepath.Base(shotPath))
	}
	scene, ok := artPresetScenes[preset]
	if !ok {
		t.Fatalf("no fixed camera for preset %q", preset)
	}
	artLockEnv(t, shotPath)
	const presetSeed = 512
	t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(presetSeed))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("preset scene has no generated map")
	}
	var want mapgen.Params
	var genErr error
	app.Post(func() {
		want = a.newGameParams(presetSeed, terrainPresets[idx].levels)
		m := mapgen.Generate(want)
		if m == nil {
			genErr = errors.New("preset map generation failed")
			return
		}
		a.params = want
		a.mapData = m
		a.mapDuration = m.Stats.Duration
		a.mapRev++
		// Test-only map swap must notify the same reactive tick HUD stats use.
		if a.mapTick != nil {
			a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
		}
	})
	app.Advance(240 * time.Millisecond)
	if genErr != nil {
		t.Fatal(genErr)
	}
	if got, want := app.Find("id:stat-trees").Text, fmt.Sprint(len(a.mapData.Trees)); got != want {
		t.Fatalf("preset HUD stat-trees = %q, want %q after map swap", got, want)
	}
	got := a.mapData.Params
	if got.Seed != want.Seed || got.Season != want.Season ||
		math.Abs(float64(got.ValleySize-want.ValleySize)) > 1e-4 ||
		math.Abs(float64(got.MountainHeight-want.MountainHeight)) > 1e-4 ||
		math.Abs(float64(got.WaterLevel-want.WaterLevel)) > 1e-4 ||
		math.Abs(float64(got.ValleyRelief-want.ValleyRelief)) > 1e-4 ||
		math.Abs(float64(got.ForestDensity-want.ForestDensity)) > 1e-4 {
		t.Fatalf("preset params mismatch: got %+v want %+v", got, want)
	}
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	a.cam.Clamp()
	app.Advance(120 * time.Millisecond)
	a.elapsed = artFixedElapsed - 32*time.Millisecond
	app.Advance(32 * time.Millisecond)
	img, err := app.GPUReadPixels("id:valley-gpu")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	if err := artCheckWorldPixels(img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(shotPath), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(shotPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	log.Printf("art preset shot: preset=%s seed=%d season=%d time=%.4f playing=%v terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) window=%dx%d pixels=%dx%d trees=%d shot=%s",
		preset, got.Seed, got.Season, a.timeOfDay, a.timePlayingDefault,
		got.ValleySize, got.MountainHeight, got.WaterLevel, got.ValleyRelief, got.ForestDensity,
		artWindowW, artWindowH, w, h, len(a.mapData.Trees), shotPath)
}

func TestArtTerrainLockRejectsOverrides(t *testing.T) {
	base := mapgen.Params{
		Seed: artSeed, Season: artSeason,
		ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5, ValleyRelief: 1.0, ForestDensity: 0.5,
	}
	if err := artTerrainError(base); err != nil {
		t.Fatalf("valid terrain rejected: %v", err)
	}
	cases := []struct {
		name string
		edit func(*mapgen.Params)
	}{
		{"seed", func(p *mapgen.Params) { p.Seed = 999 }},
		{"season", func(p *mapgen.Params) { p.Season = mapgen.SeasonSummer }},
		{"valley size", func(p *mapgen.Params) { p.ValleySize = 1.15 }},
		{"mountain height", func(p *mapgen.Params) { p.MountainHeight = 36 }},
		{"water level", func(p *mapgen.Params) { p.WaterLevel = 0.68 }},
		{"valley relief", func(p *mapgen.Params) { p.ValleyRelief = 0.2 }},
		{"forest density", func(p *mapgen.Params) { p.ForestDensity = 1.3 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := base
			tc.edit(&p)
			if err := artTerrainError(p); err == nil {
				t.Fatalf("art terrain lock accepted altered %s: %+v", tc.name, p)
			}
		})
	}
}

// TestArtMotionRenders captures numbered frames in one continuous session for
// the 0.1.5-D/r02 LOD evidence: art-forest normal zoom 160 -> 44 -> 160,
// the fine bidirectional probe around tree #794 at its actual enter/exit
// thresholds, then a slow pan across the art-village A region at dist 56.
// Set VALLEYHAVEN_MOTION_DIR=<dir> to write frames; the fixed clock/animation
// phase and camera route are shared by every frame.
func TestArtMotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_MOTION_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_MOTION_DIR to render the continuous LOD motion frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	probeDir := filepath.Join(dir, "probe")
	if err := os.MkdirAll(probeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, dir+"/motion.png")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("motion scene has no generated map")
	}
	artCheckTerrain(t, a)
	const probeIndex = 794
	if len(a.mapData.Trees) <= probeIndex {
		t.Fatalf("motion probe tree %d missing: trees=%d", probeIndex, len(a.mapData.Trees))
	}
	probeTree := a.mapData.Trees[probeIndex]
	forest := artScenes["forest"]
	a.cam.TargetX, a.cam.TargetZ = forest.targetX, forest.targetZ
	a.cam.Yaw, a.cam.Pitch = forest.yaw, forest.pitch
	a.cam.Dist = 160
	a.cam.Clamp()
	app.Advance(120 * time.Millisecond)

	// Exact projection mirrored from internal/render/lod.go selectNaturalLOD:
	// physical frame height, eye-to-instance-centre distance and tree span.
	// LOD thresholds are 260 px enter / 195 px exit for trees.
	const (
		artTreeEnterPx = float32(260)
		artTreeExitPx  = float32(195)
		artCamFOV      = float32(0.56)
	)
	probeNear := false
	probeFlips := 0
	frame := 0
	savePNG := func(path string, img *image.RGBA) {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			_ = f.Close()
			t.Fatalf("encode %s: %v", path, err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	// motionReadback reads the GPU surface until the capture is stable across
	// two reads 1.5 s apart and differs from the recent frames in prev. On a
	// native target GPUReadPixels shows the window as WindowServer composites
	// it: with a manual clock the readback can still show an earlier capture's
	// frame (whole stretches of unchanged PNGs that way), and the wait only
	// verifies the settled frame, never alters it. The routes step the camera
	// before every capture, so a frame stuck on an earlier camera state is
	// rejected and re-read until the composite catches up.
	motionReadback := func(what string, prev [][]byte) *image.RGBA {
		start := time.Now()
		for tries := 1; ; tries++ {
			time.Sleep(1500 * time.Millisecond)
			img, err := app.GPUReadPixels("id:valley-gpu")
			if err != nil {
				t.Fatalf("motion GPUReadPixels %s: %v", what, err)
			}
			time.Sleep(1500 * time.Millisecond)
			img2, err := app.GPUReadPixels("id:valley-gpu")
			if err != nil {
				t.Fatalf("motion GPUReadPixels %s: %v", what, err)
			}
			if bytes.Equal(img.Pix, img2.Pix) {
				fresh := true
				for _, p := range prev {
					if bytes.Equal(img.Pix, p) {
						fresh = false
						break
					}
				}
				if fresh {
					return img
				}
			}
			if time.Since(start) > 45*time.Second {
				t.Fatalf("motion capture %s never settled on a fresh frame after %d tries (%v)", what, tries, time.Since(start).Round(time.Second))
			}
		}
	}
	var recents [][]byte // accepted frame pixels; the next capture must differ
	var physH float32    // measured readback height; 2x machines report 1800, 1x machines 900
	capture := func(label string, cropProbe bool) {
		frame++
		// Let the camera/LOD change commit for several frames before taking
		// the readback; a short 32 ms-only step can return the previous frame
		// while the log already shows the new distance. Then lock animation
		// phase for the captured frame.
		app.Advance(120 * time.Millisecond)
		a.elapsed = artFixedElapsed - 32*time.Millisecond
		app.Advance(32 * time.Millisecond)
		img := motionReadback(fmt.Sprintf("frame %03d %s", frame, label), recents)
		recents = append(recents, img.Pix)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		name := fmt.Sprintf("%03d-%s.png", frame, label)
		savePNG(filepath.Join(dir, name), img)

		physH = float32(img.Bounds().Dy())
		cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
		span := float32(8.5) * probeTree.Scale
		if probeTree.Kind == mapgen.TreeConifer {
			span = float32(10.5) * probeTree.Scale
		}
		center := math3d.Vec3{X: probeTree.Pos.X, Y: probeTree.Pos.Y + span*0.5, Z: probeTree.Pos.Z}
		dx, dy, dz := center.X-cam.Pos.X, center.Y-cam.Pos.Y, center.Z-cam.Pos.Z
		eyeDist := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
		if eyeDist < 1 {
			eyeDist = 1
		}
		pxPerMeter := physH / (2 * float32(math.Tan(float64(artCamFOV)*0.5)))
		probePx := span / eyeDist * pxPerMeter
		was := probeNear
		if probeNear {
			probeNear = probePx >= artTreeExitPx
		} else {
			probeNear = probePx >= artTreeEnterPx
		}
		flip := "-"
		if probeNear != was {
			probeFlips++
			if probeNear {
				flip = "ENTER"
			} else {
				flip = "EXIT"
			}
		}
		screen, _, visible := cam.WorldToScreen(center, a.viewW, a.viewH)
		log.Printf("MOTION frame=%03d label=%s dist=%.2f target=(%.2f,%.2f) yaw=%.3f pitch=%.3f view_px=%dx%d", frame, label, a.cam.Dist, a.cam.TargetX, a.cam.TargetZ, a.cam.Yaw, a.cam.Pitch, img.Bounds().Dx(), img.Bounds().Dy())
		if !strings.HasPrefix(label, "village-pan") {
			log.Printf("PROBE frame=%03d tree=%d pos=(%.4f,%.4f,%.4f) scale=%.4f span=%.3f eye_dist=%.3f px=%.3f was=%v near=%v flip=%s screen=(%.1f,%.1f) visible=%v", frame, probeIndex, probeTree.Pos.X, probeTree.Pos.Y, probeTree.Pos.Z, probeTree.Scale, span, eyeDist, probePx, was, probeNear, flip, screen.X, screen.Y, visible)
		}
		if cropProbe && visible {
			// Crop around the projected tree at physical pixel scale. The same
			// frame's full PNG stays next to it for unclipped comparison.
			sx := int(screen.X / a.viewW * float32(img.Bounds().Dx()))
			sy := int(screen.Y / a.viewH * float32(img.Bounds().Dy()))
			const half = 320
			r := image.Rect(sx-half, sy-half, sx+half, sy+half).Intersect(img.Bounds())
			if !r.Empty() {
				sub, ok := img.SubImage(r).(*image.RGBA)
				if ok {
					savePNG(filepath.Join(probeDir, fmt.Sprintf("crop-%03d-d%.2f-near%v.png", frame, a.cam.Dist, probeNear)), sub)
				}
			}
		}
	}
	// 1) Normal same-session push-in / pull-out.
	zoom := []float32{160, 140, 120, 100, 85, 75, 68, 64, 60, 56, 52, 50, 48, 46, 44, 46, 48, 50, 52, 56, 60, 64, 68, 72, 76, 85, 100, 120, 140, 160}
	for _, d := range zoom {
		a.cam.Dist = d
		a.cam.Clamp()
		capture(fmt.Sprintf("forest-d%03.0f", d), false)
	}
	// 2) Fine bidirectional probe around Trees[794]; actual pixel thresholds
	// are 260 px enter / 195 px exit. Each step saves full + tree crop. The
	// step distances depend on the physical frame height, because the LOD
	// thresholds count physical pixels: the 2x review machine (1800 px) keeps
	// the historical route, a 1x machine (900 px) walks the same 260/195 px
	// crossings of its own frame at the distances below. Add a route for any
	// other backing scale instead of reusing a mismatched one.
	var probeRoute []float32
	switch int(physH) {
	case 1800:
		probeRoute = []float32{75, 74.75, 74.5, 74.25, 74, 68, 102.75, 103, 103.25, 103.5, 103.75}
	case 900:
		probeRoute = []float32{30.5, 30.25, 30, 29.75, 29.5, 28.25, 45.25, 45.5, 45.75, 46, 46.25}
	default:
		t.Fatalf("no probe794 route for a %.0f px frame height; add one for this backing scale", physH)
	}
	log.Printf("TREE_PROBE index=%d pos=(%.4f,%.4f,%.4f) scale=%.4f kind=%v enter_px=%.0f exit_px=%.0f view_physical_h=%.0f route=%v", probeIndex, probeTree.Pos.X, probeTree.Pos.Y, probeTree.Pos.Z, probeTree.Scale, probeTree.Kind, artTreeEnterPx, artTreeExitPx, physH, probeRoute)
	for _, d := range probeRoute {
		a.cam.Dist = d
		a.cam.Clamp()
		capture(fmt.Sprintf("probe794-d%05.2f", d), true)
	}
	if probeFlips < 2 {
		t.Fatalf("tree %d probe did not observe both enter and exit flips: flips=%d", probeIndex, probeFlips)
	}
	// 3) Operating-distance slow pan across the art-village A region.
	artPlaceVillage(t, app, a)
	village := artScenes["village"]
	a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch = village.targetZ, village.dist, village.yaw, village.pitch
	for i := 0; i < 12; i++ {
		a.cam.TargetX = village.targetX - 4 + float32(i)*0.9
		a.cam.Clamp()
		capture(fmt.Sprintf("village-pan-%02d", i), false)
	}
}
