package artreview

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	pkgapp "valleyhaven/internal/app"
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

// 0.1.7 shared season constants.
const (
	art017SeasonSpring      = mapgen.SeasonSpring
	art017SeasonSummer      = mapgen.SeasonSummer
	art017SeasonEarlyAutumn = mapgen.SeasonEarly
	art017SeasonLateAutumn  = mapgen.SeasonLate
	art017SeasonEarlyWinter = mapgen.SeasonEarlyWinter
	art017SeasonDeepWinter  = mapgen.SeasonDeepWinter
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
		{build.StructureCottage, artBrushCells(artIrregularBuildingCells(), -7, 16)},
		{build.StructureRoad, artRoadCells},
	}
}

// artVillageShift searches the expanded layout for a dry, buildable area that
// still fits the fixed 0.1.4 village footprint (the original cells belong to
// the legacy 240 m layout and are rejected on the 480 m valley).
func artVillageShift(a *valleyApp) (dx, dz int, ok bool) {
	specs := artVillageSpecs()
	try := func(dx, dz int) bool {
		occupied := map[build.GridCell]bool{}
		for _, spec := range specs {
			cells := make([]build.GridCell, len(spec.cells))
			for i, c := range spec.cells {
				c = build.GridCell{X: c.X + dx, Z: c.Z + dz}
				if occupied[c] {
					return false
				}
				cells[i] = c
			}
			site, valid := build.NewStructureSite(spec.kind, cells)
			if !valid || !a.Map().CanPlaceStructure(site) {
				return false
			}
			for _, c := range cells {
				occupied[c] = true
			}
		}
		return true
	}
	// Prefer the closest dry area to the original 240 m village anchor so the
	// fixed art framing stays in the central valley basin.
	for radius := 0; radius <= 160; radius += 2 {
		for _, off := range ringOffsets(radius) {
			if try(off[0], off[1]) {
				return off[0], off[1], true
			}
		}
	}
	return 0, 0, false
}

func ringOffsets(r int) [][2]int {
	if r == 0 {
		return [][2]int{{0, 0}}
	}
	var out [][2]int
	for x := -r; x <= r; x += 2 {
		out = append(out, [2]int{x, -r}, [2]int{x, r})
	}
	for z := -r + 2; z <= r-2; z += 2 {
		out = append(out, [2]int{-r, z}, [2]int{r, z})
	}
	return out
}

func artShiftedVillageSpecs(dx, dz int) []artStructureSpec {
	specs := artVillageSpecs()
	out := make([]artStructureSpec, len(specs))
	for i, spec := range specs {
		cells := make([]build.GridCell, len(spec.cells))
		for j, c := range spec.cells {
			cells[j] = build.GridCell{X: c.X + dx, Z: c.Z + dz}
		}
		out[i] = artStructureSpec{kind: spec.kind, cells: cells}
	}
	return out
}

func artIrregularBuildingCells() []build.GridCell {
	return []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 0, Z: 2},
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
	"VALLEYHAVEN_WIND", "VALLEYHAVEN_FALLING", "VALLEYHAVEN_FAUNA", "VALLEYHAVEN_NIGHT",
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
	// Old art baselines explicitly lock clear weather; generic fixtures use
	// LockEnv below to clear the host override and follow the automatic timeline.
	t.Setenv("VALLEYHAVEN_WEATHER", "clear")
}

// artSeasonRequest returns the season a run renders: the art baseline's
// spring, or the explicit VALLEYHAVEN_ART_SEASON spot-check override.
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
		absF(p.ValleySize-1.0) > 1e-4 ||
		absF(p.MountainHeight-28.0) > 1e-4 ||
		absF(p.WaterLevel-0.5) > 1e-4 ||
		absF(p.ValleyRelief-1.0) > 1e-4 ||
		absF(p.ForestDensity-0.5) > 1e-4 {
		return fmt.Errorf("art terrain lock failed: seed=%d season=%d size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f",
			p.Seed, p.Season, p.ValleySize, p.MountainHeight, p.WaterLevel, p.ValleyRelief, p.ForestDensity)
	}
	return nil
}

func absF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func artCheckTerrain(t *testing.T, a *valleyApp) mapgen.Params {
	t.Helper()
	p := a.Map().Params
	if err := artTerrainError(p); err != nil {
		t.Fatal(err)
	}
	return p
}

// art017Params is the fixed 0.1.7 fixture parameter set.
func art017Params(season int) mapgen.Params {
	if season <= 0 {
		season = art017SeasonSpring
	}
	return mapgen.Params{
		Seed: artSeed, ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5, Season: season,
	}.Normalize()
}

