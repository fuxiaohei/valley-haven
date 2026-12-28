package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
)

// TestNaturalInstanceRecordMatchesPackedLayout guards the Phase 7 compact
// 68-byte record packing: the 12 affine matrix floats, RGBA8 colour and custom
// vec4 must round-trip exactly at the offsets the props vertex layout expects.
func testNaturalInstanceRecordMatchesPackedLayout(t *testing.T) {
	cases := []struct {
		tf   math3d.Mat4
		col  core.Color
		mat  math3d.Vec4
		name string
	}{
		{
			name: "identity",
			tf:   math3d.TRS(math3d.Vec3{X: 1, Y: 2, Z: 3}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1}),
			col:  core.RGBA(0x112233ff, 1),
			mat:  math3d.Vec4{X: 1},
		},
		{
			name: "rotated-scaled",
			tf: math3d.TRS(
				math3d.Vec3{X: -12.5, Y: 4.25, Z: 88.75},
				math3d.QuatFromAxisAngle(math3d.Vec3Up(), 0.73),
				math3d.Vec3{X: 1.4, Y: 0.85, Z: 1.15},
			),
			col: core.RGBA(0xa1b2c3ff, 1),
			mat: math3d.Vec4{Y: 1, Z: 0.25, W: 1},
		},
	}
	for _, tc := range cases {
		got := appendNaturalInstanceRecord(nil, tc.tf, tc.col, tc.mat)
		if len(got) != propInstanceStride {
			t.Fatalf("%s: record length = %d, want %d", tc.name, len(got), propInstanceStride)
		}
		wantFloats := []float32{
			tc.tf[0], tc.tf[1], tc.tf[2], tc.tf[4],
			tc.tf[5], tc.tf[6], tc.tf[8], tc.tf[9],
			tc.tf[10], tc.tf[12], tc.tf[13], tc.tf[14],
		}
		for i, want := range wantFloats {
			gotF := math.Float32frombits(binary.LittleEndian.Uint32(got[i*4:]))
			if gotF != want {
				t.Fatalf("%s: affine float %d = %v, want %v", tc.name, i, gotF, want)
			}
		}
		c := uint32(tc.col)
		wantColor := [4]byte{byte(c >> 24), byte(c >> 16), byte(c >> 8), byte(c)}
		for i, want := range wantColor {
			if got[propInstanceColorOffset+i] != want {
				t.Fatalf("%s: colour byte %d = %d, want %d", tc.name, i, got[propInstanceColorOffset+i], want)
			}
		}
		wantMat := []float32{tc.mat.X, tc.mat.Y, tc.mat.Z, tc.mat.W}
		for i, want := range wantMat {
			gotF := math.Float32frombits(binary.LittleEndian.Uint32(got[propInstanceCustomOffset+i*4:]))
			if gotF != want {
				t.Fatalf("%s: custom float %d = %v, want %v", tc.name, i, gotF, want)
			}
		}
		// The independent packer used by custom props must agree byte-for-byte.
		packed := packPropInstances([]math3d.Mat4{tc.tf}, []core.Color{tc.col}, []math3d.Vec4{tc.mat})
		if !bytes.Equal(got, packed) {
			t.Fatalf("%s: batch packer differs from single-record packer", tc.name)
		}
	}
}

