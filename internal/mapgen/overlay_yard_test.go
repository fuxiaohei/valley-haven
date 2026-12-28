package mapgen

import (
	"math"
	"testing"

	"valleyhaven/internal/build"
)

// TestYardRuleCZonesSurvivors verifies the confirmed rule C zoning on real
// generated yard tufts: tall stalks never survive near a door or along/near
// the short path or away from the fence, grass never survives on the path,
// totals stay at or below the old half-keep limit, and outside props/order
// are untouched.
func TestYardRuleCZonesSurvivors(t *testing.T) {
	base := Generate(DefaultParams())
	site := findCottageSite(t, base)
	m := Generate(DefaultParams())
	before := append([]Tuft(nil), m.Tufts...)
	_, _, ok := m.PlaceStructure(site)
	if !ok {
		t.Fatal("cottage placement failed")
	}
	if len(findStructures(m, build.StructureCottage)) == 0 {
		t.Fatal("cottage not placed")
	}
	st := findStructures(m, build.StructureCottage)[0]
	plan := newYardPlan(st)
	if plan == nil {
		t.Fatal("yard plan missing")
	}
	var beforeYard, afterYard, beforeTall, afterTall int
	for _, tf := range before {
		if build.PointInPoly(tf.Pos.X, tf.Pos.Z, st.Poly) && tf.Kind != 1 {
			beforeYard++
			if tf.Kind == 2 {
				beforeTall++
			}
		}
	}
	for _, tf := range m.Tufts {
		if !build.PointInPoly(tf.Pos.X, tf.Pos.Z, st.Poly) {
			continue
		}
		if tf.Kind == 1 {
			t.Fatal("flower survived inside yard")
		}
		afterYard++
		if tf.Kind == 2 {
			afterTall++
		}
		edgeDist := build.PolygonEdgeDistance(tf.Pos.X, tf.Pos.Z, st.Poly)
		nearDoor := false
		for _, hg := range plan.huts {
			lx, lz := hg.local(tf.Pos.X, tf.Pos.Z)
			dx := abs32(lx-hg.wallCX) - hg.h.DoorSpread()*hg.scale
			dz := lz - (hg.wallHZ + 0.45)
			if dx*dx+dz*dz < 1.55*1.55 {
				nearDoor = true
			}
		}
		pathDist := float32(1e9)
		if plan.pathOK {
			pathDist = yardPathDistance(tf.Pos.X, tf.Pos.Z, plan.path)
		}
		if tf.Kind == 2 {
			if nearDoor || (plan.pathOK && pathDist < 1.20) || edgeDist > 0.80 {
				t.Fatalf("tall stalk survived in forbidden zone: pos=(%.2f,%.2f) edge=%.2f path=%.2f nearDoor=%v", tf.Pos.X, tf.Pos.Z, edgeDist, pathDist, nearDoor)
			}
		} else if plan.pathOK && pathDist < 0.48 && edgeDist > 0.25 {
			t.Fatalf("grass clump survived on short path: pos=(%.2f,%.2f)", tf.Pos.X, tf.Pos.Z)
		}
	}
	if beforeYard >= 12 && afterYard*2 > beforeYard {
		t.Fatalf("rule C kept more than half: before=%d after=%d", beforeYard, afterYard)
	}
	if afterTall > beforeTall {
		t.Fatalf("rule C increased tall stalks: %d -> %d", beforeTall, afterTall)
	}
	// Yard paint must stay inside the polygon (allow only cleared tuft shadow
	// spill up to 0.6 m from the fence outside to differ).
	orig := Generate(DefaultParams())
	for py := 0; py < AlbedoSize; py += 2 {
		z := ((float32(py)+0.5)/float32(AlbedoSize)*2 - 1) * WorldHalf
		for px := 0; px < AlbedoSize; px += 2 {
			x := ((float32(px)+0.5)/float32(AlbedoSize)*2 - 1) * WorldHalf
			if build.PointInPoly(x, z, st.Poly) || build.PolygonEdgeDistance(x, z, st.Poly) < 0.6 {
				continue
			}
			i := (py*AlbedoSize + px) * 4
			if orig.Albedo[i] != m.Albedo[i] || orig.Albedo[i+1] != m.Albedo[i+1] || orig.Albedo[i+2] != m.Albedo[i+2] || orig.Albedo[i+3] != m.Albedo[i+3] {
				t.Fatalf("yard placement changed albedo outside the yard at (%.2f,%.2f)", x, z)
			}
		}
	}
}

