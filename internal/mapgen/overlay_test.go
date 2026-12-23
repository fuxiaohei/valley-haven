package mapgen

import (
	"math"
	"reflect"
	"testing"
	"valleyhaven/internal/build"
)

func findCottageSite(t *testing.T, m *Map) build.StructureSite {
	t.Helper()
	rel := []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0}, {X: 0, Z: 1}, {X: 0, Z: 2}}
	for r := float32(0); r < 80; r += 3 {
		for a := 0.0; a < math.Pi*2; a += math.Pi / 12 {
			anchor := build.BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cells := make([]build.GridCell, len(rel))
			for i, rc := range rel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			site, ok := build.NewStructureSite(build.StructureCottage, cells)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find dry irregular cottage spot")
	return build.StructureSite{}
}

func findFarmSite(t *testing.T, m *Map) build.StructureSite {
	t.Helper()
	rel := []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 0, Z: 1}, {X: 1, Z: 1}}
	for r := float32(0); r < 80; r += 3 {
		for a := 0.0; a < math.Pi*2; a += math.Pi / 12 {
			anchor := build.BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cells := make([]build.GridCell, len(rel))
			for i, rc := range rel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			site, ok := build.NewStructureSite(build.StructureFarm, cells)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find any farmable spot")
	return build.StructureSite{}
}

func findStructures(m *Map, kind build.StructureKind) []*build.Structure {
	var out []*build.Structure
	for i := range m.Structures {
		if m.Structures[i].Kind == kind {
			out = append(out, &m.Structures[i])
		}
	}
	return out
}

func sameTerrainAndWater(a, b *Map) bool {
	return reflect.DeepEqual(a.Heights, b.Heights) &&
		reflect.DeepEqual(a.WaterSurface, b.WaterSurface) &&
		reflect.DeepEqual(a.Slope, b.Slope) &&
		reflect.DeepEqual(a.Moisture, b.Moisture) &&
		reflect.DeepEqual(a.Forest, b.Forest) &&
		reflect.DeepEqual(a.Rim, b.Rim) &&
		reflect.DeepEqual(a.Lake, b.Lake) &&
		reflect.DeepEqual(a.bankDistance, b.bankDistance) &&
		reflect.DeepEqual(a.WaterMap, b.WaterMap)
}

func propsInYard(m *Map, st *build.Structure) (trees, bushes, rocks, flowers, weeds int) {
	for _, p := range m.Trees {
		if build.PointInPoly(p.Pos.X, p.Pos.Z, st.Poly) {
			trees++
		}
	}
	for _, p := range m.Bushes {
		if build.PointInPoly(p.Pos.X, p.Pos.Z, st.Poly) {
			bushes++
		}
	}
	for _, p := range m.Rocks {
		if build.PointInPoly(p.Pos.X, p.Pos.Z, st.Poly) {
			rocks++
		}
	}
	for _, p := range m.Tufts {
		if build.PointInPoly(p.Pos.X, p.Pos.Z, st.Poly) {
			if p.Kind == 1 {
				flowers++
			} else {
				weeds++
			}
		}
	}
	return
}

// assertOnlyYardPropsRemoved verifies that every retained item matches the
// original order/value and that only props inside the yard were dropped.
func assertOnlyYardPropsRemoved[T comparable](t *testing.T, name string, before, after []T, pos func(T) Vec3, st *build.Structure) {
	t.Helper()
	j := 0
	for _, item := range after {
		for j < len(before) && build.PointInPoly(pos(before[j]).X, pos(before[j]).Z, st.Poly) && before[j] != item {
			j++
		}
		if j >= len(before) || before[j] != item {
			t.Fatalf("%s: surviving prop order/value changed at %d", name, j)
		}
		j++
	}
	for ; j < len(before); j++ {
		p := pos(before[j])
		if !build.PointInPoly(p.X, p.Z, st.Poly) {
			t.Fatalf("%s: dropped outside prop %+v", name, before[j])
		}
	}
}

// assertYardRules checks the yard contract: trees, bushes, rocks and flowers are
// gone inside the fence, roughly half of the non-flower weeds survive, and all
// props outside the fence keep their order and values.
func assertYardRules(t *testing.T, before, after *Map, st *build.Structure) {
	t.Helper()
	at, ab, ar, af, aw := propsInYard(after, st)
	if at != 0 || ab != 0 || ar != 0 || af != 0 {
		t.Fatalf("yard still contains cleared classes: trees=%d bushes=%d rocks=%d flowers=%d", at, ab, ar, af)
	}
	_, _, _, _, bw := propsInYard(before, st)
	if bw >= 12 && (aw*3 < bw || aw*3 > 2*bw) {
		t.Fatalf("yard weeds not thinned to about half: %d -> %d", bw, aw)
	}
	assertOnlyYardPropsRemoved(t, "tree", before.Trees, after.Trees, func(v Tree) Vec3 { return v.Pos }, st)
	assertOnlyYardPropsRemoved(t, "bush", before.Bushes, after.Bushes, func(v Bush) Vec3 { return v.Pos }, st)
	assertOnlyYardPropsRemoved(t, "rock", before.Rocks, after.Rocks, func(v Rock) Vec3 { return v.Pos }, st)
	assertOnlyYardPropsRemoved(t, "tuft", before.Tufts, after.Tufts, func(v Tuft) Vec3 { return v.Pos }, st)
	if after.Stats.Trees != len(after.Trees) || after.Stats.Bushes != len(after.Bushes) ||
		after.Stats.Rocks != len(after.Rocks) || after.Stats.Tufts != len(after.Tufts) {
		t.Fatalf("yard cleanup left stale prop stats: %+v", after.Stats)
	}
}

// assertAllPropsCleared verifies that every natural prop class is gone inside a
// farm/yard polygon and that all removals stayed inside that polygon.
func assertAllPropsCleared(t *testing.T, before, after *Map, area *build.Structure) {
	t.Helper()
	at, ab, ar, af, aw := propsInYard(after, area)
	if at+ab+ar+af+aw != 0 {
		t.Fatalf("cleared area still contains props: trees=%d bushes=%d rocks=%d flowers=%d weeds=%d", at, ab, ar, af, aw)
	}
	assertOnlyYardPropsRemoved(t, "tree", before.Trees, after.Trees, func(v Tree) Vec3 { return v.Pos }, area)
	assertOnlyYardPropsRemoved(t, "bush", before.Bushes, after.Bushes, func(v Bush) Vec3 { return v.Pos }, area)
	assertOnlyYardPropsRemoved(t, "rock", before.Rocks, after.Rocks, func(v Rock) Vec3 { return v.Pos }, area)
	assertOnlyYardPropsRemoved(t, "tuft", before.Tufts, after.Tufts, func(v Tuft) Vec3 { return v.Pos }, area)
	if after.Stats.Trees != len(after.Trees) || after.Stats.Bushes != len(after.Bushes) ||
		after.Stats.Rocks != len(after.Rocks) || after.Stats.Tufts != len(after.Tufts) {
		t.Fatalf("area cleanup left stale prop stats: %+v", after.Stats)
	}
}

func TestStructureGridAndFarmPolygon(t *testing.T) {
	cells := []build.GridCell{{X: 1, Z: 0}, {X: 0, Z: 0}, {X: 1, Z: 1}, {X: 1, Z: 0}}
	site, ok := build.NewStructureSite(build.StructureCottage, cells)
	if !ok || site.Kind != build.StructureCottage || len(site.Cells) != 3 || site.Seed == 0 {
		t.Fatalf("cottage site = %+v ok=%v, want 3 sorted cells", site, ok)
	}
	want := []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 1, Z: 1}}
	for i := range want {
		if site.Cells[i] != want[i] {
			t.Fatalf("normalized cells = %+v, want %+v", site.Cells, want)
		}
	}
	if _, ok := build.NewStructureSite(build.StructureCottage, []build.GridCell{{X: 0, Z: 0}}); ok {
		t.Fatal("single cell should be below the minimum cottage footprint")
	}
	var tooMany []build.GridCell
	for i := 0; i <= build.CottageMaxCells; i++ {
		tooMany = append(tooMany, build.GridCell{X: i, Z: 0})
	}
	if _, ok := build.NewStructureSite(build.StructureCottage, tooMany); ok {
		t.Fatal("footprint above the maximum cottage cell count should be rejected")
	}
	if build.BuildingCellAt(0.2, 0.2) != build.BuildingCellAt(1.4, 1.4) {
		t.Fatal("points inside one module on the same side should share a cell")
	}
	if c := build.BuildingCellAt(4.2, -0.1); c.X != 2 || c.Z != -1 {
		t.Fatalf("build.BuildingCellAt(4.2,-0.1) = %+v, want (2,-1)", c)
	}

	fCells := []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 0, Z: 1}, {X: 1, Z: 1}, {X: 1, Z: 1}}
	f, ok := build.NewStructureSite(build.StructureFarm, fCells)
	if !ok || f.Kind != build.StructureFarm || len(f.Cells) != 5 || f.Seed == 0 {
		t.Fatalf("farm site = %+v ok=%v, want 5 unique cells", f, ok)
	}
	if f.Seed == site.Seed {
		t.Fatal("cottage and farm seeds should incorporate kind")
	}
	if _, ok := build.NewStructureSite(build.StructureFarm, []build.GridCell{{X: 0, Z: 0}}); ok {
		t.Fatal("single cell farm should be rejected")
	}
	poly := build.FarmPolygonForCells(f.Cells)
	if len(poly) < 4 {
		t.Fatalf("farm polygon has %d vertices, want >= 4", len(poly))
	}
	minX, minZ, maxX, maxZ := build.PolyBounds(poly)
	if minX < -0.2 || minZ < -0.2 || maxX > 4.7 || maxZ > 3.2 {
		t.Fatalf("smoothed farm polygon escaped raw bounds: [%v,%v]-[%v,%v]", minX, minZ, maxX, maxZ)
	}
	if maxX-minX < 4.0 || maxZ-minZ < 2.5 {
		t.Fatalf("smoothed farm polygon collapsed: bbox %vx%v", maxX-minX, maxZ-minZ)
	}
	// Smoothing must create diagonal / curved transitions, not only 90-degree
	// axis-aligned cell edges.
	nonAxis := false
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		if abs32(b.X-a.X) > 0.01 && abs32(b.Z-a.Z) > 0.01 {
			nonAxis = true
		}
	}
	if !nonAxis || len(poly) <= 4 {
		t.Fatalf("farm boundary is still a rigid rectangle: verts=%d nonAxis=%v", len(poly), nonAxis)
	}
	// Boundary smoothing is an option: Smooth=false keeps strict 90° grid edges.
	gridPoly := build.StructurePolygonForCells(f.Cells, build.BoundaryOptions{Smooth: false})
	for i := range gridPoly {
		a, b := gridPoly[i], gridPoly[(i+1)%len(gridPoly)]
		if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
			t.Fatalf("Smooth=false polygon has diagonal edge %+v -> %+v", a, b)
		}
	}
	gridSite, ok := build.NewStructureSiteWithBoundary(build.StructureCottage, []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 0, Z: 1}}, build.BoundaryOptions{Smooth: false})
	if !ok || gridSite.Boundary.Smooth {
		t.Fatalf("explicit Smooth=false option not preserved: %+v", gridSite)
	}
	smoothSite, _ := build.NewStructureSite(build.StructureCottage, []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 0, Z: 1}})
	if !smoothSite.Boundary.Smooth || smoothSite.Boundary == gridSite.Boundary {
		t.Fatalf("default smooth boundary not enabled: %+v", smoothSite)
	}
	cotGridPoly := build.StructurePolygonForCells(gridSite.Cells, gridSite.Boundary)
	for i := range cotGridPoly {
		a, b := cotGridPoly[i], cotGridPoly[(i+1)%len(cotGridPoly)]
		if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
			t.Fatalf("cottage Smooth=false polygon has diagonal edge %+v -> %+v", a, b)
		}
	}
	cx, cz := build.BuildingCellCenter(build.GridCell{X: 0, Z: 0})
	if !build.PointInPoly(cx+build.BuildingModule, cz+build.BuildingModule*0.5, poly) {
		t.Fatal("farm polygon center cell is outside its boundary")
	}
	if build.PointInPoly(float32(3)*build.BuildingModule-0.05, float32(2)*build.BuildingModule-0.05, poly) {
		t.Fatal("unpainted corner cell should not be inside the farm polygon")
	}
	poly2 := build.FarmPolygonForCells(f.Cells)
	for i := range poly {
		if poly2[i] != poly[i] {
			t.Fatal("farm polygon is not deterministic")
		}
	}
}

