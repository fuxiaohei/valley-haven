package render

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
)

func TestCameraPanOrbitZoomAndReset(t *testing.T) {
	c := NewCamera()
	cam := c.Frame(16.0/9.0, 1440, 900)
	if cam == nil {
		t.Fatal("Frame returned nil camera")
	}
	if math.Abs(float64(c.Yaw-camDefaultYaw)) > 1e-5 || math.Abs(float64(c.Pitch-camDefaultPitch)) > 1e-5 {
		t.Fatalf("fresh camera yaw/pitch = %v/%v", c.Yaw, c.Pitch)
	}

	yaw := c.Yaw
	c.Orbit(20, 0)
	if c.Yaw <= yaw {
		t.Fatalf("Orbit(+dx) did not turn yaw: %v -> %v", yaw, c.Yaw)
	}
	pitch := c.Pitch
	c.Orbit(0, 20)
	if c.Pitch >= pitch {
		t.Fatalf("Orbit(+dy) did not lower pitch: %v -> %v", pitch, c.Pitch)
	}

	dist := c.Dist
	c.Zoom(-10)
	if c.Dist >= dist {
		t.Fatalf("Zoom(-) did not move closer: %v -> %v", dist, c.Dist)
	}
	c.Zoom(10000)
	if c.Dist > camMaxDist {
		t.Fatalf("zoom out exceeded max distance: %v", c.Dist)
	}

	c.Reset()
	beforeX, beforeZ := c.TargetX, c.TargetZ
	c.Pan(100, 40)
	if c.TargetX == beforeX && c.TargetZ == beforeZ {
		t.Fatal("Pan did not move the camera target")
	}
	c.Pan(100000, 100000)
	lim := float32(120 * 0.94)
	if math.Abs(float64(c.TargetX)) > float64(lim)+1e-4 || math.Abs(float64(c.TargetZ)) > float64(lim)+1e-4 {
		t.Fatalf("target not clamped: (%v, %v) limit %v", c.TargetX, c.TargetZ, lim)
	}

	c.Reset()
	if c.Yaw != camDefaultYaw || c.Pitch != camDefaultPitch || c.Dist != camDefaultDist || c.TargetX != camDefaultTargetX || c.TargetZ != camDefaultTargetZ {
		t.Fatalf("Reset did not restore defaults: %+v", c)
	}
}

func TestDefaultCameraFacesMapEdgeHorizontally(t *testing.T) {
	c := NewCamera()
	if c.Yaw != 0 {
		t.Fatalf("default yaw = %v, want 0 (front-facing map edge)", c.Yaw)
	}
	cam := c.Frame(16.0/9.0, 1440, 900)
	// Same-height left/right endpoints on the near and far sides of the
	// framing must project to the same screen Y when yaw is zero.
	tx, tz := c.TargetX, c.TargetZ
	const dx, dz = float32(10), float32(10)
	nearL, _, okL1 := cam.WorldToScreen(math3d.Vec3{X: tx - dx, Y: 4, Z: tz - dz}, 1440, 900)
	nearR, _, okR1 := cam.WorldToScreen(math3d.Vec3{X: tx + dx, Y: 4, Z: tz - dz}, 1440, 900)
	farL, _, okL2 := cam.WorldToScreen(math3d.Vec3{X: tx - dx, Y: 4, Z: tz + dz}, 1440, 900)
	farR, _, okR2 := cam.WorldToScreen(math3d.Vec3{X: tx + dx, Y: 4, Z: tz + dz}, 1440, 900)
	if !okL1 || !okR1 || !okL2 || !okR2 {
		t.Fatal("frame corners not visible from default camera")
	}
	if dy := float32(math.Abs(float64(nearL.Y - nearR.Y))); dy >= 1 {
		t.Fatalf("near edge is not horizontal: y difference %.3f px", dy)
	}
	if dy := float32(math.Abs(float64(farL.Y - farR.Y))); dy >= 1 {
		t.Fatalf("far edge is not horizontal: y difference %.3f px", dy)
	}
	// Orbit away and reset: the reset must return to the front-facing yaw.
	c.Orbit(80, 0)
	if c.Yaw == 0 {
		t.Fatal("orbit did not turn camera away")
	}
	c.Reset()
	if c.Yaw != 0 {
		t.Fatalf("Reset yaw = %v, want 0", c.Yaw)
	}
}

func TestCameraWheelAndPinchZoomSensitivity(t *testing.T) {
	c := NewCamera()
	base := c.Dist
	c.Zoom(40)
	if c.Dist <= base {
		t.Fatalf("Zoom(+40) did not zoom out: %v -> %v", base, c.Dist)
	}
	if ratio := c.Dist / base; ratio > 1.2 {
		t.Fatalf("one wheel notch zoomed too far: ratio %v", ratio)
	}
	c.Reset()
	c.ZoomScale(1.25)
	if math.Abs(float64(c.Dist-camDefaultDist/1.25)) > 1e-3 {
		t.Fatalf("ZoomScale(1.25) dist = %v, want %v", c.Dist, camDefaultDist/1.25)
	}
	c.ZoomScale(0)
	if c.Dist != camDefaultDist/1.25 {
		t.Fatalf("ZoomScale(0) changed dist to %v", c.Dist)
	}
}