// artAutoShiftSpecs keeps legacy fixed fixtures usable on the expanded layout:
// when the requested cells are no longer buildable, translate the whole set to
// the nearest dry buildable area. Already-valid input is returned unchanged.
func artAutoShiftSpecs(a *valleyApp, specs []artStructureSpec) []artStructureSpec {
	fits := func(dx, dz int) bool {
		occupied := map[build.GridCell]bool{}
		for _, spec := range specs {
			cells := make([]build.GridCell, len(spec.cells))
			for i, c := range spec.cells {
				c = build.GridCell{X: c.X + dx, Z: c.Z + dz}
				if occupied[c] {
					return false
				}
				cells[i] = c
			}
			site, ok := build.NewStructureSite(spec.kind, cells)
			if !ok || !a.Map().CanPlaceStructure(site) {
				return false
			}
			for _, c := range cells {
				occupied[c] = true
			}
		}
		return true
	}
	if fits(0, 0) {
		return specs
	}
	for radius := 2; radius <= 160; radius += 2 {
		for _, off := range ringOffsets(radius) {
			if fits(off[0], off[1]) {
				out := make([]artStructureSpec, len(specs))
				for i, spec := range specs {
					cells := make([]build.GridCell, len(spec.cells))
					for j, c := range spec.cells {
						cells[j] = build.GridCell{X: c.X + off[0], Z: c.Z + off[1]}
					}
					out[i] = artStructureSpec{kind: spec.kind, cells: cells}
				}
				return out
			}
		}
	}
	return specs
}

func art017PlaceSpecs(t *testing.T, app *nsgotest.App, a *valleyApp, specs []artStructureSpec) []build.Structure {
	t.Helper()
	specs = artAutoShiftSpecs(a, specs)
	var placed []build.Structure
	var placeErr error
	app.Post(func() {
		for i, spec := range specs {
			site, ok := build.NewStructureSite(spec.kind, spec.cells)
			if !ok {
				placeErr = fmt.Errorf("art017 site %d invalid for kind %v", i, spec.kind)
				return
			}
			if !a.PlaceStructureSite(site) {
				placeErr = fmt.Errorf("art017 site %d rejected for kind %v cells=%v", i, spec.kind, spec.cells)
				return
			}
			m := a.Map()
			placed = append(placed, m.Structures[len(m.Structures)-1])
		}
	})
	app.Advance(16 * time.Millisecond)
	if placeErr != nil {
		t.Fatal(placeErr)
	}
	return placed
}

// Test harness shared by art-review and performance packages.

type valleyApp = pkgapp.TestApp

var testIconPNG []byte

func readTestAsset(rel string) []byte {
	_, file, _, ok := runtime.Caller(0)
	if ok {
		if data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../..", rel)); err == nil {
			return data
		}
	}
	data, _ := os.ReadFile(rel)
	return data
}

func registerTestFonts() {
	for _, name := range []string{"MiSans-Regular.woff2", "MiSans-Semibold.woff2", "MiSans-Bold.woff2"} {
		if data := readTestAsset("resources/fonts/" + name); len(data) > 0 {
			_ = nsgotest.RegisterFont(data)
		}
	}
}

// RunTestMain registers bundled fonts/icon and runs the NSGo test host. Each
// test package defines TestMain calling this helper.
func RunTestMain(m *testing.M) {
	registerTestFonts()
	testIconPNG = readTestAsset("assets/Icon.png")
	nsgotest.Main(m)
}

func startValley(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	args := []string{"--sandbox"}
	if os.Getenv("VALLEYHAVEN_TITLE") != "" {
		args = nil
	}
	return startValleyWithArgs(t, args, opts...)
}

func startValleyWithArgs(t *testing.T, args []string, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	var a *valleyApp
	cfg := pkgapp.Config{Args: args, IconPNG: testIconPNG}
	app := nsgotest.Start(t, pkgapp.RootForTest(cfg, func(v *valleyApp) { a = v }), opts...)
	if a == nil {
		t.Fatal("the app did not start")
	}
	applyShadowLayersForTest(t, a)
	applySdanTuningForTest(t, a)
	if app.Exists("id:first-launch-continue") {
		app.Press("id:first-launch-continue")
		app.Advance(16 * time.Millisecond)
	}
	return app, a
}

func applyShadowLayersForTest(t *testing.T, a *valleyApp) {
	t.Helper()
	layers, err := render.ParseShadowLayers(os.Getenv("VALLEYHAVEN_SHADOW_LAYERS"))
	if err != nil {
		t.Fatalf("VALLEYHAVEN_SHADOW_LAYERS: %v", err)
	}
	a.Render().SetShadowLayers(layers)
}