func TestGenerateWithStructures(t *testing.T) {
	base := Generate(DefaultParams())
	bSite := findCottageSite(t, base)
	fSite := findFarmSite(t, base)

	pBuilding := DefaultParams()
	pBuilding.Sites = (&build.Sites{}).WithStructure(bSite)
	buildingOnly := Generate(pBuilding)
	cottages := findStructures(buildingOnly, build.StructureCottage)
	if len(cottages) != 1 || buildingOnly.Stats.Buildings != 1 {
		t.Fatalf("building-only cottages = %d/%d", len(cottages), buildingOnly.Stats.Buildings)
	}
	if got := cottages[0]; len(got.Cells) != len(bSite.Cells) || got.Width != 6.0 || got.Depth != 4.5 {
		t.Fatalf("irregular cottage resolved wrong: cells=%d bbox=%vx%v", len(got.Cells), got.Width, got.Depth)
	} else {
		nonAxis := false
		for i := range got.Poly {
			a, b := got.Poly[i], got.Poly[(i+1)%len(got.Poly)]
			if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
				nonAxis = true
			}
		}
		if !got.Boundary.Smooth || !nonAxis {
			t.Fatalf("cottage smooth boundary missing: opts=%+v verts=%d nonAxis=%v", got.Boundary, len(got.Poly), nonAxis)
		}
	}
	if !sameTerrainAndWater(base, buildingOnly) {
		t.Fatal("cottage overlay changed generated terrain or water layers")
	}
	bTrees, bBushes, bRocks, bFlowers, bWeeds := propsInYard(base, cottages[0])
	if bTrees+bBushes+bRocks+bFlowers+bWeeds == 0 {
		t.Log("note: chosen test yard had no natural props to filter")
	}
	assertYardRules(t, base, buildingOnly, cottages[0])
	if digestMap(buildingOnly) == digestMap(base) {
		t.Fatal("clean cottage yard did not change props or albedo")
	}
	pFarm := DefaultParams()
	pFarm.Sites = (&build.Sites{}).WithStructure(fSite)
	if pFarm.GeometryKey() != DefaultParams().GeometryKey() || pBuilding.GeometryKey() != DefaultParams().GeometryKey() {
		t.Fatal("structure overlays must not change GeometryKey")
	}

	p := DefaultParams()
	p.Sites = (&build.Sites{}).WithStructure(bSite).WithStructure(fSite)
	m := Generate(p)
	if m.Stats.Buildings != 1 || len(findStructures(m, build.StructureCottage)) != 1 {
		t.Fatalf("cottage structures = %d stats=%d", len(findStructures(m, build.StructureCottage)), m.Stats.Buildings)
	}
	farms := findStructures(m, build.StructureFarm)
	if len(farms) != 1 || m.Stats.Fields != base.Stats.Fields+1 {
		t.Fatalf("farm structures = %d fields=%d base=%d", len(farms), m.Stats.Fields, base.Stats.Fields)
	}
	farm := farms[0]
	if len(farm.Cells) != len(fSite.Cells) || len(farm.Poly) < 4 {
		t.Fatalf("site farm missing cell/polygon data: %+v", farm)
	}
	if base.Stats.Fields != 0 {
		t.Fatalf("initial map should have no auto-generated fields, got %d", base.Stats.Fields)
	}
	// The cottage yard keeps the yard rule; the farm clears every natural prop
	// inside its own polygon, leaving all other props in their original order.
	assertAllPropsCleared(t, buildingOnly, m, farm)
	if !sameTerrainAndWater(base, m) {
		t.Fatal("farm overlay changed terrain or water layers")
	}

	// Farm paints wheat into albedo and generates deterministic wheat stalks.
	fx, fz := build.BuildingCellCenter(farm.Cells[0])
	px := int((fx + WorldHalf) / WorldSize * float32(AlbedoSize))
	pz := int((fz + WorldHalf) / WorldSize * float32(AlbedoSize))
	i := (pz*AlbedoSize + px) * 4
	if base.Albedo[i] == m.Albedo[i] && base.Albedo[i+1] == m.Albedo[i+1] && base.Albedo[i+2] == m.Albedo[i+2] {
		t.Fatalf("farm did not change albedo at its cell (rgb base=%v farm=%v)", base.Albedo[i:i+3], m.Albedo[i:i+3])
	}
	wheat := m.FarmWheat(farm)
	if len(wheat) < 10 {
		t.Fatalf("only %d wheat stalks generated for the farm", len(wheat))
	}
	for _, w := range wheat {
		if !build.PointInPoly(w.Pos.X, w.Pos.Z, farm.Poly) || w.Variant >= 3 {
			t.Fatalf("invalid wheat stalk: %+v", w)
		}
	}

	m2 := Generate(p)
	if digestMap(m) != digestMap(m2) {
		t.Fatal("maps with structures are not deterministic")
	}
	prev := GeneratePreview(p)
	if len(prev.Structures) != len(m.Structures) || prev.Stats.Buildings != m.Stats.Buildings ||
		prev.Stats.Fields != m.Stats.Fields || prev.Stats.Trees != m.Stats.Trees ||
		prev.Stats.Bushes != m.Stats.Bushes || prev.Stats.Rocks != m.Stats.Rocks ||
		prev.Stats.Tufts != m.Stats.Tufts {
		t.Fatalf("preview structure layers diverge: prev=%+v full=%+v", prev.Stats, m.Stats)
	}
	if prev.AlbedoResolution() != PreviewAlbedoSize {
		t.Fatalf("preview albedo = %dpx", prev.AlbedoResolution())
	}
}

