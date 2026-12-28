package render

import (
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
)

func newIncrementalTestCache(layouts propLayouts, nchunks int) naturalPropCache {
	c := naturalPropCache{
		ready:        true,
		maxSlotCount: make([]int, layouts.total),
		chunkBounds:  make([]math3d.AABB, nchunks),
		chunkProps:   make([][]int32, nchunks),
		chunkVisible: make([]bool, nchunks),
	}
	for i := range c.chunkBounds {
		c.chunkBounds[i] = math3d.AABBEmpty()
	}
	return c
}

// TestIncrementalNaturalRemovalsRetireAndRemap guards the Phase 6 natural
// cache diff: placement removals must retire only missing props, preserve
// surviving records byte-for-byte, remap new map indices, and let gather skip
// retired IDs. A non-subsequence change must fail so the caller falls back.
func testIncrementalNaturalRemovalsRetireAndRemap(t *testing.T) {
	layouts := propLayouts{
		broadleafStart: 0, broadleafCount: 1,
		lodBroadleafStart: 1, lodBroadleafCount: 1,
		grass: 2, lodGrass: 3,
		flower: 4, lodFlower: 5,
		total: 6,
	}
	nchunks := naturalChunkGrid * naturalChunkGrid
	c := newIncrementalTestCache(layouts, nchunks)
	local := math3d.AABB{Min: math3d.Vec3{X: -1, Y: -1, Z: -1}, Max: math3d.Vec3{X: 1, Y: 1, Z: 1}}
	trees := []mapgen.Tree{
		{Pos: mapgen.Vec3{X: 1, Y: 0, Z: 1}, Scale: 1, RotY: 0.1, Color: [3]float32{0.2, 0.4, 0.1}},
		{Pos: mapgen.Vec3{X: 2, Y: 0, Z: 2}, Scale: 1.2, RotY: 0.2, Color: [3]float32{0.3, 0.5, 0.2}},
		{Pos: mapgen.Vec3{X: 3, Y: 0, Z: 3}, Scale: 0.9, RotY: 0.3, Color: [3]float32{0.4, 0.6, 0.3}},
	}
	tufts := []mapgen.Tuft{
		{Pos: mapgen.Vec3{X: 4, Y: 0, Z: 4}, Scale: 1, RotY: 0.4, Kind: 0, Color: [3]float32{0.5, 0.7, 0.2}},
		{Pos: mapgen.Vec3{X: 5, Y: 0, Z: 5}, Scale: 1, RotY: 0.5, Kind: 1, Color: [3]float32{0.6, 0.7, 0.3}},
	}
	baseColor := func(c [3]float32) [3]float32 { return c }
	c.kindStart[0] = len(c.props)
	for i := range trees {
		t := &trees[i]
		tf := makePropTransform(t.Pos, t.RotY, math3d.Vec3{X: 1, Y: 1, Z: 1})
		c.addNaturalProp(layouts, 0, 1, -1, naturalLodTree, int32(i), tf, core.RGBA(0x112233ff, 1), baseColor(t.Color), treeSourceKey(t), local)
	}
	c.kindLen[0] = len(c.props) - c.kindStart[0]
	c.kindStart[1], c.kindLen[1] = len(c.props), 0
	c.kindStart[2], c.kindLen[2] = len(c.props), 0
	c.kindStart[3] = len(c.props)
	for i := range tufts {
		tf := &tufts[i]
		tform := makePropTransform(tf.Pos, tf.RotY, math3d.Vec3{X: 1, Y: 1, Z: 1})
		farSlot, nearSlot := layouts.grass, layouts.lodGrass
		if tf.Kind == 1 {
			farSlot, nearSlot = layouts.flower, layouts.lodFlower
		}
		c.addNaturalProp(layouts, farSlot, nearSlot, -1, naturalLodTuft, int32(i), tform, core.RGBA(0x445566ff, 1), baseColor(tf.Color), tuftSourceKey(tf), local)
	}
	c.kindLen[3] = len(c.props) - c.kindStart[3]
	original := append([]byte(nil), c.records...)

	m := &mapgen.Map{Trees: append([]mapgen.Tree(nil), trees...), Tufts: append([]mapgen.Tuft(nil), tufts...)}
	// Remove tree index 1 and tuft index 0.
	m.Trees = []mapgen.Tree{trees[0], trees[2]}
	m.Tufts = []mapgen.Tuft{tufts[1]}
	change, ok := c.applyNaturalRemovals(m)
	if !ok {
		t.Fatal("subsequence removal was rejected")
	}
	if change.removedTrees != 1 || change.removedBushes != 0 || change.removedRocks != 0 || change.removedTufts != 1 {
		t.Fatalf("removed counts = %+v", change)
	}
	if !change.trees || change.bushes || change.rocks || !change.tufts {
		t.Fatalf("change flags = %+v", change)
	}
	// IDs: tree0=0 alive, tree1=1 dead, tree2=2 alive, tuft0=3 dead, tuft1=4 alive.
	if c.alive[1] || !c.alive[0] || !c.alive[2] || c.alive[3] || !c.alive[4] {
		t.Fatalf("alive flags = %v", c.alive)
	}
	if c.props[2].lodIndex != 1 {
		t.Fatalf("surviving tree lodIndex=%d, want 1", c.props[2].lodIndex)
	}
	if c.props[4].lodIndex != 0 {
		t.Fatalf("surviving tuft lodIndex=%d, want 0", c.props[4].lodIndex)
	}
	// Surviving records and metadata stay byte-identical; retired records may
	// remain in the arrays but gather must skip them.
	if !bytesEqualRecord(c.records, original, 0) || !bytesEqualRecord(c.records, original, 2) || !bytesEqualRecord(c.records, original, 4) {
		t.Fatal("surviving instance record bytes changed")
	}

	lod := &naturalLODState{ready: true, trees: []bool{false, true}, tufts: []bool{true}}
	wide := math3d.Frustum{Planes: [6]math3d.Plane{
		math3d.PlaneFromPointNormal(math3d.Vec3{X: -200}, math3d.Vec3{X: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{X: 200}, math3d.Vec3{X: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: -200}, math3d.Vec3{Y: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: 200}, math3d.Vec3{Y: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: -200}, math3d.Vec3{Z: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: 200}, math3d.Vec3{Z: -1}),
	}}
	c.gatherNaturalVisible(wide, lod, layouts)
	count := func(slot int) int { return len(c.visibleData[slot]) / propInstanceStride }
	// Tree0 far, tree2 near (new lodIndex 1), tuft1 near (new lodIndex 0).
	if count(0) != 1 || count(1) != 1 || count(3) != 0 || count(5) != 1 {
		t.Fatalf("visible counts farTree=%d nearTree=%d nearGrass=%d nearFlower=%d, want 1/1/0/1",
			count(0), count(1), count(3), count(5))
	}
	if string(c.visibleData[0]) != string(original[0:propInstanceStride]) ||
		string(c.visibleData[1]) != string(original[2*propInstanceStride:3*propInstanceStride]) {
		t.Fatal("gathered visible records do not match surviving source records")
	}

	// A second placement removing tree0 must still work against the stable IDs.
	m.Trees = []mapgen.Tree{trees[2]}
	change2, ok := c.applyNaturalRemovals(m)
	if !ok || change2.removedTrees != 1 || change2.removedTufts != 0 {
		t.Fatalf("second removal failed: ok=%v change=%+v", ok, change2)
	}
	if c.alive[0] || !c.alive[2] || !c.alive[4] || c.props[2].lodIndex != 0 {
		t.Fatalf("second removal state alive=%v tree2Idx=%d", c.alive, c.props[2].lodIndex)
	}

	// A changed / newly added prop is not a subsequence and must trigger the
	// caller's full rebuild fallback.
	m.Trees = append(m.Trees, mapgen.Tree{Pos: mapgen.Vec3{X: 99, Y: 0, Z: 99}, Scale: 1})
	if _, ok := c.applyNaturalRemovals(m); ok {
		t.Fatal("non-subsequence map change was accepted")
	}
}

func bytesEqualRecord(got, want []byte, id int) bool {
	off := id * propInstanceStride
	return string(got[off:off+propInstanceStride]) == string(want[off:off+propInstanceStride])
}

// TestIncrementalTuftRecolorMatchesFullUpload verifies the shade-dependent
// tuft colour rewrite writes the same packed bytes as a full upload.
func TestIncrementalTuftRecolorMatchesFullUpload(t *testing.T) {
	layouts := propLayouts{grass: 0, lodGrass: 1, total: 2}
	c := newIncrementalTestCache(layouts, naturalChunkGrid*naturalChunkGrid)
	local := math3d.AABB{Min: math3d.Vec3{X: -1, Y: -1, Z: -1}, Max: math3d.Vec3{X: 1, Y: 1, Z: 1}}
	base := [3]float32{0.42, 0.62, 0.21}
	pos := mapgen.Vec3{X: 10, Y: 0.5, Z: -4}
	tf := makePropTransform(pos, 0.3, math3d.Vec3{X: 1, Y: 1, Z: 1})
	c.kindStart[3] = 0
	c.addNaturalProp(layouts, 0, 1, -1, naturalLodTuft, 0, tf, core.RGBA(0, 0), base, 1, local)
	c.kindLen[3] = 1

	shade := make([]float32, shadeRes*shadeRes)
	for i := range shade {
		shade[i] = 0.75
	}
	c.recolorTuftsForShade(shade)
	wantCol := shadeTuftColor(base, shadeAt(shade, pos.X, pos.Z))
	wantRec := appendNaturalInstanceRecord(nil, tf, wantCol, layouts.naturalMaterial(0))
	if string(c.records[0:propInstanceStride]) != string(wantRec) {
		t.Fatal("recoloured tuft record differs from full-upload record")
	}
	if string(c.records[propInstanceColorOffset:propInstanceColorOffset+4]) != string(wantRec[propInstanceColorOffset:propInstanceColorOffset+4]) {
		t.Fatal("packed tuft color bytes mismatch")
	}
}

func testIncrementalRemovalPreservesLODAndCullHysteresis(t *testing.T) {
	layouts := propLayouts{
		broadleafStart: 0, broadleafCount: 1,
		lodBroadleafStart: 1, lodBroadleafCount: 1,
		grass: 2, lodGrass: 3,
		total: 4,
	}
	c := newIncrementalTestCache(layouts, naturalChunkGrid*naturalChunkGrid)
	local := math3d.AABB{Min: math3d.Vec3{X: -1, Y: -1, Z: -1}, Max: math3d.Vec3{X: 1, Y: 1, Z: 1}}
	trees := []mapgen.Tree{
		{Pos: mapgen.Vec3{X: 1, Y: 0, Z: 1}, Scale: 1, RotY: 0.1, Color: [3]float32{0.2, 0.4, 0.1}},
		{Pos: mapgen.Vec3{X: 2, Y: 0, Z: 2}, Scale: 1.2, RotY: 0.2, Color: [3]float32{0.3, 0.5, 0.2}},
		{Pos: mapgen.Vec3{X: 3, Y: 0, Z: 3}, Scale: 0.9, RotY: 0.3, Color: [3]float32{0.4, 0.6, 0.3}},
	}
	tufts := []mapgen.Tuft{
		{Pos: mapgen.Vec3{X: 4, Y: 0, Z: 4}, Scale: 1, RotY: 0.4, Kind: 0, Color: [3]float32{0.5, 0.7, 0.2}},
		{Pos: mapgen.Vec3{X: 5, Y: 0, Z: 5}, Scale: 1, RotY: 0.5, Kind: 0, Color: [3]float32{0.6, 0.7, 0.3}},
	}
	c.kindStart[0] = len(c.props)
	for i := range trees {
		tr := &trees[i]
		tf := makePropTransform(tr.Pos, tr.RotY, math3d.Vec3{X: 1, Y: 1, Z: 1})
		c.addNaturalProp(layouts, 0, 1, -1, naturalLodTree, int32(i), tf, core.RGBA(0x112233ff, 1), tr.Color, treeSourceKey(tr), local)
	}
	c.kindLen[0] = len(c.props) - c.kindStart[0]
	c.kindStart[1], c.kindLen[1] = len(c.props), 0
	c.kindStart[2], c.kindLen[2] = len(c.props), 0
	c.kindStart[3] = len(c.props)
	for i := range tufts {
		tu := &tufts[i]
		tf := makePropTransform(tu.Pos, tu.RotY, math3d.Vec3{X: 1, Y: 1, Z: 1})
		c.addNaturalProp(layouts, layouts.grass, layouts.lodGrass, -1, naturalLodTuft, int32(i), tf, core.RGBA(0x445566ff, 1), tu.Color, tuftSourceKey(tu), local)
	}
	c.kindLen[3] = len(c.props) - c.kindStart[3]

	prev := naturalLODState{
		ready:      true,
		trees:      []bool{false, true, false},
		treeCoarse: []bool{true, true, false},
		tufts:      []bool{false, true},
		hideTrees:  []bool{true, false, true},
		hideTufts:  []bool{true, false},
	}
	m := &mapgen.Map{
		Trees: []mapgen.Tree{trees[0], trees[2]},
		Tufts: []mapgen.Tuft{tufts[1]},
	}
	if _, ok := c.applyNaturalRemovals(m); !ok {
		t.Fatal("removal was rejected")
	}
	got := c.remapNaturalLOD(prev, m)
	if len(got.trees) != 2 || len(got.treeCoarse) != 2 || len(got.hideTrees) != 2 ||
		len(got.tufts) != 1 || len(got.hideTufts) != 1 {
		t.Fatalf("remapped slice lengths trees=%d coarse=%d hide=%d tufts=%d hide=%d",
			len(got.trees), len(got.treeCoarse), len(got.hideTrees), len(got.tufts), len(got.hideTufts))
	}
	// tree0 kept (near=false, coarse=true, hidden); old tree2 shifted to index 1
	// keeping coarse=false and its hide flag; old tuft1 shifted to index 0
	// keeping near=true/hide=false.
	if got.trees[0] != false || got.hideTrees[0] != true || got.trees[1] != false || got.hideTrees[1] != true {
		t.Fatalf("remapped trees near=%v hide=%v", got.trees, got.hideTrees)
	}
	if got.treeCoarse[0] != true || got.treeCoarse[1] != false {
		t.Fatalf("remapped tree coarse=%v, want [true false]", got.treeCoarse)
	}
	if got.tufts[0] != true || got.hideTufts[0] != false {
		t.Fatalf("remapped tufts near=%v hide=%v", got.tufts, got.hideTufts)
	}
}

func TestIncrementalNaturalLOD(t *testing.T) {
	t.Run("IncrementalNaturalRemovalsRetireAndRemap", testIncrementalNaturalRemovalsRetireAndRemap)
	t.Run("IncrementalRemovalPreservesLODAndCullHysteresis", testIncrementalRemovalPreservesLODAndCullHysteresis)
}
