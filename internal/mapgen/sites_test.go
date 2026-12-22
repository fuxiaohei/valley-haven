package mapgen

import (
	"math"
	"testing"
)

func findCottageSite(t *testing.T, m *Map) StructureSite {
	t.Helper()
	rel := []GridCell{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {0, 1}, {0, 2}}
	for r := float32(0); r < 80; r += 3 {
		for a := 0.0; a < math.Pi*2; a += math.Pi / 12 {
			anchor := BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cells := make([]GridCell, len(rel))
			for i, rc := range rel {
				cells[i] = GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			site, ok := NewStructureSite(StructureCottage, cells)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find dry irregular cottage spot")
	return StructureSite{}
}

func findFarmSite(t *testing.T, m *Map) StructureSite {
	t.Helper()
	rel := []GridCell{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {1, 1}}
	for r := float32(0); r < 80; r += 3 {
		for a := 0.0; a < math.Pi*2; a += math.Pi / 12 {
			anchor := BuildingCellAt(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			cells := make([]GridCell, len(rel))
			for i, rc := range rel {
				cells[i] = GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			site, ok := NewStructureSite(StructureFarm, cells)
			if ok && m.CanPlaceStructure(site) {
				return site
			}
		}
	}
	t.Fatal("could not find any farmable spot")
	return StructureSite{}
}

func findStructures(m *Map, kind StructureKind) []*Structure {
	var out []*Structure
	for i := range m.Structures {
		if m.Structures[i].Kind == kind {
			out = append(out, &m.Structures[i])
		}
	}
	return out
}

func TestStructureGridAndFarmPolygon(t *testing.T) {
	cells := []GridCell{{1, 0}, {0, 0}, {1, 1}, {1, 0}}
	site, ok := NewStructureSite(StructureCottage, cells)
	if !ok || site.Kind != StructureCottage || len(site.Cells) != 3 || site.Seed == 0 {
		t.Fatalf("cottage site = %+v ok=%v, want 3 sorted cells", site, ok)
	}
	want := []GridCell{{0, 0}, {1, 0}, {1, 1}}
	for i := range want {
		if site.Cells[i] != want[i] {
			t.Fatalf("normalized cells = %+v, want %+v", site.Cells, want)
		}
	}
	if _, ok := NewStructureSite(StructureCottage, []GridCell{{0, 0}}); ok {
		t.Fatal("single cell should be below the minimum cottage footprint")
	}
	var tooMany []GridCell
	for i := 0; i <= CottageMaxCells; i++ {
		tooMany = append(tooMany, GridCell{X: i, Z: 0})
	}
	if _, ok := NewStructureSite(StructureCottage, tooMany); ok {
		t.Fatal("footprint above the maximum cottage cell count should be rejected")
	}
	if BuildingCellAt(0.2, 0.2) != BuildingCellAt(1.4, 1.4) {
		t.Fatal("points inside one module on the same side should share a cell")
	}
	if c := BuildingCellAt(4.2, -0.1); c.X != 2 || c.Z != -1 {
		t.Fatalf("BuildingCellAt(4.2,-0.1) = %+v, want (2,-1)", c)
	}

	fCells := []GridCell{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {1, 1}, {1, 1}}
	f, ok := NewStructureSite(StructureFarm, fCells)
	if !ok || f.Kind != StructureFarm || len(f.Cells) != 5 || f.Seed == 0 {
		t.Fatalf("farm site = %+v ok=%v, want 5 unique cells", f, ok)
	}
	if f.Seed == site.Seed {
		t.Fatal("cottage and farm seeds should incorporate kind")
	}
	if _, ok := NewStructureSite(StructureFarm, []GridCell{{0, 0}}); ok {
		t.Fatal("single cell farm should be rejected")
	}
	poly := FarmPolygonForCells(f.Cells)
	if len(poly) < 4 {
		t.Fatalf("farm polygon has %d vertices, want >= 4", len(poly))
	}
	minX, minZ, maxX, maxZ := polyBounds(poly)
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
	gridPoly := StructurePolygonForCells(f.Cells, BoundaryOptions{Smooth: false})
	for i := range gridPoly {
		a, b := gridPoly[i], gridPoly[(i+1)%len(gridPoly)]
		if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
			t.Fatalf("Smooth=false polygon has diagonal edge %+v -> %+v", a, b)
		}
	}
	gridSite, ok := NewStructureSiteWithBoundary(StructureCottage, []GridCell{{0, 0}, {1, 0}, {0, 1}}, BoundaryOptions{Smooth: false})
	if !ok || gridSite.Boundary.Smooth {
		t.Fatalf("explicit Smooth=false option not preserved: %+v", gridSite)
	}
	smoothSite, _ := NewStructureSite(StructureCottage, []GridCell{{0, 0}, {1, 0}, {0, 1}})
	if !smoothSite.Boundary.Smooth || smoothSite.Boundary == gridSite.Boundary {
		t.Fatalf("default smooth boundary not enabled: %+v", smoothSite)
	}
	cotGridPoly := StructurePolygonForCells(gridSite.Cells, gridSite.Boundary)
	for i := range cotGridPoly {
		a, b := cotGridPoly[i], cotGridPoly[(i+1)%len(cotGridPoly)]
		if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
			t.Fatalf("cottage Smooth=false polygon has diagonal edge %+v -> %+v", a, b)
		}
	}
	cx, cz := BuildingCellCenter(GridCell{X: 0, Z: 0})
	if !pointInPoly(cx+BuildingModule, cz+BuildingModule*0.5, poly) {
		t.Fatal("farm polygon center cell is outside its boundary")
	}
	if pointInPoly(float32(3)*BuildingModule-0.05, float32(2)*BuildingModule-0.05, poly) {
		t.Fatal("unpainted corner cell should not be inside the farm polygon")
	}
	poly2 := FarmPolygonForCells(f.Cells)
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
	pBuilding.Sites = (&Sites{}).WithStructure(bSite)
	buildingOnly := Generate(pBuilding)
	cottages := findStructures(buildingOnly, StructureCottage)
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
	if digestMap(buildingOnly) != digestMap(base) {
		t.Fatal("cottage overlay changed generated terrain, props or textures")
	}
	pFarm := DefaultParams()
	pFarm.Sites = (&Sites{}).WithStructure(fSite)
	if pFarm.GeometryKey() != DefaultParams().GeometryKey() || pBuilding.GeometryKey() != DefaultParams().GeometryKey() {
		t.Fatal("structure overlays must not change GeometryKey")
	}

	p := DefaultParams()
	p.Sites = (&Sites{}).WithStructure(bSite).WithStructure(fSite)
	m := Generate(p)
	if m.Stats.Buildings != 1 || len(findStructures(m, StructureCottage)) != 1 {
		t.Fatalf("cottage structures = %d stats=%d", len(findStructures(m, StructureCottage)), m.Stats.Buildings)
	}
	farms := findStructures(m, StructureFarm)
	if len(farms) != 1 || m.Stats.Fields != base.Stats.Fields+1 {
		t.Fatalf("farm structures = %d fields=%d base=%d", len(farms), m.Stats.Fields, base.Stats.Fields)
	}
	farm := farms[0]
	if len(farm.Cells) != len(fSite.Cells) || len(farm.Poly) < 4 {
		t.Fatalf("site farm missing cell/polygon data: %+v", farm)
	}
	// Natural fields list stays natural-only; farm overlays live in Structures.
	if len(m.Fields) != len(base.Fields) {
		t.Fatalf("natural fields changed from %d to %d", len(base.Fields), len(m.Fields))
	}
	if m.FieldAt(farm.Pos.X, farm.Pos.Z, 0) != nil {
		t.Fatal("FieldAt should only see natural fields, not farm overlays")
	}

	// Structure overlays never reshuffle or remove natural props.
	if m.Stats.Trees != base.Stats.Trees || m.Stats.Rocks != base.Stats.Rocks ||
		m.Stats.Bushes != base.Stats.Bushes || m.Stats.Tufts != base.Stats.Tufts {
		t.Fatalf("structure overlays reshuffled natural props: base=%+v map=%+v", base.Stats, m.Stats)
	}
	for i := range base.Trees {
		if m.Trees[i] != base.Trees[i] {
			t.Fatalf("tree %d moved after generating structure overlays", i)
		}
	}

	// Farm paints wheat into albedo and generates deterministic wheat stalks.
	fx, fz := BuildingCellCenter(farm.Cells[0])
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
		if !pointInPoly(w.Pos.X, w.Pos.Z, farm.Poly) || w.Kind != 2 {
			t.Fatalf("invalid wheat stalk: %+v", w)
		}
	}

	m2 := Generate(p)
	if digestMap(m) != digestMap(m2) {
		t.Fatal("maps with structures are not deterministic")
	}
	prev := GeneratePreview(p)
	if len(prev.Structures) != len(m.Structures) || prev.Stats.Buildings != m.Stats.Buildings ||
		prev.Stats.Fields != m.Stats.Fields {
		t.Fatalf("preview structure layers diverge: prev=%+v full=%+v", prev.Stats, m.Stats)
	}
	if prev.AlbedoResolution() != PreviewAlbedoSize {
		t.Fatalf("preview albedo = %dpx", prev.AlbedoResolution())
	}
}

func findWetCell(m *Map) (GridCell, bool) {
	for z := -78; z < 78; z += 2 {
		for x := -78; x < 78; x += 2 {
			c := GridCell{X: x, Z: z}
			if !m.cellDry(c) {
				return c, true
			}
		}
	}
	return GridCell{}, false
}

func TestPlaceCottageIncremental(t *testing.T) {
	base := Generate(DefaultParams())
	m := Generate(DefaultParams())
	beforeKey := m.StructureKey(StructureCottage)
	site := findCottageSite(t, base)
	st, dirty, ok := m.PlaceStructure(site)
	if !ok || len(dirty) != 0 || len(findStructures(m, StructureCottage)) != 1 || m.Stats.Buildings != 1 {
		t.Fatalf("PlaceStructure(cottage) failed: ok=%v dirty=%v buildings=%d", ok, len(dirty), m.Stats.Buildings)
	}
	if len(st.Cells) != len(site.Cells) || st.Width != 6 || st.Depth != 4.5 {
		t.Fatalf("resolved cottage = cells:%d bbox:%vx%v", len(st.Cells), st.Width, st.Depth)
	}
	if m.StructureKey(StructureCottage) == beforeKey {
		t.Fatal("cottage StructureKey did not change")
	}
	gridSite, _ := NewStructureSiteWithBoundary(StructureCottage, site.Cells, BoundaryOptions{Smooth: false})
	mGrid := Generate(DefaultParams())
	beforeGridKey := mGrid.StructureKey(StructureCottage)
	if _, _, ok := mGrid.PlaceStructure(gridSite); !ok {
		t.Fatal("grid-boundary cottage option could not be placed")
	}
	if mGrid.StructureKey(StructureCottage) == beforeGridKey || mGrid.StructureKey(StructureCottage) == m.StructureKey(StructureCottage) {
		t.Fatal("StructureKey does not distinguish boundary options")
	}
	if m.StructureKey(StructureFarm) != base.StructureKey(StructureFarm) {
		t.Fatal("adding a cottage must not change farm key")
	}
	if digestMap(m) != digestMap(base) {
		t.Fatal("incremental cottage placement changed generated map layers")
	}
	if _, _, ok := m.PlaceStructure(site); ok {
		t.Fatal("overlapping cottage was accepted")
	}
	if m.Stats.Buildings != 1 {
		t.Fatalf("rejected cottage changed stats: %+v", m.Stats)
	}
	// Water blocks cottages now.
	if wet, ok := findWetCell(base); ok {
		if c, ok2 := NewStructureSite(StructureCottage, []GridCell{wet, {X: wet.X + 1, Z: wet.Z}}); ok2 {
			if base.CanPlaceStructure(c) {
				t.Fatalf("cottage over water cell %+v was accepted", wet)
			}
		}
	}
	// Disconnected cells fail connectivity.
	if disc, ok := NewStructureSite(StructureCottage, []GridCell{{20, 20}, {22, 20}}); ok {
		if base.CanPlaceStructure(disc) {
			t.Fatal("disconnected cottage cells were accepted")
		}
	}
}

func TestPlaceFarmIncremental(t *testing.T) {
	base := Generate(DefaultParams())
	m := Generate(DefaultParams())
	fSite := findFarmSite(t, m)
	beforeKey := m.StructureKey(StructureFarm)
	st, dirty, ok := m.PlaceStructure(fSite)
	if !ok || len(dirty) == 0 {
		t.Fatalf("PlaceStructure(farm) failed: ok=%v dirty=%v", ok, dirty)
	}
	farms := findStructures(m, StructureFarm)
	if len(farms) != 1 || m.Stats.Fields != base.Stats.Fields+1 || len(m.Fields) != len(base.Fields) {
		t.Fatalf("farm structures=%d fields=%d naturalFields=%d", len(farms), m.Stats.Fields, len(m.Fields))
	}
	if st.Kind != StructureFarm || len(st.Poly) < 4 {
		t.Fatalf("resolved farm = %+v", st)
	}
	if m.StructureKey(StructureFarm) == beforeKey {
		t.Fatal("farm StructureKey did not change")
	}
	if m.StructureKey(StructureCottage) != base.StructureKey(StructureCottage) {
		t.Fatal("adding a farm must not change cottage key")
	}
	if m.Stats.Trees != base.Stats.Trees || m.Stats.Rocks != base.Stats.Rocks ||
		m.Stats.Bushes != base.Stats.Bushes || m.Stats.Tufts != base.Stats.Tufts {
		t.Fatalf("incremental farm reshuffled props: base=%+v map=%+v", base.Stats, m.Stats)
	}
	for i := range base.Trees {
		if m.Trees[i] != base.Trees[i] {
			t.Fatalf("tree %d moved after farm placement", i)
		}
	}
	fx, fz := BuildingCellCenter(st.Cells[0])
	px := int((fx + WorldHalf) / WorldSize * float32(AlbedoSize))
	pz := int((fz + WorldHalf) / WorldSize * float32(AlbedoSize))
	i := (pz*AlbedoSize + px) * 4
	if base.Albedo[i] == m.Albedo[i] && base.Albedo[i+1] == m.Albedo[i+1] && base.Albedo[i+2] == m.Albedo[i+2] {
		t.Fatal("incremental farm did not paint albedo")
	}
	if _, _, ok := m.PlaceStructure(fSite); ok {
		t.Fatal("overlapping farm was accepted")
	}
	// Trees, water and cottages block farmland.
	if len(m.Trees) > 0 {
		tc := BuildingCellAt(m.Trees[0].Pos.X, m.Trees[0].Pos.Z)
		if site, ok := NewStructureSite(StructureFarm, []GridCell{tc, {X: tc.X + 1, Z: tc.Z}}); ok && m.CanPlaceStructure(site) {
			t.Fatal("farm over a tree was accepted")
		}
		if m.CellPlaceable(tc, StructureFarm) {
			t.Fatal("tree cell reported farmable")
		}
	}
	if wet, ok := findWetCell(m); ok && m.CellPlaceable(wet, StructureFarm) {
		t.Fatalf("wet cell %+v reported farmable", wet)
	}
	bSite := findCottageSite(t, base)
	if st, _, ok := base.PlaceStructure(bSite); ok {
		if site, ok := NewStructureSite(StructureFarm, []GridCell{st.Cells[0], st.Cells[1]}); ok && base.CanPlaceStructure(site) {
			t.Fatal("farm over a cottage was accepted")
		}
	}
}
