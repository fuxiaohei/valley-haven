package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// ConiferStyleCount is the number of conifer archetypes shown in the preview:
// dense spruce/fir, open pine, umbrella stone pine and columnar cypress.
func ConiferStyleCount() int { return 4 }

// ConiferMesh builds one randomized individual of a conifer archetype. The
// silhouette follows the old conifer direction: tiers of leaves stacked from
// top to bottom and hanging downward around the trunk. Instead of simple
// continuous skirts, each tier combines a dark low-poly core with many
// individual drooping leaves, so the outline keeps the old pine/ spruce shape
// while gaining leaf detail.
func ConiferMesh(style int, seed uint64) *mesh.PropMesh {
	if style < 0 {
		style = -style
	}
	switch style % 4 {
	case 0:
		return buildLayeredConifer(layeredConiferSpec{
			seed: mixSeed(seed, 1, 0xc0a1), height: 10.4, spread: 2.15, trunkR: 0.29,
			tiers: 9, start: 0.14, topRadius: 0.10,
			leafLen: 0.96, leafHalfW: 0.25, countScale: 1.35, droop: 0.48,
			base: 0x1b3a2b, tip: 0x567b52, wood: 0x6d5540,
		})
	case 1:
		return buildLayeredConifer(layeredConiferSpec{
			seed: mixSeed(seed, 2, 0xc0a2), height: 9.8, spread: 2.75, trunkR: 0.29,
			tiers: 6, start: 0.36, topRadius: 0.12,
			leafLen: 1.12, leafHalfW: 0.29, countScale: 1.15, droop: 0.42,
			base: 0x23412a, tip: 0x6b8742, wood: 0x76563f,
		})
	case 2:
		return buildLayeredConifer(layeredConiferSpec{
			seed: mixSeed(seed, 3, 0xc0a3), height: 9.2, spread: 2.95, trunkR: 0.30,
			tiers: 5, start: 0.44, topRadius: 0.46,
			leafLen: 1.06, leafHalfW: 0.27, countScale: 1.15, droop: 0.38,
			base: 0x24422b, tip: 0x69864a, wood: 0x806045, umbrella: true,
		})
	default:
		return buildLayeredConifer(layeredConiferSpec{
			seed: mixSeed(seed, 4, 0xc0a4), height: 9.6, spread: 1.12, trunkR: 0.22,
			tiers: 11, start: 0.12, topRadius: 0.14,
			leafLen: 0.58, leafHalfW: 0.17, countScale: 1.30, droop: 0.20,
			base: 0x1e3c2f, tip: 0x597c58, wood: 0x6b5542, columnar: true,
		})
	}
}

type layeredConiferSpec struct {
	seed                   uint64
	height, spread, trunkR float32
	tiers                  int
	start, topRadius       float32
	leafLen, leafHalfW     float32
	countScale, droop      float32
	base, tip, wood        uint32
	umbrella, columnar     bool
}

