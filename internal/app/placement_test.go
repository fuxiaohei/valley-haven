package app

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
)

func TestPlaceRoad(t *testing.T) {
	disableRender(t)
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
