package items

import (
	"bytes"
	"math"
	"testing"
)

func TestItemCatalogMatchesFrozenAssetContract(t *testing.T) {
	wantIDs := []string{
		"item-stick", "item-log", "item-plank", "item-stone", "item-brick", "item-lime", "item-charcoal",
		"item-berries", "item-mushroom", "item-herb", "item-fish", "item-game", "item-wheat",
		"item-vegetable", "item-fruit", "item-grapes",
		"item-flour", "item-bread", "item-meal", "item-honey", "item-egg", "item-milk", "item-meat", "item-ale", "item-wine",
		"item-wool", "item-leather", "item-cloth", "item-clothes",
	}
	wantBudget := map[string]int{
		"item-stick": 50, "item-log": 160, "item-plank": 110, "item-stone": 60, "item-brick": 70, "item-lime": 120, "item-charcoal": 100,
		"item-berries": 80, "item-mushroom": 70, "item-herb": 80, "item-fish": 110, "item-game": 150, "item-wheat": 90,
		"item-vegetable": 100, "item-fruit": 100, "item-grapes": 100,
		"item-flour": 110, "item-bread": 90, "item-meal": 170, "item-honey": 90, "item-egg": 60, "item-milk": 110,
		"item-meat": 110, "item-ale": 110, "item-wine": 130,
		"item-wool": 90, "item-leather": 100, "item-cloth": 110, "item-clothes": 140,
	}
	wantGroup := map[string]ItemGroup{
		"item-stick": ItemGroupRaw, "item-log": ItemGroupRaw, "item-plank": ItemGroupRaw, "item-stone": ItemGroupRaw,
		"item-brick": ItemGroupRaw, "item-lime": ItemGroupRaw, "item-charcoal": ItemGroupRaw,
		"item-berries": ItemGroupFarm, "item-mushroom": ItemGroupFarm, "item-herb": ItemGroupFarm, "item-fish": ItemGroupFarm,
		"item-game": ItemGroupFarm, "item-wheat": ItemGroupFarm, "item-vegetable": ItemGroupFarm, "item-fruit": ItemGroupFarm,
		"item-grapes": ItemGroupFarm,
		"item-flour":  ItemGroupFood, "item-bread": ItemGroupFood, "item-meal": ItemGroupFood, "item-honey": ItemGroupFood,
		"item-egg": ItemGroupFood, "item-milk": ItemGroupFood, "item-meat": ItemGroupFood, "item-ale": ItemGroupFood,
		"item-wine": ItemGroupFood,
		"item-wool": ItemGroupTextile, "item-leather": ItemGroupTextile, "item-cloth": ItemGroupTextile, "item-clothes": ItemGroupTextile,
	}

	specs := Items()
	if len(specs) != 29 || len(specs) != len(wantIDs) {
		t.Fatalf("item catalog has %d entries, want 29", len(specs))
	}
	seen := map[string]bool{}
	groupCount := map[ItemGroup]int{}
	for i, spec := range specs {
		if spec.ID != wantIDs[i] {
			t.Fatalf("item[%d] = %q, want %q (frozen ASSETS order)", i, spec.ID, wantIDs[i])
		}
		if seen[spec.ID] {
			t.Fatalf("duplicate item ID %q", spec.ID)
		}
		seen[spec.ID] = true
		if spec.Build == nil {
			t.Fatalf("item %q has nil builder", spec.ID)
		}
		if got, want := spec.Budget, wantBudget[spec.ID]; got != want {
			t.Fatalf("item %q budget = %d, want %d", spec.ID, got, want)
		}
		if got, want := spec.Group, wantGroup[spec.ID]; got != want {
			t.Fatalf("item %q group = %q, want %q", spec.ID, got, want)
		}
		groupCount[spec.Group]++
		if spec.IconKey != "icon-"+spec.ID {
			t.Fatalf("item %q icon = %q, want %q", spec.ID, spec.IconKey, "icon-"+spec.ID)
		}
		switch spec.Origin {
		case ItemOriginCenter, ItemOriginBottom:
			if spec.Height < 0 {
				t.Fatalf("item %q has negative base height %v", spec.ID, spec.Height)
			}
		case ItemOriginGroundCenter:
			if spec.ID != "item-log" {
				t.Fatalf("item %q unexpectedly uses the legacy ground-centre origin", spec.ID)
			}
		default:
			t.Fatalf("item %q has invalid origin %q", spec.ID, spec.Origin)
		}
		first, second := spec.Build(), spec.Build()
		checkItemMesh(t, spec.ID, first)
		checkItemMesh(t, spec.ID, second)
		tris := len(first.Indices) / 3
		if tris <= 0 || tris > spec.Budget {
			t.Fatalf("item %q triangles = %d, want 1..%d", spec.ID, tris, spec.Budget)
		}
		v1, i1 := first.Pack()
		v2, i2 := second.Pack()
		if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
			t.Fatalf("item %q build is not byte-deterministic", spec.ID)
		}
		// Fresh builds must not share mutable mesh storage.
		before, beforeI := first.Pack()
		first.Vertices[0].Pos.X += 7
		third := spec.Build()
		after, afterI := third.Pack()
		if !bytes.Equal(before, after) || !bytes.Equal(beforeI, afterI) {
			t.Fatalf("item %q build shares mutable mesh storage between calls", spec.ID)
		}
		if _, ok := LookupItem(spec.ID); !ok {
			t.Fatalf("LookupItem(%q) not found", spec.ID)
		}
	}
	if _, ok := LookupItem("item-missing"); ok {
		t.Fatalf("LookupItem found an unknown ID")
	}
	for group, want := range map[ItemGroup]int{
		ItemGroupRaw: 7, ItemGroupFarm: 9, ItemGroupFood: 9, ItemGroupTextile: 4,
	} {
		if groupCount[group] != want {
			t.Fatalf("group %q has %d items, want %d", group, groupCount[group], want)
		}
	}
	// The legacy 0.3.0 log stays exactly the same mesh and triangle count.
	logSpec, ok := LookupItem("item-log")
	if !ok || logSpec.Build == nil {
		t.Fatalf("item-log missing from item catalog")
	}
	logMesh := logSpec.Build()
	if got := len(logMesh.Indices) / 3; got != 116 {
		t.Fatalf("item-log triangles = %d, want 116", got)
	}
	lv, li := logMesh.Pack()
	ov, oi := Log().Pack()
	if !bytes.Equal(lv, ov) || !bytes.Equal(li, oi) {
		t.Fatalf("item-log catalog mesh differs from the preserved Log() mesh")
	}
}

