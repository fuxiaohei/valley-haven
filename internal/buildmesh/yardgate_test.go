package buildmesh

import (
	"math"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
)

func TestYardGatePostsSharedByBothLODs(t *testing.T) {
	// One resolved yard polygon with a valid gate; both LOD post layouts must
	// include the exact same world-space gate endpoints.
	polyPts := [][2]float32{{-5, -4}, {5, -4}, {5, 4}, {-5, 4}}
	st := &build.Structure{
		Kind: build.StructureCottage,
		Pos:  geom.Vec3{X: 0, Z: 0},
		Poly: []geom.Vec2{{X: -5, Z: -4}, {X: 5, Z: -4}, {X: 5, Z: 4}, {X: -5, Z: 4}},
		Huts: []build.Cottage{{Pos: geom.Vec3{X: 0, Z: 0}, Right: geom.Vec2{X: 1}, Width: 4, Depth: 2.4}},
	}
	gate := build.YardGate(st)
	if !gate.Valid {
		t.Fatal("test yard gate invalid")
	}
	height := func(float32, float32) float32 { return 0 }
	for _, detail := range []bool{false, true} {
		nodes := FencePostPositionsStyled(polyPts, height, detail, DefaultYardStyle().Fence, gate)
		hasA, hasB := false, false
		for _, p := range nodes {
			if math.Hypot(float64(p.X-gate.EndA.X), float64(p.Z-gate.EndA.Z)) < 1e-4 {
				hasA = true
			}
			if math.Hypot(float64(p.X-gate.EndB.X), float64(p.Z-gate.EndB.Z)) < 1e-4 {
				hasB = true
			}
		}
		if !hasA || !hasB {
			t.Fatalf("detail=%v gate posts missing: A=%v B=%v nodes=%d", detail, hasA, hasB, len(nodes))
		}
	}
}
