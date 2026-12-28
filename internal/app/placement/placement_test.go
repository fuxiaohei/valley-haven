package placement

import (
	"maps"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
)

type testHost struct {
	m   *mapgen.Map
	rev uint64
}

func (h *testHost) T(key string) string                 { return key }
func (h *testHost) CloseBuildMenu()                     {}
func (h *testHost) PrepareToolSelection()               {}
func (h *testHost) BuildMenuSignal() *core.Signal[bool] { return nil }
func (h *testHost) FrameSignal() *core.Signal[uint64]   { return nil }
func (h *testHost) Map() *mapgen.Map                    { return h.m }
func (h *testHost) MapRev() uint64                      { return h.rev }
func (h *testHost) Cam() *camera.Camera                 { return nil }
func (h *testHost) ViewW() float32                      { return 0 }
func (h *testHost) ViewH() float32                      { return 0 }
func (h *testHost) ViewAspect() float32                 { return 1 }
func (h *testHost) PlaceStructureSite(s build.StructureSite) bool {
	_, _, ok := h.m.PlaceStructure(s)
	if ok {
		h.rev++
	}
	return ok
}

func newTestTool(kind build.StructureKind) (*Controller, *testHost) {
	const n = (mapgen.GridResolution + 1) * (mapgen.GridResolution + 1)
	h := &testHost{m: &mapgen.Map{WaterY: -1, Heights: make([]float32, n), Slope: make([]float32, n)}}
	c := NewController(nil, h)
	c.Kind, c.Active = kind, true
	return c, h
}

// Roads use a 1×1 brush: a single click makes one cell, a drag traces a
// one-cell-wide chain, and closing a loop must not flood-fill its interior.
func testRoadBrush(t *testing.T) {
	c, h := newTestTool(build.StructureRoad)
	c.StartPaint(build.GridCell{X: 0, Z: 0})
	c.FinishPaint()
	if len(h.m.Structures) != 1 || len(h.m.Structures[0].Cells) != 1 {
		t.Fatalf("single road click should make one cell, got %+v", h.m.Structures)
	}
	if _, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{{X: 0, Z: 0}}); !ok {
		t.Fatal("a single road cell should be a valid site")
	}

	c.StartPaint(build.GridCell{X: 2, Z: 2})
	c.PaintToCell(build.GridCell{X: 6, Z: 2})
	if len(c.PaintCells) != 5 {
		t.Fatalf("straight road drag painted %d cells, want 5 one-cell steps", len(c.PaintCells))
	}
	c.FinishPaint()
	if len(h.m.Structures) != 2 || len(h.m.Structures[1].Cells) != 5 {
		t.Fatalf("road drag structures = %+v", h.m.Structures)
	}
	// A diagonal drag must be a 4-connected stair of 1×1 cells (no diagonal gaps).
	c.StartPaint(build.GridCell{X: 30, Z: 30})
	c.PaintToCell(build.GridCell{X: 36, Z: 34})
	diag := slices.Collect(maps.Keys(c.PaintCells))
	if len(diag) != 11 { // 6 + 4 Manhattan steps + the start cell
		t.Fatalf("diagonal road drag painted %d cells, want 11 connected cells", len(diag))
	}
	c.FinishPaint()
	if len(h.m.Structures) != 3 || len(h.m.Structures[2].Cells) != 11 || c.Error != "" {
		t.Fatalf("diagonal road was not placed as connected cells: %+v err=%q", h.m.Structures, c.Error)
	}

	c.StartPaint(build.GridCell{X: 10, Z: 10})
	c.PaintToCell(build.GridCell{X: 14, Z: 10})
	c.PaintToCell(build.GridCell{X: 14, Z: 14})
	c.PaintToCell(build.GridCell{X: 10, Z: 14})
	c.PaintToCell(build.GridCell{X: 10, Z: 10})
	if len(c.PaintCells) != 16 {
		t.Fatalf("closed road loop painted %d cells, want 16 perimeter cells (no fill)", len(c.PaintCells))
	}
	if _, filled := c.PaintCells[build.GridCell{X: 12, Z: 12}]; filled {
		t.Fatal("road loop must not flood-fill its interior")
	}
	c.FinishPaint()

	c.StartPaint(build.GridCell{X: 20, Z: 20})
	c.FinishPaint()
	c.StartPaint(build.GridCell{X: 20, Z: 20})
	c.PaintToCell(build.GridCell{X: 21, Z: 20})
	c.FinishPaint()
	if len(h.m.Structures) != 6 || c.Error != "" {
		t.Fatalf("retracing/extending a road should be allowed: structures=%d err=%q", len(h.m.Structures), c.Error)
	}
}

