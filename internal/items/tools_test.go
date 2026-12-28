package items

import (
	"bytes"
	"testing"

	"valleyhaven/internal/mesh"
)

func TestToolCatalogMatchesFrozenAssetContract(t *testing.T) {
	wantIDs := []string{
		"item-axe-crude", "item-axe-upgraded",
		"item-pickaxe-crude", "item-pickaxe-upgraded",
		"item-fishing-rod-crude", "item-fishing-rod-upgraded",
		"item-hoe-crude", "item-hoe-upgraded",
		"item-scythe-crude", "item-scythe-upgraded",
		"item-hammer-crude", "item-hammer-upgraded",
		"item-blacksmith-hammer-crude", "item-blacksmith-hammer-upgraded",
		"item-tongs-crude", "item-tongs-upgraded",
		"item-shepherd-staff-crude", "item-shepherd-staff-upgraded",
		"item-hunting-bow-crude", "item-hunting-bow-upgraded",
		"item-milking-bucket-crude", "item-milking-bucket-upgraded",
		"item-shears-crude", "item-shears-upgraded",
	}
	wantBudget := map[string]int{
		"item-axe-crude": 120, "item-axe-upgraded": 140,
		"item-pickaxe-crude": 140, "item-pickaxe-upgraded": 160,
		"item-fishing-rod-crude": 130, "item-fishing-rod-upgraded": 150,
		"item-hoe-crude": 130, "item-hoe-upgraded": 150,
		"item-scythe-crude": 140, "item-scythe-upgraded": 160,
		"item-hammer-crude": 100, "item-hammer-upgraded": 120,
		"item-blacksmith-hammer-crude": 110, "item-blacksmith-hammer-upgraded": 130,
		"item-tongs-crude": 90, "item-tongs-upgraded": 110,
		"item-shepherd-staff-crude": 90, "item-shepherd-staff-upgraded": 110,
		"item-hunting-bow-crude": 120, "item-hunting-bow-upgraded": 140,
		"item-milking-bucket-crude": 90, "item-milking-bucket-upgraded": 110,
		"item-shears-crude": 100, "item-shears-upgraded": 120,
	}
	wantIcon := map[string]string{
		"item-axe": "icon-item-axe", "item-pickaxe": "icon-item-pickaxe",
		"item-fishing-rod": "icon-item-fishing-rod", "item-hoe": "icon-item-hoe",
		"item-scythe": "icon-item-scythe", "item-hammer": "icon-item-hammer",
		"item-blacksmith-hammer": "icon-item-blacksmith-hammer", "item-tongs": "icon-item-tongs",
		"item-shepherd-staff": "icon-item-shepherd-staff", "item-hunting-bow": "icon-item-hunting-bow",
		"item-milking-bucket": "icon-item-milking-bucket", "item-shears": "icon-item-shears",
	}

	specs := Tools()
	if len(specs) != len(wantIDs) || len(specs) != 24 {
		t.Fatalf("tool catalog has %d entries, want 24", len(specs))
	}
	seenID := map[string]bool{}
	byClass := map[ToolClass]map[ToolTier]ToolSpec{}
	for i, spec := range specs {
		if spec.ID != wantIDs[i] {
			t.Fatalf("tool[%d] = %q, want %q (frozen ASSETS order)", i, spec.ID, wantIDs[i])
		}
		if seenID[spec.ID] {
			t.Fatalf("duplicate tool ID %q", spec.ID)
		}
		seenID[spec.ID] = true
		if spec.Build == nil {
			t.Fatalf("tool %q has nil builder", spec.ID)
		}
		if got, want := spec.Budget, wantBudget[spec.ID]; got != want {
			t.Fatalf("tool %q budget = %d, want %d", spec.ID, got, want)
		}
		if spec.Budget > 160 {
			t.Fatalf("tool %q budget %d exceeds the 160-triangle 0.3.1 ceiling", spec.ID, spec.Budget)
		}
		if want, ok := wantIcon["item-"+string(spec.Class)]; !ok || spec.IconKey != want {
			t.Fatalf("tool %q icon = %q, want shared %q", spec.ID, spec.IconKey, want)
		}
		if spec.Tier != ToolTierCrude && spec.Tier != ToolTierUpgraded {
			t.Fatalf("tool %q has invalid tier %q", spec.ID, spec.Tier)
		}
		// Both tiers must be distinct in geometry, not only metadata.
		first, second := spec.Build(), spec.Build()
		checkItemMesh(t, spec.ID, first)
		checkItemMesh(t, spec.ID, second)
		tris := len(first.Indices) / 3
		if tris <= 0 || tris > spec.Budget {
			t.Fatalf("tool %q triangles = %d, want 1..%d", spec.ID, tris, spec.Budget)
		}
		v1, i1 := first.Pack()
		v2, i2 := second.Pack()
		if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
			t.Fatalf("tool %q build is not byte-deterministic", spec.ID)
		}
		if _, ok := LookupTool(spec.ID); !ok {
			t.Fatalf("LookupTool(%q) not found", spec.ID)
		}
		// A later build must never reuse or mutate an earlier snapshot.
		before, beforeI := first.Pack()
		first.Vertices[0].Pos.X += 9
		third := spec.Build()
		after, afterI := third.Pack()
		if !bytes.Equal(before, after) || !bytes.Equal(beforeI, afterI) {
			t.Fatalf("tool %q build shares mutable mesh storage between calls", spec.ID)
		}
	}
	if _, ok := LookupTool("item-missing"); ok {
		t.Fatalf("LookupTool found an unknown ID")
	}
	// Each of the twelve classes ships exactly one crude and one upgraded mesh,
	// and the two tiers are geometrically different.
	classes := map[ToolClass]bool{}
	for _, spec := range specs {
		classes[spec.Class] = true
		if byClass[spec.Class] == nil {
			byClass[spec.Class] = map[ToolTier]ToolSpec{}
		}
		if _, exists := byClass[spec.Class][spec.Tier]; exists {
			t.Fatalf("class %q has duplicate %q tier", spec.Class, spec.Tier)
		}
		byClass[spec.Class][spec.Tier] = spec
	}
	if len(classes) != 12 {
		t.Fatalf("tool classes = %d, want 12", len(classes))
	}
	for class, tiers := range byClass {
		crude, okCrude := tiers[ToolTierCrude]
		upgraded, okUpgraded := tiers[ToolTierUpgraded]
		if !okCrude || !okUpgraded {
			t.Fatalf("class %q tiers = %v, want crude + upgraded", class, tiers)
		}
		cv, ci := crude.Build().Pack()
		uv, ui := upgraded.Build().Pack()
		if bytes.Equal(cv, uv) && bytes.Equal(ci, ui) {
			t.Fatalf("class %q crude and upgraded meshes are identical", class)
		}
	}
	// The 0.3.0 crude axe mesh stays the shipped 108-triangle sample asset.
	axe := Axe()
	checkItemMesh(t, "item-axe-crude", axe)
	if got := len(axe.Indices) / 3; got != 108 {
		t.Fatalf("0.3.0 crude axe triangles = %d, want 108", got)
	}
}

