package assets

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/mesh"
)

func testProceduralMeshesAreValidAndDeterministic(t *testing.T) {
	groups := map[string]func() []*mesh.PropMesh{
		"broadleaf": BroadleafVariants,
		"conifer":   ConiferVariants,
		"bush":      BushVariants,
		"rock":      RockVariants,
		"grass":     func() []*mesh.PropMesh { return []*mesh.PropMesh{GrassTuftMesh()} },
		"flower":    func() []*mesh.PropMesh { return []*mesh.PropMesh{FlowerMesh()} },
		"stalk":     func() []*mesh.PropMesh { return []*mesh.PropMesh{StalkMesh()} },
	}
	for name, build := range groups {
		first := build()
		second := build()
		if len(first) == 0 {
			t.Fatalf("%s: no meshes", name)
		}
		if len(first) != len(second) {
			t.Fatalf("%s: variant count changed between builds", name)
		}
		for vi, m := range first {
			if len(m.Vertices) == 0 || len(m.Indices) == 0 {
				t.Fatalf("%s[%d]: empty mesh", name, vi)
			}
			if len(m.Indices)%3 != 0 {
				t.Fatalf("%s[%d]: %d indices is not a triangle list", name, vi, len(m.Indices))
			}
			for _, idx := range m.Indices {
				if int(idx) >= len(m.Vertices) {
					t.Fatalf("%s[%d]: index %d out of range (%d vertices)", name, vi, idx, len(m.Vertices))
				}
			}
			for _, v := range m.Vertices {
				for _, f := range []float32{v.Pos.X, v.Pos.Y, v.Pos.Z, v.Normal.X, v.Normal.Y, v.Normal.Z, v.Color.X, v.Color.Y, v.Color.Z, v.Color.W} {
					if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
						t.Fatalf("%s[%d]: non-finite vertex component", name, vi)
					}
				}
			}
			v1, i1 := m.Pack()
			v2, i2 := second[vi].Pack()
			if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
				t.Fatalf("%s[%d]: mesh packing is not deterministic", name, vi)
			}
		}
	}
}

func testDetailedNaturalVariantsQuadrupleDetail(t *testing.T) {
	pairs := []struct {
		name     string
		base     func() []*mesh.PropMesh
		detailed func() []*mesh.PropMesh
	}{
		{"broadleaf", BroadleafVariants, BroadleafDetailedVariants},
		{"conifer", ConiferVariants, ConiferDetailedVariants},
		{"bush", BushVariants, BushDetailedVariants},
		{"rock", RockVariants, RockDetailedVariants},
		{"grass", func() []*mesh.PropMesh { return []*mesh.PropMesh{GrassTuftMesh()} }, func() []*mesh.PropMesh { return []*mesh.PropMesh{GrassTuftDetailedMesh()} }},
		{"flower", func() []*mesh.PropMesh { return []*mesh.PropMesh{FlowerMesh()} }, func() []*mesh.PropMesh { return []*mesh.PropMesh{FlowerDetailedMesh()} }},
	}
	for _, pair := range pairs {
		base, near := pair.base(), pair.detailed()
		if len(base) != len(near) || len(base) == 0 {
			t.Fatalf("%s: detailed variants %d vs base %d", pair.name, len(near), len(base))
		}
		for i := range base {
			bt, nt := len(base[i].Indices)/3, len(near[i].Indices)/3
			ratio := float64(nt) / float64(bt)
			if ratio < 3.4 || ratio > 4.2 {
				t.Fatalf("%s[%d]: detailed/base triangles = %d/%d (%.2fx), want about 4x", pair.name, i, nt, bt, ratio)
			}
			for _, idx := range near[i].Indices {
				if int(idx) >= len(near[i].Vertices) {
					t.Fatalf("%s[%d]: index %d out of range", pair.name, i, idx)
				}
			}
			v1, i1 := near[i].Pack()
			v2, i2 := pair.detailed()[i].Pack()
			if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
				t.Fatalf("%s[%d]: detailed mesh is not deterministic", pair.name, i)
			}
		}
	}
}

func testRockVariantsHaveChiselledFacets(t *testing.T) {
	for vi, m := range RockVariants() {
		counts := map[[3]int32]int{}
		for i := 0; i < len(m.Indices); i += 3 {
			n := m.Vertices[m.Indices[i]].Normal
			key := [3]int32{int32(n.X * 1000), int32(n.Y * 1000), int32(n.Z * 1000)}
			counts[key]++
		}
		coplanar, widest := 0, 0
		for _, c := range counts {
			if c >= 2 {
				coplanar++
			}
			if c > widest {
				widest = c
			}
		}
		if coplanar < 3 || widest < 4 {
			t.Fatalf("rock %d lacks broad chiselled facets: %d coplanar groups, widest %d", vi, coplanar, widest)
		}
	}
}

func TestProceduralNaturalMeshes(t *testing.T) {
	t.Run("ProceduralMeshesAreValidAndDeterministic", testProceduralMeshesAreValidAndDeterministic)
	t.Run("DetailedNaturalVariantsQuadrupleDetail", testDetailedNaturalVariantsQuadrupleDetail)
	t.Run("RockVariantsHaveChiselledFacets", testRockVariantsHaveChiselledFacets)
}