func testBrushPolygon(t *testing.T) {
	type cell = build.GridCell
	for _, kind := range []build.StructureKind{build.StructureCottage, build.StructureFarm} {
		t.Run(kind.String(), func(t *testing.T) {
			c, h := newTestTool(kind)
			c.StartPaint(cell{X: -2, Z: -1})
			c.FinishPaint()
			if len(h.m.Structures) != 1 || len(h.m.Structures[0].Cells) != 4 {
				t.Fatal("single click did not place a 2×2 footprint")
			}
			c.StartPaint(cell{X: -3, Z: -2})
			c.FinishPaint()
			if len(h.m.Structures) != 1 || c.Error == "" {
				t.Fatal("only the far corner overlaps; whole stamp must fail")
			}
			c.StartPaint(cell{X: 2, Z: 2})
			c.PaintToCell(cell{X: 6, Z: 6})
			if len(c.PaintCells) != 16 {
				t.Fatalf("diagonal stamp union has %d cells", len(c.PaintCells))
			}
			preview := c.PaintPoly
			c.FinishPaint()
			if len(h.m.Structures) != 2 || !slices.Equal(h.m.Structures[1].Poly, preview) {
				t.Fatal("fast diagonal drag disconnected or changed on release")
			}
			c.StartPaint(cell{X: 78, Z: 0})
			c.FinishPaint()
			if c.Error == "" || len(h.m.Structures) != 2 {
				t.Fatal("map edge clipped a partial stamp")
			}
			c.StartPaint(cell{X: -65, Z: 10})
			c.PaintToCell(cell{X: 30, Z: 10})
			c.FinishPaint()
			if c.Error == "" || len(h.m.Structures) != 2 {
				t.Fatal("oversized stroke was silently truncated")
			}
		})
	}
	t.Run("enclosed obstacles", func(t *testing.T) {
		c, h := newTestTool(build.StructureFarm)
		center := cell{X: 3, Z: 3}
		// A cottage still blocks farmland; natural props no longer do.
		h.m.Structures = []build.Structure{{Kind: build.StructureCottage, Cells: []build.GridCell{center}}}
		c.StartPaint(cell{})
		c.PaintToCell(cell{X: 5})
		c.PaintToCell(cell{X: 5, Z: 5})
		c.PaintToCell(cell{Z: 5})
		if _, ok := c.PaintCells[center]; ok {
			t.Fatal("open U was filled")
		}
		c.PaintToCell(cell{})
		if len(c.PaintCells) != 49 || !c.PaintBlocked[center] {
			t.Fatal("closed loop missed interior obstacle")
		}
		c.FinishPaint()
		if c.Error == "" || len(h.m.Structures) != 1 {
			t.Fatal("farm crossed cottage in enclosed area")
		}
	})
	t.Run("road over natural props", func(t *testing.T) {
		c, h := newTestTool(build.StructureRoad)
		cl := cell{X: 1, Z: 1}
		x, z := build.BuildingCellCenter(cl)
		p := geom.Vec3{X: x, Z: z}
		h.m.Trees = []mapgen.Tree{{Pos: p}}
		h.m.Bushes = []mapgen.Bush{{Pos: p}}
		h.m.Rocks = []mapgen.Rock{{Pos: p}}
		h.m.Tufts = []mapgen.Tuft{{Pos: p, Kind: 1}, {Pos: p, Kind: 0}}
		if !h.m.CellPlaceable(cl, build.StructureRoad) {
			t.Fatal("natural props still block road")
		}
		c.StartPaint(cl)
		c.FinishPaint()
		if c.Error != "" || len(h.m.Structures) != 1 || h.m.Structures[0].Kind != build.StructureRoad {
			t.Fatalf("road over natural props was rejected: err=%q", c.Error)
		}
		if len(h.m.Trees) != 0 || len(h.m.Bushes) != 0 || len(h.m.Rocks) != 0 || len(h.m.Tufts) != 0 {
			t.Fatalf("natural props survived inside road: trees=%d bushes=%d rocks=%d tufts=%d",
				len(h.m.Trees), len(h.m.Bushes), len(h.m.Rocks), len(h.m.Tufts))
		}
	})
	t.Run("natural props do not block farm", func(t *testing.T) {
		c, h := newTestTool(build.StructureFarm)
		cl := cell{X: 1, Z: 1}
		x, z := build.BuildingCellCenter(cl)
		p := geom.Vec3{X: x, Z: z}
		h.m.Trees = []mapgen.Tree{{Pos: p}}
		h.m.Bushes = []mapgen.Bush{{Pos: p}}
		h.m.Rocks = []mapgen.Rock{{Pos: p}}
		h.m.Tufts = []mapgen.Tuft{{Pos: p, Kind: 1}, {Pos: p, Kind: 0}}
		if !h.m.CellPlaceable(cl, build.StructureFarm) {
			t.Fatal("natural props still block farmland")
		}
		c.StartPaint(cl)
		c.FinishPaint()
		if c.Error != "" || len(h.m.Structures) != 1 || h.m.Structures[0].Kind != build.StructureFarm {
			t.Fatalf("farm over natural props was rejected: err=%q", c.Error)
		}
		if len(h.m.Trees) != 0 || len(h.m.Bushes) != 0 || len(h.m.Rocks) != 0 || len(h.m.Tufts) != 0 {
			t.Fatalf("natural props survived inside farm: trees=%d bushes=%d rocks=%d tufts=%d",
				len(h.m.Trees), len(h.m.Bushes), len(h.m.Rocks), len(h.m.Tufts))
		}
	})
}

func TestPlacementBrushes(t *testing.T) {
	t.Run("RoadBrush", testRoadBrush)
	t.Run("BrushPolygon", testBrushPolygon)
}
