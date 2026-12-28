package render

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

func testNaturalLODUsesScreenHeightAndHysteresis(t *testing.T) {
	cam := &scene3d.Camera{Pos: math3d.Vec3{}}
	// One tree whose base sits on the camera centreline (Y cancels the half
	// height used by the projection estimate).
	treeAt := func(z float32) *mapgen.Tree {
		return &mapgen.Tree{Pos: mapgen.Vec3{Y: -4.25, Z: z}, Scale: 1}
	}
	m := &mapgen.Map{Trees: make([]mapgen.Tree, 1)}
	prev := naturalLODState{ready: true, trees: []bool{false}}

	m.Trees[0] = *treeAt(-28)
	near, changed := selectNaturalLOD(m, cam, 720, prev)
	if !near.trees[0] || !changed {
		t.Fatal("close tree did not select detailed LOD0")
	}

	// At an intermediate distance the tree is inside the enter/exit gap: it
	// keeps whichever LOD it already had instead of flickering.
	m.Trees[0] = *treeAt(-44)
	stayNear, _ := selectNaturalLOD(m, cam, 720, near)
	if !stayNear.trees[0] {
		t.Fatal("hysteresis dropped LOD0 before the exit threshold")
	}
	stayFar, _ := selectNaturalLOD(m, cam, 720, prev)
	if stayFar.trees[0] {
		t.Fatal("hysteresis promoted LOD0 before the enter threshold")
	}

	m.Trees[0] = *treeAt(-70)
	far, changed := selectNaturalLOD(m, cam, 720, near)
	if far.trees[0] || !changed {
		t.Fatal("far tree did not return to the base LOD1 mesh")
	}
}

func testNaturalTreeCoarseOverviewLODAndHysteresis(t *testing.T) {
	cam := &scene3d.Camera{Pos: math3d.Vec3{}}
	treeAt := func(z float32) *mapgen.Map {
		return &mapgen.Map{Trees: []mapgen.Tree{{Pos: mapgen.Vec3{Y: -4.25, Z: z}, Scale: 1}}}
	}
	// 300 m: ~35 px tall on a 720p view -> compact LOD2 overview crown.
	far, changed := selectNaturalLOD(treeAt(-300), cam, 720, naturalLODState{})
	if !far.treeCoarse[0] || far.trees[0] || !changed {
		t.Fatalf("distant tree: coarse=%v near=%v changed=%v, want coarse LOD2", far.treeCoarse[0], far.trees[0], changed)
	}
	// 140 m: ~76 px, inside the coarse enter/exit band. It keeps whichever
	// state it had instead of flickering across the threshold.
	stayCoarse, changed := selectNaturalLOD(treeAt(-140), cam, 720, far)
	if !stayCoarse.treeCoarse[0] || changed {
		t.Fatalf("coarse hysteresis dropped LOD2 inside band: coarse=%v changed=%v", stayCoarse.treeCoarse[0], changed)
	}
	stayMid, _ := selectNaturalLOD(treeAt(-140), cam, 720, naturalLODState{})
	if stayMid.treeCoarse[0] {
		t.Fatal("hysteresis promoted coarse LOD2 before the enter threshold")
	}
	// 100 m: ~107 px -> back to the base LOD1 tree.
	mid, changed := selectNaturalLOD(treeAt(-100), cam, 720, far)
	if mid.treeCoarse[0] || mid.trees[0] || !changed {
		t.Fatalf("100m tree: coarse=%v near=%v changed=%v, want base LOD1", mid.treeCoarse[0], mid.trees[0], changed)
	}
	// Very close trees stay on LOD0 near; coarse must stay off.
	closeTree, _ := selectNaturalLOD(treeAt(-28), cam, 720, naturalLODState{})
	if !closeTree.trees[0] || closeTree.treeCoarse[0] {
		t.Fatalf("close tree: near=%v coarse=%v, want LOD0 only", closeTree.trees[0], closeTree.treeCoarse[0])
	}
}

func testNaturalLODThresholdsForBushAndRock(t *testing.T) {
	cam := &scene3d.Camera{Pos: math3d.Vec3{}}
	m := &mapgen.Map{
		Bushes: []mapgen.Bush{{Pos: mapgen.Vec3{Y: -0.475, Z: -12}, Scale: 1}},
		Rocks:  []mapgen.Rock{{Pos: mapgen.Vec3{Y: -0.4, Z: -7}, Scale: 1}},
		Tufts: []mapgen.Tuft{
			{Pos: mapgen.Vec3{Y: -0.21, Z: -12}, Scale: 1, Kind: 0},
			{Pos: mapgen.Vec3{Y: -0.20, Z: -12}, Scale: 1, Kind: 1},
			{Pos: mapgen.Vec3{Y: -0.21, Z: -12}, Scale: 1, Kind: 2},
		},
	}
	next, _ := selectNaturalLOD(m, cam, 720, naturalLODState{})
	if !next.bushes[0] || !next.rocks[0] {
		t.Fatalf("close bush/rock did not select LOD0: bush=%v rock=%v", next.bushes[0], next.rocks[0])
	}
	if !next.tufts[0] || !next.tufts[1] {
		t.Fatalf("close grass/flower did not select LOD0: grass=%v flower=%v", next.tufts[0], next.tufts[1])
	}
	if next.tufts[2] {
		t.Fatal("tall stalk should stay on LOD1")
	}
}

