package render

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
)

func testGameCameraTargetAndReset(t *testing.T) {
	p := mapgen.Params{
		Seed: 427, ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5, Season: mapgen.SeasonSpring,
	}.Normalize()
	m := mapgen.Generate(p)
	if m == nil {
		t.Fatal("map generation failed")
	}
	tx, tz := camera.GameCameraTarget(m)
	lim := float32(mapgen.WorldHalf * 0.42)
	if tx < -lim-1e-3 || tx > lim+1e-3 || tz < -lim-1e-3 || tz > lim+1e-3 {
		t.Fatalf("game target (%.2f,%.2f) outside natural scan region %.2f", tx, tz, lim)
	}
	if tx == camera.NewCamera().TargetX && tz == camera.NewCamera().TargetZ {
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
	tx2, tz2 := camera.GameCameraTarget(m)
	if tx2 != tx || tz2 != tz {
		t.Fatalf("game target not deterministic: (%.2f,%.2f) vs (%.2f,%.2f)", tx, tz, tx2, tz2)
	}
	if len(m.NaturalTrees) == 0 {
		t.Fatal("generated map has no NaturalTrees snapshot")
	}
	m.Trees = nil
	tx3, tz3 := camera.GameCameraTarget(m)
	if tx3 != tx || tz3 != tz {
		t.Fatalf("game target moved after player tree clearing: (%.2f,%.2f) vs (%.2f,%.2f)", tx3, tz3, tx, tz)
	}
	if len(m.NaturalTrees) == 0 {
		t.Fatal("player clearing changed NaturalTrees snapshot")
	}

	c := camera.NewCamera()
	c.Reset()
	old := *c
	c.ResetGame(m)
	fresh := camera.NewCamera()
	if c.Dist != camera.GameCameraDistance || c.Yaw != fresh.Yaw || c.Pitch != fresh.Pitch {
		t.Fatalf("ResetGame camera = %+v, want dist=%v yaw=%v pitch=%v", c, camera.GameCameraDistance, fresh.Yaw, fresh.Pitch)
	}
	if c.TargetX != tx || c.TargetZ != tz {
		t.Fatalf("ResetGame target = (%.2f,%.2f), want (%.2f,%.2f)", c.TargetX, c.TargetZ, tx, tz)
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
}

func testExpandedCameraOpeningFramingAndPicking(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 427
	m := mapgen.GeneratePreview(p)
	c := camera.NewCamera()
	c.SetWorld(p.Layout().Half)
	c.SetViewSize(1440, 900)
	c.Reset()
	// Opening keeps the original close magnification and framing instead of
	// zooming out to the whole 480 m map.
	opening := camera.NewCamera()
	if c.Yaw != opening.Yaw || c.Pitch != opening.Pitch || c.TargetX != opening.TargetX || c.TargetZ != opening.TargetZ || c.Dist != opening.Dist {
		t.Fatalf("expanded opening camera = %+v, want legacy framing %+v", c, opening)
	}
	cornersInView := func(dist float32) bool {
		cc := *c
		cc.TargetX, cc.TargetZ, cc.Dist = 0, 0, dist
		cam := cc.Frame(1440.0/900.0, 1440, 900)
		for _, q := range [][2]float32{{-240, -240}, {240, -240}, {-240, 240}, {240, 240}} {
			y := float32(0)
			if h := m.HeightAt(q[0], q[1]); h > y {
				y = h
			}
			sp, _, _ := cam.WorldToScreen(math3d.Vec3{X: q[0], Y: y, Z: q[1]}, 1440, 900)
			if sp.X < 0 || sp.X > 1440 || sp.Y < 40 || sp.Y > 860 {
				return false
			}
		}
		return true
	}
	if cornersInView(c.Dist) {
		t.Fatalf("opening distance %.1f unexpectedly shows the whole expanded map", c.Dist)
	}
	c.Zoom(10000)
	if c.Dist != 360 {
		t.Fatalf("expanded camera max distance = %.1f, want 360 m", c.Dist)
	}
	maxD := c.Dist
	if cornersInView(maxD) {
		t.Fatalf("max zoom-out distance %.1f unexpectedly shows the whole expanded map", maxD)
	}
	// Ground picking still reaches an outer corner beyond the legacy ±120 m
	// map while the camera is zoomed out within the 360 m limit.
	cc := *c
	cc.TargetX, cc.TargetZ, cc.Dist = 180, -170, maxD
	cam := cc.Frame(1440.0/900.0, 1440, 900)
	sp, _, _ := cam.WorldToScreen(math3d.Vec3{X: 180, Y: m.HeightAt(180, -170), Z: -170}, 1440, 900)
	got, ok := cc.GroundPoint(sp.X, sp.Y, 1440, 900, 1440.0/900.0, m)
	if !ok {
		t.Fatal("GroundPoint at outer corner target failed")
	}
	if math.Hypot(float64(got.X-180), float64(got.Z+170)) > 18 {
		t.Fatalf("GroundPoint at outer corner hit (%.1f,%.1f), want near (180,-170)", got.X, got.Z)
	}
}

func testGameCameraTargetSeesWaterWithoutFlooding(t *testing.T) {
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
		tx, tz := camera.GameCameraTarget(m)
		wf := camera.VisibleWaterFraction(m, tx, tz)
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
			x2, z2 := camera.GameCameraTarget(m)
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

func testGameCameraTargetIgnoresStructureSites(t *testing.T) {
	p := mapgen.Params{Seed: 427, ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5, Season: mapgen.SeasonSpring}.Normalize()
	base := mapgen.Generate(p)
	if base == nil {
		t.Fatal("base generation failed")
	}
	tx, tz := camera.GameCameraTarget(base)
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
	x2, z2 := camera.GameCameraTarget(built)
	if x2 != tx || z2 != tz {
		t.Fatalf("natural target changed with player sites: (%.2f,%.2f) -> (%.2f,%.2f)", tx, tz, x2, z2)
	}
	if len(built.NaturalTrees) != len(base.NaturalTrees) {
		t.Fatalf("NaturalTrees snapshot changed with sites: %d vs %d", len(base.NaturalTrees), len(built.NaturalTrees))
	}
}

func TestGameCameraTargetWorksOnExpandedLayout(t *testing.T) {
	for _, seed := range []uint64{427, 512, 513} {
		p := mapgen.NewWorldParams()
		p.Seed = seed
		p.Season = mapgen.SeasonSpring
		m := mapgen.GeneratePreview(p)
		tx, tz := camera.GameCameraTarget(m)
		h, w := m.HeightAt(tx, tz), m.WaterAt(tx, tz)
		if h <= w+0.5 {
			t.Fatalf("seed %d expanded target not dry: h=%.2f w=%.2f", seed, h, w)
		}
		if m.SampleGrid(m.Slope, tx, tz) > 0.6 {
			t.Fatalf("seed %d expanded target too steep", seed)
		}
		wf := camera.VisibleWaterFraction(m, tx, tz)
		if wf < 0.03 || wf > 0.6 {
			t.Fatalf("seed %d expanded target water fraction %.3f out of range", seed, wf)
		}
		if tx2, tz2 := camera.GameCameraTarget(m); tx2 != tx || tz2 != tz {
			t.Fatalf("seed %d expanded target not deterministic", seed)
		}
	}
}

func TestGameCameraTargetSeed5OpensOnWater(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 5
	p.Season = mapgen.SeasonSpring
	m := mapgen.GeneratePreview(p)
	tx, tz := camera.GameCameraTarget(m)
	wf := camera.VisibleWaterFraction(m, tx, tz)
	if wf < 0.05 || wf > 0.35 {
		t.Fatalf("seed 5 opening target (%.2f,%.2f) water fraction %.3f, want 5%%..35%%", tx, tz, wf)
	}
	if h, w := m.HeightAt(tx, tz), m.WaterAt(tx, tz); h <= w+0.5 {
		t.Fatalf("seed 5 opening target is not dry: h=%.2f w=%.2f", h, w)
	}
	if m.SampleGrid(m.Slope, tx, tz) > 0.58 {
		t.Fatalf("seed 5 opening target slope too steep")
	}
	if tx2, tz2 := camera.GameCameraTarget(m); tx2 != tx || tz2 != tz {
		t.Fatalf("seed 5 opening target not deterministic")
	}
}

func TestCameraTargetAndOpening(t *testing.T) {
	t.Run("GameCameraTargetAndReset", testGameCameraTargetAndReset)
	t.Run("ExpandedCameraOpeningFramingAndPicking", testExpandedCameraOpeningFramingAndPicking)
}

func TestGameCameraTargetScenarios(t *testing.T) {
	t.Run("GameCameraTargetSeesWaterWithoutFlooding", testGameCameraTargetSeesWaterWithoutFlooding)
	t.Run("GameCameraTargetIgnoresStructureSites", testGameCameraTargetIgnoresStructureSites)
}
