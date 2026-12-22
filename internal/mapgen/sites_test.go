package mapgen

import (
	"math"
	"testing"
)

func findFarmSite(t *testing.T, m *Map) FarmSite {
	t.Helper()
	for r := float32(0); r < 75; r += 2.5 {
		for a := 0.0; a < math.Pi*2; a += math.Pi / 12 {
			cx := r * float32(math.Cos(a))
			cz := r * float32(math.Sin(a))
			site, ok := MakeFarmSite(cx-4.0, cz-3.0, cx+4.0, cz+3.0)
			if ok && m.CanPlaceFarm(site) {
				return site
			}
		}
	}
	t.Fatal("could not find any fenced-farm spot")
	return FarmSite{}
}

func rectCells(x0, z0, w, d int) []GridCell {
	var cells []GridCell
	for z := 0; z < d; z++ {
		for x := 0; x < w; x++ {
			cells = append(cells, GridCell{X: x0 + x, Z: z0 + z})
		}
	}
	return cells
}

func TestBuildingCellsAndFarmPolygon(t *testing.T) {
	// Cell creation normalizes, dedupes and sorts; one cell is too small.
	cells := []GridCell{{1, 0}, {0, 0}, {1, 1}, {1, 0}}
	site, ok := NewBuildingSite(cells)
	if !ok {
		t.Fatal("valid 3-cell L-shape was rejected")
	}
	if len(site.Cells) != 3 || site.Seed == 0 {
		t.Fatalf("site = %+v, want 3 sorted cells with a seed", site)
	}
	want := []GridCell{{0, 0}, {1, 0}, {1, 1}}
	for i := range want {
		if site.Cells[i] != want[i] {
			t.Fatalf("normalized cells = %+v, want %+v", site.Cells, want)
		}
	}
	if _, ok := NewBuildingSite([]GridCell{{0, 0}}); ok {
		t.Fatal("single cell should be below the minimum footprint")
	}
	var tooMany []GridCell
	for i := 0; i <= BuildingMaxCells; i++ {
		tooMany = append(tooMany, GridCell{X: i, Z: 0})
	}
	if _, ok := NewBuildingSite(tooMany); ok {
		t.Fatal("footprint above the maximum cell count should be rejected")
	}
	// Nearby ground points map to the same module cell.
	if BuildingCellAt(0.2, 0.2) != BuildingCellAt(1.4, 1.4) {
		t.Fatal("points inside one module on the same side should share a cell")
	}
	if c := BuildingCellAt(4.2, -0.1); c.X != 2 || c.Z != -1 {
		t.Fatalf("BuildingCellAt(4.2,-0.1) = %+v, want (2,-1)", c)
	}

	f, ok := MakeFarmSite(-4, -3, 4, 3)
	if !ok || f.HalfW != 4 || f.HalfH != 3 {
		t.Fatalf("farm site = %+v ok=%v", f, ok)
	}
	poly := FarmPolygon(f)
	if len(poly) != 8 {
		t.Fatalf("farm polygon has %d vertices, want 8", len(poly))
	}
	for i, p := range poly {
		if abs32(p.X-f.X) > f.HalfW+1e-4 || abs32(p.Z-f.Z) > f.HalfH+1e-4 {
			t.Fatalf("polygon vertex %d %+v escapes drawn bounds %+v", i, p, f)
		}
	}
	if !pointInPoly(f.X, f.Z, poly) {
		t.Fatal("farm center is outside its own polygon")
	}
	if pointInPoly(f.X+f.HalfW-0.01, f.Z+f.HalfH-0.01, poly) {
		t.Fatal("un-cut far corner should stay outside the irregular farm polygon")
	}
	for i := range poly {
		if FarmPolygon(f)[i] != poly[i] {
			t.Fatal("farm polygon is not deterministic")
		}
	}
}