func applySdanTuningForTest(t *testing.T, a *valleyApp) {
	t.Helper()
	tune := render.DefaultSdanTuning()
	switch strings.ToUpper(strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_LIGHT"))) {
	case "", "B":
	case "A":
		tune.AmbientScale, tune.SunScale = 1.32, 0.873
	case "C":
		tune.AmbientScale, tune.SunScale = 0.79, 1.115
	default:
		t.Fatalf("VALLEYHAVEN_SDAN_LIGHT must be A, B or C, got %q", os.Getenv("VALLEYHAVEN_SDAN_LIGHT"))
	}
	parse := func(env string, dst *float32) {
		v := strings.TrimSpace(os.Getenv(env))
		if v == "" {
			return
		}
		f, err := strconv.ParseFloat(v, 32)
		if err != nil {
			t.Fatalf("%s: %v", env, err)
		}
		*dst = float32(f)
	}
	parse("VALLEYHAVEN_SDAN_AMBIENT", &tune.AmbientScale)
	parse("VALLEYHAVEN_SDAN_SUN", &tune.SunScale)
	parse("VALLEYHAVEN_SDAN_SHADE", &tune.ShadeStrength)
	a.Render().SetSdanTuning(tune)
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_POST")) == "0" {
		a.Render().SetPostGradeEnabled(false)
	}
}

func keyStep(app *nsgotest.App, key string) {
	app.KeyDown(key)
	// Hold the key across at least one 60 Hz loop update (16.67 ms) so the
	// press is never released before stepLoop polls KeysDown.
	app.Advance(32 * time.Millisecond)
	app.KeyUp(key)
	app.Advance(16 * time.Millisecond)
}

func structuresOf(m *mapgen.Map, kind build.StructureKind) []*build.Structure {
	var out []*build.Structure
	for i := range m.Structures {
		if m.Structures[i].Kind == kind {
			out = append(out, &m.Structures[i])
		}
	}
	return out
}

func albedoPixel(m *mapgen.Map, x, z float32) [3]byte {
	size := m.AlbedoResolution()
	l := m.Params.Layout()
	px := int((x + l.Half) / l.Span() * float32(size))
	pz := int((z + l.Half) / l.Span() * float32(size))
	if px < 0 {
		px = 0
	}
	if pz < 0 {
		pz = 0
	}
	if px >= size {
		px = size - 1
	}
	if pz >= size {
		pz = size - 1
	}
	i := (pz*size + px) * 4
	return [3]byte{m.Albedo[i], m.Albedo[i+1], m.Albedo[i+2]}
}

func presetIDs() []string { return pkgapp.TestPresetIDs() }

func newGamePresetParams(seed uint64, idx int) mapgen.Params {
	return pkgapp.TestNewGameParamsForPreset(seed, idx)
}

// Exported fixture facades used by internal/perfcheck.

const (
	WindowW      = artWindowW
	WindowH      = artWindowH
	SeasonSpring = art017SeasonSpring
)

type (
	Scene         = artScene
	StructureSpec = artStructureSpec
)

func (s artScene) Dist() float32    { return s.dist }
func (s artScene) TargetX() float32 { return s.targetX }
func (s artScene) TargetZ() float32 { return s.targetZ }
func (s artScene) Yaw() float32     { return s.yaw }
func (s artScene) Pitch() float32   { return s.pitch }

func (s artStructureSpec) Kind() build.StructureKind { return s.kind }
func (s artStructureSpec) Cells() []build.GridCell   { return s.cells }

// LockEnv pins the fixed scene/timing for generic review and perf fixtures
// while clearing any host weather override so the automatic weather timeline
// is evaluated from the fixed seed and clock.
func LockEnv(t *testing.T, shotPath string) {
	artLockEnvAt(t, shotPath, "10:05")
	t.Setenv("VALLEYHAVEN_WEATHER", "")
}

// LockEnvAt is LockEnv with an explicit clock time, used only by the optional
// 0.2.5 summer-night perf sampling (VALLEYHAVEN_PERF_TIME).
func LockEnvAt(t *testing.T, shotPath, timeHHMM string) {
	artLockEnvAt(t, shotPath, timeHHMM)
	t.Setenv("VALLEYHAVEN_WEATHER", "")
}

func CheckTerrain(t *testing.T, a *pkgapp.TestApp) mapgen.Params { return artCheckTerrain(t, a) }

func StartValley(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *pkgapp.TestApp) {
	return startValley(t, opts...)
}

func VillageSpecs() []StructureSpec { return artVillageSpecs() }

func PlaceSpecs(t *testing.T, app *nsgotest.App, a *pkgapp.TestApp, specs []StructureSpec) []build.Structure {
	return art017PlaceSpecs(t, app, a, specs)
}

func BrushCells(anchors []build.GridCell, ax, az int) []build.GridCell {
	return artBrushCells(anchors, ax, az)
}

func SmallCottageAnchors() []build.GridCell { return artSmallCottageAnchors() }

func SceneByKey(key string) Scene { return artScenes[key] }

func Params(season int) mapgen.Params { return art017Params(season) }

func runTestMain(m *testing.M) { RunTestMain(m) }

func testSetDisableRender(v bool) { pkgapp.TestSetDisableRender(v) }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func settingsTabCount() int { return pkgapp.TestSettingsTabCount() }