func buildLayeredConifer(spec layeredConiferSpec) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	rng := mesh.Rand{State: spec.seed}
	h := spec.height * (0.92 + 0.16*mesh.Hash(spec.seed^0x1a2b))
	spread := spec.spread * (0.92 + 0.16*mesh.Hash(spec.seed^0x2b3c))
	tone := 0.90 + 0.20*mesh.Hash(spec.seed^0x4d5e)
	leafLen := spec.leafLen * (0.90 + 0.20*mesh.Hash(spec.seed^0x3c4d))
	leafHalfW := spec.leafHalfW * (0.90 + 0.20*mesh.Hash(spec.seed^0x3c4d))
	baseCol := srgbHex(spec.base).Scale(tone)
	tipCol := srgbHex(spec.tip).Scale(tone * (0.95 + 0.10*mesh.Hash(spec.seed^0x5e6f)))
	wood := srgbHex(spec.wood)
	upv := up()
	phase := rng.Range(0, 2*math.Pi)

	leanDir := radial(rng.Range(0, 2*math.Pi))
	trunkTop := h * 0.95
	trunkPts := []math3d.Vec3{
		upv.Scale(-0.16),
		leanDir.Scale(spread * 0.022).Add(upv.Scale(h * 0.22)),
		leanDir.Scale(spread * 0.045).Add(upv.Scale(h * 0.55)),
		leanDir.Scale(spread * 0.070).Add(upv.Scale(trunkTop)),
	}
	appendTaperedBranch(m, trunkPts,
		[]float32{spec.trunkR * 1.24, spec.trunkR * 0.90, spec.trunkR * 0.50, spec.trunkR * 0.10},
		5, wood, spec.seed+7)
	foliageStart := len(m.Vertices)

	// A dark low-poly core cone/skirt behind the leaf rings gives the crown
	// body (and hides the trunk/backside gaps) without replacing the leaves.
	addTierCore := func(y, radius, tierH, light float32) {
		const sides = 7
		top := math3d.Vec3{Y: y + tierH*0.55}
		topCol := lerp3(baseCol, tipCol, 0.35).Scale((0.74 + 0.25*light))
		topIdx := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices, mesh.PropVertex{
			Pos: top, Normal: upv,
			Color: math3d.Vec4{X: topCol.X, Y: topCol.Y, Z: topCol.Z, W: 1},
		})
		midAt := func(a float32, rr, yy float32) (math3d.Vec3, math3d.Vec3) {
			rd := radial(a)
			pos := math3d.Vec3{X: rd.X * rr, Y: yy, Z: rd.Z * rr}
			normal := safeNorm(rd.Add(upv.Scale(0.75)), upv)
			return pos, normal
		}
		midStart := uint32(len(m.Vertices))
		outerStart := midStart + sides
		for k := 0; k < sides; k++ {
			a := phase + float32(k)*2*math.Pi/float32(sides)
			midPos, midN := midAt(a, radius*0.58, y+tierH*0.22)
			midC := lerp3(baseCol, tipCol, 0.20).Scale(0.60 + 0.24*light)
			m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: midPos, Normal: midN,
				Color: math3d.Vec4{X: midC.X, Y: midC.Y, Z: midC.Z, W: 1}})
			outerPos, outerN := midAt(a, radius, y-tierH*0.18)
			outerC := baseCol.Scale(0.48 + 0.20*light)
			m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: outerPos, Normal: outerN,
				Color: math3d.Vec4{X: outerC.X, Y: outerC.Y, Z: outerC.Z, W: 1}})
		}
		for k := 0; k < sides; k++ {
			n := (k + 1) % sides
			m.Indices = append(m.Indices,
				topIdx, midStart+uint32(k), midStart+uint32(n),
				midStart+uint32(k), outerStart+uint32(k), outerStart+uint32(n),
				midStart+uint32(k), outerStart+uint32(n), midStart+uint32(n),
			)
		}
	}

	start := spec.start
	for ti := 0; ti < spec.tiers; ti++ {
		t := float32(ti) / float32(max(1, spec.tiers-1)) // 0 bottom .. 1 top
		y := h*(start+(0.88-start)*t) + rng.Range(-h*0.008, h*0.008)
		radius := spread * (spec.topRadius + (1-spec.topRadius)*(1-t))
		if spec.columnar {
			radius = spread * (0.82 + 0.24*float32(math.Sin(float64(math.Pi*(0.12+0.80*t))))) * (1 - 0.18*t)
		}
		if spec.umbrella {
			// Flat-topped crown: top tiers stay broad and shorten vertically.
			radius = spread * (spec.topRadius + (1-spec.topRadius)*float32(math.Pow(float64(1-t), 0.72)))
		}
		tierH := h * (0.125 - 0.048*t)
		if spec.columnar {
			tierH = h * (0.085 - 0.025*t)
		}
		lightTier := 0.62 + 0.42*t
		addTierCore(y, radius, tierH, lightTier)

		// Outer leaf ring: leaves fan out around the tier rim and hang down,
		// keeping the old downward-stacked bough orientation.
		outerCount := int(math.Round(float64(radius * 14 * spec.countScale)))
		if outerCount < 14 {
			outerCount = 14
		}
		if outerCount > 30 {
			outerCount = 30
		}
		if spec.columnar {
			outerCount = int(math.Round(float64(radius * 15 * spec.countScale)))
			if outerCount < 14 {
				outerCount = 14
			}
			if outerCount > 24 {
				outerCount = 24
			}
		}
		for k := 0; k < outerCount; k++ {
			hz := func(n uint64) float32 {
				return mesh.Hash(spec.seed ^ (uint64(ti*97+k*13) * 0x9e3779b9) ^ (n * 0xbf58476d))
			}
			angle := phase + float32(ti)*0.83 + 2*math.Pi*float32(k)/float32(outerCount) + (hz(1)-0.5)*0.28
			rd := radial(angle)
			tangent := math3d.Vec3{X: -rd.Z, Z: rd.X}
			root := math3d.Vec3{
				X: rd.X * radius * 0.86,
				Y: y + tierH*(0.10+0.10*hz(2)),
				Z: rd.Z * radius * 0.86,
			}
			down := spec.droop * (0.72 + 0.48*hz(3))
			dir := rd.Scale(0.82).
				Add(tangent.Scale((hz(4) - 0.5) * 0.55)).
				Add(upv.Scale(0.16 - down))
			dir = safeNorm(dir, rd)
			face := safeNorm(upv.Scale(0.80).Add(rd.Scale(0.46)).Add(tangent.Scale((hz(5)-0.5)*0.20)), upv)
			size := leafLen * (0.78 + 0.45*hz(6)) * (0.94 + 0.10*(1-t))
			hw := leafHalfW * (0.82 + 0.32*hz(7)) * (0.94 + 0.10*(1-t))
			light := lightTier * (0.86 + 0.28*hz(8))
			appendConiferLeaf(m, root.Add(rd.Scale(-radius*0.07)), dir, face, size, hw, light, baseCol, tipCol,
				spec.seed+1000+uint64(ti*211+k*17))
		}
		// Inner ring fills the tier top with shorter upward/outward leaves.
		innerCount := max(6, outerCount/2)
		for k := 0; k < innerCount; k++ {
			hz := func(n uint64) float32 {
				return mesh.Hash(spec.seed ^ (uint64(ti*131+k*19+7) * 0x9e3779b9) ^ (n * 0x94d049bb))
			}
			angle := phase + float32(ti)*0.83 + math.Pi/float32(innerCount) + 2*math.Pi*float32(k)/float32(innerCount) + (hz(1)-0.5)*0.30
			rd := radial(angle)
			root := math3d.Vec3{
				X: rd.X * radius * 0.50,
				Y: y + tierH*(0.48+0.10*hz(2)),
				Z: rd.Z * radius * 0.50,
			}
			dir := safeNorm(rd.Scale(0.64).Add(upv.Scale(0.18-spec.droop*0.35*(0.7+0.5*hz(3)))).
				Add(math3d.Vec3{X: -rd.Z, Z: rd.X}.Scale((hz(4)-0.5)*0.35)), upv)
			face := safeNorm(upv.Scale(0.85).Add(rd.Scale(0.38)), upv)
			size := leafLen * (0.66 + 0.34*hz(5)) * (0.94 + 0.08*(1-t))
			hw := leafHalfW * (0.76 + 0.28*hz(6)) * (0.94 + 0.08*(1-t))
			appendConiferLeaf(m, root, dir, face, size, hw, lightTier*(0.96+0.22*hz(7)), baseCol, tipCol,
				spec.seed+3000+uint64(ti*173+k*23))
		}
	}
	// Spire tip: a few upright leaves close the top point.
	topY := h * (start + (0.88 - start))
	for k := 0; k < 5; k++ {
		a := phase + float32(k)*1.26
		rd := radial(a)
		dir := safeNorm(upv.Scale(0.72).Add(rd.Scale(0.52)), upv)
		face := safeNorm(upv.Scale(0.82).Add(rd.Scale(0.36)), upv)
		root := math3d.Vec3{X: rd.X * spread * spec.topRadius * 0.55, Y: topY + h*0.005, Z: rd.Z * spread * spec.topRadius * 0.55}
		appendConiferLeaf(m, root, dir, face, leafLen*0.62, leafHalfW*0.72, 1.04, baseCol, tipCol,
			spec.seed+5000+uint64(k*29))
	}
	roundCrown(m, foliageStart, 0.46, 0.20)
	return m
}
