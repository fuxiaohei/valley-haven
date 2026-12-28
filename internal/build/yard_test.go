package build

import (
	"math"
	"slices"
	"testing"
)

type flatField struct{}

func (flatField) HeightAt(x, z float32) float32 { return 0 }
func (flatField) WaterAt(x, z float32) float32  { return -10 }
func (flatField) SlopeAt(x, z float32) float32  { return 0 }

func TestCourtyardLayout(t *testing.T) {
	field := flatField{}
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
			st := ResolveStructure(field, nil, ss)
			if !slices.Equal(st.Huts, ResolveStructure(field, nil, ss).Huts) || len(st.Huts) != tc.want {
				t.Fatalf("unexpected cottage layout: %+v", st.Huts)
			}
			var covered float32
			for i, h := range st.Huts {
				covered += h.Width * h.Depth
				for _, sign := range []float32{-1, 1} {
					for j := -10; j <= 10; j++ {
						u := float32(j) / 20
						for _, p := range []struct{ x, z float32 }{{h.Width * sign / 2, h.Depth * u}, {h.Width * u, h.Depth * sign / 2}} {
							q := h.point(p.x, p.z)
							if !PointInPoly(q.X, q.Z, st.Poly) || PolygonEdgeDistance(q.X, q.Z, st.Poly) < 0.1 {
								t.Fatalf("roof meets fence at %+v", q)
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
		if !PointInPoly(x, z, poly) {
			t.Fatalf("lost cell %v", c)
		}
	}
}

func TestCourtyardWingsFaceInward(t *testing.T) {
	for _, tc := range []struct{ size, count int }{{6, 2}, {8, 3}} {
		var cells []GridCell
		for z := 0; z < tc.size; z++ {
			for x := 0; x < tc.size; x++ {
				cells = append(cells, GridCell{x, z})
			}
		}
		site, ok := NewStructureSite(StructureCottage, cells)
		if !ok {
			t.Fatal("invalid plot")
		}
		st := ResolveStructure(flatField{}, nil, site)
		if len(st.Huts) != tc.count || !YardGate(&st).Valid {
			t.Fatalf("%dx%d: expected %d cottages and a gate, got %+v", tc.size, tc.size, tc.count, st.Huts)
		}
		main := st.Huts[0]
		for i, wing := range st.Huts[1:] {
			dx, dz := wing.Pos.X-main.Pos.X, wing.Pos.Z-main.Pos.Z
			if wing.Right.X*main.Right.X+wing.Right.Z*main.Right.Z != 0 ||
				dx*wing.Right.Z-dz*wing.Right.X <= 0 || dz*main.Right.X-dx*main.Right.Z <= 0 {
				t.Fatalf("wing does not face into courtyard: %+v", st.Huts)
			}
			for _, prev := range st.Huts[:i+1] {
				gap := float32(math.Hypot(float64(wing.Pos.X-prev.Pos.X), float64(wing.Pos.Z-prev.Pos.Z))) - wing.radius() - prev.radius()
				if gap < 1.4 {
					t.Fatalf("passage only %.2fm", gap)
				}
			}
		}
		if tc.count == 3 && st.Huts[1].Right == st.Huts[2].Right {
			t.Fatal("wings on same side")
		}
	}
}

func testCottageBrushFootprint(t *testing.T) {
	anchor := PlacementCell(StructureCottage, 0, 0)
	if anchor != (GridCell{-1, -1}) {
		t.Fatalf("unexpected brush anchor %v", anchor)
	}
	want := BrushCells(anchor)
	if got := StampCells(StructureCottage, anchor); !slices.Equal(got, want[:]) {
		t.Fatalf("expected 2×2 cottage brush, got %v", got)
	}
}

func testCottageBrushKeepsFixedSizeOnRoomyPlots(t *testing.T) {
	for _, path := range [][]GridCell{
		{{0, 0}, {1, 0}, {1, 1}, {0, 1}},
		{{0, 0}, {2, 0}, {4, 0}, {0, 2}, {2, 2}, {4, 2}, {0, 4}, {2, 4}, {4, 4}},
	} {
		for x := -8; x <= 8; x++ {
			var cells []GridCell
			for _, c := range path {
				c.X += x
				cells = append(cells, StampCells(StructureCottage, c)...)
			}
			site, ok := NewStructureSite(StructureCottage, cells)
			if !ok {
				t.Fatal("invalid footprint")
			}
			st := ResolveStructure(flatField{}, nil, site)
			if len(st.Huts) == 0 {
				t.Fatalf("no house for %v", cells)
			}
			for _, h := range st.Huts {
				if h.Width != CottageWidth || h.Depth != CottageWidth*.59 {
					t.Fatalf("house resized on %v: %+v", path, h)
				}
			}
		}
	}
}

func TestCottageBrushFootprints(t *testing.T) {
	t.Run("CottageBrushFootprint", testCottageBrushFootprint)
	t.Run("CottageBrushKeepsFixedSizeOnRoomyPlots", testCottageBrushKeepsFixedSizeOnRoomyPlots)
}
