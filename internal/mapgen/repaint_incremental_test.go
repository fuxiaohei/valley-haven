package mapgen

import (
	"testing"
	"valleyhaven/internal/build"
)

// TestSequentialPlacementsMatchFreshGeneration chains cottage, farm and road
// placements through the Phase 6 sub-rect albedo repaint path and checks the
// live map stays byte-identical to a fresh generation (including every yard,
// farm, road, gate seam and remaining tuft shadow pixel).
func TestSequentialPlacementsMatchFreshGeneration(t *testing.T) {
	m := Generate(DefaultParams())
	place := func(site build.StructureSite) {
		t.Helper()
		if _, _, ok := m.PlaceStructure(site); !ok {
			t.Fatal("placement was rejected")
		}
		m.Params.Sites = m.Params.Sites.WithStructure(site)
	}
	place(findCottageSite(t, m))
	place(findFarmSite(t, m))
	for i := 0; i < 6; i++ {
		place(findRoadSite(t, m))
	}
	if len(m.Structures) != 8 {
		t.Fatalf("structures = %d, want 8", len(m.Structures))
	}
	fresh := Generate(m.Params)
	if digestMap(m) != digestMap(fresh) {
		t.Fatal("sequential incremental repaint differs from fresh Generate")
	}
}
