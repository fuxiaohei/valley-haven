package app

import (
	"maps"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/app/placement"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// Roads use a 1×1 brush: a single click makes one cell, a drag traces a
// one-cell-wide chain, and closing a loop must not flood-fill its interior.
func TestRoadBrush(t *testing.T) {
	const n = (mapgen.GridResolution + 1) * (mapgen.GridResolution + 1)
	newTool := func() *valleyApp {
		a := &valleyApp{mapData: &mapgen.Map{WaterY: -1, Heights: make([]float32, n), Slope: make([]float32, n)}}
		a.Place = placement.NewController(nil, &placementHost{a: a})
		a.Place.Kind, a.Place.Active = build.StructureRoad, true
		return a
	}
	a := newTool()
	a.Place.StartPaint(build.GridCell{X: 0, Z: 0})
	a.Place.FinishPaint()
	if len(a.mapData.Structures) != 1 || len(a.mapData.Structures[0].Cells) != 1 {
		t.Fatalf("single road click should make one cell, got %+v", a.mapData.Structures)
	}
	if _, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{{X: 0, Z: 0}}); !ok {
		t.Fatal("a single road cell should be a valid site")
	}

	a.Place.StartPaint(build.GridCell{X: 2, Z: 2})
	a.Place.PaintToCell(build.GridCell{X: 6, Z: 2})
	if len(a.Place.PaintCells) != 5 {
		t.Fatalf("straight road drag painted %d cells, want 5 one-cell steps", len(a.Place.PaintCells))
	}
	a.Place.FinishPaint()
	if len(a.mapData.Structures) != 2 || len(a.mapData.Structures[1].Cells) != 5 {
		t.Fatalf("road drag structures = %+v", a.mapData.Structures)
	}
	// A diagonal drag must be a 4-connected stair of 1×1 cells (no diagonal gaps).
	a.Place.StartPaint(build.GridCell{X: 30, Z: 30})
	a.Place.PaintToCell(build.GridCell{X: 36, Z: 34})
	diag := slices.Collect(maps.Keys(a.Place.PaintCells))
	if len(diag) != 11 { // 6 + 4 Manhattan steps + the start cell
		t.Fatalf("diagonal road drag painted %d cells, want 11 connected cells", len(diag))
	}
	a.Place.FinishPaint()
	if len(a.mapData.Structures) != 3 || len(a.mapData.Structures[2].Cells) != 11 || a.Place.Error != "" {
		t.Fatalf("diagonal road was not placed as connected cells: %+v err=%q", a.mapData.Structures, a.Place.Error)
	}

	a.Place.StartPaint(build.GridCell{X: 10, Z: 10})
	a.Place.PaintToCell(build.GridCell{X: 14, Z: 10})
	a.Place.PaintToCell(build.GridCell{X: 14, Z: 14})
	a.Place.PaintToCell(build.GridCell{X: 10, Z: 14})
	a.Place.PaintToCell(build.GridCell{X: 10, Z: 10})
	if len(a.Place.PaintCells) != 16 {
		t.Fatalf("closed road loop painted %d cells, want 16 perimeter cells (no fill)", len(a.Place.PaintCells))
	}
	if _, filled := a.Place.PaintCells[build.GridCell{X: 12, Z: 12}]; filled {
		t.Fatal("road loop must not flood-fill its interior")
	}
	a.Place.FinishPaint()

	a.Place.StartPaint(build.GridCell{X: 20, Z: 20})
	a.Place.FinishPaint()
	a.Place.StartPaint(build.GridCell{X: 20, Z: 20})
	a.Place.PaintToCell(build.GridCell{X: 21, Z: 20})
	a.Place.FinishPaint()
	if len(a.mapData.Structures) != 6 || a.Place.Error != "" {
		t.Fatalf("retracing/extending a road should be allowed: structures=%d err=%q", len(a.mapData.Structures), a.Place.Error)
	}
}