func TestToolGripOriginsAndWorkingDirections(t *testing.T) {
	type check struct {
		id string
		fn func(lo, hi [3]float32) bool
	}
	checks := []check{
		{"item-axe-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.45 && hi[0] > 0.2 }},
		{"item-axe-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.5 && hi[0] > 0.24 }},
		{"item-pickaxe-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.45 && hi[0] > 0.3 && lo[0] < -0.1 }},
		{"item-pickaxe-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.45 && hi[0] > 0.32 && lo[0] < -0.32 }},
		{"item-fishing-rod-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.5 && hi[1] > 1.1 && hi[0] > 0.35 }},
		{"item-fishing-rod-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.5 && hi[1] > 1.1 && hi[0] > 0.35 }},
		{"item-hoe-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.6 && hi[0] > 0.27 }},
		{"item-hoe-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.6 && hi[0] > 0.29 }},
		{"item-scythe-crude", func(lo, hi [3]float32) bool { return hi[1] > 0.65 && hi[0] > 0.6 }},
		{"item-scythe-upgraded", func(lo, hi [3]float32) bool { return hi[1] > 0.65 && hi[0] > 0.7 }},
		{"item-hammer-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.4 && hi[0] > 0.12 }},
		{"item-hammer-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.4 && hi[0] > 0.13 && lo[0] < -0.18 }},
		{"item-blacksmith-hammer-crude", func(lo, hi [3]float32) bool { return hi[1] > 0.35 && hi[0] > 0.1 && lo[0] < -0.14 }},
		{"item-blacksmith-hammer-upgraded", func(lo, hi [3]float32) bool { return hi[1] > 0.35 && hi[0] > 0.1 && lo[0] < -0.18 }},
		{"item-tongs-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.26 }},
		{"item-tongs-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.28 }},
		{"item-shepherd-staff-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.7 && hi[1] > 0.75 && hi[0] > 0.25 }},
		{"item-shepherd-staff-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.7 && hi[1] > 0.75 && hi[0] > 0.25 }},
		{"item-hunting-bow-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.5 && hi[1] > 0.5 && lo[0] < -0.12 && hi[0] < 0.05 }},
		{"item-hunting-bow-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.58 && hi[1] > 0.58 && lo[0] < -0.12 && hi[0] < 0.05 }},
		{"item-milking-bucket-crude", func(lo, hi [3]float32) bool { return hi[1] <= 0.01 && lo[1] < -0.33 && hi[0] > 0.18 }},
		{"item-milking-bucket-upgraded", func(lo, hi [3]float32) bool { return hi[1] <= 0.01 && lo[1] < -0.33 && hi[0] > 0.18 }},
		{"item-shears-crude", func(lo, hi [3]float32) bool { return lo[1] < -0.15 && hi[1] > 0.3 }},
		{"item-shears-upgraded", func(lo, hi [3]float32) bool { return lo[1] < -0.2 && hi[1] > 0.3 }},
	}
	if len(checks) != 24 {
		t.Fatalf("direction checks = %d, want 24", len(checks))
	}
	for _, tc := range checks {
		spec, ok := LookupTool(tc.id)
		if !ok {
			t.Fatalf("missing tool %q", tc.id)
		}
		var probe *mesh.PropMesh = spec.Build()
		lo, hi := bounds(probe)
		if !tc.fn(lo, hi) {
			t.Fatalf("tool %q bounds = [%v]..[%v], does not match its frozen origin/orientation contract", tc.id, lo, hi)
		}
		// A tool is a hand-sized prop: even the longest rod/staff stays below
		// a little over 2 m in its longest local axis.
		for axis := 0; axis < 3; axis++ {
			if hi[axis]-lo[axis] > 2.2 {
				t.Fatalf("tool %q axis %d extent %v exceeds 2.2 m", tc.id, axis, hi[axis]-lo[axis])
			}
		}
	}
}
