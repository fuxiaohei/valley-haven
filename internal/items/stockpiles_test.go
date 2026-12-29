package items

import (
	"reflect"
	"testing"
)

func TestStockpileCatalogMatchesContract(t *testing.T) {
	want := []struct {
		id        string
		layers    int
		budget    int
		structure bool
		contents  []string
	}{
		{"stock-log-pile", 3, 700, false, []string{"item-log"}},
		{"stock-plank-pile", 4, 600, false, []string{"item-plank"}},
		{"stock-stone-pile", 3, 560, false, []string{"item-stone"}},
		{"stock-grain-sacks", 3, 700, false, []string{"item-flour"}},
		{"stock-fodder-pile", 3, 600, false, nil},
		{"stock-wool-cloth", 2, 700, false, []string{"item-wool", "item-cloth"}},
		{"stock-tool-rack", 3, 1000, true, []string{"item-axe-crude", "item-hammer-crude", "item-hoe-crude", "item-shears-crude", "item-tongs-crude"}},
		{"stock-barrel", 2, 480, true, []string{"item-ale", "item-wine"}},
	}
	specs := Stockpiles()
	if len(specs) != len(want) {
		t.Fatalf("stockpile catalog = %d entries, want %d", len(specs), len(want))
	}
	for i, w := range want {
		spec := specs[i]
		if spec.ID != w.id {
			t.Fatalf("stockpile[%d] = %q, want %q", i, spec.ID, w.id)
		}
		if spec.Layers != w.layers {
			t.Fatalf("%s layers = %d, want %d", w.id, spec.Layers, w.layers)
		}
		if spec.Budget != w.budget {
			t.Fatalf("%s budget = %d, want %d", w.id, spec.Budget, w.budget)
		}
		if (spec.Structure != nil) != w.structure {
			t.Fatalf("%s structure presence = %v, want %v", w.id, spec.Structure != nil, w.structure)
		}
		if !reflect.DeepEqual(spec.Contents, w.contents) {
			t.Fatalf("%s contents = %v, want %v", w.id, spec.Contents, w.contents)
		}
		if spec.Layer == nil {
			t.Fatalf("%s has no layer builder", w.id)
		}
		if found, ok := LookupStockpile(w.id); !ok || found.ID != w.id {
			t.Fatalf("LookupStockpile(%q) = %+v, ok=%v", w.id, found, ok)
		}
	}
	if _, ok := LookupStockpile("stock-missing"); ok {
		t.Fatal("unknown stockpile lookup returned ok")
	}
}

func TestStockpileLayersBudgetsAndDeterminism(t *testing.T) {
	for _, spec := range Stockpiles() {
		t.Run(spec.ID, func(t *testing.T) {
			total := 0
			if spec.Structure != nil {
				first, second := spec.Structure(), spec.Structure()
				checkItemMesh(t, spec.ID+" structure", first)
				checkItemMesh(t, spec.ID+" structure", second)
				if !reflect.DeepEqual(first, second) {
					t.Fatalf("%s structure is not deterministic", spec.ID)
				}
				n := len(first.Indices) / 3
				if spec.ID == "stock-tool-rack" && n > 250 {
					t.Fatalf("tool rack structure = %d triangles, target 250", n)
				}
				if spec.ID == "stock-barrel" && n > 180 {
					t.Fatalf("barrel structure = %d triangles, target 180", n)
				}
				total += n
			}
			for layer := 0; layer < spec.Layers; layer++ {
				first, second := spec.Layer(layer), spec.Layer(layer)
				checkItemMesh(t, spec.ID+" layer", first)
				checkItemMesh(t, spec.ID+" layer", second)
				if !reflect.DeepEqual(first, second) {
					t.Fatalf("%s layer %d is not deterministic", spec.ID, layer)
				}
				if n := len(first.Indices) / 3; n == 0 {
					t.Fatalf("%s layer %d is empty", spec.ID, layer)
				}
				total += len(first.Indices) / 3
			}
			t.Log(spec.ID, total)
			if total > spec.Budget {
				t.Fatalf("%s full state = %d triangles, budget %d", spec.ID, total, spec.Budget)
			}
			// Every layer must own distinct geometry; a copy-pasted layer
			// would make the half/full states read as one block.
			for a := 0; a < spec.Layers; a++ {
				for b := a + 1; b < spec.Layers; b++ {
					if reflect.DeepEqual(spec.Layer(a), spec.Layer(b)) {
						t.Fatalf("%s layers %d and %d are identical geometry", spec.ID, a, b)
					}
				}
			}
		})
	}
}

func TestStockpilesReturnsCopies(t *testing.T) {
	first := Stockpiles()
	if len(first) == 0 || len(first[0].Contents) == 0 {
		t.Fatal("stockpile catalog missing contents fixture")
	}
	first[0].Contents[0] = "item-missing"
	first[0].ID = "mutated"
	second := Stockpiles()
	if second[0].ID == "mutated" {
		t.Fatal("Stockpiles returned a shared catalog slice")
	}
	if second[0].Contents[0] == "item-missing" {
		t.Fatal("Stockpiles returned shared Contents slices")
	}
	if found, ok := LookupStockpile("stock-log-pile"); !ok || found.ID != "stock-log-pile" {
		t.Fatal("catalog was mutated through the returned copy")
	}
}