func TestGenerateWithSites(t *testing.T) {
	base := Generate(DefaultParams())
	bSite, ok := NewBuildingSite([]GridCell{{-1, -1}, {0, -1}, {-1, 0}, {0, 0}, {1, 0}})
	if !ok {
		t.Fatal("could not build irregular cottage cells")
	}
	if !base.CanPlaceBuilding(bSite) {
		t.Fatal("an in-bounds irregular building should be placeable")
	}
	fSite := findFarmSite(t, base)

	// Buildings are visual overlays: they do not change generation keys,
	// props, albedo or terrain.
	pBuilding := DefaultParams()
	pBuilding.Sites = (&Sites{}).WithBuilding(bSite)
	if pBuilding.GeometryKey() != DefaultParams().GeometryKey() {
		t.Fatal("building sites must not change GeometryKey")
	}
	buildingOnly := Generate(pBuilding)
	if len(buildingOnly.Buildings) != 1 || buildingOnly.Stats.Buildings != 1 {
		t.Fatalf("building-only map buildings = %d/%d", len(buildingOnly.Buildings), buildingOnly.Stats.Buildings)
	}
	if got := buildingOnly.Buildings[0]; len(got.Cells) != 5 || got.Width != 4.5 || got.Depth != 3.0 {
		t.Fatalf("irregular building resolved wrong: cells=%d bbox=%vx%v", len(got.Cells), got.Width, got.Depth)
	}
	if digestMap(buildingOnly) != digestMap(base) {
		t.Fatal("building overlay changed generated terrain, props or textures")
	}
	if buildingOnly.Stats.Trees != base.Stats.Trees || buildingOnly.Stats.Fields != base.Stats.Fields {
		t.Fatalf("building overlay altered stats: %+v vs %+v", buildingOnly.Stats, base.Stats)
	}

	// Farms still invalidate geometry/surface generation.
	pFarm := DefaultParams()
	pFarm.Sites = (&Sites{}).WithFarm(fSite)
	if pFarm.GeometryKey() == DefaultParams().GeometryKey() {
		t.Fatal("farm sites are not folded into GeometryKey")
	}

	sites := (&Sites{}).WithBuilding(bSite).WithFarm(fSite)
	p := DefaultParams()
	p.Sites = sites
	m := Generate(p)
	if m.Stats.Buildings != 1 || len(m.Buildings) != 1 {
		t.Fatalf("buildings = %d/%d, want one", len(m.Buildings), m.Stats.Buildings)
	}
	if m.Stats.Fields != base.Stats.Fields+1 || len(m.Fields) != len(base.Fields)+1 {
		t.Fatalf("fields = %d (base %d), want one extra farm", len(m.Fields), len(base.Fields))
	}
	b := m.Buildings[0]
	if got := m.BuildingAt(b.Pos.X, b.Pos.Z, 0); got == nil {
		t.Fatal("BuildingAt missed the placed cottage center")
	}
	if m.BuildingAt(b.Pos.X+b.Width*0.5+0.2, b.Pos.Z, 0) != nil {
		t.Fatal("BuildingAt reported a point outside the bbox")
	}
	farm := m.Fields[len(m.Fields)-1]
	if len(farm.Poly) < 8 || farm.Kind != 0 {
		t.Fatalf("site farm missing irregular wheat polygon: %+v", farm)
	}
	got := m.FieldAt(fSite.X, fSite.Z, 0)
	if got == nil || len(got.Poly) != len(farm.Poly) || got.Center != farm.Center || got.Seed != farm.Seed {
		t.Fatal("FieldAt did not find the farm polygon at its center")
	}

	// The farm clears natural props inside its polygon and adds wheat stalks;
	// a building must not clear any props inside its footprint.
	for i := range m.Trees {
		tr := &m.Trees[i]
		if pointInPoly(tr.Pos.X, tr.Pos.Z, farm.Poly) {
			t.Fatalf("tree encroaches on a farm: %+v", tr.Pos)
		}
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		if pointInPoly(rk.Pos.X, rk.Pos.Z, farm.Poly) {
			t.Fatalf("rock encroaches on a farm: %+v", rk.Pos)
		}
	}
	for i := range m.Bushes {
		bush := &m.Bushes[i]
		if pointInPoly(bush.Pos.X, bush.Pos.Z, farm.Poly) {
			t.Fatalf("bush encroaches on a farm: %+v", bush.Pos)
		}
	}
	wheat := 0
	for i := range m.Tufts {
		tf := &m.Tufts[i]
		if pointInPoly(tf.Pos.X, tf.Pos.Z, farm.Poly) {
			if tf.Kind != 2 {
				t.Fatalf("non-wheat ground cover inside farm: %+v", tf)
			}
			wheat++
		}
	}
	if wheat < 30 {
		t.Fatalf("only %d wheat stalks placed in the farm", wheat)
	}

	// The farm paints a distinct wheat patch into the albedo.
	px := int((fSite.X + WorldHalf) / WorldSize * float32(AlbedoSize))
	pz := int((fSite.Z + WorldHalf) / WorldSize * float32(AlbedoSize))
	i := (pz*AlbedoSize + px) * 4
	changed := false
	for _, basePix := range [][2]int{{i, i}, {i - 4, i}, {i + 4, i}} {
		a0, b0 := base.Albedo[basePix[0]], m.Albedo[basePix[0]]
		a1, b1 := base.Albedo[basePix[1]], m.Albedo[basePix[1]]
		if a0 != b0 || a1 != b1 {
			changed = true
		}
	}
	if !changed {
		t.Fatalf("farm did not change albedo near its center (rgb base=%v farm=%v)",
			base.Albedo[i:i+3], m.Albedo[i:i+3])
	}

	// Repeating with the same immutable Sites snapshot is deterministic.
	m2 := Generate(p)
	if digestMap(m) != digestMap(m2) {
		t.Fatal("maps with sites are not deterministic")
	}
	prev := GeneratePreview(p)
	if len(prev.Buildings) != len(m.Buildings) || len(prev.Fields) != len(m.Fields) ||
		prev.Stats.Buildings != m.Stats.Buildings || prev.Stats.Fields != m.Stats.Fields {
		t.Fatalf("preview site layers diverge: prev=%+v full=%+v", prev.Stats, m.Stats)
	}
	if prev.AlbedoResolution() != PreviewAlbedoSize {
		t.Fatalf("preview albedo = %dpx", prev.AlbedoResolution())
	}
}