func TestBrushPolygon(t *testing.T) {
	type cell = build.GridCell
	const n = (mapgen.GridResolution + 1) * (mapgen.GridResolution + 1)
	newTool := func(kind build.StructureKind) *valleyApp {
		a := &valleyApp{mapData: &mapgen.Map{WaterY: -1, Heights: make([]float32, n), Slope: make([]float32, n)}}
		a.Place = placement.NewController(nil, &placementHost{a: a})
		a.Place.Kind, a.Place.Active = kind, true
		return a
	}
	for _, kind := range []build.StructureKind{build.StructureCottage, build.StructureFarm} {
		t.Run(kind.String(), func(t *testing.T) {
			a := newTool(kind)
			a.Place.StartPaint(cell{X: -2, Z: -1})
			a.Place.FinishPaint()
			if len(a.mapData.Structures) != 1 || len(a.mapData.Structures[0].Cells) != 4 {
				t.Fatal("single click did not place a 2×2 footprint")
			}
			a.Place.StartPaint(cell{X: -3, Z: -2})
			a.Place.FinishPaint()
			if len(a.mapData.Structures) != 1 || a.Place.Error == "" {
				t.Fatal("only the far corner overlaps; whole stamp must fail")
			}
			a.Place.StartPaint(cell{X: 2, Z: 2})
			a.Place.PaintToCell(cell{X: 6, Z: 6})
			if len(a.Place.PaintCells) != 16 {
				t.Fatalf("diagonal stamp union has %d cells", len(a.Place.PaintCells))
			}
			preview := a.Place.PaintPoly
			a.Place.FinishPaint()
			if len(a.mapData.Structures) != 2 || !slices.Equal(a.mapData.Structures[1].Poly, preview) {
				t.Fatal("fast diagonal drag disconnected or changed on release")
			}
			a.Place.StartPaint(cell{X: 78, Z: 0})
			a.Place.FinishPaint()
			if a.Place.Error == "" || len(a.mapData.Structures) != 2 {
				t.Fatal("map edge clipped a partial stamp")
			}
			a.Place.StartPaint(cell{X: -65, Z: 10})
			a.Place.PaintToCell(cell{X: 30, Z: 10})
			a.Place.FinishPaint()
			if a.Place.Error == "" || len(a.mapData.Structures) != 2 {
				t.Fatal("oversized stroke was silently truncated")
			}
		})
	}
	t.Run("enclosed obstacles", func(t *testing.T) {
		a := newTool(build.StructureFarm)
		center := cell{X: 3, Z: 3}
		// A cottage still blocks farmland; natural props no longer do.
		a.mapData.Structures = []build.Structure{{Kind: build.StructureCottage, Cells: []build.GridCell{center}}}
		a.Place.StartPaint(cell{})
		a.Place.PaintToCell(cell{X: 5})
		a.Place.PaintToCell(cell{X: 5, Z: 5})
		a.Place.PaintToCell(cell{Z: 5})
		if _, ok := a.Place.PaintCells[center]; ok {
			t.Fatal("open U was filled")
		}
		a.Place.PaintToCell(cell{})
		if len(a.Place.PaintCells) != 49 || !a.Place.PaintBlocked[center] {
			t.Fatal("closed loop missed interior obstacle")
		}
		a.Place.FinishPaint()
		if a.Place.Error == "" || len(a.mapData.Structures) != 1 {
			t.Fatal("farm crossed cottage in enclosed area")
		}
	})
	t.Run("road over natural props", func(t *testing.T) {
		a := newTool(build.StructureRoad)
		c := cell{X: 1, Z: 1}
		x, z := build.BuildingCellCenter(c)
		p := geom.Vec3{X: x, Z: z}
		a.mapData.Trees = []mapgen.Tree{{Pos: p}}
		a.mapData.Bushes = []mapgen.Bush{{Pos: p}}
		a.mapData.Rocks = []mapgen.Rock{{Pos: p}}
		a.mapData.Tufts = []mapgen.Tuft{{Pos: p, Kind: 1}, {Pos: p, Kind: 0}}
		if !a.mapData.CellPlaceable(c, build.StructureRoad) {
			t.Fatal("natural props still block road")
		}
		a.Place.StartPaint(c)
		a.Place.FinishPaint()
		if a.Place.Error != "" || len(a.mapData.Structures) != 1 || a.mapData.Structures[0].Kind != build.StructureRoad {
			t.Fatalf("road over natural props was rejected: err=%q", a.Place.Error)
		}
		if len(a.mapData.Trees) != 0 || len(a.mapData.Bushes) != 0 || len(a.mapData.Rocks) != 0 || len(a.mapData.Tufts) != 0 {
			t.Fatalf("natural props survived inside road: trees=%d bushes=%d rocks=%d tufts=%d",
				len(a.mapData.Trees), len(a.mapData.Bushes), len(a.mapData.Rocks), len(a.mapData.Tufts))
		}
	})
	t.Run("natural props do not block farm", func(t *testing.T) {
		a := newTool(build.StructureFarm)
		c := cell{X: 1, Z: 1}
		x, z := build.BuildingCellCenter(c)
		p := geom.Vec3{X: x, Z: z}
		a.mapData.Trees = []mapgen.Tree{{Pos: p}}
		a.mapData.Bushes = []mapgen.Bush{{Pos: p}}
		a.mapData.Rocks = []mapgen.Rock{{Pos: p}}
		a.mapData.Tufts = []mapgen.Tuft{{Pos: p, Kind: 1}, {Pos: p, Kind: 0}}
		if !a.mapData.CellPlaceable(c, build.StructureFarm) {
			t.Fatal("natural props still block farmland")
		}
		a.Place.StartPaint(c)
		a.Place.FinishPaint()
		if a.Place.Error != "" || len(a.mapData.Structures) != 1 || a.mapData.Structures[0].Kind != build.StructureFarm {
			t.Fatalf("farm over natural props was rejected: err=%q", a.Place.Error)
		}
		if len(a.mapData.Trees) != 0 || len(a.mapData.Bushes) != 0 || len(a.mapData.Rocks) != 0 || len(a.mapData.Tufts) != 0 {
			t.Fatalf("natural props survived inside farm: trees=%d bushes=%d rocks=%d tufts=%d",
				len(a.mapData.Trees), len(a.mapData.Bushes), len(a.mapData.Rocks), len(a.mapData.Tufts))
		}
	})
}

