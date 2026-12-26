package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// GrassStyleCount is the number of ground-cover archetypes: short meadow,
// tall fountaining tuft, thin wild grass and dry seeding stalks.
func GrassStyleCount() int { return 4 }

// GrassMesh builds one randomized grass clump. Every style is a tuft of
// narrow, folded, three-segment blades tapering to a single point — separate
// from tree/shrub leaf sprigs and woody stems.
func GrassMesh(style int, seed uint64) *mesh.PropMesh {
	specs := []grassSpec{
		{seed: 0x6a11, blades: 10, height: 1.00, width: 1.00, dryBias: 0.00, seedHeads: 0},
		{seed: 0x6a22, blades: 11, height: 1.12, width: 1.05, dryBias: 0.10, seedHeads: 0},
		{seed: 0x6a33, blades: 10, height: 0.96, width: 0.82, dryBias: 0.25, seedHeads: 1},
		{seed: 0x6a44, blades: 9, height: 0.95, width: 0.90, dryBias: 0.55, seedHeads: 2},
	}
	if style < 0 {
		style = -style
	}
	s := specs[style%len(specs)]
	s.seed = mixSeed(seed, uint64(style)+1, s.seed)
	return buildGrass(s)
}

// GrassStyles returns one fixed showcase clump per grass archetype.
func GrassStyles() []*mesh.PropMesh {
	out := make([]*mesh.PropMesh, 0, GrassStyleCount())
	for i := 0; i < GrassStyleCount(); i++ {
		out = append(out, GrassMesh(i, 0x6000))
	}
	return out
}

type grassSpec struct {
	seed      uint64
	blades    int
	height    float32
	width     float32
	dryBias   float32
	seedHeads int
}

