package buildmesh

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mesh"
)

// The layout tests reserve an oriented rectangle, not just the foundations.
// Include all straw tips, chimney/twin-entry parts, doorstep and ridge pole in
// that budget.
func TestCottageEnvelope(t *testing.T) {
	for seed := range 24 {
		right := geom.Vec2{X: 0.6, Z: -0.8}
		width := float32(2.4) + float32(seed)*0.1
		h := build.Cottage{Pos: geom.Vec3{X: -41, Y: 2, Z: 63}, Right: right, Width: width, Depth: 0.59 * width, Seed: uint64(seed)}
		var prop mesh.PropMesh
		AppendYardStyled(&prop, &build.Structure{Huts: []build.Cottage{h}}, nil, false, DefaultYardStyle())
		var straw, wood, stone, plaster, pane, rope, grass int
		for _, v := range prop.Vertices {
			dx, dz := v.Pos.X-h.Pos.X, v.Pos.Z-h.Pos.Z
			x, z := dx*right.X+dz*right.Z, dz*right.X-dx*right.Z
			if mesh.Abs32(x) > h.Width/2+1e-5 || mesh.Abs32(z) > h.Depth/2+1e-5 {
				t.Fatalf("seed %d: vertex (%g,%g) outside %g × %g", seed, x, z, h.Width, h.Depth)
			}
			if mesh.Abs32(v.Normal.Dot(v.Normal)-1) > 1e-4 || v.Color.W < 0 || v.Color.W > 1 {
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
			case v.Color.W > 0.26:
				plaster++
			case v.Color.W > 0.17:
				wood++
			case v.Color.W > 0.04:
				stone++
			default:
				t.Fatalf("seed %d: untagged yard vertex alpha=%g", seed, v.Color.W)
			}
		}
		if straw == 0 || wood == 0 || stone == 0 || plaster == 0 || pane == 0 || rope == 0 || grass == 0 {
			t.Fatalf("seed %d: incomplete materials straw=%d wood=%d stone=%d plaster=%d pane=%d rope=%d grass=%d", seed, straw, wood, stone, plaster, pane, rope, grass)
		}
		if seed == 0 {
			t.Logf("cottage: %d vertices, %d triangles", len(prop.Vertices), len(prop.Indices)/3)
		}
	}
}

