package preview

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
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

// valleyStaticScene exercises the same entry the renderer calls, with the
// default valley theme, and returns only the static batches these tests check.
func valleyStaticScene(seed uint64, season int, category string) []Batch {
	return AnimatedSceneWithTheme(seed, season, category, kit.ValleyBundle()).Static
}

func TestPreviewSceneIsFiniteAndComplete(t *testing.T) {
	scene := valleyStaticScene(7, SeasonSpring, CategoryMixed)
	if len(scene) < 2 {
		t.Fatalf("scene has only %d batches", len(scene))
	}
	totalTris, totalVerts := 0, 0
	hasGround := false
	meshCount := 0
	for _, b := range scene {
		if b.Label == "ground" {
			hasGround = true
		}
		if b.Mesh == nil || len(b.Mesh.Vertices) == 0 || len(b.Mesh.Indices) == 0 {
			t.Fatalf("batch %q is empty", b.Label)
		}
		if b.Label != "ground" {
			meshCount++
		}
		if len(b.Mesh.Indices)%3 != 0 {
			t.Fatalf("batch %q index count %d is not a multiple of 3", b.Label, len(b.Mesh.Indices))
		}
		if len(b.Transforms) != len(b.Colors) || len(b.Transforms) != len(b.Materials) {
			t.Fatalf("batch %q instance arrays differ: %d/%d/%d", b.Label, len(b.Transforms), len(b.Colors), len(b.Materials))
		}
		maxIdx := uint32(len(b.Mesh.Vertices) - 1)
		for _, idx := range b.Mesh.Indices {
			if idx > maxIdx {
				t.Fatalf("batch %q index %d out of range %d", b.Label, idx, maxIdx)
			}
		}
		for i, v := range b.Mesh.Vertices {
			n2 := v.Normal.X*v.Normal.X + v.Normal.Y*v.Normal.Y + v.Normal.Z*v.Normal.Z
			if finite(v.Pos.X) && finite(v.Pos.Y) && finite(v.Pos.Z) &&
				finite(v.Normal.X) && finite(v.Normal.Y) && finite(v.Normal.Z) && n2 > 0.1 && n2 < 4 {
				continue
			}
			t.Fatalf("batch %q vertex %d has invalid values: %+v", b.Label, i, v)
		}
		totalTris += len(b.Mesh.Indices) / 3
		totalVerts += len(b.Mesh.Vertices)
	}
	if !hasGround || meshCount < 4 {
		t.Fatalf("scene missing ground/specimens: ground=%v batches=%d", hasGround, meshCount)
	}
	if totalTris < 500 || totalVerts < 300 {
		t.Fatalf("scene unexpectedly sparse: %d triangles, %d vertices", totalTris, totalVerts)
	}
	t.Logf("scene: %d batches, %d unique-mesh triangles, %d vertices", len(scene), totalTris, totalVerts)
}

func TestPreviewShowsOnlyInGameAssets(t *testing.T) {
	bundle := kit.ValleyBundle()
	type variantGroup struct {
		family  string
		meshes  []*mesh.PropMesh
		require bool
	}
	groups := []variantGroup{
		{family: "broadleaf", meshes: bundle.Natural.Broadleaf, require: true},
		{family: "conifer", meshes: bundle.Natural.Conifer, require: true},
		{family: "shrub", meshes: bundle.Natural.Bush, require: true},
		{family: "grass", meshes: []*mesh.PropMesh{bundle.Natural.Grass}, require: true},
	}
	type variant struct {
		family string
		data   []byte
	}
	variants := make([]variant, 0, 16)
	for _, g := range groups {
		for _, m := range g.meshes {
			if m == nil {
				continue
			}
			variants = append(variants, variant{family: g.family, data: packMesh(m)})
		}
	}

	seenFamily := make(map[string]bool, len(groups))
	for _, b := range valleyStaticScene(11, SeasonSpring, CategoryMixed) {
		if b.Label == "ground" {
			continue
		}
		if len(b.Label) >= 4 && b.Label[:4] == "new-" {
			t.Fatalf("scene still exposes removed experimental batch %q", b.Label)
		}
		got := packMesh(b.Mesh)
		match := false
		for _, want := range variants {
			if !different(got, want.data) {
				seenFamily[want.family] = true
				match = true
				break
			}
		}
		if !match {
			t.Fatalf("batch %q does not match any in-game vegetation mesh", b.Label)
		}
	}
	for _, g := range groups {
		if g.require && !seenFamily[g.family] {
			t.Fatalf("scene is missing in-game %s vegetation", g.family)
		}
	}
}

func TestPreviewMeshesAreDeterministic(t *testing.T) {
	pack := func() []byte {
		var out []byte
		for _, b := range valleyStaticScene(19, SeasonSpring, CategoryMixed) {
			out = append(out, packMesh(b.Mesh)...)
		}
		return out
	}
	if different(pack(), pack()) {
		t.Fatal("preview geometry is not deterministic")
	}
}