// TestNaturalPropCacheChunkCullingAndLOD covers the Phase 5 spatial cache:
// props are bucketed into chunks, chunk bounds expand to world space, frustum
// culling drops hidden chunks, and visible records are routed to their far/near
// slot using the current LOD state.
func TestNaturalPropCacheChunkCullingAndLOD(t *testing.T) {
	layouts := propLayouts{
		broadleafStart: 0, broadleafCount: 1,
		lodBroadleafStart: 1, lodBroadleafCount: 1,
		total: 2,
	}
	nchunks := naturalChunkGrid * naturalChunkGrid
	half := mapgen.NewWorldParams().Layout().Half
	c := naturalPropCache{
		ready:        true,
		worldHalf:    half,
		maxSlotCount: make([]int, layouts.total),
		chunkBounds:  make([]math3d.AABB, nchunks),
		chunkProps:   make([][]int32, nchunks),
		chunkVisible: make([]bool, nchunks),
	}
	for i := range c.chunkBounds {
		c.chunkBounds[i] = math3d.AABBEmpty()
	}
	local := math3d.AABB{
		Min: math3d.Vec3{X: -1, Y: -1, Z: -1},
		Max: math3d.Vec3{X: 1, Y: 1, Z: 1},
	}
	tfVisible := math3d.TRS(math3d.Vec3{X: 5, Y: 0, Z: 5}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
	tfHidden := math3d.TRS(math3d.Vec3{X: 100, Y: 0, Z: 100}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
	c.addNaturalProp(layouts, 0, 1, -1, naturalLodTree, 0, tfVisible, core.RGBA(0xff0000ff, 1), [3]float32{1, 0, 0}, 101, local)
	c.addNaturalProp(layouts, 0, 1, -1, naturalLodTree, 1, tfHidden, core.RGBA(0x00ff00ff, 1), [3]float32{0, 1, 0}, 102, local)
	if len(c.props) != 2 || len(c.records) != 2*propInstanceStride {
		t.Fatalf("cache props=%d records=%d", len(c.props), len(c.records))
	}
	if c.maxSlotCount[0] != 2 || c.maxSlotCount[1] != 2 {
		t.Fatalf("maxSlotCount=%v, want [2 2]", c.maxSlotCount)
	}
	ciVisible := chunkIndexForHalf(5, 5, half)
	ciHidden := chunkIndexForHalf(100, 100, half)
	if len(c.chunkProps[ciVisible]) != 1 || c.chunkProps[ciVisible][0] != 0 {
		t.Fatalf("visible chunk props=%v, want [0]", c.chunkProps[ciVisible])
	}
	if len(c.chunkProps[ciHidden]) != 1 || c.chunkProps[ciHidden][0] != 1 {
		t.Fatalf("hidden chunk props=%v, want [1]", c.chunkProps[ciHidden])
	}
	if !c.chunkBounds[ciVisible].Contains(math3d.Vec3{X: 5, Y: 0, Z: 5}) ||
		!c.chunkBounds[ciHidden].Contains(math3d.Vec3{X: 100, Y: 0, Z: 100}) {
		t.Fatal("chunk bounds do not contain their prop centres")
	}

	// A box frustum covering x,z in [0,10] and y in [-10,10] sees only the
	// first chunk.
	box := math3d.Frustum{Planes: [6]math3d.Plane{
		math3d.PlaneFromPointNormal(math3d.Vec3{}, math3d.Vec3{X: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{X: 10}, math3d.Vec3{X: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: -10}, math3d.Vec3{Y: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: 10}, math3d.Vec3{Y: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: 0}, math3d.Vec3{Z: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: 10}, math3d.Vec3{Z: -1}),
	}}
	lod := &naturalLODState{ready: true, trees: []bool{false, true}}
	c.gatherNaturalVisible(box, lod, layouts)
	if got := len(c.visibleData[0]) / propInstanceStride; got != 1 {
		t.Fatalf("far slot visible count=%d, want 1", got)
	}
	if got := len(c.visibleData[1]); got != 0 {
		t.Fatalf("near slot visible bytes=%d, want 0 (visible prop is far, hidden prop culled)", got)
	}
	if !bytes.Equal(c.visibleData[0], c.records[:propInstanceStride]) {
		t.Fatal("visible far record does not match cached prop 0 record")
	}

	// Widen the frustum and mark both trees near: both go to near slot 1 in
	// chunk-major order with byte-identical records.
	wide := math3d.Frustum{Planes: [6]math3d.Plane{
		math3d.PlaneFromPointNormal(math3d.Vec3{X: -200}, math3d.Vec3{X: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{X: 200}, math3d.Vec3{X: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: -200}, math3d.Vec3{Y: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: 200}, math3d.Vec3{Y: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: -200}, math3d.Vec3{Z: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: 200}, math3d.Vec3{Z: -1}),
	}}
	lod.trees[0] = true
	c.gatherNaturalVisible(wide, lod, layouts)
	if got := len(c.visibleData[0]); got != 0 {
		t.Fatalf("far slot bytes=%d, want 0 when both trees near", got)
	}
	if got := len(c.visibleData[1]) / propInstanceStride; got != 2 {
		t.Fatalf("near slot visible count=%d, want 2", got)
	}
	rec0 := c.records[0:propInstanceStride]
	rec1 := c.records[propInstanceStride : 2*propInstanceStride]
	want := append(append([]byte(nil), rec0...), rec1...)
	if !bytes.Equal(c.visibleData[1], want) {
		t.Fatal("visible near records are not the two cached records in chunk order")
	}
}

// TestNaturalGatherRoutesCoarseTreeSlot verifies that a far tree in coarse
// state packs its instance record into the LOD2 slot while near state still
// wins for close trees.
func testNaturalGatherRoutesCoarseTreeSlot(t *testing.T) {
	layouts := propLayouts{
		broadleafStart: 0, broadleafCount: 1,
		lodBroadleafStart: 1, lodBroadleafCount: 1,
		coarseBroadleafStart: 2, coarseBroadleafCount: 1,
		total: 3,
	}
	nchunks := naturalChunkGrid * naturalChunkGrid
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
	local := math3d.AABB{Min: math3d.Vec3{X: -1, Y: -1, Z: -1}, Max: math3d.Vec3{X: 1, Y: 1, Z: 1}}
	tf := math3d.TRS(math3d.Vec3{X: 5, Y: 0, Z: 5}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
	id := c.addNaturalProp(layouts, 0, 1, 2, naturalLodTree, 0, tf, core.RGBA(0x112233ff, 1), [3]float32{1, 0, 0}, 7, local)
	if id != 0 {
		t.Fatalf("prop id = %d", id)
	}
	if c.maxSlotCount[0] != 1 || c.maxSlotCount[1] != 1 || c.maxSlotCount[2] != 1 {
		t.Fatalf("maxSlotCount=%v, want [1 1 1]", c.maxSlotCount)
	}
	wide := math3d.Frustum{Planes: [6]math3d.Plane{
		math3d.PlaneFromPointNormal(math3d.Vec3{X: -200}, math3d.Vec3{X: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{X: 200}, math3d.Vec3{X: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: -200}, math3d.Vec3{Y: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Y: 200}, math3d.Vec3{Y: -1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: -200}, math3d.Vec3{Z: 1}),
		math3d.PlaneFromPointNormal(math3d.Vec3{Z: 200}, math3d.Vec3{Z: -1}),
	}}
	coarse := &naturalLODState{ready: true, trees: []bool{false}, treeCoarse: []bool{true}}
	c.gatherNaturalVisible(wide, coarse, layouts)
	if len(c.visibleData[2]) != propInstanceStride {
		t.Fatalf("coarse slot bytes=%d, want %d", len(c.visibleData[2]), propInstanceStride)
	}
	if len(c.visibleData[0]) != 0 || len(c.visibleData[1]) != 0 {
		t.Fatalf("unexpected base/near records while coarse: %d/%d", len(c.visibleData[0]), len(c.visibleData[1]))
	}
	near := &naturalLODState{ready: true, trees: []bool{true}, treeCoarse: []bool{false}}
	c.gatherNaturalVisible(wide, near, layouts)
	if len(c.visibleData[1]) != propInstanceStride || len(c.visibleData[2]) != 0 {
		t.Fatalf("near routing failed: near=%d coarse=%d", len(c.visibleData[1]), len(c.visibleData[2]))
	}
}

func TestNaturalPropRecordAndGather(t *testing.T) {
	t.Run("NaturalInstanceRecordMatchesPackedLayout", testNaturalInstanceRecordMatchesPackedLayout)
	t.Run("NaturalGatherRoutesCoarseTreeSlot", testNaturalGatherRoutesCoarseTreeSlot)
}
