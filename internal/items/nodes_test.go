package items

import (
	"reflect"
	"testing"

	"valleyhaven/internal/mesh"
)

func TestResourceNodePartBudgetsAndDeterminism(t *testing.T) {
	parts := []struct {
		name   string
		budget int
		build  func() *mesh.PropMesh
		ground bool
		flat   bool
	}{
		{"TreeStump", 80, TreeStump, true, false},
		{"TreeStumpGround", 40, TreeStumpGround, true, true},
		{"BerryClusters", 180, BerryClusters, false, false},
		{"Mushrooms", 160, Mushrooms, true, false},
		{"Herbs", 200, Herbs, true, false},
		{"FishingBank", 140, FishingBank, true, false},
		{"FishingLine", 140, FishingLine, false, false},
		{"FishingBobber", 140, FishingBobber, false, false},
		{"FallenBranches", 90, FallenBranches, true, false},
		{"RubbleGravel", 120, RubbleGravel, true, false},
		{"Beehive", 180, Beehive, true, false},
		{"BeeSwarm", 60, BeeSwarm, false, false},
	}
	for _, tc := range parts {
		t.Run(tc.name, func(t *testing.T) {
			first, second := tc.build(), tc.build()
			checkItemMesh(t, tc.name, first)
			checkItemMesh(t, tc.name, second)
			if tris := len(first.Indices) / 3; tris > tc.budget {
				t.Fatalf("%s uses %d triangles, budget %d", tc.name, tris, tc.budget)
			}
			if !reflect.DeepEqual(first, second) {
				t.Fatalf("%s is not deterministic", tc.name)
			}
			if tc.ground {
				lo, hi := bounds(first)
				if lo[1] < -.05 || lo[1] > .05 {
					t.Fatalf("%s ground support = %v, want its base at Y=0", tc.name, lo[1])
				}
				if !tc.flat && hi[1] <= .10 {
					t.Fatalf("%s height = %v, want readable node geometry", tc.name, hi[1])
				}
			}
		})
	}
}

func TestFishingSpotPartsShareOneBudget(t *testing.T) {
	total := len(FishingBank().Indices)/3 + len(FishingLine().Indices)/3 + len(FishingBobber().Indices)/3
	if total > 140 {
		t.Fatalf("fishing spot bank+line+bobber = %d triangles, budget 140", total)
	}
}

// TestResourceNodePartsAreDistinct guards against an accidental copy-paste
// that would make two node state pieces use identical geometry.
func TestResourceNodePartsAreDistinct(t *testing.T) {
	parts := map[string]*mesh.PropMesh{
		"stump": TreeStump(), "stump-ground": TreeStumpGround(), "berries": BerryClusters(),
		"mushrooms": Mushrooms(), "herbs": Herbs(), "bank": FishingBank(), "line": FishingLine(),
		"bobber": FishingBobber(), "branches": FallenBranches(), "gravel": RubbleGravel(),
		"hive": Beehive(), "bees": BeeSwarm(),
	}
	for a, ma := range parts {
		for b, mb := range parts {
			if a >= b {
				continue
			}
			if reflect.DeepEqual(ma, mb) {
				t.Fatalf("resource-node parts %s and %s have identical geometry", a, b)
			}
		}
	}
}

func TestPreyHabitatPartBudgets(t *testing.T) {
	parts := []struct {
		name  string
		build func() *mesh.PropMesh
	}{
		{"RabbitHabitat", RabbitHabitat},
		{"DeerHabitat", DeerHabitat},
		{"BoarHabitat", BoarHabitat},
	}
	for _, tc := range parts {
		t.Run(tc.name, func(t *testing.T) {
			first, second := tc.build(), tc.build()
			checkItemMesh(t, tc.name, first)
			if !reflect.DeepEqual(first, second) {
				t.Fatalf("%s is not deterministic", tc.name)
			}
			if tris := len(first.Indices) / 3; tris > 40 {
				t.Fatalf("%s uses %d triangles, habitat budget 40", tc.name, tris)
			}
			lo, hi := bounds(first)
			if lo[1] < -.05 || lo[1] > .05 {
				t.Fatalf("%s ground support = %v, want Y≈0", tc.name, lo[1])
			}
			if hi[1] <= .05 {
				t.Fatalf("%s has no readable height: %v", tc.name, hi[1])
			}
		})
	}
}
