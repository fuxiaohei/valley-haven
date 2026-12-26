package preview

import (
	"math"
	"testing"

	"valleyhaven/internal/mesh"
)

func packMesh(m *mesh.PropMesh) []byte {
	vb, ib := m.Pack()
	return append(vb, ib...)
}

func different(a, b []byte) bool {
	if len(a) != len(b) {
		return true
	}
	for i := range a {
		if a[i] != b[i] {
			return true
		}
	}
	return false
}

func TestPreviewCategoriesAreFiniteAndComplete(t *testing.T) {
	categories := []string{CategoryMixed, CategoryBroadleaf, CategoryConifer, CategoryShrub, CategoryGrass, CategoryCompare}
	for _, category := range categories {
		scene := SceneFor(category, 7)
		if len(scene) < 4 {
			t.Fatalf("%s scene has only %d batches", category, len(scene))
		}
		totalTris, totalVerts := 0, 0
		hasGround := false
		meshCount := 0
		for _, b := range scene {
			if b.Label == "ground" {
				hasGround = true
			}
			if b.Mesh == nil || len(b.Mesh.Vertices) == 0 || len(b.Mesh.Indices) == 0 {
				t.Fatalf("%s batch %q is empty", category, b.Label)
			}
			if b.Label != "ground" {
				meshCount++
			}
			if len(b.Mesh.Indices)%3 != 0 {
				t.Fatalf("%s batch %q index count %d is not a multiple of 3", category, b.Label, len(b.Mesh.Indices))
			}
			if len(b.Transforms) != len(b.Colors) || len(b.Transforms) != len(b.Materials) {
				t.Fatalf("%s batch %q instance arrays differ: %d/%d/%d", category, b.Label, len(b.Transforms), len(b.Colors), len(b.Materials))
			}
			maxIdx := uint32(len(b.Mesh.Vertices) - 1)
			for _, idx := range b.Mesh.Indices {
				if idx > maxIdx {
					t.Fatalf("%s batch %q index %d out of range %d", category, b.Label, idx, maxIdx)
				}
			}
			for i, v := range b.Mesh.Vertices {
				n2 := v.Normal.X*v.Normal.X + v.Normal.Y*v.Normal.Y + v.Normal.Z*v.Normal.Z
				if finite(v.Pos.X) && finite(v.Pos.Y) && finite(v.Pos.Z) &&
					finite(v.Normal.X) && finite(v.Normal.Y) && finite(v.Normal.Z) && n2 > 0.1 && n2 < 4 {
					continue
				}
				t.Fatalf("%s batch %q vertex %d has invalid values: %+v", category, b.Label, i, v)
			}
			totalTris += len(b.Mesh.Indices) / 3
			totalVerts += len(b.Mesh.Vertices)
		}
		if !hasGround || meshCount < 4 {
			t.Fatalf("%s scene missing ground/specimens: ground=%v batches=%d", category, hasGround, meshCount)
		}
		if totalTris < 5000 || totalVerts < 3000 {
			t.Fatalf("%s scene unexpectedly sparse: %d triangles, %d vertices", category, totalTris, totalVerts)
		}
		t.Logf("%s scene: %d batches, %d unique-mesh triangles, %d vertices", category, len(scene), totalTris, totalVerts)
	}
}