func testBuildingLODChoosesNearYardsWithHysteresis(t *testing.T) {
	cam := &scene3d.Camera{Pos: math3d.Vec3{}}
	m := &mapgen.Map{Structures: make([]build.Structure, 1)}
	m.Structures[0] = build.Structure{
		Kind: build.StructureCottage,
		Huts: []build.Cottage{{Pos: geom.Vec3{Y: -0.8, Z: -28}, Width: 4.6, Depth: 2.7}},
	}
	prev := make([]bool, 1)
	near, changed := selectBuildingLOD(m, cam, 720, prev, true)
	if !near[0] || !changed {
		t.Fatal("close cottage yard did not select detailed LOD0")
	}
	// 60m gives ~96px width, inside the enter/exit gate: near state stays.
	m.Structures[0].Huts[0].Pos.Z = -66.5
	stay, _ := selectBuildingLOD(m, cam, 720, near, true)
	if !stay[0] {
		t.Fatal("building hysteresis dropped LOD0 before exit threshold")
	}
	farState, _ := selectBuildingLOD(m, cam, 720, prev, true)
	if farState[0] {
		t.Fatal("building hysteresis promoted LOD0 before enter threshold")
	}
	m.Structures[0].Huts[0].Pos.Z = -90
	far, changed := selectBuildingLOD(m, cam, 720, near, true)
	if far[0] || !changed {
		t.Fatal("far cottage yard did not return to LOD1")
	}
}

func testTreeInstanceScaleVariesTreeShape(t *testing.T) {
	widths := map[float32]bool{}
	heights := map[float32]bool{}
	for i := 0; i < 24; i++ {
		tr := &mapgen.Tree{Pos: mapgen.Vec3{X: float32(i)*3.7 - 40, Z: float32(i)*5.3 - 60}, Scale: 1}
		s := treeInstanceScale(tr)
		w := float32(math.Sqrt(float64(s.X * s.Z)))
		if w < 0.88 || w > 1.13 || s.Y < 0.86 || s.Y > 1.12 {
			t.Fatalf("tree shape jitter out of range: %+v (width=%.3f)", s, w)
		}
		if s.X < 0.74 || s.X > 1.27 || s.Z < 0.74 || s.Z > 1.27 {
			t.Fatalf("tree horizontal stretch out of range: %+v", s)
		}
		widths[float32(int(w*100))] = true
		heights[float32(int(s.Y*100))] = true
	}
	if len(widths) < 8 || len(heights) < 8 {
		t.Fatalf("tree shape jitter not varied enough: widths=%d heights=%d", len(widths), len(heights))
	}
}

// TestNaturalLODSliceReuseMatchesFresh checks that reusing scratch slices
// across map/camera changes produces exactly the same near/far flags as a
// fresh allocation and that an unchanged input reports no change.
func TestNaturalLODSliceReuseMatchesFresh(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	if m == nil || len(m.Trees) == 0 {
		t.Fatal("map generation failed")
	}
	cam := &scene3d.Camera{Pos: math3d.Vec3{X: -10, Y: 40, Z: 20}}
	var scratch naturalLODState
	prev := naturalLODState{
		ready:      true,
		trees:      make([]bool, len(m.Trees)),
		treeCoarse: make([]bool, len(m.Trees)),
		bushes:     make([]bool, len(m.Bushes)),
		rocks:      make([]bool, len(m.Rocks)),
		tufts:      make([]bool, len(m.Tufts)),
		hideTrees:  make([]bool, len(m.Trees)),
		hideBushes: make([]bool, len(m.Bushes)),
		hideRocks:  make([]bool, len(m.Rocks)),
		hideTufts:  make([]bool, len(m.Tufts)),
	}
	checkBools := func(name string, got, want []bool) {
		if len(got) != len(want) {
			t.Fatalf("%s length %d, want %d", name, len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s[%d] = %v, want %v", name, i, got[i], want[i])
			}
		}
	}
	for step := 0; step < 4; step++ {
		cam.Pos.Z += 14
		cam.Pos.X -= 6
		fresh, wantChanged := selectNaturalLOD(m, cam, 900, prev)
		gotChanged := selectNaturalLODInto(m, cam, 900, prev, &scratch)
		if gotChanged != wantChanged {
			t.Fatalf("step %d changed = %v, want %v", step, gotChanged, wantChanged)
		}
		checkBools("trees", scratch.trees, fresh.trees)
		checkBools("treeCoarse", scratch.treeCoarse, fresh.treeCoarse)
		checkBools("bushes", scratch.bushes, fresh.bushes)
		checkBools("rocks", scratch.rocks, fresh.rocks)
		checkBools("tufts", scratch.tufts, fresh.tufts)
		checkBools("hideTrees", scratch.hideTrees, fresh.hideTrees)
		checkBools("hideBushes", scratch.hideBushes, fresh.hideBushes)
		checkBools("hideRocks", scratch.hideRocks, fresh.hideRocks)
		checkBools("hideTufts", scratch.hideTufts, fresh.hideTufts)
		// Reused state becomes the next previous state, exactly like the
		// renderer's swap; the fresh state stays independent.
		old := prev
		prev = scratch
		scratch = old
		if selectNaturalLODInto(m, cam, 900, prev, &scratch) {
			t.Fatalf("step %d unchanged camera reported a change", step)
		}
	}
}

func TestNaturalLODScreenAndThresholds(t *testing.T) {
	t.Run("NaturalLODUsesScreenHeightAndHysteresis", testNaturalLODUsesScreenHeightAndHysteresis)
	t.Run("NaturalTreeCoarseOverviewLODAndHysteresis", testNaturalTreeCoarseOverviewLODAndHysteresis)
	t.Run("NaturalLODThresholdsForBushAndRock", testNaturalLODThresholdsForBushAndRock)
}

func TestBuildingLODAndTreeScale(t *testing.T) {
	t.Run("BuildingLODChoosesNearYardsWithHysteresis", testBuildingLODChoosesNearYardsWithHysteresis)
	t.Run("TreeInstanceScaleVariesTreeShape", testTreeInstanceScaleVariesTreeShape)
}
