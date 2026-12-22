package assets

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/mesh"
)

func TestProceduralMeshesAreValidAndDeterministic(t *testing.T) {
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