func TestPreviewShowsMultipleRandomizedIndividualsPerStyle(t *testing.T) {
	// Category scenes must contain several distinct meshes and unequal seeds;
	// same-style individuals are generated with different seeds.
	for _, tc := range []struct {
		category string
		minMesh  int
	}{
		{CategoryBroadleaf, 10}, // 5 styles x 2 randomized individuals
		{CategoryConifer, 12},   // 4 styles x 3 randomized individuals
		{CategoryShrub, 12},     // 4 styles x 3 randomized individuals
		{CategoryGrass, 12},     // 4 styles x 3 randomized individuals
	} {
		scene := SceneFor(tc.category, 11)
		count := 0
		seen := map[string]bool{}
		for _, b := range scene {
			if b.Label == "ground" {
				continue
			}
			count++
			seen[string(packMesh(b.Mesh)[:64])] = true
		}
		if count < tc.minMesh {
			t.Fatalf("%s shows %d specimens, want at least %d", tc.category, count, tc.minMesh)
		}
		if len(seen) < 3 {
			t.Fatalf("%s specimens are not varied enough (%d unique prefixes)", tc.category, len(seen))
		}
	}

	// Different seeds change geometry for every archetype family.
	for _, tc := range []struct {
		name string
		a, b *mesh.PropMesh
	}{
		{"broadleaf", BroadleafMesh(0, 101), BroadleafMesh(0, 202)},
		{"conifer", ConiferMesh(0, 101), ConiferMesh(0, 202)},
		{"shrub", ShrubMesh(0, 101), ShrubMesh(0, 202)},
		{"grass", GrassMesh(0, 101), GrassMesh(0, 202)},
	} {
		if !different(packMesh(tc.a), packMesh(tc.b)) {
			t.Fatalf("%s geometry does not vary with seed", tc.name)
		}
	}
}

func TestPreviewMeshesAreDeterministic(t *testing.T) {
	for _, category := range []string{CategoryMixed, CategoryBroadleaf, CategoryConifer, CategoryShrub, CategoryGrass, CategoryCompare} {
		pack := func() []byte {
			var out []byte
			for _, b := range SceneFor(category, 19) {
				out = append(out, packMesh(b.Mesh)...)
			}
			return out
		}
		a, b := pack(), pack()
		if different(a, b) {
			t.Fatalf("%s preview geometry is not deterministic", category)
		}
	}
}

func TestPreviewTriBudget(t *testing.T) {
	for i := 0; i < BroadleafStyleCount(); i++ {
		m := BroadleafMesh(i, 23)
		tris := len(m.Indices) / 3
		if tris < 600 || tris > 2600 {
			t.Fatalf("broadleaf style %d triangle count %d outside preview budget", i, tris)
		}
		t.Logf("broadleaf %d: %d triangles, %d vertices", i, tris, len(m.Vertices))
	}
	for i := 0; i < ConiferStyleCount(); i++ {
		m := ConiferMesh(i, 23)
		tris := len(m.Indices) / 3
		if tris < 300 || tris > 3200 {
			t.Fatalf("conifer style %d triangle count %d outside preview budget", i, tris)
		}
		t.Logf("conifer %d: %d triangles, %d vertices", i, tris, len(m.Vertices))
	}
	for i := 0; i < ShrubStyleCount(); i++ {
		m := ShrubMesh(i, 23)
		tris := len(m.Indices) / 3
		if tris < 120 || tris > 1200 {
			t.Fatalf("shrub style %d triangle count %d outside preview budget", i, tris)
		}
		t.Logf("shrub %d: %d triangles, %d vertices", i, tris, len(m.Vertices))
	}
	for i := 0; i < GrassStyleCount(); i++ {
		m := GrassMesh(i, 23)
		tris := len(m.Indices) / 3
		if tris < 40 || tris > 600 {
			t.Fatalf("grass style %d triangle count %d outside preview budget", i, tris)
		}
		t.Logf("grass %d: %d triangles, %d vertices", i, tris, len(m.Vertices))
	}
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

func TestEveryCategoryShowsOldAndNewSideBySide(t *testing.T) {
	for _, category := range []string{CategoryMixed, CategoryBroadleaf, CategoryConifer, CategoryShrub, CategoryGrass, CategoryCompare} {
		oldCount, newCount := 0, 0
		for _, b := range SceneFor(category, 5) {
			switch {
			case len(b.Label) >= 4 && b.Label[:4] == "old-":
				oldCount++
			case len(b.Label) >= 4 && b.Label[:4] == "new-":
				newCount++
			}
		}
		if oldCount < 1 || newCount < 1 {
			t.Fatalf("%s scene old=%d new=%d, want both sides populated", category, oldCount, newCount)
		}
	}
}
