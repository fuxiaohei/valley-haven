package mapgen

import (
	"testing"

	"valleyhaven/internal/build"
)

func TestMapCloneIsIndependent(t *testing.T) {
	base := Generate(DefaultParams())
	clone := base.Clone()
	if digestMap(clone) != digestMap(base) {
		t.Fatal("fresh clone differs from source map")
	}
	before := digestMap(base)

	// Mutate every mutable slice family on the clone; the source must not move.
	clone.Heights[0] += 3
	clone.Albedo[0] ^= 0xff
	clone.WaterMap[0] ^= 0xff
	clone.Trees = append(clone.Trees, Tree{})
	clone.NaturalTrees = append(clone.NaturalTrees, Tree{})
	clone.Rocks = append(clone.Rocks, Rock{})
	clone.Bushes = append(clone.Bushes, Bush{})
	clone.Tufts = append(clone.Tufts, Tuft{})
	clone.Structures = append(clone.Structures, build.Structure{Kind: build.StructureRoad})
	clone.Palette.UplandRocks = append(clone.Palette.UplandRocks, 1)
	clone.Params.Sites = (&build.Sites{}).WithStructure(build.StructureSite{Kind: build.StructureRoad})

	if digestMap(base) != before {
		t.Fatal("mutating clone changed the source map")
	}
	if base.Params.Sites != nil || len(base.Structures) != len(clone.Structures)-1 {
		t.Fatal("clone aliased structures or site snapshots")
	}
}