func TestItemOriginsAndStandingSizes(t *testing.T) {
	for _, spec := range Items() {
		m := spec.Build()
		lo, hi := bounds(m)
		// Every item is a hand-sized prop: no dimension exceeds 1 m.
		for axis := 0; axis < 3; axis++ {
			if ext := hi[axis] - lo[axis]; ext <= 0 || ext > 1.0 {
				t.Fatalf("item %q axis %d extent %v outside (0, 1.0]", spec.ID, axis, ext)
			}
		}
		switch spec.Origin {
		case ItemOriginCenter:
			if lo[1] >= 0 || hi[1] <= 0 {
				t.Fatalf("centre-origin item %q Y bounds = [%v,%v], want geometry on both sides of the origin", spec.ID, lo[1], hi[1])
			}
		case ItemOriginBottom:
			if lo[1] < -0.005 || lo[1] > 0.01 {
				t.Fatalf("bottom-origin item %q min Y = %v, want resting on Y=0", spec.ID, lo[1])
			}
			if got := hi[1] - lo[1]; math.Abs(float64(got-spec.Height)) > 0.06 {
				t.Fatalf("item %q height = %v, want about %v", spec.ID, got, spec.Height)
			}
		case ItemOriginGroundCenter:
			if math.Abs(float64(lo[1])) > 0.005 {
				t.Fatalf("ground-centre item %q min Y = %v, want Y=0", spec.ID, lo[1])
			}
		}
	}
}
