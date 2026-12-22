package assets

import (
	"bytes"
	"math"
	"testing"
)

func TestProceduralMeshesAreValidAndDeterministic(t *testing.T) {
	groups := map[string]func() []*PropMesh{
		"broadleaf": BroadleafVariants,
		"conifer":   ConiferVariants,
		"bush":      BushVariants,
		"rock":      RockVariants,
		"grass":     func() []*PropMesh { return []*PropMesh{GrassTuftMesh()} },
		"flower":    func() []*PropMesh { return []*PropMesh{FlowerMesh()} },
		"stalk":     func() []*PropMesh { return []*PropMesh{StalkMesh()} },
		"cottage": func() []*PropMesh {
			rect := [][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {0, 1}, {1, 1}, {2, 1}, {3, 1}, {0, 2}, {1, 2}, {2, 2}, {3, 2}}
			curved := [][2]float32{{-2.8, -1.4}, {-1.8, -2.1}, {1.2, -2.2}, {2.7, -1.2}, {3.0, 0.2}, {2.2, 1.9}, {-1.5, 2.1}, {-2.9, 0.9}}
			return []*PropMesh{
				CottageMeshCells(rect),
				CottageMeshCells([][2]int{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {0, 2}, {1, 2}}),
				CottageMeshCells([][2]int{{0, 0}, {1, 0}}),
				CottageMeshCellsBoundary(rect, curved),
			}
		},
		"fence": func() []*PropMesh {
			poly := [][2]float32{{-4, -3}, {4, -3}, {5, 0}, {3.5, 3}, {-4, 3}, {-4.8, 0}}
			return []*PropMesh{FenceMesh(poly, func(x, z float32) float32 { return 0.15*x - 0.1*z })}
		},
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
		for vi, mesh := range first {
			if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
				t.Fatalf("%s[%d]: empty mesh", name, vi)
			}
			if len(mesh.Indices)%3 != 0 {
				t.Fatalf("%s[%d]: %d indices is not a triangle list", name, vi, len(mesh.Indices))
			}
			for _, idx := range mesh.Indices {
				if int(idx) >= len(mesh.Vertices) {
					t.Fatalf("%s[%d]: index %d out of range (%d vertices)", name, vi, idx, len(mesh.Vertices))
				}
			}
			for _, v := range mesh.Vertices {
				for _, f := range []float32{v.Pos.X, v.Pos.Y, v.Pos.Z, v.Normal.X, v.Normal.Y, v.Normal.Z, v.Color.X, v.Color.Y, v.Color.Z, v.Color.W} {
					if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
						t.Fatalf("%s[%d]: non-finite vertex component", name, vi)
					}
				}
			}
			v1, i1 := mesh.Pack()
			v2, i2 := second[vi].Pack()
			if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
				t.Fatalf("%s[%d]: mesh packing is not deterministic", name, vi)
			}
		}
	}
}
