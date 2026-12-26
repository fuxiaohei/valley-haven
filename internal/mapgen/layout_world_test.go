package mapgen

import (
	"testing"

	"valleyhaven/internal/build"
)

// findOuterRect scans the expanded world outside the legacy ±120 m map for a
// dry connected rectangle of cells accepted by the placement rule.
func findOuterRect(t *testing.T, m *Map, kind build.StructureKind, wantW, wantH int, outer bool) []build.GridCell {
	t.Helper()
	const mod = build.BuildingModule
	cellOK := func(c build.GridCell) bool {
		if kind == build.StructureCottage {
			return m.CellBuildable(c)
		}
		if kind == build.StructureFarm {
			return m.CellFarmable(c)
		}
		return m.CellRoadable(c)
	}
	for z := int(-240/mod) + 4; z < int(240/mod)-wantH-4; z += 2 {
		for x := int(-240/mod) + 4; x < int(240/mod)-wantW-4; x += 2 {
			cx := (float32(x) + float32(wantW)*0.5) * mod
			cz := (float32(z) + float32(wantH)*0.5) * mod
			if outer && abs32(cx) <= 125 && abs32(cz) <= 125 {
				continue
			}
			cells := make([]build.GridCell, 0, wantW*wantH)
			ok := true
			for dz := 0; dz < wantH && ok; dz++ {
				for dx := 0; dx < wantW; dx++ {
					c := build.GridCell{X: x + dx, Z: z + dz}
					if !cellOK(c) {
						ok = false
						break
					}
					cells = append(cells, c)
				}
			}
			if !ok {
				continue
			}
			if _, valid := build.NewStructureSite(kind, cells); valid {
				return cells
			}
		}
	}
	t.Fatalf("no %s rectangle %dx%d found in %+v map", kind, wantW, wantH, m.Params.Layout())
	return nil
}

func TestExpandedLayoutPlacesStructuresBeyondLegacyBounds(t *testing.T) {
	p := NewWorldParams()
	p.Seed = 427
	m := GeneratePreview(p)

	// Natural props must populate the newly added area beyond the old ±120 m.
	var outerTrees, outerTufts, outerRocks int
	for _, tr := range m.Trees {
		if abs32(tr.Pos.X) > 120 || abs32(tr.Pos.Z) > 120 {
			outerTrees++
		}
	}
	for _, tu := range m.Tufts {
		if abs32(tu.Pos.X) > 120 || abs32(tu.Pos.Z) > 120 {
			outerTufts++
		}
	}
	for _, r := range m.Rocks {
		if abs32(r.Pos.X) > 120 || abs32(r.Pos.Z) > 120 {
			outerRocks++
		}
	}
	if outerTrees == 0 || outerTufts == 0 || outerRocks == 0 {
		t.Fatalf("expanded area props missing: trees=%d tufts=%d rocks=%d", outerTrees, outerTufts, outerRocks)
	}

	const mod = build.BuildingModule
	var sites []build.StructureSite
	place := func(kind build.StructureKind, cells []build.GridCell) {
		site, ok := build.NewStructureSite(kind, cells)
		if !ok {
			t.Fatalf("invalid %s site", kind)
		}
		if _, _, placed := m.PlaceStructure(site); !placed {
			t.Fatalf("failed to place %s beyond legacy bounds", kind)
		}
		sites = append(sites, site)
	}
	cottageCells := findOuterRect(t, m, build.StructureCottage, 2, 2, true)
	place(build.StructureCottage, cottageCells)
	farmCells := findOuterRect(t, m, build.StructureFarm, 3, 2, true)
	place(build.StructureFarm, farmCells)
	// A road crossing the old x=120 m boundary: pick a dry strip around it.
	var roadCells []build.GridCell
	for z := int(-216/mod) + 3; z < int(216/mod)-3 && len(roadCells) == 0; z++ {
		var cells []build.GridCell
		for x := int(108/mod) - 1; x <= int(132/mod)+1; x++ {
			c := build.GridCell{X: x, Z: z}
			if !m.CellRoadable(c) {
				cells = nil
				break
			}
			cells = append(cells, c)
		}
		if len(cells) > 0 {
			roadCells = cells
		}
	}
	if len(roadCells) == 0 {
		t.Fatal("no road strip crossing legacy x=120 boundary found")
	}
	place(build.StructureRoad, roadCells)
	// The road must actually span the old boundary x=120.
	road := m.Structures[len(m.Structures)-1]
	var minRX, maxRX float32 = 1e9, -1e9
	for _, c := range road.Cells {
		x := (float32(c.X) + 0.5) * mod
		minRX = min(minRX, x)
		maxRX = max(maxRX, x)
	}
	if !(minRX < 120 && maxRX > 120) {
		t.Fatalf("road did not cross legacy x=120: %.2f..%.2f", minRX, maxRX)
	}
	// Incremental placement must match a fresh generation carrying the same
	// sites byte-for-byte (including props, doors and painted albedo).
	pSites := p
	pSites.Sites = &build.Sites{Structures: sites}
	fresh := GeneratePreview(pSites)
	if digestMap(m) != digestMap(fresh) {
		t.Fatal("incremental placement outside legacy bounds differs from fresh generation")
	}
	if len(fresh.Structures) != 3 {
		t.Fatalf("fresh map structures = %d, want 3", len(fresh.Structures))
	}
}

func TestLayoutKeySeparatesLegacyAndExpandedMaps(t *testing.T) {
	a := NewWorldParams()
	b := NewWorldParams()
	b.Seed = a.Seed + 1
	if a.GeometryKey() == b.GeometryKey() {
		t.Fatal("seed change did not alter geometry key")
	}
	legacy := DefaultParams()
	legacy.Seed = a.Seed
	legacy.ForestDensity = a.ForestDensity
	if a.GeometryKey() == legacy.GeometryKey() || a.SurfaceKey() == legacy.SurfaceKey() {
		t.Fatal("480 layout shares geometry/surface keys with legacy layout")
	}
	c := a
	c.LayoutVersion = LayoutLegacy
	if c.GeometryKey() != legacy.GeometryKey() {
		t.Fatal("layout version not included in geometry key")
	}
	if a.PropKey() == legacy.PropKey() {
		t.Fatal("480 layout shares prop key with legacy layout")
	}
}