func TestPreviewShuffleChangesArrangement(t *testing.T) {
	a, b := valleyStaticScene(1, SeasonSpring, CategoryMixed), valleyStaticScene(2, SeasonSpring, CategoryMixed)
	if len(a) != len(b) {
		t.Fatalf("scene batches changed with seed: %d vs %d", len(a), len(b))
	}
	for _, family := range []string{"broadleaf", "conifer", "shrub", "grass"} {
		found, moved := false, false
		for i := range a {
			if !strings.HasPrefix(a[i].Label, family) {
				continue
			}
			found = true
			if a[i].Label != b[i].Label || len(a[i].Transforms) != len(b[i].Transforms) {
				moved = true
				continue
			}
			for j := range a[i].Transforms {
				if a[i].Transforms[j] != b[i].Transforms[j] {
					moved = true
					break
				}
			}
		}
		if !found {
			t.Fatalf("scene has no %s batch", family)
		}
		if !moved {
			t.Fatalf("%s specimens did not respond to shuffle seed", family)
		}
	}
}

func TestPreviewSeasonsChangePalette(t *testing.T) {
	spring := valleyStaticScene(5, SeasonSpring, CategoryMixed)
	winter := valleyStaticScene(5, SeasonDeepWinter, CategoryMixed)
	if len(spring) != len(winter) {
		t.Fatalf("season changed batch layout: %d vs %d", len(spring), len(winter))
	}
	same, changed := true, false
	for i := range spring {
		if spring[i].Label != winter[i].Label {
			t.Fatalf("season batch label changed: %q vs %q", spring[i].Label, winter[i].Label)
		}
		if different(packMesh(spring[i].Mesh), packMesh(winter[i].Mesh)) {
			changed = true
		}
		if len(spring[i].Colors) != len(winter[i].Colors) {
			t.Fatalf("batch %q color count changed", spring[i].Label)
		}
		for j := range spring[i].Colors {
			if spring[i].Colors[j] != winter[i].Colors[j] {
				same = false
			}
		}
	}
	if same || !changed {
		t.Fatalf("season palettes did not change scene appearance (colors same=%v mesh changed=%v)", same, changed)
	}
	for _, season := range []int{SeasonSpring, SeasonSummer, SeasonEarly, SeasonLate, SeasonEarlyWinter, SeasonDeepWinter} {
		a, b := valleyStaticScene(3, season, CategoryMixed), valleyStaticScene(3, season, CategoryMixed)
		for i := range a {
			if different(packMesh(a[i].Mesh), packMesh(b[i].Mesh)) {
				t.Fatalf("season %d preview is not deterministic", season)
			}
		}
	}
}

func TestCottageSceneShowsRandomizedBuildingAndFence(t *testing.T) {
	for seed := uint64(1); seed <= 4; seed++ {
		scene := valleyStaticScene(seed, SeasonSpring, CategoryCottage)
		if len(scene) < 2 {
			t.Fatalf("cottage scene has only %d batches", len(scene))
		}
		ground, cottage := false, false
		for _, b := range scene {
			switch b.Label {
			case "ground":
				ground = true
			case "cottage":
				cottage = true
				if len(b.Mesh.Vertices) < 500 || len(b.Mesh.Indices) < 1000 {
					t.Fatalf("cottage mesh unexpectedly small: %d verts, %d indices", len(b.Mesh.Vertices), len(b.Mesh.Indices))
				}
				if len(b.Materials) != 1 || b.Materials[0].Z != 1 || b.Materials[0].W != 1 {
					t.Fatalf("cottage material = %+v, want yard general material {Z:1,W:1}", b.Materials)
				}
				if len(b.Transforms) != 1 || len(b.Colors) != 1 {
					t.Fatalf("cottage batch instance arrays = %d/%d/%d", len(b.Transforms), len(b.Colors), len(b.Materials))
				}
			}
		}
		if !ground || !cottage {
			t.Fatalf("cottage scene missing ground/cottage: ground=%v cottage=%v", ground, cottage)
		}
		again := valleyStaticScene(seed, SeasonSpring, CategoryCottage)
		for i := range scene {
			if different(packMesh(scene[i].Mesh), packMesh(again[i].Mesh)) {
				t.Fatalf("seed %d cottage scene is not deterministic", seed)
			}
		}
	}
	a := valleyStaticScene(1, SeasonSpring, CategoryCottage)[1]
	b := valleyStaticScene(2, SeasonSpring, CategoryCottage)[1]
	if !different(packMesh(a.Mesh), packMesh(b.Mesh)) {
		t.Fatal("shuffle did not change cottage components/fence")
	}

	polySigs := map[string]bool{}
	compSigs := map[uint64]bool{}
	for seed := uint64(1); seed <= 8; seed++ {
		st := previewCottageStructure(seed)
		if len(st.Huts) == 0 || len(st.Poly) < 3 {
			t.Fatalf("seed %d resolved no cottage yard: huts=%d poly=%d", seed, len(st.Huts), len(st.Poly))
		}
		var sig string
		for _, p := range st.Poly {
			sig += fmt.Sprintf("%.2f,%.2f;", p.X, p.Z)
		}
		polySigs[sig] = true
		compSigs[st.Seed] = true
		for _, h := range st.Huts {
			compSigs[h.Seed] = true
		}
	}
	if len(polySigs) < 2 {
		t.Fatal("yard fence outline did not vary across shuffle seeds")
	}
	if len(compSigs) < 4 {
		t.Fatal("cottage component seeds did not vary across shuffle seeds")
	}
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