func buildGrass(spec grassSpec) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	seed := spec.seed
	seed = mixSeed(seed, 1, spec.seed)
	rng := mesh.Rand{State: seed}
	upv := up()
	phase := rng.Range(0, 2*math.Pi)
	rootCol := srgbHex(0x263e21)
	midCol := srgbHex(0x4d6c30)
	tipCol := srgbHex(0x81994b)
	dryCol := srgbHex(0xa38e55)
	heightScale := spec.height * (0.92 + 0.16*mesh.Hash(seed^0x7171))
	widthScale := spec.width * (0.92 + 0.16*mesh.Hash(seed^0x8282))

	lerpCol := func(t float32) math3d.Vec3 {
		switch {
		case t < 0.55:
			return lerp3(rootCol, midCol, smooth01(t/0.55))
		default:
			return lerp3(midCol, tipCol, smooth01((t-0.55)/0.45))
		}
	}

	for i := 0; i < spec.blades; i++ {
		angle := phase + float32(i)*2.3999632 + rng.Range(-0.24, 0.24)
		root := radial(angle).Scale(rng.Range(0.012, 0.135))
		root.Y = -0.028
		leanAngle := angle + rng.Range(-0.78, 0.78)
		ld := radial(leanAngle)
		height := rng.Range(0.34, 0.68) * heightScale
		reach := rng.Range(0.18, 0.46) * heightScale
		droop := rng.Range(0.0, 1.0)
		p1 := root.Add(ld.Scale(reach * 0.22)).Add(upv.Scale(height * 0.44))
		p2 := root.Add(ld.Scale(reach * 0.70)).Add(upv.Scale(height * 0.88))
		tip := root.Add(ld.Scale(reach)).Add(upv.Scale(height))
		tip.Y -= height * 0.10 * droop
		bez := func(t float32) math3d.Vec3 {
			u := 1 - t
			return root.Scale(u * u * u).
				Add(p1.Scale(3 * u * u * t)).
				Add(p2.Scale(3 * u * t * t)).
				Add(tip.Scale(t * t * t))
		}

		halfW := rng.Range(0.028, 0.054) * heightScale * widthScale
		shade := 0.88 + 0.26*mesh.Hash(seed+uint64(i)*97+3)
		// Dry blades match the straw-coloured tufts in the meadow reference.
		dry := float32(0)
		if i%5 == 2 || mesh.Hash(seed+uint64(i)*53+11) > 0.80 {
			dry = 0.55 + 0.32*mesh.Hash(seed+uint64(i)*29+5)
		}
		if spec.dryBias > 0 {
			dry = clamp01(dry + spec.dryBias*(0.6+0.4*mesh.Hash(seed+uint64(i)*61+7)))
		}
		stationT := [...]float32{0.0, 0.34, 0.68}
		stationW := [...]float32{0.52, 1.0, 0.72}
		baseIdx := uint32(len(m.Vertices))
		for k, t := range stationT {
			p := bez(t)
			eps := float32(0.02)
			t0 := max(0, t-eps)
			t1 := min(1, t+eps)
			tangent := safeNorm(bez(t1).Sub(bez(t0)), upv)
			side := safeNorm(tangent.Cross(upv), radial(angle+math.Pi/2))
			foldN := safeNorm(upv.Add(radial(leanAngle).Scale(0.22)), upv)
			hw := halfW * stationW[k] * (1 + 0.10*mesh.Hash(seed+uint64(i)*41+uint64(k)))
			ridge := hw * 0.55
			edgeDrop := hw * 0.12
			left := p.Sub(side.Scale(hw)).Sub(foldN.Scale(edgeDrop))
			center := p.Add(foldN.Scale(ridge))
			right := p.Add(side.Scale(hw)).Sub(foldN.Scale(edgeDrop))

			nL := safeNorm(foldN.Sub(side.Scale(0.38)).Add(tangent.Scale(0.06)), upv)
			nC := safeNorm(foldN.Add(tangent.Scale(0.05)), upv)
			nR := safeNorm(foldN.Add(side.Scale(0.38)).Add(tangent.Scale(0.06)), upv)

			c := lerpCol(t)
			if dry > 0 {
				c = lerp3(c, dryCol, dry*smooth01(t)*0.72)
			}
			col := func(bright float32) math3d.Vec4 {
				b := bright * shade * (0.72 + 0.42*smooth01(t))
				return math3d.Vec4{X: c.X * b, Y: c.Y * b, Z: c.Z * b, W: 1}
			}
			m.Vertices = append(m.Vertices,
				mesh.PropVertex{Pos: left, Normal: nL, Color: col(0.86)},
				mesh.PropVertex{Pos: center, Normal: nC, Color: col(1.08)},
				mesh.PropVertex{Pos: right, Normal: nR, Color: col(0.86)},
			)
		}
		tipN := safeNorm(upv.Add(radial(leanAngle).Scale(0.25)), upv)
		tipC := lerp3(midCol, tipCol, 1)
		if dry > 0 {
			tipC = lerp3(tipC, dryCol, dry*0.85)
		}
		bt := 1.14 * shade
		tipIdx := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices, mesh.PropVertex{
			Pos: tip, Normal: tipN,
			Color: math3d.Vec4{X: tipC.X * bt, Y: tipC.Y * bt, Z: tipC.Z * bt, W: 1},
		})
		for k := 0; k < 2; k++ {
			a := baseIdx + uint32(k*3)
			b := baseIdx + uint32((k+1)*3)
			m.Indices = append(m.Indices,
				a, a+1, b+1, a, b+1, b,
				a+1, a+2, b+2, a+1, b+2, b+1,
			)
		}
		last := baseIdx + 6
		m.Indices = append(m.Indices, last, last+1, tipIdx, last+1, last+2, tipIdx)
	}

	// Seeding grass types add a few golden stalks with small pointed grains.
	stalkCol := srgbHex(0x6d7f42)
	grainBase := srgbHex(0x86733e)
	grainTip := srgbHex(0xc2a864)
	for hIdx := 0; hIdx < spec.seedHeads; hIdx++ {
		angle := phase + 1.1 + float32(hIdx)*2.4 + rng.Range(-0.4, 0.4)
		dir := radial(angle)
		base := dir.Scale(rng.Range(0.02, 0.09))
		base.Y = -0.02
		stalkH := rng.Range(0.62, 0.86) * heightScale
		reach := rng.Range(0.10, 0.22) * heightScale
		mid := base.Add(dir.Scale(reach * 0.42)).Add(upv.Scale(stalkH * 0.55))
		top := base.Add(dir.Scale(reach)).Add(upv.Scale(stalkH))
		stalk := []math3d.Vec3{base, mid, top}
		appendTaperedBranch(m, stalk, []float32{0.010, 0.007, 0.003}, 3, stalkCol, seed+700+uint64(hIdx)*37)
		for k := 0; k < 6; k++ {
			t := 0.64 + 0.045*float32(k)
			pos := samplePath(stalk, t)
			sideAz := angle + math.Pi/2 + float32(k%2)*math.Pi + rng.Range(-0.35, 0.35)
			sd := radial(sideAz)
			nd := safeNorm(upv.Scale(0.78).Add(sd.Scale(0.45)).Add(dir.Scale(0.16)), upv)
			face := safeNorm(upv.Add(sd.Scale(0.18)), upv)
			appendNeedle(m, pos, nd, face,
				0.090+0.045*mesh.Hash(seed+uint64(hIdx*31+k*7+3)),
				0.026+0.012*mesh.Hash(seed+uint64(hIdx*19+k*11+5)),
				0.96+0.12*mesh.Hash(seed+uint64(hIdx*13+k*17+9)),
				grainBase, grainTip, seed+900+uint64(hIdx*43+k*7))
		}
	}
	return m
}
