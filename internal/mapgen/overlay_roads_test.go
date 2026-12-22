package mapgen

import (
	"math"
	"testing"
	"valleyhaven/internal/build"
)

func testYardMap(poly []Vec2, right Vec2, roads []build.GridCell) *Map {
	return &Map{
		Params: DefaultParams(),
		Structures: []build.Structure{
			{
				Kind: build.StructureCottage,
				Poly: poly,
				Huts: []build.Cottage{{
					Pos:   Vec3{},
					Right: right,
					Width: 4.6, Depth: 2.714, Seed: 7,
				}},
			},
			{Kind: build.StructureRoad, Cells: roads},
		},
	}
}

func TestCottageDoorTurnsTowardNearbyRoad(t *testing.T) {
	yard := []Vec2{{X: -8, Z: -6}, {X: 5, Z: -6}, {X: 5, Z: 6}, {X: -8, Z: 6}}
	eastRoad := []build.GridCell{{X: 4, Z: -1}, {X: 4, Z: 0}}

	// Without a road, or with a road too far away, the default layout is kept.
	noRoad := testYardMap(yard, Vec2{X: 1}, nil)
	if build.OrientCottageToRoads(&noRoad.Structures[0], noRoad.Structures) || noRoad.Structures[0].Huts[0].Right != (Vec2{X: 1}) {
		t.Fatal("no-road yard changed orientation")
	}
	farRoad := testYardMap(yard, Vec2{X: 1}, []build.GridCell{{X: 30, Z: 0}})
	if build.OrientCottageToRoads(&farRoad.Structures[0], farRoad.Structures) || farRoad.Structures[0].Huts[0].Right != (Vec2{X: 1}) {
		t.Fatal("far road changed the default orientation")
	}

	// A road east of the yard should turn the door from +Z toward +X.
	m := testYardMap(yard, Vec2{X: 1}, eastRoad)
	beforeKey := m.StructureKey(build.StructureCottage)
	if !build.OrientCottageToRoads(&m.Structures[0], m.Structures) {
		t.Fatal("nearby road did not reorient the new cottage")
	}
	h := m.Structures[0].Huts[0]
	front := Vec2{X: -h.Right.Z, Z: h.Right.X}
	if front.X < 0.95 || abs32(front.Z) > 0.2 {
		t.Fatalf("door direction = %+v, want toward east road", front)
	}
	if m.StructureKey(build.StructureCottage) == beforeKey {
		t.Fatal("StructureKey did not reflect hut orientation for GPU rebuild")
	}
	// Running again is stable.
	if build.OrientCottageToRoads(&m.Structures[0], m.Structures) {
		t.Fatal("orientation pass is not idempotent")
	}

	// A tight yard where only the original orientation fits must fall back.
	tight := []Vec2{{X: -6, Z: -1.8}, {X: 8, Z: -1.8}, {X: 8, Z: 1.8}, {X: -6, Z: 1.8}}
	fallback := testYardMap(tight, Vec2{X: 1}, eastRoad)
	if build.OrientCottageToRoads(&fallback.Structures[0], fallback.Structures) {
		t.Fatalf("tight yard rotated into invalid space: right=%+v", fallback.Structures[0].Huts[0].Right)
	}
	if fallback.Structures[0].Huts[0].Right != (Vec2{X: 1}) {
		t.Fatal("fallback changed the original orientation")
	}
}

