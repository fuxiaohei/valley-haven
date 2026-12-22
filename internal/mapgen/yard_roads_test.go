package mapgen

import (
	"math"
	"testing"
)

func testYardMap(poly []Vec2, right Vec2, roads []GridCell) *Map {
	return &Map{
		Params: DefaultParams(),
		Structures: []Structure{
			{
				Kind: StructureCottage,
				Poly: poly,
				Huts: []Cottage{{
					Pos:   Vec3{},
					Right: right,
					Width: 4.6, Depth: 2.714, Seed: 7,
				}},
			},
			{Kind: StructureRoad, Cells: roads},
		},
	}
}

func TestCottageDoorTurnsTowardNearbyRoad(t *testing.T) {
	yard := []Vec2{{X: -8, Z: -6}, {X: 5, Z: -6}, {X: 5, Z: 6}, {X: -8, Z: 6}}
	eastRoad := []GridCell{{X: 4, Z: -1}, {X: 4, Z: 0}}

	// Without a road, or with a road too far away, the default layout is kept.
	noRoad := testYardMap(yard, Vec2{X: 1}, nil)
	if noRoad.orientCottagesToRoads() || noRoad.Structures[0].Huts[0].Right != (Vec2{X: 1}) {
		t.Fatal("no-road yard changed orientation")
	}
	farRoad := testYardMap(yard, Vec2{X: 1}, []GridCell{{X: 30, Z: 0}})
	if farRoad.orientCottagesToRoads() || farRoad.Structures[0].Huts[0].Right != (Vec2{X: 1}) {
		t.Fatal("far road changed the default orientation")
	}

	// A road east of the yard should turn the door from +Z toward +X.
	m := testYardMap(yard, Vec2{X: 1}, eastRoad)
	beforeKey := m.StructureKey(StructureCottage)
	if !m.orientCottagesToRoads() {
		t.Fatal("nearby road did not reorient the cottage")
	}
	h := m.Structures[0].Huts[0]
	front := Vec2{X: -h.Right.Z, Z: h.Right.X}
	if front.X < 0.95 || abs32(front.Z) > 0.2 {
		t.Fatalf("door direction = %+v, want toward east road", front)
	}
	if m.StructureKey(StructureCottage) == beforeKey {
		t.Fatal("StructureKey did not reflect hut orientation for GPU rebuild")
	}
	// Running again is stable.
	if m.orientCottagesToRoads() {
		t.Fatal("orientation pass is not idempotent")
	}

	// A tight yard where only the original orientation fits must fall back.
	tight := []Vec2{{X: -6, Z: -1.8}, {X: 8, Z: -1.8}, {X: 8, Z: 1.8}, {X: -6, Z: 1.8}}
	fallback := testYardMap(tight, Vec2{X: 1}, eastRoad)
	if fallback.orientCottagesToRoads() {
		t.Fatalf("tight yard rotated into invalid space: right=%+v", fallback.Structures[0].Huts[0].Right)
	}
	if fallback.Structures[0].Huts[0].Right != (Vec2{X: 1}) {
		t.Fatal("fallback changed the original orientation")
	}
}

func findRectCottageSite(t *testing.T, m *Map) StructureSite {
	t.Helper()
	var cells []GridCell
	for dz := 0; dz < 4; dz++ {
		for dx := 0; dx < 6; dx++ {
			cells = append(cells, GridCell{X: dx, Z: dz})
		}
	}
	for r := float32(0); r < 75; r += 3 {
		for a := 0.0; a < 2*math.Pi; a += math.Pi / 10 {
			anc := BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cs := make([]GridCell, len(cells))
			for i, c := range cells {
				cs[i] = GridCell{X: anc.X + c.X, Z: anc.Z + c.Z}
			}
			site, ok := NewStructureSite(StructureCottage, cs)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find a rectangular dry yard")
	return StructureSite{}
}

func TestPlaceRoadReorientsNearbyCottage(t *testing.T) {
	base := Generate(DefaultParams())
	cSite := findRectCottageSite(t, base)
	m := Generate(DefaultParams())
	cst, _, ok := m.PlaceStructure(cSite)
	if !ok || len(cst.Huts) == 0 {
		t.Fatal("could not place test cottage")
	}
	beforeRight := cst.Huts[0].Right
	beforeKey := m.StructureKey(StructureCottage)
	front := Vec2{X: -beforeRight.Z, Z: beforeRight.X}

	var roadCell GridCell
	found := false
	for r := 4.0; r <= 12.0 && !found; r += 1.0 {
		for a := 0.0; a < 2*math.Pi; a += 0.3 {
			x := cst.Pos.X + float32(math.Cos(a))*float32(r)
			z := cst.Pos.Z + float32(math.Sin(a))*float32(r)
			c := BuildingCellAt(x, z)
			if !m.CellRoadable(c) {
				continue
			}
			cx := (float32(c.X) + 0.5) * BuildingModule
			cz := (float32(c.Z) + 0.5) * BuildingModule
			dx, dz := cx-cst.Pos.X, cz-cst.Pos.Z
			dist := float32(math.Hypot(float64(dx), float64(dz)))
			if dist > 14 || (front.X*dx+front.Z*dz)/dist > 0.1 {
				continue
			}
			roadCell = c
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no dry road cell found off the default door side")
	}
	roadSite, ok := NewStructureSite(StructureRoad, []GridCell{roadCell})
	if !ok || !m.CanPlaceStructure(roadSite) {
		t.Fatal("candidate road cell not placeable")
	}
	rst, _, ok := m.PlaceStructure(roadSite)
	if !ok || rst.Kind != StructureRoad {
		t.Fatal("road placement failed")
	}
	m.Params.Sites = (&Sites{}).WithStructure(cSite).WithStructure(roadSite)
	cottages := findStructures(m, StructureCottage)
	if len(cottages) != 1 || len(cottages[0].Huts) == 0 {
		t.Fatal("cottage lost during road placement")
	}
	h := cottages[0].Huts[0]
	newFront := Vec2{X: -h.Right.Z, Z: h.Right.X}
	rx := (float32(roadCell.X) + 0.5) * BuildingModule
	rz := (float32(roadCell.Z) + 0.5) * BuildingModule
	dx, dz := rx-cst.Pos.X, rz-cst.Pos.Z
	dist := float32(math.Hypot(float64(dx), float64(dz)))
	if (newFront.X*dx+newFront.Z*dz)/dist < 0.25 {
		t.Fatalf("door did not turn toward road: right=%+v front=%+v dir=(%g,%g)", h.Right, newFront, dx/dist, dz/dist)
	}
	if m.StructureKey(StructureCottage) == beforeKey {
		t.Fatal("building StructureKey did not change after door rotated")
	}
	fresh := Generate(m.Params)
	if len(fresh.Structures) != 2 {
		t.Fatalf("fresh structures = %d", len(fresh.Structures))
	}
	fc := findStructures(fresh, StructureCottage)[0]
	if len(fc.Huts) != len(cottages[0].Huts) || fc.Huts[0].Right != h.Right {
		t.Fatalf("fresh orientation = %+v, incremental = %+v", fc.Huts, cottages[0].Huts)
	}
	// Site order must not matter: road-then-cottage resolves to the same door.
	reverseParams := DefaultParams()
	reverseParams.Sites = (&Sites{}).WithStructure(roadSite).WithStructure(cSite)
	reverse := Generate(reverseParams)
	rc := findStructures(reverse, StructureCottage)[0]
	if len(rc.Huts) == 0 || rc.Huts[0].Right != h.Right {
		t.Fatalf("reverse site order orientation = %+v, want %+v", rc.Huts, h.Right)
	}
}
