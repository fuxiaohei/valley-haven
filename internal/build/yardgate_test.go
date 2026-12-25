package build

import (
	"math"
	"testing"

	"valleyhaven/internal/geom"
)

func TestYardGateSharedAcrossLayouts(t *testing.T) {
	field := flatField{}
	cases := []struct {
		name  string
		cells []GridCell
	}{
		{"2x2", []GridCell{{X: -1, Z: 10}, {X: 0, Z: 10}, {X: -1, Z: 11}, {X: 0, Z: 11}}},
		{"narrow1x4", []GridCell{{X: -10, Z: 10}, {X: -10, Z: 11}, {X: -10, Z: 12}, {X: -10, Z: 13}}},
		{"multi8x6", func() []GridCell {
			var cs []GridCell
			for z := 10; z < 16; z++ {
				for x := -10; x < -2; x++ {
					cs = append(cs, GridCell{X: x, Z: z})
				}
			}
			return cs
		}()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ss, ok := NewStructureSite(StructureCottage, tc.cells)
			if !ok {
				t.Fatal("invalid site")
			}
			st := ResolveStructure(field, nil, ss)
			gate := YardGate(&st)
			if !gate.Valid {
				t.Fatal("YardGate returned invalid for a normal yard")
			}
			if gate.Width < 0.55 || gate.Width > YardGateWidth*1.1 {
				t.Fatalf("gate width = %.3f", gate.Width)
			}
			for i, p := range []geom.Vec2{gate.EndA, gate.EndB} {
				d := PolygonEdgeDistance(p.X, p.Z, st.Poly)
				if d > 0.08 {
					t.Fatalf("gate endpoint %d is %.3f m off the boundary", i, d)
				}
			}
			if !PointInPoly(gate.Center.X+gate.Inward.X*0.25, gate.Center.Z+gate.Inward.Z*0.25, st.Poly) {
				t.Fatal("gate inward direction does not point into the yard")
			}
			h := st.Huts[0]
			front := geom.Vec2{X: -h.Right.Z, Z: h.Right.X}
			dx, dz := gate.Center.X-h.Pos.X, gate.Center.Z-h.Pos.Z
			if dx*front.X+dz*front.Z <= 0 {
				t.Fatal("gate ended up behind the main cottage")
			}
			// Deterministic world-space result independent of any render LOD.
			if again := YardGate(&st); again != gate {
				t.Fatalf("YardGate changed between calls: %+v vs %+v", gate, again)
			}
			// Gate endpoints should form a short chord around the opening.
			span := float32(math.Hypot(float64(gate.EndB.X-gate.EndA.X), float64(gate.EndB.Z-gate.EndA.Z)))
			if span < 0.55 {
				t.Fatalf("gate span collapsed to %.3f", span)
			}
		})
	}
}
