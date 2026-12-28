package render

import (
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

func testStructureContactMap(t *testing.T) *mapgen.Map {
	t.Helper()
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	if m == nil {
		t.Fatal("map generation failed")
	}
	const cx, cz = float32(4), float32(6)
	m.Structures = []build.Structure{
		{
			Kind: build.StructureCottage,
			Poly: []geom.Vec2{{X: cx - 5, Z: cz - 4}, {X: cx + 5, Z: cz - 4}, {X: cx + 5, Z: cz + 4}, {X: cx - 5, Z: cz + 4}},
			Huts: []build.Cottage{{Pos: geom.Vec3{X: cx, Y: 0, Z: cz}, Right: geom.Vec2{X: 1}, Width: 4, Depth: 2.4, Seed: 3}},
		},
		{
			Kind: build.StructureFarm,
			Poly: []geom.Vec2{{X: 12, Z: 12}, {X: 20, Z: 12}, {X: 20, Z: 20}, {X: 12, Z: 20}},
		},
		{
			Kind: build.StructureRoad,
			Poly: []geom.Vec2{{X: -2, Z: -2}, {X: 1, Z: -2}, {X: 1, Z: 1}, {X: -2, Z: 1}},
		},
	}
	return m
}

// TestContactSplitMatchesCombinedMesh guards the Phase 2 contact-layer split:
// drawing the natural and structure halves separately must cover the exact
// same patches as the combined builder for both LODs and fence styles.
func testContactSplitMatchesCombinedMesh(t *testing.T) {
	m := testStructureContactMap(t)
	natural := buildNaturalContactMesh(m)
	for _, fence := range []buildmesh.FenceStyle{buildmesh.FenceLight, buildmesh.FenceOriginal} {
		for _, near := range [][]bool{{true, false, false}, {false, false, false}} {
			combined := buildContactMeshStyled(m, near, fence)
			structure := buildStructureContactMeshStyled(m, near, fence)
			if len(natural.Positions)+len(structure.Positions) != len(combined.Positions) ||
				len(natural.Indices)+len(structure.Indices) != len(combined.Indices) {
				t.Fatalf("style=%v near=%v split sizes %d+%d/%d+%d != combined %d/%d", fence, near,
					len(natural.Positions), len(structure.Positions), len(natural.Indices), len(structure.Indices),
					len(combined.Positions), len(combined.Indices))
			}
			offset := uint32(len(natural.Positions))
			for i := range structure.Positions {
				if structure.Positions[i] != combined.Positions[len(natural.Positions)+i] ||
					structure.Normals[i] != combined.Normals[len(natural.Positions)+i] ||
					structure.UVs[i] != combined.UVs[len(natural.Positions)+i] {
					t.Fatalf("style=%v near=%v structure vertex %d differs from combined mesh", fence, near, i)
				}
			}
			for i, idx := range structure.Indices {
				if idx+offset != combined.Indices[len(natural.Indices)+i] {
					t.Fatalf("style=%v near=%v structure index %d = %d, want %d", fence, near, i, idx+offset, combined.Indices[len(natural.Indices)+i])
				}
			}
		}
	}
}

// TestPostShadowCacheMatchesDirectBatch guards that the per-structure post
// shadow cache produces the same fence-post silhouettes as the uncached
// builder across LOD toggles and fence styles.
func testPostShadowCacheMatchesDirectBatch(t *testing.T) {
	m := testStructureContactMap(t)
	for _, fence := range []buildmesh.FenceStyle{buildmesh.FenceLight, buildmesh.FenceOriginal} {
		var r Renderer
		r.SetYardStyle(buildmesh.YardStyle{Fence: fence})
		res := &mapResources{}
		for _, near := range [][]bool{{true, false, false}, {false, false, false}, {false, false, false}, {true, false, false}} {
			want, wantPosts := buildPostShadowBatchStyled(m, near, fence)
			got, gotPosts := r.buildPostShadowBatchCached(m, res, near)
			if gotPosts != wantPosts || len(got.transforms) != len(want.transforms) {
				t.Fatalf("style=%v near=%v cached posts = %d/%d, want %d/%d", fence, near, gotPosts, len(got.transforms), wantPosts, len(want.transforms))
			}
			for i := range want.transforms {
				if got.transforms[i] != want.transforms[i] || got.colors[i] != want.colors[i] || got.custom[i] != want.custom[i] {
					t.Fatalf("style=%v near=%v cached post %d differs from direct batch", fence, near, i)
				}
			}
		}
	}
}

func TestStructureFingerprintTracksYardInputs(t *testing.T) {
	m := testStructureContactMap(t)
	base := structureFingerprint(&m.Structures[0])
	if again := structureFingerprint(&m.Structures[0]); again != base {
		t.Fatal("structure fingerprint is not stable")
	}
	rotated := m.Structures[0]
	rotated.Huts = append([]build.Cottage(nil), rotated.Huts...)
	rotated.Huts[0].Right = geom.Vec2{X: 0, Z: 1}
	if structureFingerprint(&rotated) == base {
		t.Fatal("hut orientation change did not change the structure fingerprint")
	}
	resized := m.Structures[0]
	resized.Poly = append([]geom.Vec2(nil), resized.Poly...)
	resized.Poly[0].X -= 1
	if structureFingerprint(&resized) == base {
		t.Fatal("yard polygon change did not change the structure fingerprint")
	}
}

func TestBuildingCaches(t *testing.T) {
	t.Run("ContactSplitMatchesCombinedMesh", testContactSplitMatchesCombinedMesh)
	t.Run("PostShadowCacheMatchesDirectBatch", testPostShadowCacheMatchesDirectBatch)
}