func TestStructureMeshesAreValidAndDeterministic(t *testing.T) {
	groups := map[string]func() []*mesh.PropMesh{
		"cottage": func() []*mesh.PropMesh {
			st := build.Structure{Poly: []geom.Vec2{{X: -3, Z: -2}, {X: 3, Z: -2}, {X: 3, Z: 2}, {X: -3, Z: 2}}, Huts: []build.Cottage{{Right: geom.Vec2{X: 1}, Width: 4, Depth: 2.36, Seed: 43}}}
			prop := &mesh.PropMesh{}
			AppendYardStyled(prop, &st, func(x, z float32) float32 { return x * 0.04 }, false, DefaultYardStyle())
			return []*mesh.PropMesh{prop}
		},
		"fence": func() []*mesh.PropMesh {
			poly := [][2]float32{{-4, -3}, {4, -3}, {5, 0}, {3.5, 3}, {-4, 3}, {-4.8, 0}}
			return []*mesh.PropMesh{FenceMeshStyled(poly, func(x, z float32) float32 { return 0.15*x - 0.1*z }, false, DefaultYardStyle().Fence)}
		},
		"wheat-growing":  func() []*mesh.PropMesh { return WheatVariants(build.CropGrowing) },
		"wheat-full":     func() []*mesh.PropMesh { return WheatVariants(build.CropFull) },
		"wheat-harvest":  func() []*mesh.PropMesh { return WheatVariants(build.CropHarvest) },
		"wheat-withered": func() []*mesh.PropMesh { return WheatVariants(build.CropWithered) },
	}
	for name, buildGroup := range groups {
		first := buildGroup()
		second := buildGroup()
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

func TestWheatStagesHaveDistinctHeights(t *testing.T) {
	maxY := func(stage build.CropStage) float32 {
		top := float32(-10)
		for _, m := range WheatVariants(stage) {
			if len(m.Vertices) == 0 || len(m.Indices) == 0 {
				t.Fatalf("%s: empty wheat mesh", stage)
			}
			for _, v := range m.Vertices {
				if v.Color.W != 1 {
					t.Fatalf("%s: wheat vertex tint weight = %v, want 1 (leaf lighting)", stage, v.Color.W)
				}
				if v.Pos.Y > top {
					top = v.Pos.Y
				}
			}
		}
		return top
	}
	growing, full, harvest, withered := maxY(build.CropGrowing), maxY(build.CropFull), maxY(build.CropHarvest), maxY(build.CropWithered)
	if !(full > growing && harvest > full && withered < harvest) {
		t.Fatalf("unexpected wheat stage heights: growing=%.2f full=%.2f harvest=%.2f withered=%.2f", growing, full, harvest, withered)
	}
	if harvest < 1.2 {
		t.Fatalf("harvest wheat too short to read above the fence: %.2f", harvest)
	}
}

func TestDetailedYardAndFenceVariants(t *testing.T) {
	st := build.Structure{
		Poly: []geom.Vec2{{X: -4.5, Z: -3}, {X: 4.5, Z: -3}, {X: 4.5, Z: 3}, {X: -4.5, Z: 3}},
		Huts: []build.Cottage{{Pos: geom.Vec3{Y: 0}, Right: geom.Vec2{X: 1}, Width: 4.6, Depth: 4.6 * 0.59, Seed: 43}},
	}
	height := func(x, z float32) float32 { return 0.04*x - 0.03*z }
	baseYard, detailYard := &mesh.PropMesh{}, &mesh.PropMesh{}
	AppendYardStyled(baseYard, &st, height, false, DefaultYardStyle())
	AppendYardStyled(detailYard, &st, height, true, DefaultYardStyle())
	poly := [][2]float32{{-4.5, -3}, {4.5, -3}, {4.5, 3}, {-4.5, 3}}
	baseFence := FenceMeshStyled(poly, height, false, DefaultYardStyle().Fence)
	detailFence := FenceMeshStyled(poly, height, true, DefaultYardStyle().Fence)
	cases := []struct {
		name       string
		base, near *mesh.PropMesh
		min, max   float64
	}{
		{"yard", baseYard, detailYard, 2.4, 4.2},
		{"fence", baseFence, detailFence, 2.2, 4.2},
	}
	for _, tc := range cases {
		bt, nt := len(tc.base.Indices)/3, len(tc.near.Indices)/3
		ratio := float64(nt) / float64(bt)
		t.Logf("%s detailed/base triangles = %d/%d (%.2fx)", tc.name, nt, bt, ratio)
		if ratio < tc.min || ratio > tc.max {
			t.Fatalf("%s detailed/base triangles = %d/%d (%.2fx), want %.1fx..%.1fx (see AGENTS.md 0.1.8 contract)", tc.name, nt, bt, ratio, tc.min, tc.max)
		}
		if len(tc.near.Indices)%3 != 0 {
			t.Fatalf("%s detailed indices are not triangles", tc.name)
		}
		for _, idx := range tc.near.Indices {
			if int(idx) >= len(tc.near.Vertices) {
				t.Fatalf("%s detailed index %d out of range (%d vertices)", tc.name, idx, len(tc.near.Vertices))
			}
		}
		for _, v := range tc.near.Vertices {
			for _, f := range []float32{v.Pos.X, v.Pos.Y, v.Pos.Z, v.Normal.X, v.Normal.Y, v.Normal.Z, v.Color.X, v.Color.Y, v.Color.Z, v.Color.W} {
				if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
					t.Fatalf("%s detailed non-finite vertex component", tc.name)
				}
			}
		}
	}
	// Deterministic repeat.
	again := &mesh.PropMesh{}
	AppendYardStyled(again, &st, height, true, DefaultYardStyle())
	v1, i1 := detailYard.Pack()
	v2, i2 := again.Pack()
	if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
		t.Fatal("detailed yard mesh is not deterministic")
	}
}

func TestHallEntrancesAcrossLODs(t *testing.T) {
	h := build.Cottage{Seed: 1, Width: build.CottageWidth, Depth: build.CottageWidth * .59, Right: geom.Vec2{X: 1}}
	for _, detail := range []bool{false, true} {
		var m mesh.PropMesh
		AppendYardStyled(&m, &build.Structure{Huts: []build.Cottage{h}}, nil, detail, DefaultYardStyle())
		var steps, doors [2]bool
		for _, v := range m.Vertices {
			if mesh.Abs32(v.Pos.X) > h.Width/2 || mesh.Abs32(v.Pos.Z) > h.Depth/2 {
				t.Fatal("hall exceeds footprint")
			}
			x := v.Pos.X*4/h.Width - frameOffset
			z := v.Pos.Z * 2.36 / h.Depth
			for i, c := range []float32{-.73, .73} {
				if mesh.Abs32(x-c) > .38 {
					continue
				}
				if z > 1.10 && v.Pos.Y < .15 {
					steps[i] = true
				}
				if v.Color.W >= matVestibule && v.Color.W < matVestibule+float32(LampSteps)*LampTagStep && mesh.Abs32(z-.609) < .001 {
					doors[i] = true
				}
			}
		}
		if !steps[0] || !steps[1] || !doors[0] || !doors[1] {
			t.Fatalf("detail=%v steps=%v doors=%v", detail, steps, doors)
		}
	}
}
