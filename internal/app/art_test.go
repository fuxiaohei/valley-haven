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
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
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

// artLockEnv pins the fixed scene inputs (seed, season, the 10:05 clock,
// pause and output path) and blanks every other host override for this test's
// lifetime.
func artLockEnv(t *testing.T, shotPath string) {
	t.Helper()
	artLockEnvAt(t, shotPath, "10:05")
}

// artLockEnvAt pins the same inputs at another clock time for the 0.1.6
// five-time shadow matrix. VALLEYHAVEN_SHADOW_LAYERS passes through (default
// all layers) but is validated here so a mistyped layer list fails the run
// before any capture, and the shot log records the selection.
func artLockEnvAt(t *testing.T, shotPath, timeHHMM string) {
	t.Helper()
	if _, err := environment.ParseTimeOfDay(timeHHMM); err != nil {
		t.Fatalf("art time %q: %v", timeHHMM, err)
	}
	if _, err := render.ParseShadowLayers(os.Getenv("VALLEYHAVEN_SHADOW_LAYERS")); err != nil {
		t.Fatalf("VALLEYHAVEN_SHADOW_LAYERS: %v", err)
	}
	// Season spot-checks (plan: 初秋/深冬抽查) pass through explicitly; the
	// 0.1.4/0.1.5 art baseline stays spring unless the runner asks otherwise.
	season := fmt.Sprint(artSeason)
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART_SEASON")); v != "" {
		switch v {
		case "1", "2", "3", "4", "5", "6":
			season = v
		default:
			t.Fatalf("VALLEYHAVEN_ART_SEASON must be 1..6, got %q", v)
		}
	}
	for _, k := range artEnvCleared {
		t.Setenv(k, "")
	}
	t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(artSeed))
	t.Setenv("VALLEYHAVEN_SEASON", season)
	t.Setenv("VALLEYHAVEN_TIME", timeHHMM)
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	t.Setenv("VALLEYHAVEN_SHOT", shotPath)
}

// artTerrainError reports whether generated params deviate from the fixed
// 0.1.4 art fixture (seed, season and the five terrain sliders).
// artSeasonRequest returns the season a run renders: the art baseline's
// spring, or the explicit VALLEYHAVEN_ART_SEASON spot-check override (plan:
// 初秋/深冬抽查).
func artSeasonRequest() int {
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART_SEASON")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 6 {
			return n
		}
	}
	return artSeason
}

