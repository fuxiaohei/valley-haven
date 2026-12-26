package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// BroadleafStyleCount is the number of broadleaf archetypes available to the
// asset preview and its category browser.
func BroadleafStyleCount() int { return 5 }

// BroadleafMesh builds one randomized individual of a broadleaf archetype.
// The crown follows the old tree's rounded, layered silhouette: overlapping
// canopy lobes stacked low-to-high with side lobes on the fork branches. Those
// lobes are filled with many small detailed leaves instead of simple canopy
// shells or a few large diamond leaves. Same style + different seed changes
// lobe proportions, branch placement, leaf arrangement and leaf tone.
func BroadleafMesh(style int, seed uint64) *mesh.PropMesh {
	specs := []treeSpec{
		{ // 0: wide oak
			seed: 0x7a11, height: 8.2, width: 2.35, trunkR: 0.26, forks: 3, tiers: 3,
			lean: 0.18, leanAngle: 0.4,
			leafBase: 0x243b1f, leafTip: 0x587535, wood: 0x765238,
		},
		{ // 1: tall slender birch
			seed: 0x7a22, height: 9.8, width: 1.90, trunkR: 0.21, forks: 3, tiers: 3,
			lean: 0.10, leanAngle: 2.1,
			leafBase: 0x284224, leafTip: 0x64813d, wood: 0x9c917a,
		},
		{ // 2: low wind-shaped meadow tree
			seed: 0x7a33, height: 7.4, width: 2.55, trunkR: 0.24, forks: 4, tiers: 2,
			lean: 0.28, leanAngle: -0.5,
			leafBase: 0x2d4722, leafTip: 0x667f38, wood: 0x7b5a40,
		},
		{ // 3: round maple
			seed: 0x7a44, height: 8.6, width: 2.20, trunkR: 0.24, forks: 3, tiers: 3,
			lean: 0.10, leanAngle: 1.2,
			leafBase: 0x263f1f, leafTip: 0x617c36, wood: 0x735136,
		},
		{ // 4: columnar poplar
			seed: 0x7a55, height: 10.6, width: 1.65, trunkR: 0.20, forks: 3, tiers: 4,
			lean: 0.08, leanAngle: 2.4,
			leafBase: 0x2a4221, leafTip: 0x637b37, wood: 0x8c7f68,
		},
	}
	if style < 0 {
		style = -style
	}
	s := specs[style%len(specs)]
	s.seed = mixSeed(seed, uint64(style)+1, s.seed)
	return buildBroadleaf(s)
}

// TreeStyles returns one fixed showcase individual per broadleaf archetype.
func TreeStyles() []*mesh.PropMesh {
	out := make([]*mesh.PropMesh, 0, BroadleafStyleCount())
	for i := 0; i < BroadleafStyleCount(); i++ {
		out = append(out, BroadleafMesh(i, 0x7000))
	}
	return out
}

func mixSeed(seed uint64, salt, base uint64) uint64 {
	mix := seed*0x9e3779b97f4a7c15 + salt*0xbf58476d1ce4e5b9
	return (mix ^ (mix >> 29) ^ base) | 1
}

type treeSpec struct {
	seed                    uint64
	height, width, trunkR   float32
	forks, tiers            int
	lean, leanAngle         float32
	leafBase, leafTip, wood uint32
}