func TestGameCameraTargetAndReset(t *testing.T) {
	p := mapgen.Params{
		Seed: 427, ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5, Season: mapgen.SeasonSpring,
	}.Normalize()
	m := mapgen.Generate(p)
	if m == nil {
		t.Fatal("map generation failed")
	}
	tx, tz := GameCameraTarget(m)
	lim := float32(mapgen.WorldHalf * 0.42)
	if tx < -lim-1e-3 || tx > lim+1e-3 || tz < -lim-1e-3 || tz > lim+1e-3 {
		t.Fatalf("game target (%.2f,%.2f) outside natural scan region %.2f", tx, tz, lim)
	}
	if tx == camDefaultTargetX && tz == camDefaultTargetZ {
		t.Fatalf("game target stayed on the legacy forest framing (%.2f,%.2f)", tx, tz)
	}
	h, w := m.HeightAt(tx, tz), m.WaterAt(tx, tz)
	if h <= w+0.5 {
		t.Fatalf("game target is not dry valley floor: height=%.3f water=%.3f", h, w)
	}
	if slope := m.SampleGrid(m.Slope, tx, tz); slope > 0.55 {
		t.Fatalf("game target slope too steep: %.3f", slope)
	}
	// Target selection must ignore player sites: the same natural map with
	// sites resolves the same target, and clearing/adding visible m.Trees after
	// generation must not move it (NaturalTrees keeps the natural snapshot).
	tx2, tz2 := GameCameraTarget(m)
	if tx2 != tx || tz2 != tz {
		t.Fatalf("game target not deterministic: (%.2f,%.2f) vs (%.2f,%.2f)", tx, tz, tx2, tz2)
	}
	if len(m.NaturalTrees) == 0 {
		t.Fatal("generated map has no NaturalTrees snapshot")
	}
	before := len(m.Trees)
	m.Trees = nil
	tx3, tz3 := GameCameraTarget(m)
	if tx3 != tx || tz3 != tz {
		t.Fatalf("game target moved after player tree clearing: (%.2f,%.2f) vs (%.2f,%.2f)", tx3, tz3, tx, tz)
	}
	if len(m.NaturalTrees) == 0 {
		t.Fatal("player clearing changed NaturalTrees snapshot")
	}
	_ = before
	c := NewCamera()
	c.Reset()
	old := *c
	c.ResetGame(m)
	if c.Dist != GameCameraDistance || c.Yaw != camDefaultYaw || c.Pitch != camDefaultPitch {
		t.Fatalf("ResetGame camera = %+v, want dist=%v yaw=%v pitch=%v", c, GameCameraDistance, camDefaultYaw, camDefaultPitch)
	}
	if c.TargetX != tx || c.TargetZ != tz {
		t.Fatalf("ResetGame target = (%.2f,%.2f), want (%.2f,%.2f)", c.TargetX, c.TargetZ, tx, tz)
	}
	// Limits and interaction stay on the legacy ranges.
	c.Zoom(10000)
	if c.Dist != camMaxDist {
		t.Fatalf("game camera zoom max = %v, want %v", c.Dist, camMaxDist)
	}
	c.Zoom(-10000)
	if c.Dist != camMinDist {
		t.Fatalf("game camera zoom min = %v, want %v", c.Dist, camMinDist)
	}
	c.Pan(100000, 100000)
	tlim := float32(mapgen.WorldHalf * 0.94)
	if math.Abs(float64(c.TargetX)) > float64(tlim)+1e-4 || math.Abs(float64(c.TargetZ)) > float64(tlim)+1e-4 {
		t.Fatalf("game camera target not clamped: (%.2f,%.2f)", c.TargetX, c.TargetZ)
	}
	c.Reset()
	if c.Dist != old.Dist || c.TargetX != old.TargetX || c.TargetZ != old.TargetZ {
		t.Fatalf("Reset after ResetGame did not restore legacy framing: %+v", c)
	}
	// Ground picking still works through the operating camera.
	c.ResetGame(m)
	got, ok := c.GroundPoint(720, 450, 1440, 900, 1440.0/900.0, m)
	if !ok {
		t.Fatal("GroundPoint failed for operating camera")
	}
	if math.Hypot(float64(got.X-tx), float64(got.Z-tz)) > 24 {
		t.Fatalf("centre ground pick (%.2f,%.2f) far from target (%.2f,%.2f)", got.X, got.Z, tx, tz)
	}
	// Nil/hand-built maps fall back to the valley centre.
	if x, z := GameCameraTarget(nil); x != 0 || z != 0 {
		t.Fatalf("nil map target = (%.2f,%.2f), want (0,0)", x, z)
	}
}