func artTerrainError(p mapgen.Params) error {
	if p.Seed != artSeed || p.Season != artSeasonRequest() ||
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
// artCheckFrameEdges rejects window-capture shifts: a mis-composited readback
// lands the frame a few pixels off and fills the emptied border with pure
// black. The rendered world never produces pure black (the clear colour is
// sky), so any solid black run along an edge is a corrupted capture.
func artCheckFrameEdges(img *image.RGBA) error {
	b := img.Bounds()
	const band = 8
	bad := 0
	count := func(x, y int) {
		r, g, bl, _ := img.At(x, y).RGBA()
		if r == 0 && g == 0 && bl == 0 {
			bad++
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Min.X+band; x++ {
			count(x, y)
		}
		for x := b.Max.X - band; x < b.Max.X; x++ {
			count(x, y)
		}
	}
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Min.Y+band; y++ {
			count(x, y)
		}
		for y := b.Max.Y - band; y < b.Max.Y; y++ {
			count(x, y)
		}
	}
	border := 2 * band * (b.Dx() + b.Dy())
	if bad*100 > border { // more than 1% of the border is pure black
		return fmt.Errorf("art shot has a black capture border: %d/%d edge pixels pure black (shifted window capture?)", bad, border)
	}
	return nil
}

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
// artRequest is a resolved art shot: the fixed scene camera plus the optional
// -HHMM time-of-day suffix of the 0.1.6 five-time shadow matrix. Shots without
// a suffix keep the historical 10:05 framing.
type artRequest struct {
	scene    artScene
	shotPath string
	timeHHMM string
	tod      float32
}

// artMatrixTime parses the -HHMM suffix of a five-time matrix shot into its
// HH:MM label and time of day through the production parser.
func artMatrixTime(hhmm string) (string, float32, error) {
	if len(hhmm) != 4 {
		return "", 0, fmt.Errorf("time suffix %q: want HHMM", hhmm)
	}
	label := hhmm[:2] + ":" + hhmm[2:]
	tod, err := environment.ParseTimeOfDay(label)
	if err != nil {
		return "", 0, err
	}
	return label, tod, nil
}

// artSunAzEl reports the active sun (or moon) azimuth in degrees clockwise
// from +Z and elevation in degrees for the shot's clock, straight from the
// production lighting model, so every evidence frame records the direction
// its shadows were projected along.
func artSunAzEl(tod float32) (az, el float32) {
	d := environment.LightingAt(tod, artSeason).SunDir
	el = float32(math.Asin(math.Max(-1, math.Min(1, float64(d[1]))))) * (180 / math.Pi)
	az = float32(math.Atan2(float64(d[0]), float64(d[2]))) * (180 / math.Pi)
	return az, el
}

func resolveArtRequest(getenv func(string) string) (artRequest, error) {
	sceneKey := strings.TrimSpace(getenv("VALLEYHAVEN_ART"))
	if sceneKey == "" {
		return artRequest{}, errArtNotRequested
	}
	scene, ok := artScenes[sceneKey]
	if !ok {
		return artRequest{}, fmt.Errorf("VALLEYHAVEN_ART must be one of village|wide|yard|forest|bank, got %q", sceneKey)
	}
	shotPath := strings.TrimSpace(getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		return artRequest{}, errors.New("VALLEYHAVEN_SHOT is required for TestArtRenders")
	}
	base := strings.TrimSuffix(filepath.Base(shotPath), ".png")
	timeHHMM := "10:05"
	tod := float32(artTime)
	if i := strings.LastIndex(base, "-"); i >= 0 {
		if label, t, err := artMatrixTime(base[i+1:]); err == nil {
			base, timeHHMM, tod = base[:i], label, t
		}
	}
	if base != scene.name {
		return artRequest{}, fmt.Errorf("art shot output must be %s.png or %s-HHMM.png, got %s", scene.name, scene.name, filepath.Base(shotPath))
	}
	return artRequest{scene: scene, shotPath: shotPath, timeHHMM: timeHHMM, tod: tod}, nil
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
	req, err := resolveArtRequest(os.Getenv)
	if errors.Is(err, errArtNotRequested) {
		t.Skip("set VALLEYHAVEN_ART (village|wide|yard|forest|bank) and VALLEYHAVEN_SHOT to render an art frame")
	}
	if err != nil {
		t.Fatal(err)
	}
	scene, shotPath := req.scene, req.shotPath
	artLockEnvAt(t, shotPath, req.timeHHMM)

	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("art scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if math.Abs(float64(a.timeOfDay-req.tod)) > 0.002 {
		t.Fatalf("art clock = %v, want ~%s (%v)", a.timeOfDay, req.timeHHMM, req.tod)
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
	// Commit the camera/LOD change across real display frames with the
	// wind/water animation phase pinned: the clock is re-locked before every
	// settle step so no presented frame drifts more than one step's real time
	// off artFixedElapsed, whichever frame a compositor-backed readback
	// exposes. Without the pin, two runs of the same shot pick different wave
	// phases out of the settle window (the 0.1.6 L0 two-pass check caught up
	// to 12% differing pixels in water-heavy frames that way).
	for i := 0; i < 20; i++ {
		a.elapsed = artFixedElapsed - 10*time.Millisecond
		app.Advance(10 * time.Millisecond)
	}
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
	if err := artCheckFrameEdges(img); err != nil {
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
	sunAz, sunEl := artSunAzEl(a.timeOfDay)
	layers := a.render.ShadowLayers()
	degrade := a.render.DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	log.Printf("art shot: name=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) features=(trees=%d bushes=%d rocks=%d tufts=%d) window=%dx%d pixels=%dx%d cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs structures=[%s] shot=%s",
		scene.name, terrain.Seed, terrain.Season, a.timeOfDay, a.timePlayingDefault, sunAz, sunEl, layers, degrade,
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
		{"five-time suffix", map[string]string{"VALLEYHAVEN_ART": "forest", "VALLEYHAVEN_SHOT": "/tmp/art-forest-0620.png"}, ""},
		{"bad time suffix", map[string]string{"VALLEYHAVEN_ART": "forest", "VALLEYHAVEN_SHOT": "/tmp/art-forest-2470.png"}, "must be art-forest.png"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := resolveArtRequest(env(tc.env))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if req.scene.name == "" || req.shotPath == "" {
					t.Fatalf("resolved empty request: %+v", req)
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
	for i := 0; i < 20; i++ {
		a.elapsed = artFixedElapsed - 10*time.Millisecond
		app.Advance(10 * time.Millisecond)
	}
	img, err := app.GPUReadPixels("id:valley-gpu")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	if err := artCheckWorldPixels(img); err != nil {
		t.Fatal(err)
	}
	if err := artCheckFrameEdges(img); err != nil {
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
	sunAz, sunEl := artSunAzEl(a.timeOfDay)
	layers := a.render.ShadowLayers()
	degrade := a.render.DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	log.Printf("art preset shot: preset=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) window=%dx%d pixels=%dx%d trees=%d shot=%s",
		preset, got.Seed, got.Season, a.timeOfDay, a.timePlayingDefault, sunAz, sunEl, layers, degrade,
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
// artCaptureOnce takes a single compositor-backed GPU readback. It can lag the
// app's last present; evidence captures go through artStableReadback and use
// these only as reference frames.
func artCaptureOnce(t *testing.T, app *nsgotest.App) *image.RGBA {
	t.Helper()
	img, err := app.GPUReadPixels("id:valley-gpu")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	return img
}

// artStableReadback reads the compositor-backed GPU capture until the frame is
// stable across two reads 1.5 s apart and differs from every frame in prev.
// On a native target GPUReadPixels shows the window as WindowServer composites
// it: with a manual clock the readback can still show an earlier capture's
// frame (whole stretches of unchanged PNGs that way), and the wait only
// verifies the settled frame, never alters it. Every art route steps the
// camera (or the clock) before each capture, so a frame stuck on an earlier
// state is rejected and re-read until the composite catches up. Rejects are
// counted and logged so evidence runs can be audited.
func artStableReadback(t *testing.T, app *nsgotest.App, what string, rejects *int, prev ...[]byte) *image.RGBA {
	t.Helper()
	start := time.Now()
	for tries := 1; ; tries++ {
		time.Sleep(1500 * time.Millisecond)
		img := artCaptureOnce(t, app)
		time.Sleep(1500 * time.Millisecond)
		img2 := artCaptureOnce(t, app)
		if !bytes.Equal(img.Pix, img2.Pix) {
			if rejects != nil {
				*rejects = *rejects + 1
				log.Printf("motion capture %s: try %d rejected (composite still in flux)", what, tries)
			}
		} else {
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
			if rejects != nil {
				*rejects = *rejects + 1
				log.Printf("motion capture %s: try %d rejected (readback stuck on an earlier frame)", what, tries)
			}
		}
		if time.Since(start) > 45*time.Second {
			t.Fatalf("motion capture %s never settled on a fresh frame after %d tries (%v)", what, tries, time.Since(start).Round(time.Second))
		}
	}
}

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
	// motionRejects counts readbacks the settle protocol threw away; every
	// rejection logs its reason so evidence runs can be audited (0.1.5 r02
	// review asked for countable rejection lines).
	motionRejects := 0
	motionReadback := func(what string, prev [][]byte) *image.RGBA {
		return artStableReadback(t, app, what, &motionRejects, prev...)
	}
	var recents [][]byte // accepted frame pixels; the next capture must differ
	var physH float32    // measured readback height; 2x machines report 1800, 1x machines 900
	capture := func(label string, cropProbe bool) {
		frame++
		// Commit the camera/LOD change with the animation phase pinned (see the
		// shot settle in TestArtRenders) before taking the readback.
		for i := 0; i < 20; i++ {
			a.elapsed = artFixedElapsed - 10*time.Millisecond
			app.Advance(10 * time.Millisecond)
		}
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
		sunAz, sunEl := artSunAzEl(a.timeOfDay)
		layers := a.render.ShadowLayers()
		degrade := a.render.DegradeReason()
		if degrade == "" {
			degrade = "none"
		}
		log.Printf("MOTION frame=%03d label=%s dist=%.2f target=(%.2f,%.2f) yaw=%.3f pitch=%.3f view_px=%dx%d sun=(az=%.1f,el=%.1f) layers=%s degrade=%s", frame, label, a.cam.Dist, a.cam.TargetX, a.cam.TargetZ, a.cam.Yaw, a.cam.Pitch, img.Bounds().Dx(), img.Bounds().Dy(), sunAz, sunEl, layers, degrade)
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
	log.Printf("motion readback: %d rejected reads while settling %d frames", motionRejects, frame)
}

// TestShadowLODRenders captures r02 R2 LOD evidence: the same placed village
// at a near camera (cottage yards LOD0, dense fence posts) and far away
// (caught LOD1, coarse fence posts). The renderer log records the active
// building LOD and the fence post shadow count so the frames can be checked
// against what the yard mesh really draws.
func TestShadowLODRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LOD_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LOD_DIR to render the building LOD shadow frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, filepath.Join(dir, "lod0.png"))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("lod scene has no generated map")
	}
	artCheckTerrain(t, a)
	artPlaceVillage(t, app, a)
	scene := artScenes["village"]
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Yaw, a.cam.Pitch = scene.yaw, scene.pitch
	save := func(name string, dist float32) {
		a.cam.Dist = dist
		a.cam.Clamp()
		for i := 0; i < 20; i++ {
			a.elapsed = artFixedElapsed - 10*time.Millisecond
			app.Advance(10 * time.Millisecond)
		}
		rejects := 0
		img := artStableReadback(t, app, name, &rejects)
		if err := artCheckFrameEdges(img); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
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
		sunAz, sunEl := artSunAzEl(a.timeOfDay)
		log.Printf("shadow lod shot: name=%s dist=%.2f pixels=%dx%d sun=(az=%.1f,el=%.1f) layers=%s degrade=%s rejects=%d",
			name, dist, img.Bounds().Dx(), img.Bounds().Dy(), sunAz, sunEl, a.render.ShadowLayers(), degradeOrNone(a), rejects)
	}
	// LOD0: close enough that all three cottage yards use detailed fences.
	save("lod0", scene.dist)
	// LOD1: far enough that the yard fences fall back to the coarse post spacing.
	save("lod1", 240)
	// Mixed state: some yards near, some far; rotate yaw so the transition is
	// actually exercised between the two above.
	a.cam.Yaw = scene.yaw + 0.55
	save("lod-mixed", 126)
}

// TestShadowYardClosingRenders captures the r02 R1 continuity check: the fixed
// art-yard camera with the placed village, 16:20 through 16:40 in one-minute
// steps (21 frames). The sun is low enough to throw long shadows across the
// lower yard slope while still well above the dawn/dusk fade; r01 showed
// moving geometric holes there. The scene is paused and the animation phase
// re-locked on every frame; each frame logs its real clock, sun az/el, layers
// and camera quintuple.
func TestShadowYardClosingRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_YARD_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_YARD_DIR to render the 16:20-16:40 yard closing frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnvAt(t, filepath.Join(dir, "yard-1620.png"), "16:20")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("yard closing scene has no generated map")
	}
	artCheckTerrain(t, a)
	artPlaceVillage(t, app, a)
	scene := artScenes["yard"]
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	a.cam.Clamp()
	rejects := 0
	for minute := 0; minute <= 20; minute++ {
		clock := 16*60 + 20 + minute
		a.timeOfDay = float32(clock) / 1440
		for i := 0; i < 20; i++ {
			a.elapsed = artFixedElapsed - 10*time.Millisecond
			app.Advance(10 * time.Millisecond)
		}
		label := fmt.Sprintf("yard-%02d%02d", clock/60, clock%60)
		img := artStableReadback(t, app, label, &rejects)
		if err := artCheckFrameEdges(img); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, label+".png"))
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
		sunAz, sunEl := artSunAzEl(a.timeOfDay)
		log.Printf("YARDCLOSE frame=%s time=%.4f sun=(az=%.1f,el=%.1f) layers=%s degrade=%s cam=(%.2f,%.2f,%.2f,%.2f,%.2f) rejects=%d",
			label, a.timeOfDay, sunAz, sunEl, a.render.ShadowLayers(), degradeOrNone(a),
			a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, rejects)
	}
	log.Printf("yard closing: %d rejected reads across 21 frames", rejects)
}

func degradeOrNone(a *valleyApp) string {
	if d := a.render.DegradeReason(); d != "" {
		return d
	}
	return "none"
}

// TestShadowMotionRenders captures the 0.1.6 shadow stability evidence in one
// continuous session (plan 运动与稳定性). The build group runs first so the
// later orbit actually circles the placed main cottage:
//
//  1. clear/build: art-yard before and after placing the big cottage over its
//     trees. A cleared tree loses its shadow, the hut gains one, and no stale
//     shadow survives the incremental repaint.
//  2. orbit: art-yard's main cottage at distance 56, yaw swept -25°..+25°
//     around the scene yaw in 13 frames. Shadows must stay pinned to the
//     world, never drift with the camera, smear or flicker.
//  3. clock: art-forest's fixed camera, 08:00..18:00 in 30-minute steps (21
//     frames). Shadow direction and length move smoothly with the clock.
//
// Set VALLEYHAVEN_MOTION_DIR=<dir> to write frames; the clock is paused and
// the animation phase locked on every frame, and each frame logs the real
// time of day, sun azimuth/elevation, layer set and camera quintuple.
// TestShadowZoomRenders captures the r03 R4 recompose evidence: continuous
// zoom frames across the two r02 discontinuity ranges, the maximum camera
// distance, off-centre pans/pitches, and (via VALLEYHAVEN_ZOOM_MODE=aspect)
// alternate window aspect ratios. Frames are captured from one session after
// the fixed art-village placement; each frame logs its clock, sun, camera
// quintuple, layer switch, degrade state and readback reject count.
func TestShadowZoomRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ZOOM_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_ZOOM_DIR to render the R4 zoom frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	mode := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ZOOM_MODE"))
	if mode == "" {
		mode = "main"
	}
	prefix := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ZOOM_PREFIX"))
	if prefix == "" {
		prefix = "zoom"
	}
	winW, winH := artWindowW, artWindowH
	sizeOpt := nsgotest.Size(artWindowW, artWindowH)
	switch strings.ToLower(strings.TrimSpace(os.Getenv("VALLEYHAVEN_ZOOM_SIZE"))) {
	case "":
	case "4x3":
		winW, winH = 1200, 900
		sizeOpt = nsgotest.Size(1200, 900)
	case "21x9":
		winW, winH = 1680, 720
		sizeOpt = nsgotest.Size(1680, 720)
	case "square":
		winW, winH = 1000, 1000
		sizeOpt = nsgotest.Size(1000, 1000)
	default:
		t.Fatalf("VALLEYHAVEN_ZOOM_SIZE must be 4x3|21x9|square, got %q", os.Getenv("VALLEYHAVEN_ZOOM_SIZE"))
	}
	artLockEnv(t, filepath.Join(dir, prefix+"-setup.png"))
	app, a := startValley(t, sizeOpt)
	if a.mapData == nil {
		t.Fatal("zoom scene has no generated map")
	}
	artCheckTerrain(t, a)
	artPlaceVillage(t, app, a)
	scene := artScenes["village"]
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Yaw, a.cam.Pitch = scene.yaw, scene.pitch
	a.cam.Dist = 56
	a.cam.Clamp()
	a.timeOfDay = artTime
	rejects := 0
	var prev [][]byte
	seenCams := map[[5]float32]bool{}
	capture := func(label string, dist, tx, tz, yaw, pitch float32) {
		a.cam.TargetX, a.cam.TargetZ = tx, tz
		a.cam.Dist, a.cam.Yaw, a.cam.Pitch = dist, yaw, pitch
		a.cam.Clamp()
		for i := 0; i < 20; i++ {
			a.elapsed = artFixedElapsed - 10*time.Millisecond
			app.Advance(10 * time.Millisecond)
		}
		camState := [5]float32{a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch}
		repeatCam := seenCams[camState]
		var img *image.RGBA
		start := time.Now()
		for tries := 0; ; tries++ {
			img = artCaptureOnce(t, app)
			fresh := true
			if !repeatCam {
				for _, p := range prev {
					if bytes.Equal(img.Pix, p) {
						fresh = false
						break
					}
				}
			}
			if fresh {
				// Confirm stability with a short second read to avoid a
				// mid-composite capture.
				time.Sleep(40 * time.Millisecond)
				img2 := artCaptureOnce(t, app)
				if bytes.Equal(img.Pix, img2.Pix) {
					break
				}
			}
			rejects++
			if time.Since(start) > 15*time.Second {
				t.Fatalf("zoom capture %s never settled after %d tries", label, tries+1)
			}
			time.Sleep(80 * time.Millisecond)
		}
		if err := artCheckFrameEdges(img); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, label+".png"))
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
		prev = append(prev, img.Pix)
		if len(prev) > 2 {
			prev = prev[len(prev)-2:]
		}
		seenCams[camState] = true
		sunAz, sunEl := artSunAzEl(a.timeOfDay)
		log.Printf("ZOOM frame=%s mode=%s mode_size=%dx%d pixels=%dx%d dist=%.0f target=(%.1f,%.1f) yaw=%.2f pitch=%.2f sun=(az=%.1f,el=%.1f) layers=%s degrade=%s rejects=%d",
			label, mode, winW, winH, img.Bounds().Dx(), img.Bounds().Dy(), a.cam.Dist, a.cam.TargetX, a.cam.TargetZ, a.cam.Yaw, a.cam.Pitch, sunAz, sunEl, a.render.ShadowLayers(), degradeOrNone(a), rejects)
	}
	baseTX, baseTZ, baseYaw, basePitch := scene.targetX, scene.targetZ, scene.yaw, scene.pitch
	if mode == "aspect" {
		for _, d := range []float32{265, 305, 330} {
			capture(fmt.Sprintf("%s-d%.0f", prefix, d), d, baseTX, baseTZ, baseYaw, basePitch)
		}
		capture(prefix+"-pan-nw-d265", 265, baseTX-40, baseTZ-35, baseYaw, basePitch)
		capture(prefix+"-pan-se-d305", 305, baseTX+35, baseTZ+28, baseYaw, basePitch)
		log.Printf("zoom aspect: %d rejected reads across %d frames", rejects, 5)
		return
	}
	// Forward/back continuous zoom through both r02 bad ranges.
	for d := 260; d <= 270; d++ {
		capture(fmt.Sprintf("out-d%d", d), float32(d), baseTX, baseTZ, baseYaw, basePitch)
	}
	for d := 269; d >= 260; d-- {
		capture(fmt.Sprintf("in-d%d", d), float32(d), baseTX, baseTZ, baseYaw, basePitch)
	}
	for d := 300; d <= 310; d++ {
		capture(fmt.Sprintf("out-d%d", d), float32(d), baseTX, baseTZ, baseYaw, basePitch)
	}
	for d := 309; d >= 300; d-- {
		capture(fmt.Sprintf("in-d%d", d), float32(d), baseTX, baseTZ, baseYaw, basePitch)
	}
	capture("out-d330", 330, baseTX, baseTZ, baseYaw, basePitch)
	// Pan / pitch spot checks at the transition distances.
	capture("pan-nw-d265", 265, baseTX-40, baseTZ-35, baseYaw, basePitch)
	capture("pan-se-d305", 305, baseTX+35, baseTZ+28, baseYaw, basePitch)
	capture("pitch-low-d265", 265, baseTX, baseTZ, baseYaw, 0.42)
	capture("pitch-high-d305", 305, baseTX, baseTZ, baseYaw, 1.12)
	log.Printf("zoom main: %d rejected reads across %d frames", rejects, 47)
}

func TestShadowMotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_MOTION_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_MOTION_DIR to render the shadow stability frames")
	}
	group := strings.TrimSpace(os.Getenv("VALLEYHAVEN_MOTION_GROUP"))
	if group == "" {
		group = "all"
	}
	allGroups := []string{"clear", "orbit", "clock"}
	selected := allGroups
	if group != "all" {
		valid := false
		for _, g := range allGroups {
			if g == group {
				valid = true
			}
		}
		if !valid {
			t.Fatalf("VALLEYHAVEN_MOTION_GROUP must be all|clear|orbit|clock, got %q", group)
		}
		selected = []string{group}
	}
	for _, sub := range selected {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	artLockEnv(t, dir+"/shadow.png")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("shadow motion scene has no generated map")
	}
	artCheckTerrain(t, a)
	rejects, frames := 0, 0
	var recents [][]byte
	save := func(path string, img *image.RGBA) {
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
	capture := func(group, label string) {
		frames++
		for i := 0; i < 20; i++ {
			a.elapsed = artFixedElapsed - 10*time.Millisecond
			app.Advance(10 * time.Millisecond)
		}
		img := artStableReadback(t, app, group+"/"+label, &rejects, recents...)
		recents = append(recents, img.Pix)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		save(filepath.Join(dir, group, label+".png"), img)
		sunAz, sunEl := artSunAzEl(a.timeOfDay)
		layers := a.render.ShadowLayers()
		degrade := a.render.DegradeReason()
		if degrade == "" {
			degrade = "none"
		}
		log.Printf("SHADOW group=%s frame=%s time=%.4f sun=(az=%.1f,el=%.1f) layers=%s degrade=%s cam=(%.2f,%.2f,%.2f,%.2f,%.2f)",
			group, label, a.timeOfDay, sunAz, sunEl, layers, degrade, a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch)
	}
	placeBigCottage := func() {
		site, ok := build.NewStructureSite(build.StructureCottage, artBrushCells(artBigCottageAnchors(), -10, 10))
		if !ok {
			t.Fatal("big cottage site is invalid")
		}
		placedOK := false
		app.Post(func() { placedOK = a.placeStructureSite(site) })
		app.Advance(16 * time.Millisecond)
		if !placedOK {
			t.Fatal("big cottage placement was rejected")
		}
	}
	placeRestVillage := func() {
		villErr := ""
		app.Post(func() {
			for _, spec := range artVillageSpecs()[1:] {
				site, ok := build.NewStructureSite(spec.kind, spec.cells)
				if !ok || !a.placeStructureSite(site) {
					villErr = fmt.Sprintf("village site %v placement failed", spec.kind)
					return
				}
			}
		})
		app.Advance(16 * time.Millisecond)
		if villErr != "" {
			t.Fatal(villErr)
		}
	}
	placeWholeVillage := func() {
		placeBigCottage()
		placeRestVillage()
	}

	yard := artScenes["yard"]
	baseYaw := yard.yaw
	runClear := func() {
		// 1) Clear trees and build over them: shadows leave with their casters
		// and appear with new ones, no residue from the incremental repaint.
		a.cam.TargetX, a.cam.TargetZ = yard.targetX, yard.targetZ
		a.cam.Dist, a.cam.Yaw, a.cam.Pitch = 56, baseYaw, yard.pitch
		a.timeOfDay = artTime
		capture("clear", "01-before")
		placeBigCottage()
		capture("clear", "02-cottage")
		placeRestVillage()
		capture("clear", "03-village")
	}
	runOrbit := func() {
		// 2) Orbit the placed main cottage: the shadow must not follow the camera.
		placeWholeVillage()
		a.timeOfDay = artTime
		a.cam.TargetX, a.cam.TargetZ = yard.targetX, yard.targetZ
		a.cam.Dist, a.cam.Pitch = 56, yard.pitch
		for i := 0; i < 13; i++ {
			a.cam.Yaw = baseYaw - 25*math.Pi/180 + float32(i)*50*math.Pi/180/12
			a.cam.Clamp()
			capture("orbit", fmt.Sprintf("orbit-%02d", i))
		}
	}
	runClock := func() {
		// 3) Push the clock under a fixed camera: shadows turn and stretch with
		// the sun, smoothly, without edge crawl.
		placeWholeVillage()
		forest := artScenes["forest"]
		a.cam.TargetX, a.cam.TargetZ = forest.targetX, forest.targetZ
		a.cam.Dist, a.cam.Yaw, a.cam.Pitch = forest.dist, forest.yaw, forest.pitch
		for i := 0; i < 21; i++ {
			a.timeOfDay = float32(8*60+i*30) / 1440
			a.cam.Clamp()
			capture("clock", fmt.Sprintf("clock-%02d-%02d%02d", i, 8+i/2, (i%2)*30))
		}
	}
	switch group {
	case "all":
		// The build group runs first so the later orbit circles the placed
		// main cottage in the same continuous session (historical layout).
		runClear()
		runOrbit()
		runClock()
	case "clear":
		runClear()
	case "orbit":
		runOrbit()
	case "clock":
		runClock()
	}
	log.Printf("shadow motion: %d rejected reads across %d frames", rejects, frames)
}