func TestPlaceRoad(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	app, a := startValley(t, nsgotest.Size(1000, 760))

	// Find a dry horizontal 5-cell strip containing at least one natural prop.
	var path []build.GridCell
	var poly []geom.Vec2
	for r := float32(0); r < 70 && path == nil; r += 3 {
		for ang := 0.0; ang < 2*math.Pi; ang += math.Pi / 10 {
			anchor := build.BuildingCellAt(r*float32(math.Cos(ang)), r*float32(math.Sin(ang)))
			cells := make([]build.GridCell, 5)
			for i := range cells {
				cells[i] = build.GridCell{X: anchor.X + i, Z: anchor.Z}
			}
			ok := true
			for _, c := range cells {
				if !a.mapData.CellPlaceable(c, build.StructureRoad) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			candPoly := build.StructurePolygonForCells(cells, build.BoundaryOptions{})
			tt, bb, rr, ff, ww := yardPropCounts(a.mapData, candPoly)
			if tt+bb+rr+ff+ww == 0 {
				continue
			}
			path = cells
			poly = candPoly
			break
		}
	}
	if path == nil {
		t.Fatal("no natural-ground road strip found")
	}
	inTrees, inBushes, inRocks, inFlowers, inWeeds := yardPropCounts(a.mapData, poly)
	treesBefore := a.mapData.Stats.Trees
	bushesBefore := a.mapData.Stats.Bushes
	rocksBefore := a.mapData.Stats.Rocks
	tuftsBefore := a.mapData.Stats.Tufts
	buildingsBefore := a.mapData.Stats.Buildings
	fieldsBefore := a.mapData.Stats.Fields
	mapBefore := a.mapData
	rev := a.mapRev
	seqBefore := a.Gen.GenSeq.Load()
	fx, fz := build.BuildingCellCenter(path[0])
	var sampleX, sampleZ [5]float32
	var sampleBefore [5][3]byte
	for i, d := range [5]float32{-0.3, -0.15, 0, 0.15, 0.3} {
		sampleX[i], sampleZ[i] = fx+d, fz-d*0.5
		sampleBefore[i] = albedoPixel(a.mapData, sampleX[i], sampleZ[i])
	}

	minX, minZ, maxX, maxZ := cellsBounds(path)
	a.cam.TargetX, a.cam.TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.cam.Dist = 24
	a.cam.Pitch = 0.74
	a.cam.Clamp()
	app.Advance(32 * time.Millisecond)

	pressBuildTool(t, app, "place-road")
	if !a.Place.Active || a.Place.Kind != build.StructureRoad {
		t.Fatalf("road tool = active:%v kind:%v", a.Place.Active, a.Place.Kind)
	}
	pts := make([]core.Point, len(path))
	for i, c := range path {
		x, z := build.BuildingCellCenter(c)
		p, ok := screenWorld(a, x, z)
		if !ok {
			t.Fatalf("road cell %+v not visible", c)
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	if !a.Place.HoverCellActive || a.Place.HoverCellBlocked || a.Place.HoverCell != path[0] {
		t.Fatalf("road hover = active:%v blocked:%v cell:%+v want %+v", a.Place.HoverCellActive, a.Place.HoverCellBlocked, a.Place.HoverCell, path[0])
	}
	wantBrush := build.StructurePolygonForCells([]build.GridCell{path[0]}, build.BoundaryOptions{})
	if !slices.Equal(a.Place.BrushPoly, wantBrush) {
		t.Fatalf("road hover brush is not a 1×1 cell: %v", a.Place.BrushPoly)
	}
	app.Find("id:place-overlay")
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	if len(a.Place.PaintCells) != len(path) {
		t.Fatalf("road drag painted %d cells, want %d (1×1 brush)", len(a.Place.PaintCells), len(path))
	}
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(32 * time.Millisecond)

	roads := structuresOf(a.mapData, build.StructureRoad)
	if len(roads) != 1 || a.mapData.Stats.Roads != 1 {
		t.Fatalf("map roads = %d stats=%d", len(roads), a.mapData.Stats.Roads)
	}
	if len(roads[0].Cells) != len(path) {
		t.Fatalf("placed road cells = %d, want %d", len(roads[0].Cells), len(path))
	}
	if len(siteStructures(a.params.Sites, build.StructureRoad)) != 1 {
		t.Fatal("road site was not recorded")
	}
	if a.mapData != mapBefore || a.mapRev != rev+1 || a.Gen.GenSeq.Load() != seqBefore {
		t.Fatal("road placement should be an incremental render bump without regeneration")
	}
	if a.mapData.Stats.Buildings != buildingsBefore || a.mapData.Stats.Fields != fieldsBefore {
		t.Fatal("road placement changed building/farm counts")
	}
	if leftTrees, leftBushes, leftRocks, leftFlowers, leftWeeds := yardPropCounts(a.mapData, roads[0].Poly); leftTrees+leftBushes+leftRocks+leftFlowers+leftWeeds != 0 {
		t.Fatalf("placed road still contains natural props: trees=%d bushes=%d rocks=%d flowers=%d weeds=%d", leftTrees, leftBushes, leftRocks, leftFlowers, leftWeeds)
	}
	if a.mapData.Stats.Trees != treesBefore-inTrees || a.mapData.Stats.Bushes != bushesBefore-inBushes ||
		a.mapData.Stats.Rocks != rocksBefore-inRocks || a.mapData.Stats.Tufts != tuftsBefore-(inFlowers+inWeeds) {
		t.Fatalf("road stats mismatch: trees %d->%d (%d) bushes %d->%d (%d) rocks %d->%d (%d) tufts %d->%d (%d)",
			treesBefore, a.mapData.Stats.Trees, inTrees, bushesBefore, a.mapData.Stats.Bushes, inBushes,
			rocksBefore, a.mapData.Stats.Rocks, inRocks, tuftsBefore, a.mapData.Stats.Tufts, inFlowers+inWeeds)
	}
	painted := false
	for i := range sampleBefore {
		if albedoPixel(a.mapData, sampleX[i], sampleZ[i]) != sampleBefore[i] {
			painted = true
			break
		}
	}
	if !painted {
		t.Fatal("road placement did not paint dirt albedo")
	}
	if !a.Place.Active || a.Place.Kind != build.StructureRoad {
		t.Fatal("road tool should remain active for continuous building")
	}
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	if a.Place.Active {
		t.Fatal("escape did not leave road tool")
	}
}