func TestPlaceBuildingIsIncrementalOverlay(t *testing.T) {
	base := Generate(DefaultParams())
	m := Generate(DefaultParams())
	beforeKey := m.BuildingKey()
	site, ok := NewBuildingSite(rectCells(0, 0, 4, 3))
	if !ok {
		t.Fatal("NewBuildingSite(4x3) failed")
	}
	b, ok := m.PlaceBuilding(site)
	if !ok || len(m.Buildings) != 1 || m.Stats.Buildings != 1 {
		t.Fatalf("PlaceBuilding failed: ok=%v buildings=%d stats=%+v", ok, len(m.Buildings), m.Stats)
	}
	if len(b.Cells) != 12 || b.Width != 6 || b.Depth != 4.5 {
		t.Fatalf("resolved building = cells:%d bbox:%vx%v", len(b.Cells), b.Width, b.Depth)
	}
	if m.BuildingKey() == beforeKey {
		t.Fatal("BuildingKey did not change after adding a building")
	}
	// Only the overlay slice changed; terrain/props/albedo/water stay identical.
	if digestMap(m) != digestMap(base) {
		t.Fatal("incremental PlaceBuilding changed generated map layers")
	}
	// Overlapping another building is rejected; non-overlapping irregular
	// additions are accepted and share no cells.
	if _, ok := m.PlaceBuilding(site); ok {
		t.Fatal("overlapping building was accepted")
	}
	if m.Stats.Buildings != 1 {
		t.Fatalf("rejected building changed stats: %+v", m.Stats)
	}
	adj, _ := NewBuildingSite([]GridCell{{4, 0}, {5, 0}, {5, 1}})
	if _, ok := m.PlaceBuilding(adj); !ok {
		t.Fatal("adjacent irregular non-overlapping building was rejected")
	}
	if m.Stats.Buildings != 2 {
		t.Fatalf("adjacent building stats = %+v, want 2", m.Stats)
	}
	// Disconnected cells fail the connectivity check.
	disc, ok := NewBuildingSite([]GridCell{{20, 20}, {22, 20}})
	if !ok {
		t.Fatal("site with 2 cells should still construct")
	}
	if base.CanPlaceBuilding(disc) {
		t.Fatal("disconnected cells should not form a building")
	}
	// Trees, trails, fields and water never block a building now: a site over
	// the first generated crop field is accepted.
	if len(base.Fields) > 0 {
		center := base.Fields[0].Center
		c := BuildingCellAt(center.X, center.Z)
		overField, _ := NewBuildingSite([]GridCell{c, {X: c.X + 1, Z: c.Z}})
		if !base.CanPlaceBuilding(overField) {
			t.Fatal("building over a crop field should be allowed")
		}
	}
}