func TestGameCameraTargetSeesWaterWithoutFlooding(t *testing.T) {
	cases := []struct {
		name       string
		seed       uint64
		size, h    float32
		w, relief  float32
		forest     float32
		minWater   float32
		maxWater   float32
		wantTarget bool
	}{
		{"seed427-art", 427, 1.0, 28, 0.5, 1.0, 0.5, 0.03, 0.60, true},
		{"seed512-lake", 512, 1.15, 22, 0.85, 0.7, 0.5, 0.08, 0.55, true},
		{"seed513-lake", 513, 1.15, 22, 0.85, 0.7, 0.5, 0.08, 0.55, true},
		{"seed512-open", 512, 1.3, 22, 0.5, 0.7, 0.5, 0.05, 0.55, false},
	}
	targets := make(map[string][2]float32, 2)
	for _, tc := range cases {
		p := mapgen.Params{Seed: tc.seed, ValleySize: tc.size, MountainHeight: tc.h, WaterLevel: tc.w,
			ValleyRelief: tc.relief, ForestDensity: tc.forest, Season: mapgen.SeasonSpring}.Normalize()
		m := mapgen.Generate(p)
		if m == nil {
			t.Fatalf("%s: map generation failed", tc.name)
		}
		tx, tz := GameCameraTarget(m)
		wf := visibleWaterFraction(m, tx, tz)
		if got := m.HeightAt(tx, tz); got <= m.WaterAt(tx, tz)+0.5 {
			t.Fatalf("%s target is not dry/buildable: h=%.2f w=%.2f", tc.name, got, m.WaterAt(tx, tz))
		}
		if wf < tc.minWater {
			t.Fatalf("%s target (%.2f,%.2f) sees too little water: %.3f < %.3f", tc.name, tx, tz, wf, tc.minWater)
		}
		if wf > tc.maxWater {
			t.Fatalf("%s target (%.2f,%.2f) sees too much water: %.3f > %.3f", tc.name, tx, tz, wf, tc.maxWater)
		}
		if tc.wantTarget {
			// One natural target must be selected consistently; this is the
			// same deterministic result for every reset.
			x2, z2 := GameCameraTarget(m)
			if x2 != tx || z2 != tz {
				t.Fatalf("%s target not deterministic: (%.2f,%.2f) vs (%.2f,%.2f)", tc.name, tx, tz, x2, z2)
			}
		}
		targets[tc.name] = [2]float32{tx, tz}
	}
	// The lake preset must not fall back to the same far dry meadow as open
	// presets when its lake is visible; seed 512/513 targets are distinct.
	openTarget, lakeTarget := targets["seed512-open"], targets["seed512-lake"]
	if openTarget[0] == lakeTarget[0] && openTarget[1] == lakeTarget[1] {
		t.Fatalf("open and lake presets picked the same target (%.2f,%.2f)", openTarget[0], openTarget[1])
	}
}

func TestGameCameraTargetIgnoresStructureSites(t *testing.T) {
	p := mapgen.Params{Seed: 427, ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5, Season: mapgen.SeasonSpring}.Normalize()
	base := mapgen.Generate(p)
	if base == nil {
		t.Fatal("base generation failed")
	}
	tx, tz := GameCameraTarget(base)
	// Find one real valid 2x2 cottage cell set on the natural map, build a
	// real Params.Sites snapshot, regenerate through the normal site overlay
	// path (clearing natural props), and compare the natural target.
	var site build.StructureSite
	found := false
	for z := -30; z <= 30 && !found; z += 3 {
		for x := -30; x <= 30 && !found; x += 3 {
			cells := []build.GridCell{{X: x, Z: z}, {X: x + 1, Z: z}, {X: x, Z: z + 1}, {X: x + 1, Z: z + 1}}
			cand, ok := build.NewStructureSite(build.StructureCottage, cells)
			if !ok || !base.CanPlaceStructure(cand) {
				continue
			}
			poly := build.StructurePolygonForCells(cand.Cells, cand.Boundary)
			treesInYard := 0
			for i := range base.Trees {
				if build.PointInPoly(base.Trees[i].Pos.X, base.Trees[i].Pos.Z, poly) {
					treesInYard++
				}
			}
			if treesInYard > 0 {
				site, found = cand, true
			}
		}
	}
	if !found {
		t.Fatal("no valid cottage site found for target independence fixture")
	}
	var sites *build.Sites
	sites = sites.WithStructure(site)
	p2 := p
	p2.Sites = sites
	built := mapgen.Generate(p2)
	if built == nil {
		t.Fatal("built generation failed")
	}
	if len(built.Trees) >= len(base.Trees) {
		t.Fatalf("fixture site did not clear trees: base=%d built=%d", len(base.Trees), len(built.Trees))
	}
	x2, z2 := GameCameraTarget(built)
	if x2 != tx || z2 != tz {
		t.Fatalf("natural target changed with player sites: (%.2f,%.2f) -> (%.2f,%.2f)", tx, tz, x2, z2)
	}
	if len(built.NaturalTrees) != len(base.NaturalTrees) {
		t.Fatalf("NaturalTrees snapshot changed with sites: %d vs %d", len(base.NaturalTrees), len(built.NaturalTrees))
	}
}
