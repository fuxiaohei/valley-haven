package artreview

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
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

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
	m := a.Map()
	switch scene.name {
	case "art-forest":
		const x, z = -48.0, 22.0
		h := m.HeightAt(x, z)
		if math.Abs(float64(h-1.421)) > 0.05 || h <= m.WaterAt(x, z)+0.2 {
			t.Fatalf("art-forest terrain anchor changed: height=%.3f water=%.3f", h, m.WaterAt(x, z))
		}
		for _, pt := range [][2]float32{{-60, 22}, {-35, 22}, {-48, 5}} {
			px, py, vis := artScreen(a, pt[0], pt[1])
			if !vis || px < 24 || px > a.ViewW()-24 || py < 70 || py > a.ViewH()-90 {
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
			if !vis || px < 24 || px > a.ViewW()-24 || py < 70 || py > a.ViewH()-90 {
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
	placed, _, _ := artPlaceVillageShifted(t, app, a)
	return placed
}

func artPlaceVillageShifted(t *testing.T, app *nsgotest.App, a *valleyApp) ([]build.Structure, int, int) {
	t.Helper()
	dx, dz, ok := artVillageShift(a)
	if !ok {
		t.Fatal("no dry buildable area found for village fixture on expanded map")
	}
	var placed []build.Structure
	var placeErr error
	app.Post(func() {
		for i, spec := range artShiftedVillageSpecs(dx, dz) {
			site, ok := build.NewStructureSite(spec.kind, spec.cells)
			if !ok {
				placeErr = fmt.Errorf("art site %d invalid for kind %v", i, spec.kind)
				return
			}
			if !a.PlaceStructureSite(site) {
				placeErr = fmt.Errorf("art site %d rejected for kind %v (target=%+v)", i, spec.kind, site)
				return
			}
			placed = append(placed, a.Map().Structures[len(a.Map().Structures)-1])
		}
	})
	app.Advance(16 * time.Millisecond)
	if placeErr != nil {
		t.Fatal(placeErr)
	}
	cottages := structuresOf(a.Map(), build.StructureCottage)
	farms := structuresOf(a.Map(), build.StructureFarm)
	roads := structuresOf(a.Map(), build.StructureRoad)
	if len(cottages) < 3 || len(farms) != 1 || len(roads) != 1 {
		t.Fatalf("art village fixture incomplete: cottages=%d farms=%d roads=%d", len(cottages), len(farms), len(roads))
	}
	t.Logf("art village fixture shifted by cells=(%d,%d) world=(%.1f,%.1f)", dx, dz, float32(dx)*build.BuildingModule, float32(dz)*build.BuildingModule)
	return placed, dx, dz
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
	if a.Map() == nil {
		t.Fatal("art scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if math.Abs(float64(a.TimeOfDay()-req.tod)) > 0.002 {
		t.Fatalf("art clock = %v, want ~%s (%v)", a.TimeOfDay(), req.timeHHMM, req.tod)
	}
	if a.TimePlayingDefault() {
		t.Fatal("art scenes must start paused")
	}

	var placed []build.Structure
	shiftX, shiftZ := 0, 0
	if scene.withVillage {
		placed, shiftX, shiftZ = artPlaceVillageShifted(t, app, a)
	}

	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	// Commit the camera/LOD change across real display frames with the
	// wind/water animation phase pinned: the clock is re-locked before every
	// settle step so no presented frame drifts more than one step's real time
	// off artFixedElapsed, whichever frame a compositor-backed readback
	// exposes. Without the pin, two runs of the same shot pick different wave
	// phases out of the settle window (the 0.1.6 L0 two-pass check caught up
	// to 12% differing pixels in water-heavy frames that way).
	for i := 0; i < 20; i++ {
		a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
		a.SetAnimationTime(artFixedElapsed)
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
	sunAz, sunEl := artSunAzEl(a.TimeOfDay())
	layers := a.Render().ShadowLayers()
	degrade := a.Render().DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	log.Printf("art shot: name=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) features=(trees=%d bushes=%d rocks=%d tufts=%d) window=%dx%d pixels=%dx%d cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs structures=[%s] shot=%s",
		scene.name, terrain.Seed, terrain.Season, a.TimeOfDay(), a.TimePlayingDefault(), sunAz, sunEl, layers, degrade,
		terrain.ValleySize, terrain.MountainHeight, terrain.WaterLevel, terrain.ValleyRelief, terrain.ForestDensity,
		len(a.Map().Trees), len(a.Map().Bushes), len(a.Map().Rocks), len(a.Map().Tufts),
		artWindowW, artWindowH, w, h,
		a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, a.Elapsed().Seconds(), structDesc, shotPath)
	t.Logf("art shot %s: window=%dx%d pixels=%dx%d cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs structures=[%s]",
		scene.name, artWindowW, artWindowH, w, h, a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, a.Elapsed().Seconds(), structDesc)
}

func artScreen(a *valleyApp, x, z float32) (float32, float32, bool) {
	cam := a.Cam().Frame(a.ViewAspect(), a.ViewW(), a.ViewH())
	y := a.Map().HeightAt(x, z)
	if w := a.Map().WaterAt(x, z); w > y {
		y = w
	}
	p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.ViewW(), a.ViewH())
	return p.X, p.Y, vis
}

func artCheckFraming(t *testing.T, a *valleyApp, scene artScene) {
	t.Helper()
	cottages := structuresOf(a.Map(), build.StructureCottage)
	farms := structuresOf(a.Map(), build.StructureFarm)
	roads := structuresOf(a.Map(), build.StructureRoad)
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
		if !vis || px < 40 || px > a.ViewW()-40 || py < 70 || py > a.ViewH()-90 {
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
		cam := a.Cam().Frame(a.ViewAspect(), a.ViewW(), a.ViewH())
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
				p, _, vis := cam.WorldToScreen(pt, a.ViewW(), a.ViewH())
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
		pct := float32(math.Abs(float64(maxX-minX))) / a.ViewW() * 100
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
		"VALLEYHAVEN_LOADING_PREVIEW", "VALLEYHAVEN_WEATHER",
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
		"VALLEYHAVEN_WEATHER":   "clear",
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
	for i, id := range presetIDs() {
		if strings.TrimSpace(preset) == strings.TrimPrefix(id, "new-game-preset-") {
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
	if a.Map() == nil {
		t.Fatal("preset scene has no generated map")
	}
	var want mapgen.Params
	var genErr error
	app.Post(func() {
		want = newGamePresetParams(presetSeed, idx)
		m := mapgen.Generate(want)
		if m == nil {
			genErr = errors.New("preset map generation failed")
			return
		}
		a.SetParams(want)
		a.SetMap(m)
		a.SetMapDuration(m.Stats.Duration)
		a.BumpMapRev()
		// Test-only map swap must notify the same reactive tick HUD stats use.
		a.BumpMapTick()
	})
	app.Advance(240 * time.Millisecond)
	if genErr != nil {
		t.Fatal(genErr)
	}
	if got, want := app.Find("id:stat-trees").Text, fmt.Sprint(len(a.Map().Trees)); got != want {
		t.Fatalf("preset HUD stat-trees = %q, want %q after map swap", got, want)
	}
	got := a.Map().Params
	if got.Seed != want.Seed || got.Season != want.Season ||
		math.Abs(float64(got.ValleySize-want.ValleySize)) > 1e-4 ||
		math.Abs(float64(got.MountainHeight-want.MountainHeight)) > 1e-4 ||
		math.Abs(float64(got.WaterLevel-want.WaterLevel)) > 1e-4 ||
		math.Abs(float64(got.ValleyRelief-want.ValleyRelief)) > 1e-4 ||
		math.Abs(float64(got.ForestDensity-want.ForestDensity)) > 1e-4 {
		t.Fatalf("preset params mismatch: got %+v want %+v", got, want)
	}
	a.Cam().TargetX, a.Cam().TargetZ = scene.targetX, scene.targetZ
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	for i := 0; i < 20; i++ {
		a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
		a.SetAnimationTime(artFixedElapsed)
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
	sunAz, sunEl := artSunAzEl(a.TimeOfDay())
	layers := a.Render().ShadowLayers()
	degrade := a.Render().DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	log.Printf("art preset shot: preset=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) window=%dx%d pixels=%dx%d trees=%d shot=%s",
		preset, got.Seed, got.Season, a.TimeOfDay(), a.TimePlayingDefault(), sunAz, sunEl, layers, degrade,
		got.ValleySize, got.MountainHeight, got.WaterLevel, got.ValleyRelief, got.ForestDensity,
		artWindowW, artWindowH, w, h, len(a.Map().Trees), shotPath)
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
