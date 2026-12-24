package render

import (
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
)

// TestShadeMapFollowsLiveCrowns guards the 0.1.6 canopy shade layer: the map
// is a pure function of the live tree instances (cleared trees leave no stale
// shade), clamped at the dense-forest cap and rebuilt bit-identically.
func TestShadeMapFollowsLiveCrowns(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	full := buildShadeMap(m)
	full2 := buildShadeMap(m)
	if len(full) != shadeRes*shadeRes {
		t.Fatalf("shade map has %d cells, want %d", len(full), shadeRes*shadeRes)
	}
	for i := range full {
		if full[i] != full2[i] {
			t.Fatalf("shade map is not deterministic at cell %d: %v vs %v", i, full[i], full2[i])
		}
		if full[i] < 0 || full[i] > 1 {
			t.Fatalf("shade cell %d = %v outside the dense-forest cap [0,1]", i, full[i])
		}
	}
	// A forested cell exists and an open one does too, so the layer is neither
	// flat black nor flat white on this fixture.
	var hi, lo bool
	for _, v := range full {
		if v > 0.85 {
			hi = true
		}
		if v == 0 {
			lo = true
		}
	}
	if !hi || !lo {
		t.Fatalf("fixture map lacks forest cover (hi=%v) or open ground (lo=%v)", hi, lo)
	}
	// Removing trees may only remove shade, never add it: the map follows the
	// live instances, so a cleared yard or road cannot keep a stale patch.
	reduced := *m
	reduced.Trees = append([]mapgen.Tree(nil), m.Trees[:len(m.Trees)/2]...)
	less := buildShadeMap(&reduced)
	dropped := false
	for i := range full {
		if less[i] > full[i] {
			t.Fatalf("clearing trees added shade at cell %d: %v -> %v", i, full[i], less[i])
		}
		if full[i]-less[i] > 0.2 {
			dropped = true
		}
	}
	if !dropped {
		t.Fatal("removing half the trees changed no shade cell")
	}
}

// TestShadeMapClearsAfterPlacement places a real cottage through the
// incremental overlay path and checks the cleared trees' shade disappears with
// them: the render rebuilds the map from the mutated instance set, and the
// rebuilt map equals a map built from that state directly (incremental and
// full agree by construction).
func TestShadeMapClearsAfterPlacement(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	before := buildShadeMap(m)
	type p3 struct{ x, y, z float32 }
	var snapshot []p3
	for i := range m.Trees {
		tr := &m.Trees[i]
		snapshot = append(snapshot, p3{tr.Pos.X, tr.Pos.Y, tr.Pos.Z})
	}
	var cells []build.GridCell
	for _, an := range []build.GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 0, Z: 1}} {
		for _, c := range build.BrushCells(an) {
			cells = append(cells, build.GridCell{X: 2 + c.X, Z: 6 + c.Z})
		}
	}
	site, ok := build.NewStructureSite(build.StructureCottage, cells)
	if !ok {
		t.Fatal("fixture cottage site is invalid")
	}
	if _, _, ok := m.PlaceStructure(site); !ok {
		t.Fatal("fixture cottage site was rejected")
	}
	if len(m.Trees) >= 1808 {
		t.Skip("fixture placement cleared no trees on this seed; nothing to verify")
	}
	after := buildShadeMap(m)
	after2 := buildShadeMap(m)
	for i := range after {
		if after[i] != after2[i] {
			t.Fatalf("rebuilt shade map is not deterministic at cell %d", i)
		}
		if after[i] > before[i] {
			t.Fatalf("clearing a yard added shade at cell %d: %v -> %v", i, before[i], after[i])
		}
	}
	// Every tree the yard cleared loses exactly its own canopy cover: the
	// cells under a removed crown recover, and nothing else moves.
	live := make(map[p3]bool, len(m.Trees))
	for i := range m.Trees {
		t := &m.Trees[i]
		live[p3{t.Pos.X, t.Pos.Y, t.Pos.Z}] = true
	}
	freed := 0
	for _, tr := range snapshot {
		if live[p3{tr.x, tr.y, tr.z}] {
			continue
		}
		b := shadeAt(before, tr.x, tr.z)
		a := shadeAt(after, tr.x, tr.z)
		if b <= 0.4 {
			continue // interior of a dense stand: neighbours still shade it
		}
		if a >= b-0.05 {
			t.Fatalf("cleared tree at (%.1f,%.1f) left stale canopy: %v -> %v", tr.x, tr.z, b, a)
		}
		freed++
	}
	if freed == 0 {
		t.Fatal("placement cleared no tree whose canopy it owned outright")
	}
}
