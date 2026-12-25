package buildmesh

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mesh"
)

func TestCottageFacadeRoofStylesStayInEnvelopeAndTagMaterials(t *testing.T) {
	styles := []struct {
		name  string
		style YardStyle
	}{
		{"original", OriginalYardStyle()},
		{"pale-wood", YardStyle{Facade: FacadePaleWood, Roof: RoofOriginal, Fence: FenceOriginal}},
		{"plaster", YardStyle{Facade: FacadePlaster, Roof: RoofLayered, Fence: FenceLight}},
	}
	height := func(x, z float32) float32 { return 0.04*x - 0.03*z }
	for _, tc := range styles {
		for seed := range 16 {
			right := geom.Vec2{X: 0.6, Z: -0.8}
			width := float32(2.4) + float32(seed)*0.1
			h := build.Cottage{Pos: geom.Vec3{X: -41, Y: 2, Z: 63}, Right: right, Width: width, Depth: 0.59 * width, Seed: uint64(seed)}
			st := &build.Structure{Kind: build.StructureCottage, Huts: []build.Cottage{h}}
			var prop mesh.PropMesh
			AppendYardStyled(&prop, st, height, false, tc.style)
			var straw, wood, stone, plaster, pane, rope, grass int
			for _, v := range prop.Vertices {
				dx, dz := v.Pos.X-h.Pos.X, v.Pos.Z-h.Pos.Z
				x, z := dx*right.X+dz*right.Z, dz*right.X-dx*right.Z
				if math.Abs(float64(x)) > float64(h.Width/2)+1e-4 || math.Abs(float64(z)) > float64(h.Depth/2)+1e-4 {
					t.Fatalf("%s seed %d: vertex (%.3f,%.3f) outside %.2f x %.2f", tc.name, seed, x, z, h.Width, h.Depth)
				}
				if math.Abs(float64(v.Normal.Dot(v.Normal)-1)) > 1e-4 {
					t.Fatalf("%s seed %d: non-unit normal %+v", tc.name, seed, v.Normal)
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
					t.Fatalf("%s seed %d: untagged alpha %g", tc.name, seed, v.Color.W)
				}
			}
			if straw == 0 || wood == 0 || stone == 0 || pane == 0 || rope == 0 || grass == 0 {
				t.Fatalf("%s seed %d: missing standard materials", tc.name, seed)
			}
			if tc.style.Facade == FacadePlaster && plaster == 0 {
				t.Fatalf("%s seed %d: plaster facade emitted no matPlaster vertices", tc.name, seed)
			}
			if tc.style.Facade != FacadePlaster && plaster != 0 {
				t.Fatalf("%s seed %d: non-plaster facade emitted matPlaster vertices", tc.name, seed)
			}
			var again mesh.PropMesh
			AppendYardStyled(&again, st, height, false, tc.style)
			v1, i1 := prop.Pack()
			v2, i2 := again.Pack()
			if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
				t.Fatalf("%s seed %d: styled yard is not deterministic", tc.name, seed)
			}
		}
	}
}

func TestFenceStylesShareGateEndpointsAcrossLODs(t *testing.T) {
	poly := [][2]float32{{-5, -4}, {5, -4}, {5, 4}, {-5, 4}}
	st := &build.Structure{
		Kind: build.StructureCottage,
		Pos:  geom.Vec3{},
		Poly: []geom.Vec2{{X: -5, Z: -4}, {X: 5, Z: -4}, {X: 5, Z: 4}, {X: -5, Z: 4}},
		Huts: []build.Cottage{{Pos: geom.Vec3{}, Right: geom.Vec2{X: 1}, Width: 4, Depth: 2.4}},
	}
	gate := build.YardGate(st)
	if !gate.Valid {
		t.Fatal("test gate invalid")
	}
	height := func(float32, float32) float32 { return 0 }
	for _, style := range []FenceStyle{FenceLight, FenceOriginal} {
		var lightBase, lightDetail int
		for _, detail := range []bool{false, true} {
			nodes := FencePostPositionsStyled(poly, height, detail, style, gate)
			hasA, hasB := false, false
			for _, p := range nodes {
				if math.Hypot(float64(p.X-gate.EndA.X), float64(p.Z-gate.EndA.Z)) < 1e-4 {
					hasA = true
				}
				if math.Hypot(float64(p.X-gate.EndB.X), float64(p.Z-gate.EndB.Z)) < 1e-4 {
					hasB = true
				}
			}
			if !hasA || !hasB {
				t.Fatalf("style=%v detail=%v missing gate posts: A=%v B=%v n=%d", style, detail, hasA, hasB, len(nodes))
			}
			if style == FenceLight && detail {
				lightDetail = len(nodes)
			}
			if style == FenceLight && !detail {
				lightBase = len(nodes)
			}
		}
		if style == FenceLight && lightDetail <= lightBase {
			t.Fatalf("light fence detail posts %d should exceed base %d", lightDetail, lightBase)
		}
	}
	oldBase := len(FencePostPositionsStyled(poly, height, false, FenceOriginal, gate))
	newBase := len(FencePostPositionsStyled(poly, height, false, FenceLight, gate))
	oldDetail := len(FencePostPositionsStyled(poly, height, true, FenceOriginal, gate))
	newDetail := len(FencePostPositionsStyled(poly, height, true, FenceLight, gate))
	if newBase >= oldBase || newDetail >= oldDetail {
		t.Fatalf("light fence should reduce post count: base %d->%d detail %d->%d", oldBase, newBase, oldDetail, newDetail)
	}
}
