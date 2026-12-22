package assets

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
)

// The layout tests reserve an oriented rectangle, not just the foundations.
// Include all straw tips, the lean-to, doorstep and ridge pole in that budget.
func TestCottageEnvelope(t *testing.T) {
	for seed := range 24 {
		right := mapgen.Vec2{X: 0.6, Z: -0.8}
		width := float32(2.4) + float32(seed)*0.1
		h := mapgen.Cottage{Pos: mapgen.Vec3{X: -41, Y: 2, Z: 63}, Right: right, Width: width, Depth: 0.59 * width, Seed: uint64(seed)}
		var mesh PropMesh
		AppendYard(&mesh, &mapgen.Structure{Huts: []mapgen.Cottage{h}}, nil)
		var straw, wood, stone, pane, rope, grass int
		for _, v := range mesh.Vertices {
			dx, dz := v.Pos.X-h.Pos.X, v.Pos.Z-h.Pos.Z
			x, z := dx*right.X+dz*right.Z, dz*right.X-dx*right.Z
			if abs32(x) > h.Width/2+1e-5 || abs32(z) > h.Depth/2+1e-5 {
				t.Fatalf("seed %d: vertex (%g,%g) outside %g × %g", seed, x, z, h.Width, h.Depth)
			}
			if abs32(v.Normal.Dot(v.Normal)-1) > 1e-4 || v.Color.W < 0 || v.Color.W > 1 {
				t.Fatalf("seed %d: invalid normal or material coordinate: %+v", seed, v)
			}
			switch {
			case v.Color.W > 0.6:
				straw++
			case v.Color.W > 0.45:
				grass++
			case v.Color.W > 0.41:
				rope++
			case v.Color.W > 0.30:
				pane++
			case v.Color.W > 0.17:
				wood++
			case v.Color.W > 0.04:
				stone++
			default:
				t.Fatalf("seed %d: untagged yard vertex alpha=%g", seed, v.Color.W)
			}
		}
		if straw == 0 || wood == 0 || stone == 0 || pane == 0 || rope == 0 || grass == 0 {
			t.Fatalf("seed %d: incomplete materials straw=%d wood=%d stone=%d pane=%d rope=%d grass=%d", seed, straw, wood, stone, pane, rope, grass)
		}
		if seed == 0 {
			t.Logf("cottage: %d vertices, %d triangles", len(mesh.Vertices), len(mesh.Indices)/3)
		}
	}
}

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
			st := mapgen.Structure{Poly: []mapgen.Vec2{{X: -3, Z: -2}, {X: 3, Z: -2}, {X: 3, Z: 2}, {X: -3, Z: 2}}, Huts: []mapgen.Cottage{{Right: mapgen.Vec2{X: 1}, Width: 4, Depth: 2.36, Seed: 43}}}
			mesh := &PropMesh{}
			AppendYard(mesh, &st, func(x, z float32) float32 { return x * 0.04 })
			return []*PropMesh{mesh}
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