func findRoadSite(t *testing.T, m *Map) build.StructureSite {
	t.Helper()
	rel := []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0}, {X: 4, Z: 0}, {X: 5, Z: 0}}
	for r := float32(0); r < 80; r += 3 {
		for a := 0.0; a < math.Pi*2; a += math.Pi / 12 {
			anchor := build.BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cells := make([]build.GridCell, len(rel))
			for i, rc := range rel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			site, ok := build.NewStructureSite(build.StructureRoad, cells)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find a dry road strip")
	return build.StructureSite{}
}

func TestRoadPlacementAndPaint(t *testing.T) {
	base := Generate(DefaultParams())
	m := Generate(DefaultParams())
	site := findRoadSite(t, base)
	st, dirty, ok := m.PlaceStructure(site)
	if !ok || len(dirty) == 0 || st.Kind != build.StructureRoad || m.Stats.Roads != 1 {
		t.Fatalf("PlaceStructure(road) failed: ok=%v dirty=%v kind=%v roads=%d", ok, len(dirty), st.Kind, m.Stats.Roads)
	}
	m.Params.Sites = (&build.Sites{}).WithStructure(site)
	if !sameTerrainAndWater(base, m) {
		t.Fatal("road placement changed terrain or water layers")
	}
	assertAllPropsCleared(t, base, m, &st)
	if fresh := Generate(m.Params); digestMap(m) != digestMap(fresh) {
		t.Fatal("incremental road placement differs from fresh Generate")
	}
	// The middle of the first road cell must show dirt colour, while a point
	// far away keeps its original albedo.
	fx, fz := build.BuildingCellCenter(st.Cells[0])
	px := int((fx + WorldHalf) / WorldSize * float32(AlbedoSize))
	pz := int((fz + WorldHalf) / WorldSize * float32(AlbedoSize))
	i := (pz*AlbedoSize + px) * 4
	if base.Albedo[i] == m.Albedo[i] && base.Albedo[i+1] == m.Albedo[i+1] && base.Albedo[i+2] == m.Albedo[i+2] {
		t.Fatal("road did not paint dirt at its centre")
	}
	farX, farZ := fx+24, fz+24
	fpx := int((farX + WorldHalf) / WorldSize * float32(AlbedoSize))
	fpz := int((farZ + WorldHalf) / WorldSize * float32(AlbedoSize))
	fi := (fpz*AlbedoSize + fpx) * 4
	if base.Albedo[fi] != m.Albedo[fi] || base.Albedo[fi+1] != m.Albedo[fi+1] || base.Albedo[fi+2] != m.Albedo[fi+2] {
		t.Fatal("road placement changed albedo far beyond its footprint")
	}
	// Style check: within a road cell the trail should not be a solid slab —
	// worn gaps and frayed edges leave some ground untouched.
	changed, total := 0, 0
	step := float32(0.05)
	for dz := float32(-0.73); dz <= 0.73; dz += step {
		for dx := float32(-0.73); dx <= 0.73; dx += step {
			x, z := fx+dx, fz+dz
			tx := int((x + WorldHalf) / WorldSize * float32(AlbedoSize))
			tz := int((z + WorldHalf) / WorldSize * float32(AlbedoSize))
			ti := (tz*AlbedoSize + tx) * 4
			if base.Albedo[ti] != m.Albedo[ti] || base.Albedo[ti+1] != m.Albedo[ti+1] || base.Albedo[ti+2] != m.Albedo[ti+2] {
				changed++
			}
			total++
		}
	}
	if changed == 0 || changed*3 < total || changed == total {
		t.Fatalf("road paint inside a cell = %d/%d pixels (want ragged, not solid)", changed, total)
	}
	// Roads need dry ground but may cross existing roads (retraced strokes).
	if wet, ok := findWetCell(m); ok && m.CellRoadable(wet) {
		t.Fatalf("wet cell %+v reported roadable", wet)
	}
	if len(st.Cells) > 0 {
		extra := append(append([]build.GridCell(nil), site.Cells...), build.GridCell{X: site.Cells[len(site.Cells)-1].X + 1, Z: site.Cells[len(site.Cells)-1].Z})
		if retrace, ok := build.NewStructureSite(build.StructureRoad, extra); ok && m.CanPlaceStructure(retrace) {
			if _, _, ok := m.PlaceStructure(retrace); !ok {
				t.Fatal("retracing/extending a road was rejected")
			}
			m.Params.Sites = m.Params.Sites.WithStructure(retrace)
			if fresh := Generate(m.Params); digestMap(m) != digestMap(fresh) {
				t.Fatal("retraced road differs from fresh Generate")
			}
		}
	}
}

func findWetCell(m *Map) (build.GridCell, bool) {
	for z := -78; z < 78; z += 2 {
		for x := -78; x < 78; x += 2 {
			c := build.GridCell{X: x, Z: z}
			if !m.cellDry(c) {
				return c, true
			}
		}
	}
	return build.GridCell{}, false
}

func TestPlaceCottageIncremental(t *testing.T) {
	base := Generate(DefaultParams())
	m := Generate(DefaultParams())
	beforeKey := m.StructureKey(build.StructureCottage)
	site := findCottageSite(t, base)
	st, dirty, ok := m.PlaceStructure(site)
	if !ok || len(dirty) == 0 || len(findStructures(m, build.StructureCottage)) != 1 || m.Stats.Buildings != 1 {
		t.Fatalf("PlaceStructure(cottage) failed: ok=%v dirty=%v buildings=%d", ok, len(dirty), m.Stats.Buildings)
	}
	m.Params.Sites = (&build.Sites{}).WithStructure(site)
	if !sameTerrainAndWater(base, m) {
		t.Fatal("incremental cottage changed terrain or water layers")
	}
	assertYardRules(t, base, m, &st)
	if fresh := Generate(m.Params); digestMap(m) != digestMap(fresh) {
		t.Fatal("incremental clean-yard placement differs from fresh Generate")
	}
	if len(st.Cells) != len(site.Cells) || st.Width != 6 || st.Depth != 4.5 {
		t.Fatalf("resolved cottage = cells:%d bbox:%vx%v", len(st.Cells), st.Width, st.Depth)
	}
	if m.StructureKey(build.StructureCottage) == beforeKey {
		t.Fatal("cottage StructureKey did not change")
	}
	gridSite, _ := build.NewStructureSiteWithBoundary(build.StructureCottage, site.Cells, build.BoundaryOptions{Smooth: false})
	mGrid := Generate(DefaultParams())
	beforeGridKey := mGrid.StructureKey(build.StructureCottage)
	if _, _, ok := mGrid.PlaceStructure(gridSite); !ok {
		t.Fatal("grid-boundary cottage option could not be placed")
	}
	if mGrid.StructureKey(build.StructureCottage) == beforeGridKey || mGrid.StructureKey(build.StructureCottage) == m.StructureKey(build.StructureCottage) {
		t.Fatal("StructureKey does not distinguish boundary options")
	}
	if m.StructureKey(build.StructureFarm) != base.StructureKey(build.StructureFarm) {
		t.Fatal("adding a cottage must not change farm key")
	}
	if digestMap(m) == digestMap(base) {
		t.Fatal("incremental cottage placement did not change yard props or albedo")
	}
	if _, _, ok := m.PlaceStructure(site); ok {
		t.Fatal("overlapping cottage was accepted")
	}
	if m.Stats.Buildings != 1 {
		t.Fatalf("rejected cottage changed stats: %+v", m.Stats)
	}
	// Water blocks cottages now.
	if wet, ok := findWetCell(base); ok {
		if c, ok2 := build.NewStructureSite(build.StructureCottage, []build.GridCell{wet, {X: wet.X + 1, Z: wet.Z}}); ok2 {
			if base.CanPlaceStructure(c) {
				t.Fatalf("cottage over water cell %+v was accepted", wet)
			}
		}
	}
	// Disconnected cells fail connectivity.
	if disc, ok := build.NewStructureSite(build.StructureCottage, []build.GridCell{{X: 20, Z: 20}, {X: 22, Z: 20}}); ok {
		if base.CanPlaceStructure(disc) {
			t.Fatal("disconnected cottage cells were accepted")
		}
	}
}

// Inject one marker of every natural prop class both inside and outside a
// resolved cottage yard, then verify incremental placement clears only the
// inside markers and every pre-existing inside prop while preserving all
// outside props in order.
func TestYardClearsNaturalPropsInsideOnly(t *testing.T) {
	base := Generate(DefaultParams())
	site := findCottageSite(t, base)
	m := Generate(DefaultParams())
	probe := m.resolveStructure(site)
	inside := false
	var ix, iz float32
	for _, c := range site.Cells {
		x, z := build.BuildingCellCenter(c)
		if build.PointInPoly(x, z, probe.Poly) {
			ix, iz, inside = x, z, true
			break
		}
	}
	if !inside {
		t.Fatal("no cell centre inside resolved cottage yard")
	}
	ox, oz := ix+24, iz+18
	if build.PointInPoly(ox, oz, probe.Poly) {
		ox += 8
	}
	if abs32(ox) > WorldHalf-2 || abs32(oz) > WorldHalf-2 {
		ox, oz = ix-24, iz-18
	}
	if build.PointInPoly(ox, oz, probe.Poly) {
		t.Fatal("failed to place outside marker clear of yard")
	}
	insidePos := func(dx, dz float32) Vec3 { return Vec3{X: ix + dx, Y: m.HeightAt(ix+dx, iz+dz), Z: iz + dz} }
	outsidePos := Vec3{X: ox, Y: m.HeightAt(ox, oz), Z: oz}
	m.Trees = append(m.Trees,
		Tree{Pos: insidePos(0, 0), Scale: 9.1, RotY: 0.4, Kind: TreeBroadleaf, Color: [3]float32{1, 0, 0}},
		Tree{Pos: outsidePos, Scale: 9.2, RotY: 0.5, Kind: TreeConifer, Color: [3]float32{0, 1, 0}},
	)
	m.Bushes = append(m.Bushes, Bush{Pos: insidePos(0.15, 0.12), Scale: 9.3, RotY: 0.6, Color: [3]float32{1, 0, 0}}, Bush{Pos: outsidePos, Scale: 9.4, RotY: 0.7, Color: [3]float32{0, 1, 0}})
	m.Rocks = append(m.Rocks, Rock{Pos: insidePos(-0.18, 0.10), Scale: 9.5, RotY: 0.8, Variant: 1, Color: [3]float32{1, 0, 0}}, Rock{Pos: outsidePos, Scale: 9.6, RotY: 0.9, Variant: 2, Color: [3]float32{0, 1, 0}})
	for k := range 3 {
		m.Tufts = append(m.Tufts,
			Tuft{Pos: insidePos(0.10-float32(k)*0.08, -0.08+float32(k)*0.06), Scale: 9.7, RotY: 1.0 + float32(k)*0.1, Kind: uint8(k), Color: [3]float32{1, 0, 0}},
			Tuft{Pos: outsidePos, Scale: 9.8, RotY: 1.4 + float32(k)*0.1, Kind: uint8(k), Color: [3]float32{0, 1, 0}},
		)
	}
	beforeTrees := append([]Tree(nil), m.Trees...)
	beforeBushes := append([]Bush(nil), m.Bushes...)
	beforeRocks := append([]Rock(nil), m.Rocks...)
	beforeTufts := append([]Tuft(nil), m.Tufts...)
	before := &Map{Trees: beforeTrees, Bushes: beforeBushes, Rocks: beforeRocks, Tufts: beforeTufts}
	st, dirty, ok := m.PlaceStructure(site)
	if !ok || len(dirty) == 0 {
		t.Fatalf("yard placement failed: ok=%v dirty=%v", ok, len(dirty))
	}
	assertYardRules(t, before, m, &st)
	countInside := func(n int, in func(i int) bool) int {
		total := 0
		for i := 0; i < n; i++ {
			if in(i) {
				total++
			}
		}
		return total
	}
	wantTrees := countInside(len(beforeTrees), func(i int) bool {
		p := beforeTrees[i].Pos
		return build.PointInPoly(p.X, p.Z, st.Poly)
	})
	wantBushes := countInside(len(beforeBushes), func(i int) bool {
		p := beforeBushes[i].Pos
		return build.PointInPoly(p.X, p.Z, st.Poly)
	})
	wantRocks := countInside(len(beforeRocks), func(i int) bool {
		p := beforeRocks[i].Pos
		return build.PointInPoly(p.X, p.Z, st.Poly)
	})
	if len(m.Trees) != len(beforeTrees)-wantTrees || len(m.Bushes) != len(beforeBushes)-wantBushes || len(m.Rocks) != len(beforeRocks)-wantRocks {
		t.Fatalf("unexpected removals: trees %d->%d (want -%d) bushes %d->%d (want -%d) rocks %d->%d (want -%d)",
			len(beforeTrees), len(m.Trees), wantTrees, len(beforeBushes), len(m.Bushes), wantBushes, len(beforeRocks), len(m.Rocks), wantRocks)
	}
	_, _, _, bf, bw := propsInYard(before, &st)
	_, _, _, af, aw := propsInYard(m, &st)
	if bf == 0 || af != 0 || bw < 12 || aw*3 < bw || aw*3 > 2*bw {
		t.Fatalf("injected yard weeds rule failed: flowers %d->%d weeds %d->%d", bf, af, bw, aw)
	}
	if m.Trees[len(m.Trees)-1].Kind != TreeConifer || m.Trees[len(m.Trees)-1].Pos != outsidePos {
		t.Fatalf("outside tree marker was not preserved: %+v", m.Trees[len(m.Trees)-1])
	}
	outsideMarkers := 0
	for _, b := range m.Bushes {
		if b.Pos == outsidePos {
			outsideMarkers++
		}
	}
	for _, r := range m.Rocks {
		if r.Pos == outsidePos {
			outsideMarkers++
		}
	}
	for _, tf := range m.Tufts {
		if tf.Pos == outsidePos {
			outsideMarkers++
		}
	}
	if outsideMarkers != 5 {
		t.Fatalf("outside injected markers preserved = %d, want 5", outsideMarkers)
	}
}

func TestPlaceFarmIncremental(t *testing.T) {
	base := Generate(DefaultParams())
	m := Generate(DefaultParams())
	fSite := findFarmSite(t, m)
	beforeKey := m.StructureKey(build.StructureFarm)
	st, dirty, ok := m.PlaceStructure(fSite)
	if !ok || len(dirty) == 0 {
		t.Fatalf("PlaceStructure(farm) failed: ok=%v dirty=%v", ok, dirty)
	}
	farms := findStructures(m, build.StructureFarm)
	if len(farms) != 1 || m.Stats.Fields != base.Stats.Fields+1 {
		t.Fatalf("farm structures=%d fields=%d", len(farms), m.Stats.Fields)
	}
	if st.Kind != build.StructureFarm || len(st.Poly) < 4 {
		t.Fatalf("resolved farm = %+v", st)
	}
	if m.StructureKey(build.StructureFarm) == beforeKey {
		t.Fatal("farm StructureKey did not change")
	}
	if m.StructureKey(build.StructureCottage) != base.StructureKey(build.StructureCottage) {
		t.Fatal("adding a farm must not change cottage key")
	}
	m.Params.Sites = (&build.Sites{}).WithStructure(fSite)
	if !sameTerrainAndWater(base, m) {
		t.Fatal("incremental farm changed terrain or water layers")
	}
	assertAllPropsCleared(t, base, m, &st)
	if fresh := Generate(m.Params); digestMap(m) != digestMap(fresh) {
		t.Fatal("incremental farm placement differs from fresh Generate")
	}
	fx, fz := build.BuildingCellCenter(st.Cells[0])
	px := int((fx + WorldHalf) / WorldSize * float32(AlbedoSize))
	pz := int((fz + WorldHalf) / WorldSize * float32(AlbedoSize))
	i := (pz*AlbedoSize + px) * 4
	if base.Albedo[i] == m.Albedo[i] && base.Albedo[i+1] == m.Albedo[i+1] && base.Albedo[i+2] == m.Albedo[i+2] {
		t.Fatal("incremental farm did not paint albedo")
	}
	if _, _, ok := m.PlaceStructure(fSite); ok {
		t.Fatal("overlapping farm was accepted")
	}
	// Natural trees/bushes/rocks no longer block farmland; water and cottages do.
	farmableTree := false
	for _, tr := range base.Trees {
		c := build.BuildingCellAt(tr.Pos.X, tr.Pos.Z)
		x, z := build.BuildingCellCenter(c)
		if base.cellDry(c) && base.SampleGrid(base.Slope, x, z) <= 1.25 {
			if !base.CellFarmable(c) {
				t.Fatalf("dry tree cell %+v should be farmable", c)
			}
			farmableTree = true
			break
		}
	}
	if !farmableTree {
		t.Fatal("no dry tree cell found to test farmable natural ground")
	}
	if wet, ok := findWetCell(m); ok && m.CellPlaceable(wet, build.StructureFarm) {
		t.Fatalf("wet cell %+v reported farmable", wet)
	}
	bSite := findCottageSite(t, base)
	if st, _, ok := base.PlaceStructure(bSite); ok {
		if site, ok := build.NewStructureSite(build.StructureFarm, []build.GridCell{st.Cells[0], st.Cells[1]}); ok && base.CanPlaceStructure(site) {
			t.Fatal("farm over a cottage was accepted")
		}
	}
}
