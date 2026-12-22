package mapgen

import (
	"math"
	"slices"
	"testing"
)

func TestCourtyardLayout(t *testing.T) {
	m := GeneratePreview(DefaultParams())
	for _, tc := range []struct {
		name  string
		w, d  int
		notch bool
		want  int
	}{
		{"one stamp", 2, 2, false, 1}, {"narrow", 8, 2, false, 1}, {"notched", 8, 5, true, 2}, {"large", 10, 8, false, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cells []GridCell
			for z := 0; z < tc.d; z++ {
				for x := 0; x < tc.w; x++ {
					if tc.notch && x >= 3 && x < 5 && z >= 3 {
						continue
					}
					cells = append(cells, GridCell{x - 16, z + 8})
				}
			}
			ss, ok := NewStructureSite(StructureCottage, cells)
			if !ok {
				t.Fatal("invalid site")
			}
			st := m.resolveStructure(ss)
			if !slices.Equal(st.Huts, m.resolveStructure(ss).Huts) || len(st.Huts) != tc.want {
				t.Fatalf("unexpected cottage layout: %+v", st.Huts)
			}
			var covered float32
			for i, h := range st.Huts {
				covered += h.Width * h.Depth
				for _, sign := range []float32{-1, 1} {
					for j := -10; j <= 10; j++ {
						u := float32(j) / 20
						for _, p := range []Vec2{h.point(h.Width*sign/2, h.Depth*u), h.point(h.Width*u, h.Depth*sign/2)} {
							if !pointInPoly(p.X, p.Z, st.Poly) || polygonEdgeDistance(p.X, p.Z, st.Poly) < 0.1 {
								t.Fatalf("roof meets fence at %+v", p)
							}
						}
					}
				}
				for _, prev := range st.Huts[:i] {
					if float32(math.Hypot(float64(h.Pos.X-prev.Pos.X), float64(h.Pos.Z-prev.Pos.Z)))-prev.radius()-h.radius() < 1.39 {
						t.Fatal("no passage between roofs")
					}
				}
			}
			if covered >= float32(len(cells))*BuildingModule*BuildingModule*0.5 {
				t.Fatal("roofs crowded out the yard")
			}
		})
	}
}

func TestOrganicLongEdges(t *testing.T) {
	var cells []GridCell
	for z := 0; z < 4; z++ {
		for x := 0; x < 12; x++ {
			cells = append(cells, GridCell{x, z})
		}
	}
	poly := StructurePolygonForCells(cells, StructureCottage.DefaultBoundary())
	lo, hi := float32(10), float32(-10)
	for _, p := range poly {
		if p.X > 3 && p.X < 15 && p.Z < 1 {
			lo = min(lo, p.Z)
			hi = max(hi, p.Z)
		}
	}
	if hi-lo < 0.24 {
		t.Fatalf("long side is still straight outside the corners: %.3f to %.3f", lo, hi)
	}
	for _, c := range cells {
		x, z := BuildingCellCenter(c)
		if !pointInPoly(x, z, poly) {
			t.Fatalf("lost cell %v", c)
		}
	}
}
