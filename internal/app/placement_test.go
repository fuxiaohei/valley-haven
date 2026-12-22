package app

import (
	"slices"
	"testing"
	"valleyhaven/internal/mapgen"
)

func TestBrushPolygon(t *testing.T) {
	type cell = mapgen.GridCell
	const n = (mapgen.GridResolution + 1) * (mapgen.GridResolution + 1)
	newTool := func(kind mapgen.StructureKind) *valleyApp {
		return &valleyApp{placeKind: kind, placeActive: true, mapData: &mapgen.Map{WaterY: -1, Heights: make([]float32, n), Slope: make([]float32, n)}}
	}
	for _, kind := range []mapgen.StructureKind{mapgen.StructureCottage, mapgen.StructureFarm} {
		t.Run(kind.String(), func(t *testing.T) {
			a := newTool(kind)
			a.startPaint(cell{X: -2, Z: -1})
			a.finishPaint()
			if len(a.mapData.Structures) != 1 || len(a.mapData.Structures[0].Cells) != 4 {
				t.Fatal("single click did not place a 2×2 footprint")
			}
			a.startPaint(cell{X: -3, Z: -2})
			a.finishPaint()
			if len(a.mapData.Structures) != 1 || a.placeError == "" {
				t.Fatal("only the far corner overlaps; whole stamp must fail")
			}
			a.startPaint(cell{X: 2, Z: 2})
			a.paintToCell(cell{X: 6, Z: 6})
			if len(a.paintCells) != 16 {
				t.Fatalf("diagonal stamp union has %d cells", len(a.paintCells))
			}
			preview := a.paintPoly
			a.finishPaint()
			if len(a.mapData.Structures) != 2 || !slices.Equal(a.mapData.Structures[1].Poly, preview) {
				t.Fatal("fast diagonal drag disconnected or changed on release")
			}
			a.startPaint(cell{X: 78, Z: 0})
			a.finishPaint()
			if a.placeError == "" || len(a.mapData.Structures) != 2 {
				t.Fatal("map edge clipped a partial stamp")
			}
			a.startPaint(cell{X: -65, Z: 10})
			a.paintToCell(cell{X: 30, Z: 10})
			a.finishPaint()
			if a.placeError == "" || len(a.mapData.Structures) != 2 {
				t.Fatal("oversized stroke was silently truncated")
			}
		})
	}
	t.Run("enclosed obstacles", func(t *testing.T) {
		a := newTool(mapgen.StructureFarm)
		center := cell{X: 3, Z: 3}
		x, z := mapgen.BuildingCellCenter(center)
		a.mapData.Trees = []mapgen.Tree{{Pos: mapgen.Vec3{X: x, Z: z}}}
		a.startPaint(cell{})
		a.paintToCell(cell{X: 5})
		a.paintToCell(cell{X: 5, Z: 5})
		a.paintToCell(cell{Z: 5})
		if _, ok := a.paintCells[center]; ok {
			t.Fatal("open U was filled")
		}
		a.paintToCell(cell{})
		if len(a.paintCells) != 49 || !a.paintBlocked[center] {
			t.Fatal("closed loop missed interior obstacle")
		}
		a.finishPaint()
		if a.placeError == "" || len(a.mapData.Structures) != 0 {
			t.Fatal("farm crossed tree in enclosed area")
		}
	})
}
