package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// ShrubStyleCount is the number of shrub archetypes: low cushion, loose
// spreading, tall vase-shaped and flowering.
func ShrubStyleCount() int { return 4 }

// ShrubMesh builds one randomized individual of a shrub archetype. It keeps
// the old bush's rounded mound silhouette: overlapping low lobes filled with
// many small detailed leaves instead of smooth canopy shells or spiky leaf
// sprigs, plus a few low woody stems and optional blossom clusters.
func ShrubMesh(style int, seed uint64) *mesh.PropMesh {
	specs := []bushSpec{
		{ // 0: low cushion / box-like shrub
			seed: 0x9b01, height: 0.78, spread: 0.96, stems: 3, lobes: 4,
			leafLen: 0.36, leafHalfW: 0.16, leafCount: 22,
			leafBase: 0x284020, leafTip: 0x607b37, wood: 0x705038,
		},
		{ // 1: loose spreading shrub
			seed: 0x9b02, height: 0.88, spread: 1.16, stems: 3, lobes: 5,
			leafLen: 0.38, leafHalfW: 0.165, leafCount: 20,
			leafBase: 0x2c4522, leafTip: 0x677f39, wood: 0x77563c,
		},
		{ // 2: tall vase-shaped multi-stem shrub
			seed: 0x9b03, height: 1.34, spread: 0.78, stems: 4, lobes: 5,
			leafLen: 0.30, leafHalfW: 0.135, leafCount: 20,
			leafBase: 0x294221, leafTip: 0x5e7836, wood: 0x6d5039,
		},
		{ // 3: flowering low shrub (cream blossom clusters)
			seed: 0x9b04, height: 0.84, spread: 0.92, stems: 3, lobes: 4,
			leafLen: 0.34, leafHalfW: 0.155, leafCount: 19,
			leafBase: 0x304a27, leafTip: 0x6d843f, wood: 0x74553c,
			flowers: true,
		},
	}
	if style < 0 {
		style = -style
	}
	s := specs[style%len(specs)]
	s.seed = mixSeed(seed, uint64(style)+1, s.seed)
	return buildBush(s)
}

// BushStyles returns one fixed showcase individual per shrub archetype.
func BushStyles() []*mesh.PropMesh {
	out := make([]*mesh.PropMesh, 0, ShrubStyleCount())
	for i := 0; i < ShrubStyleCount(); i++ {
		out = append(out, ShrubMesh(i, 0x9000))
	}
	return out
}

type bushSpec struct {
	seed                    uint64
	height, spread          float32
	stems, lobes            int
	leafLen, leafHalfW      float32
	leafCount               int
	leafBase, leafTip, wood uint32
	flowers                 bool
}

func buildBush(spec bushSpec) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	rng := mesh.Rand{State: spec.seed}
	h := spec.height * (0.92 + 0.16*mesh.Hash(spec.seed^0xb1c2))
	spread := spec.spread * (0.92 + 0.16*mesh.Hash(spec.seed^0xc2d3))
	tone := 0.88 + 0.22*mesh.Hash(spec.seed^0xe4f5)
	leafBase := srgbHex(spec.leafBase).Scale(tone)
	leafTip := srgbHex(spec.leafTip).Scale(tone * (0.95 + 0.10*mesh.Hash(spec.seed^0xf506)))
	wood := srgbHex(spec.wood)
	upv := up()
	phase := rng.Range(0, 2*math.Pi)

	type lobeDef struct {
		center math3d.Vec3
		rx, ry float32
		light  float32
	}
	var defs []lobeDef
	if spec.height > 1.15 {
		// Tall vase shrub: stacked rounded lobes along upright stems.
		for k := 0; k < spec.lobes; k++ {
			ft := float32(k) / float32(max(1, spec.lobes-1))
			a := phase + float32(k)*2.4
			off := radial(a).Scale(spread * (0.26 - 0.10*ft))
			rx := spread * (0.46 - 0.12*ft)
			ry := h * (0.105 - 0.020*ft)
			defs = append(defs, lobeDef{
				center: math3d.Vec3{X: off.X, Y: h * (0.42 + 0.44*ft), Z: off.Z},
				rx:     rx, ry: ry, light: 0.76 + 0.24*ft,
			})
		}
	} else {
		// Low mound: a ring of overlapping lobes plus a raised crown lobe.
		ring := spec.lobes - 1
		for k := 0; k < ring; k++ {
			a := phase + 2*math.Pi*float32(k)/float32(ring) + rng.Range(-0.22, 0.22)
			off := radial(a).Scale(spread * (0.34 + 0.10*rng.Range(0, 1)))
			rx := spread * rng.Range(0.40, 0.48)
			ry := h * rng.Range(0.26, 0.32)
			defs = append(defs, lobeDef{
				center: math3d.Vec3{X: off.X, Y: h * rng.Range(0.36, 0.44), Z: off.Z},
				rx:     rx, ry: ry, light: 0.78 + 0.06*rng.Range(0, 1),
			})
		}
		defs = append(defs, lobeDef{
			center: math3d.Vec3{Y: h * 0.62},
			rx:     spread * 0.42, ry: h * 0.30, light: 0.98,
		})
	}

	// A few short woody stems at the base tie the leaf mound to the ground.
	for i := 0; i < spec.stems; i++ {
		a := phase + 2*math.Pi*float32(i)/float32(spec.stems) + rng.Range(-0.2, 0.2)
		rd := radial(a)
		base := rd.Scale(0.05).Add(upv.Scale(-0.04))
		top := defs[i%len(defs)].center.Add(rd.Scale(-spread * 0.05)).Add(upv.Scale(-h * 0.08))
		mid := base.Add(top.Sub(base).Scale(0.55)).Add(rd.Scale(spread * 0.08))
		appendTaperedBranch(m, []math3d.Vec3{base, mid, top},
			[]float32{0.036, 0.024, 0.010}, 3, wood, spec.seed+31+uint64(i)*17)
	}

	foliageStart := len(m.Vertices)
	baseLeaf := leafBase
	tipLeaf := leafTip
	for i, def := range defs {
		lobe := leafLobe{
			center: def.center, rx: def.rx, ry: def.ry, rz: def.rx * (0.92 + 0.14*rng.Range(0, 1)),
			leafLen:   spec.leafLen * (0.90 + 0.16*rng.Range(0, 1)),
			leafHalfW: spec.leafHalfW * (0.90 + 0.16*rng.Range(0, 1)),
			count:     spec.leafCount + int(rng.Range(0, 4)),
			light:     def.light,
			seed:      spec.seed + 100 + uint64(i)*997,
		}
		appendLobeLeaves(m, lobe, baseLeaf, tipLeaf, 1.0)
		if spec.flowers && i%2 == 0 {
			// Cream blossom clusters sit on the upper/outer surface of every
			// other lobe, like the flowering shrubs in the meadow references.
			for k := 0; k < 3; k++ {
				a := phase + float32(i)*1.3 + float32(k)*2.1
				rd := radial(a)
				pos := def.center.Add(math3d.Vec3{
					X: rd.X * def.rx * 0.86,
					Y: def.ry * (0.45 + 0.18*float32(k)),
					Z: rd.Z * def.rx * 0.86,
				})
				appendBlossom(m, pos, safeNorm(rd.Scale(0.35).Add(upv), upv),
					0.075+0.030*rng.Range(0, 1), srgbHex(0xf1e2cd), spec.seed+500+uint64(i*31+k*7))
			}
		}
	}
	roundCrown(m, foliageStart, 0.34, 0.32)
	return m
}