func findRectCottageSite(t *testing.T, m *Map) build.StructureSite {
	t.Helper()
	var cells []build.GridCell
	for dz := 0; dz < 4; dz++ {
		for dx := 0; dx < 6; dx++ {
			cells = append(cells, build.GridCell{X: dx, Z: dz})
		}
	}
	for r := float32(0); r < 75; r += 3 {
		for a := 0.0; a < 2*math.Pi; a += math.Pi / 10 {
			anc := build.BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cs := make([]build.GridCell, len(cells))
			for i, c := range cells {
				cs[i] = build.GridCell{X: anc.X + c.X, Z: anc.Z + c.Z}
			}
			site, ok := build.NewStructureSite(build.StructureCottage, cs)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find a rectangular dry yard")
	return build.StructureSite{}
}

func TestBuiltCottageKeepsDoorWhenRoadComesLater(t *testing.T) {
	base := Generate(DefaultParams())
	cSite := findRectCottageSite(t, base)
	m := Generate(DefaultParams())
	cst, _, ok := m.PlaceStructure(cSite)
	if !ok || len(cst.Huts) == 0 {
		t.Fatal("could not place test cottage")
	}
	beforeRight := cst.Huts[0].Right
	beforeKey := m.StructureKey(build.StructureCottage)
	front := Vec2{X: -beforeRight.Z, Z: beforeRight.X}

	// Find a dry road cell near the yard but off the default door side.
	var roadCell build.GridCell
	found := false
	for r := 4.0; r <= 12.0 && !found; r += 1.0 {
		for a := 0.0; a < 2*math.Pi; a += 0.3 {
			x := cst.Pos.X + float32(math.Cos(a))*float32(r)
			z := cst.Pos.Z + float32(math.Sin(a))*float32(r)
			c := build.BuildingCellAt(x, z)
			if !m.CellRoadable(c) {
				continue
			}
			cx := (float32(c.X) + 0.5) * build.BuildingModule
			cz := (float32(c.Z) + 0.5) * build.BuildingModule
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
	roadSite, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{roadCell})
	if !ok || !m.CanPlaceStructure(roadSite) {
		t.Fatal("candidate road cell not placeable")
	}
	// A road built later must NOT rotate existing cottages or alter buildingKey.
	if _, _, ok := m.PlaceStructure(roadSite); !ok {
		t.Fatal("road placement failed")
	}
	built := findStructures(m, build.StructureCottage)[0]
	if built.Huts[0].Right != beforeRight {
		t.Fatalf("built door rotated after later road: %+v -> %+v", beforeRight, built.Huts[0].Right)
	}
	if m.StructureKey(build.StructureCottage) != beforeKey {
		t.Fatal("later road placement changed the building key of an existing cottage")
	}
	// Generating with the same chronological site order preserves that door.
	m.Params.Sites = (&build.Sites{}).WithStructure(cSite).WithStructure(roadSite)
	freshLate := Generate(m.Params)
	lateCottage := findStructures(freshLate, build.StructureCottage)[0]
	if lateCottage.Huts[0].Right != beforeRight {
		t.Fatalf("late-road regeneration rotated the old cottage: %+v", lateCottage.Huts[0].Right)
	}

	// If the road already exists when the cottage is built, the new door
	// prefers the road side, and regeneration with that order agrees.
	m2 := Generate(DefaultParams())
	if _, _, ok := m2.PlaceStructure(roadSite); !ok {
		t.Fatal("road-first placement failed")
	}
	builtNearRoad, _, ok := m2.PlaceStructure(cSite)
	if !ok || len(builtNearRoad.Huts) == 0 {
		t.Fatal("cottage beside existing road failed")
	}
	h := builtNearRoad.Huts[0]
	newFront := Vec2{X: -h.Right.Z, Z: h.Right.X}
	rx := (float32(roadCell.X) + 0.5) * build.BuildingModule
	rz := (float32(roadCell.Z) + 0.5) * build.BuildingModule
	dx, dz := rx-cst.Pos.X, rz-cst.Pos.Z
	dist := float32(math.Hypot(float64(dx), float64(dz)))
	if (newFront.X*dx+newFront.Z*dz)/dist < 0.25 {
		t.Fatalf("new cottage did not face existing road: right=%+v dir=(%g,%g)", h.Right, dx/dist, dz/dist)
	}
	if h.Right == beforeRight {
		t.Fatalf("new cottage beside road did not change from default door direction %+v", beforeRight)
	}
	m2.Params.Sites = (&build.Sites{}).WithStructure(roadSite).WithStructure(cSite)
	freshEarly := Generate(m2.Params)
	earlyCottage := findStructures(freshEarly, build.StructureCottage)[0]
	if earlyCottage.Huts[0].Right != h.Right {
		t.Fatalf("road-first regeneration orientation = %+v, want %+v", earlyCottage.Huts[0].Right, h.Right)
	}
}