func buildBroadleaf(spec treeSpec) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	rng := mesh.Rand{State: spec.seed}
	h := spec.height * (0.93 + 0.14*mesh.Hash(spec.seed^0x5a17))
	w := spec.width * (0.93 + 0.14*mesh.Hash(spec.seed^0x6b28))
	tone := 0.88 + 0.22*mesh.Hash(spec.seed^0x9e5b)
	leafBase := srgbHex(spec.leafBase).Scale(tone)
	leafTip := srgbHex(spec.leafTip).Scale(tone * (0.95 + 0.10*mesh.Hash(spec.seed^0xaf6c)))
	wood := srgbHex(spec.wood)
	upv := up()
	phase := rng.Range(0, 2*math.Pi)
	leanDir := radial(spec.leanAngle)
	trunkR := spec.trunkR * (w / 2.2)
	forkY := h * 0.34

	// Wood skeleton: flared trunk, forked side limbs and a central leader,
	// matching the old tree's trunk/branch proportions.
	trunkPts := []math3d.Vec3{
		upv.Scale(-0.18),
		leanDir.Scale(spec.lean * 0.25).Add(upv.Scale(forkY * 0.45)),
		leanDir.Scale(spec.lean * 0.65).Add(upv.Scale(forkY * 0.82)),
		leanDir.Scale(spec.lean * 0.90).Add(upv.Scale(forkY)),
	}
	appendTaperedBranch(m, trunkPts,
		[]float32{trunkR * 1.26, trunkR * 0.98, trunkR * 0.78, trunkR * 0.58},
		6, wood, spec.seed+11)
	fork := trunkPts[len(trunkPts)-1]
	peak := radial(float32(phase + 1.2)).Scale(0.08 * w).Add(upv.Scale(h * 0.68))
	appendTaperedBranch(m, []math3d.Vec3{fork, fork.Add(peak.Sub(fork).Scale(0.55)).Add(upv.Scale(h * 0.02)), peak},
		[]float32{trunkR * 0.50, trunkR * 0.30, trunkR * 0.10}, 5, wood, spec.seed+17)

	var lobes []leafLobe
	// Rounded main crown tiers stacked low-to-high, as in the old canopy: wide
	// lower skirt, progressively narrower upper lobes, top closing the crown.
	for ti := 0; ti < spec.tiers; ti++ {
		ft := float32(0)
		if spec.tiers > 1 {
			ft = float32(ti) / float32(spec.tiers-1)
		}
		offset := radial(phase + float32(ti)*2.65 + float32(spec.seed%7)*1.7).Scale(w * (0.10 - 0.03*ft))
		center := math3d.Vec3{
			X: peak.X + offset.X,
			Y: h*(0.60+0.27*ft) + rng.Range(-h*0.012, h*0.012),
			Z: peak.Z + offset.Z,
		}
		rx := w * (0.84 - 0.35*ft) * rng.Range(0.94, 1.06)
		ry := h * (0.150 - 0.040*ft) * rng.Range(0.94, 1.06)
		leafLen := h * 0.080 * (1 - 0.08*ft)
		lobes = append(lobes, leafLobe{
			center: center, rx: rx, ry: ry, rz: rx * (0.92 + 0.14*rng.Range(0, 1)),
			leafLen: leafLen, leafHalfW: leafLen * 0.43,
			count: int(math.Round(float64(38 - 8*ft))),
			light: 0.80 + 0.24*ft,
			seed:  spec.seed + 100 + uint64(ti)*997,
		})
	}
	// Side-lobe canopies at the fork branch ends; they widen the crown and
	// carry the old staggered-branch asymmetry.
	for j := 0; j < spec.forks; j++ {
		angle := phase + 2*math.Pi*float32(j)/float32(spec.forks) + rng.Range(-0.27, 0.27)
		rd := radial(angle)
		reach := w * rng.Range(0.56, 0.74)
		branchY := h * rng.Range(0.46, 0.62)
		end := rd.Scale(reach)
		end.Y = branchY
		mid := fork.Add(end.Sub(fork).Scale(0.52)).Add(upv.Scale(h * 0.035))
		appendTaperedBranch(m, []math3d.Vec3{fork, mid, end},
			[]float32{trunkR * 0.46, trunkR * 0.27, trunkR * 0.095}, 4, wood, spec.seed+50+uint64(j)*13)
		rx := w * rng.Range(0.42, 0.50)
		ry := h * rng.Range(0.105, 0.132)
		leafLen := h * 0.075 * (0.92 + 0.12*rng.Range(0, 1))
		lobes = append(lobes, leafLobe{
			center: end.Add(upv.Scale(h * 0.045)),
			rx:     rx, ry: ry, rz: rx * (0.90 + 0.18*rng.Range(0, 1)),
			leafLen: leafLen, leafHalfW: leafLen * 0.43,
			count: 22 + int(rng.Range(0, 4)),
			light: 0.78 + 0.14*(branchY/h-0.42),
			seed:  spec.seed + 500 + uint64(j)*1319,
		})
	}
	// One small cap lobe above the upper tier keeps tall trees from ending in
	// a flat top and gives the crown a rounded old-style dome silhouette.
	topCap := leafLobe{
		center: math3d.Vec3{X: peak.X, Y: h * 0.80, Z: peak.Z},
		rx:     w * 0.38, ry: h * 0.100, rz: w * 0.38,
		leafLen: h * 0.070, leafHalfW: h * 0.030,
		count: 22, light: 1.02, seed: spec.seed + 4001,
	}
	lobes = append(lobes, topCap)

	foliageStart := len(m.Vertices)
	for _, lobe := range lobes {
		appendLobeLeaves(m, lobe, leafBase, leafTip, 1.0)
	}
	roundCrown(m, foliageStart, 0.40, 0.26)
	return m
}
