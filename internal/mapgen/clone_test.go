package mapgen

import (
	"testing"

	"valleyhaven/internal/build"
)

func TestMapCloneIsIndependent(t *testing.T) {
	base := Generate(DefaultParams())
	base.Structures = append(base.Structures, build.Structure{
		Kind: build.StructureCottage,
		Pos:  Vec3{X: 3, Y: 2, Z: 4},
		Cells: []build.GridCell{
			{X: 1, Z: 1}, {X: 2, Z: 1},
		},
		Width: 4, Depth: 2.4, Rot: 0.3, Seed: 11,
		Boundary: build.BoundaryOptions{Smooth: true, Organic: true, CornerCuts: 2, Simplify: 0.075},
		Poly:     []Vec2{{X: 1, Z: 2}, {X: 4, Z: 2}, {X: 4, Z: 5}, {X: 1, Z: 5}},
		Huts: []build.Cottage{{
			Pos: Vec3{X: 3, Y: 2, Z: 4}, Right: Vec2{X: 1, Z: 0},
			Width: 4, Depth: 2.4, Seed: 13,
		}},
	})
	base.Params.Sites = (&build.Sites{}).WithStructure(build.StructureSite{
		Kind:  build.StructureCottage,
		Cells: []build.GridCell{{X: 1, Z: 1}},
		Seed:  11,
	})
	clone := base.Clone()
	if digestMap(clone) != digestMap(base) {
		t.Fatal("fresh clone differs from source map")
	}
	before := digestMap(base)

	// Mutate every mutable slice family on the clone; the source must not move.
	clone.Heights[0] += 3
	clone.WaterSurface[0] += 3
	clone.Slope[0] += 3
	clone.Moisture[0] += 3
	clone.Forest[0] += 3
	clone.Rim[0] += 3
	clone.Lake[0] += 3
	clone.bankDistance[0] += 3
	clone.Albedo[0] ^= 0xff
	clone.WaterMap[0] ^= 0xff
	clone.Passes = append(clone.Passes, Pass{})
	clone.Rivers = append(clone.Rivers, River{})
	clone.Trees[0].Pos.X += 5
	clone.Trees = append(clone.Trees, Tree{})
	clone.NaturalTrees[0].Pos.X += 5
	clone.NaturalTrees = append(clone.NaturalTrees, Tree{})
	clone.Rocks[0].Pos.X += 5
	clone.Rocks = append(clone.Rocks, Rock{})
	clone.Bushes[0].Pos.X += 5
	clone.Bushes = append(clone.Bushes, Bush{})
	clone.Tufts[0].Pos.X += 5
	clone.Tufts = append(clone.Tufts, Tuft{})
	clone.Structures[0].Kind = build.StructureRoad
	clone.Structures[0].Cells[0].X++
	clone.Structures[0].Poly[0].X++
	clone.Structures[0].Huts[0].Pos.X++
	clone.Structures = append(clone.Structures, build.Structure{Kind: build.StructureRoad})
	clone.Palette.UplandRocks[0] ^= 0xffff
	clone.Palette.UplandRocks = append(clone.Palette.UplandRocks, 1)
	clone.Params.Sites.Structures[0].Cells[0].X++
	clone.Params.Sites = clone.Params.Sites.WithStructure(build.StructureSite{Kind: build.StructureRoad})

	if digestMap(base) != before {
		t.Fatal("mutating clone changed the source map")
	}
	if base.Params.Sites == nil || len(base.Params.Sites.Structures) != 1 || base.Params.Sites.Structures[0].Cells[0].X != 1 {
		t.Fatal("clone aliased site snapshots")
	}
	if len(base.Structures) != 1 || base.Structures[0].Kind != build.StructureCottage ||
		base.Structures[0].Cells[0].X != 1 || base.Structures[0].Poly[0].X != 1 || base.Structures[0].Huts[0].Pos.X != 3 {
		t.Fatal("clone aliased structure slices or huts")
	}
}