// TestRoadGateSeamOnlyWhenTouching checks that a gate seam appears only when
// an existing road cell is tightly adjacent to the yard gate, and that the
// seam only alters pixels inside existing road cells.
func TestRoadGateSeamOnlyWhenTouching(t *testing.T) {
	base := Generate(DefaultParams())
	site := findCottageSite(t, base)
	m := Generate(DefaultParams())
	if _, _, ok := m.PlaceStructure(site); !ok {
		t.Fatal("cottage placement failed")
	}
	st := findStructures(m, build.StructureCottage)[0]
	gate := build.YardGate(st)
	if !gate.Valid {
		t.Fatal("gate invalid")
	}
	outward := Vec2{X: -gate.Inward.X, Z: -gate.Inward.Z}
	var nearCell, farCell build.GridCell
	nearFound, farFound := false, false
	for step := float32(0.8); step <= 3.0 && !nearFound; step += 0.2 {
		c := build.BuildingCellAt(gate.Center.X+outward.X*step, gate.Center.Z+outward.Z*step)
		if m.CellRoadable(c) {
			nearCell, nearFound = c, true
		}
	}
	for r := float32(10); r < 60 && !farFound; r += 2 {
		for a := 0.0; a < 2*math.Pi; a += math.Pi / 8 {
			c := build.BuildingCellAt(st.Pos.X+r*float32(math.Cos(a)), st.Pos.Z+r*float32(math.Sin(a)))
			if m.CellRoadable(c) {
				// Make sure it is far from the gate and not touching.
				cx, cz := build.BuildingCellCenter(c)
				if math.Hypot(float64(cx-gate.Center.X), float64(cz-gate.Center.Z)) > 6 {
					farCell, farFound = c, true
					break
				}
			}
		}
	}
	if !nearFound || !farFound {
		t.Skip("no dry road cells near/far from the test yard")
	}
	// Far road alone must not produce any seam.
	mFar := Generate(DefaultParams())
	if _, _, ok := mFar.PlaceStructure(site); !ok {
		t.Fatal("far-map cottage failed")
	}
	farSite, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{farCell})
	if _, _, placed := mFar.PlaceStructure(farSite); !ok || !placed {
		t.Skip("far road cell not placeable on this seed")
	}
	if seams := activeGateSeams(mFar, roadCellSet(mFar)); len(seams) != 0 {
		t.Fatalf("far road created a gate seam: %+v", seams)
	}
	// Road cell next to the gate must produce one seam.
	nearSite, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{nearCell})
	if _, _, placed := m.PlaceStructure(nearSite); !ok || !placed {
		t.Skip("near road cell not placeable on this seed")
	}
	seams := activeGateSeams(m, roadCellSet(m))
	if len(seams) == 0 {
		t.Fatal("adjacent road did not create a gate seam")
	}
	// Seam wear has support at the gate threshold and that support belongs to
	// a touching existing road cell (painting also gates on containsCell).
	worn := false
	for _, step := range []float32{0.15, 0.35, 0.55, 0.75} {
		x, z := gate.Center.X+outward.X*step, gate.Center.Z+outward.Z*step
		for si := range seams {
			if seams[si].seamWear(x, z) > 0.02 {
				worn = true
				if !seams[si].containsCell(x, z) {
					t.Fatalf("active seam wear at (%.2f,%.2f) is outside its touching cell", x, z)
				}
			}
		}
	}
	if !worn {
		t.Fatal("active gate seam has no worn pixels at the threshold")
	}
}

// TestMainVillage38CellMultiHutYardPathOK guards review R1 with the historical
// 38-cell two-hut yard fixture on seed 427 (no longer the shifted art-village
// placement): it must resolve a valid shared gate and a fully inside short
// path using the gate's inward normal, not a chord to the yard centroid.
func TestMainVillage38CellMultiHutYardPathOK(t *testing.T) {
	var anchors []build.GridCell
	for z := 0; z < 4; z++ {
		for x := 0; x < 7; x++ {
			if z < 2 || x < 3 || x > 4 {
				anchors = append(anchors, build.GridCell{X: x, Z: z})
			}
		}
	}
	var cells []build.GridCell
	for _, an := range anchors {
		for _, c := range build.BrushCells(an) {
			cells = append(cells, build.GridCell{X: -10 + c.X, Z: 10 + c.Z})
		}
	}
	site, ok := build.NewStructureSite(build.StructureCottage, cells)
	if !ok || len(site.Cells) != 38 {
		t.Fatalf("main cottage fixture = %d cells (ok=%v), want 38", len(site.Cells), ok)
	}
	p := DefaultParams()
	p.Seed = 427
	p.Season = SeasonSpring
	p = p.Normalize()
	m := Generate(p)
	if _, _, placed := m.PlaceStructure(site); !placed {
		t.Fatal("38-cell main cottage placement failed")
	}
	st := findStructures(m, build.StructureCottage)[0]
	if len(st.Huts) < 2 {
		t.Fatalf("main yard huts = %d, want multi-hut shared yard", len(st.Huts))
	}
	gate := build.YardGate(st)
	if !gate.Valid || gate.Width < 0.9 {
		t.Fatalf("shared gate invalid: valid=%v width=%.3f center=(%.3f,%.3f)", gate.Valid, gate.Width, gate.Center.X, gate.Center.Z)
	}
	plan := newYardPlan(st)
	if plan == nil || !plan.pathOK {
		t.Fatalf("main yard path rejected: gate=%v inward=(%.3f,%.3f) pathOK=%v", gate.Valid, gate.Inward.X, gate.Inward.Z, plan != nil && plan.pathOK)
	}
	if len(plan.path) != 25 {
		t.Fatalf("path points = %d, want 25", len(plan.path))
	}
	for i, q := range plan.path {
		if !build.PointInPoly(q.X, q.Z, st.Poly) {
			t.Fatalf("path point %d (%.3f,%.3f) outside yard polygon", i, q.X, q.Z)
		}
		for _, h := range plan.huts {
			if h.wallSDF(q.X, q.Z) < -0.02 {
				t.Fatalf("path point %d (%.3f,%.3f) inside a hut wall", i, q.X, q.Z)
			}
		}
	}
	// Endpoint must sit just inside the shared gate along Inward, and the
	// start must sit in front of the main hut door.
	end := plan.path[len(plan.path)-1]
	wantEnd := Vec2{X: gate.Center.X + gate.Inward.X*0.58, Z: gate.Center.Z + gate.Inward.Z*0.58}
	if math.Hypot(float64(end.X-wantEnd.X), float64(end.Z-wantEnd.Z)) > 1e-3 {
		t.Fatalf("path end (%.3f,%.3f) != gate inward point (%.3f,%.3f)", end.X, end.Z, wantEnd.X, wantEnd.Z)
	}
	if gateOut := math.Hypot(float64(end.X-gate.Center.X), float64(end.Z-gate.Center.Z)); gateOut > 0.7 {
		t.Fatalf("path end %.3f m from gate center, want inside just behind gate", gateOut)
	}
}
