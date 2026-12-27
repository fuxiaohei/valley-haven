package buildmesh

import (
	"math"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mesh"
)

// windowLampTag decodes the 0.2.5 narrow material band back to its role and
// quantized onset step. It intentionally mirrors the shader's decoder so a
// change to the packing must update both.
func windowLampTag(tag float32) (glass bool, step int, ok bool) {
	for _, cand := range []struct {
		base  float32
		glass bool
	}{{LampPaneBase, true}, {LampVestibuleBase, false}} {
		d := (tag - cand.base) / LampTagStep
		if d < -0.25 || d > float32(LampSteps)-1+0.25 {
			continue
		}
		step = int(math.Round(float64(d)))
		if step < 0 || step >= LampSteps {
			continue
		}
		// The tag must round-trip to the quantized value, not just land in the
		// band: this is what the fragment shader relies on.
		if mesh.Abs32(tag-LampTag(cand.base, step)) > 1e-6 {
			continue
		}
		return cand.glass, step, true
	}
	return false, 0, false
}

func TestWindowLightYardLampTagsAreStableAcrossLODs(t *testing.T) {
	hut := build.Cottage{Seed: 1, Width: build.CottageWidth, Depth: build.CottageWidth * .59, Right: geom.Vec2{X: 1}}
	for i := 0; i < 12; i++ {
		st := &build.Structure{
			Kind: build.StructureCottage,
			Seed: uint64(100 + i*17),
			Pos:  geom.Vec3{X: float32(i)*3.5 - 9, Z: 6 - float32(i)*1.7},
			Huts: []build.Cottage{hut},
		}
		wantStep := YardLampStep(st)
		if wantStep < 0 || wantStep >= LampSteps {
			t.Fatalf("YardLampStep = %d out of range", wantStep)
		}
		var far, near mesh.PropMesh
		AppendYardStyled(&far, st, nil, false, DefaultYardStyle())
		AppendYardStyled(&near, st, nil, true, DefaultYardStyle())

		collect := func(m *mesh.PropMesh) (glassSteps, vestSteps map[int]int, plaster, timber, rope, grass int) {
			glassSteps, vestSteps = map[int]int{}, map[int]int{}
			for _, v := range m.Vertices {
				tag := v.Color.W
				if g, step, ok := windowLampTag(tag); ok {
					if step != wantStep {
						t.Fatalf("seed %d: lamp step %d, want stable %d (tag %.5f)", st.Seed, step, wantStep, tag)
					}
					if g {
						glassSteps[step]++
					} else {
						vestSteps[step]++
					}
					continue
				}
				// A tag near a window base that did not decode is a packing
				// regression: it would fall into the generic pane branch.
				if tag > 0.30 && tag < 0.40 {
					t.Fatalf("seed %d: undecodable window-band tag %.6f (glass/vestibule ambiguity)", st.Seed, tag)
				}
				switch {
				case mesh.Abs32(tag-matPlaster) < 1e-6:
					plaster++
				case mesh.Abs32(tag-matWood) < 1e-6:
					timber++
				case mesh.Abs32(tag-matRope) < 1e-6:
					rope++
				case mesh.Abs32(tag-matGrass) < 1e-6:
					grass++
				}
			}
			return
		}
		fg, fv, fp, _, fr, fgr := collect(&far)
		ng, nv, np, ntw, nr, ngr := collect(&near)
		if len(fg) != 1 || fg[wantStep] == 0 || len(fv) != 1 || fv[wantStep] == 0 {
			t.Fatalf("seed %d far LOD: glass=%v vestibule=%v, want one step %d", st.Seed, fg, fv, wantStep)
		}
		if len(ng) != 1 || len(nv) != 1 {
			t.Fatalf("seed %d near LOD: glass=%v vestibule=%v, want one step", st.Seed, ng, nv)
		}
		// Plaster, timber, rope and grass tags must remain untouched so no
		// existing material branch can receive the lamp encoding.
		if np == 0 || ntw == 0 || fgr+nr+ngr == 0 {
			t.Fatalf("seed %d: LOD0 lost base material tags (plaster=%d timber=%d rope=%d grass=%d)", st.Seed, np, ntw, fr, fgr)
		}
		if fp == 0 {
			t.Fatalf("seed %d: far LOD has no plaster tags", st.Seed)
		}
	}
}

func TestWindowLightYardLampStepDependsOnlyOnOwnStructure(t *testing.T) {
	mk := func(seed uint64, x, z float32, neighbours int) *build.Structure {
		st := &build.Structure{Kind: build.StructureCottage, Seed: seed, Pos: geom.Vec3{X: x, Z: z}}
		for i := 0; i < neighbours; i++ {
			st.Huts = append(st.Huts, build.Cottage{Seed: uint64(i + 1), Width: build.CottageWidth, Depth: build.CottageWidth * .59, Right: geom.Vec2{X: 1}})
		}
		return st
	}
	base := mk(55, 4, -7, 1)
	want := YardLampStep(base)
	if got := YardLampStep(mk(55, 4, -7, 3)); got != want {
		t.Fatalf("adding a neighbour moved the lamp step: %d -> %d", want, got)
	}
	if got := YardLampStep(mk(55, 4, -7, 1)); got != want {
		t.Fatalf("rebuilt structure changed the lamp step: %d -> %d", want, got)
	}
	seen := map[int]bool{}
	for i := 0; i < 40; i++ {
		seen[YardLampStep(mk(uint64(1000+i*31), float32(i)*1.7-20, float32(i)*2.3-15, 0))] = true
	}
	if len(seen) < 4 {
		t.Fatalf("40 yards produced only %d distinct lamp steps; stagger must actually vary", len(seen))
	}
}
