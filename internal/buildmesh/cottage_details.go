package buildmesh

import (
	"math"
	"valleyhaven/internal/mesh"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// A shallow reed canopy on the work end of the house. Posts sit on stone
// shoes; knee braces meet the outer beam in both directions.
func (b *structureBuilder) leanTo(seed uint64) {
	wood := mesh.HexLinear(0x9b5f38)
	for _, s := range []float32{-1, 1} {
		z := s * 0.644
		shoe := len(b.m.Vertices)
		b.box(1.91, -0.15, z-0.067, 2.045, 0.14, z+0.067, mesh.HexLinear(0xc0b099))
		b.gradeY(shoe, len(b.m.Vertices), math3d.Vec3{X: 0.93, Y: 0.96, Z: 1.02}, math3d.Vec3{X: 1.05, Y: 1.02, Z: 0.94})
		b.mark(shoe, len(b.m.Vertices), matStone)
		post := len(b.m.Vertices)
		b.box(1.928, 0.12, z-0.043, 2.018, 1.29, z+0.043, wood)
		b.gradeY(post, len(b.m.Vertices), math3d.Vec3{X: 0.96, Y: 0.93, Z: 0.86}, math3d.Vec3{X: 0.69, Y: 0.62, Z: 0.54})
		joint := math3d.Vec3{X: 1.97, Y: 0.94, Z: z}
		b.beam(joint, math3d.Vec3{X: 1.97, Y: 1.27, Z: z * 0.53}, 0.055, 0.055, wood)
		b.beam(joint, math3d.Vec3{X: 1.65, Y: 1.34, Z: z}, 0.055, 0.055, wood)
		b.beam(math3d.Vec3{X: 1.35, Y: 1.4, Z: z}, math3d.Vec3{X: 2.09, Y: 1.265, Z: z}, 0.074, 0.078, mesh.HexLinear(0xa5683e))
		// Pale rope lashing where the brace meets the post.
		lashing := len(b.m.Vertices)
		mesh.AppendLimb(b.m, math3d.Vec3{X: 1.973, Y: 0.925, Z: z}, math3d.Vec3{X: 1.973, Y: 0.963, Z: z}, 0.052, 0.052, 7, mesh.HexLinear(0xf1d29a))
		b.mark(lashing, len(b.m.Vertices), matRope)
	}
	b.box(1.93, 1.238, -0.76, 2.01, 1.31, 0.76, mesh.HexLinear(0x8f5834))
	b.beam(math3d.Vec3{X: 1.35, Y: 1.43, Z: 0}, math3d.Vec3{X: 2.06, Y: 1.28, Z: 0}, 1.50, 0.065, mesh.HexLinear(0x86512d))

	cols := 60
	if b.detail {
		cols = 180
	}
	if b.style.Roof == RoofLayered {
		cols = 40
		if b.detail {
			cols = 112
		}
	}
	const halfW = float32(0.765)
	strawBase := shadeLin(mesh.HexLinear(0xfacb70), 0.95+0.08*mesh.Hash(seed+513))
	first := len(b.m.Vertices)
	// Three overlapping courses, sloping out from the wall to a thick
	// drooping lip. Each starts in the dark shadow under the previous lip.
	type course struct {
		rootX, rootY, edgeX, edgeY float32
		lip, fringe, shadow        float32
	}
	courses := [3]course{
		{1.335, 1.512, 1.565, 1.462, 0.032, 0.042, 0.60},
		{1.515, 1.449, 1.815, 1.406, 0.036, 0.056, 0.52},
		{1.760, 1.403, 2.042, 1.350, 0.048, 0.076, 0.50},
	}
	edgeWobble := func(ci int, z float32) float32 {
		return 0.016 * float32(math.Sin(float64(z*7.1+float32(ci)*1.3+float32(seed%5))))
	}
	waveAt := func(ci int, z float32) float32 {
		return 0.010*float32(math.Sin(float64(z*4.6+float32(ci)*1.1+float32(seed%11)))) + 0.005*float32(math.Sin(float64(z*10.5+float32(ci)*0.7+1.7)))
	}
	for ci, spec := range courses {
		var lastRoot, lastEdge, lastLip math3d.Vec3
		for i := 0; i <= cols; i++ {
			z := -halfW + 2*halfW*float32(i)/float32(cols)
			hash := func(k uint64) float32 { return mesh.Hash(seed + uint64(ci)*1013 + uint64(i)*137 + k*977) }
			if i > 0 && i < cols {
				z += 0.015 * (hash(11) - 0.5)
			}
			wave := waveAt(ci, z)
			root := math3d.Vec3{X: spec.rootX + 0.010*(hash(11)-0.5), Y: spec.rootY + wave*0.55, Z: z}
			v := hash(14)
			edgeX := spec.edgeX + edgeWobble(ci, z) + 0.012*(v-0.5)
			droop := 0.024 * (z / halfW) * (z / halfW)
			edge := math3d.Vec3{X: edgeX, Y: spec.edgeY + wave - 0.010*v - droop, Z: z}
			lipY := spec.lip * (0.72 + 0.38*hash(20))
			lip := edge.Add(math3d.Vec3{X: -0.010, Y: -lipY})
			if i > 0 {
				n := math3d.Vec3{X: 0.21, Y: 1}.Norm()
				tone := 0.94 + 0.060*float32(math.Sin(float64(z*3.5+float32(ci)*1.7+float32(seed%7)))) + 0.045*(hash(23)-0.5)
				col := shadeLin(strawBase, tone)
				start := len(b.m.Vertices)
				b.quadRaw(lastRoot, root, edge, lastEdge, n, col)
				rootMul := math3d.Vec3{X: 0.58, Y: 0.49, Z: 0.37}
				if ci > 0 {
					rootMul = math3d.Vec3{X: 0.43, Y: 0.35, Z: 0.26}
				}
				tipMul := math3d.Vec3{X: 1.10, Y: 1.045, Z: 0.86}
				b.setRGB(start, tintLin(col, rootMul))
				b.setRGB(start+1, tintLin(col, rootMul))
				b.setRGB(start+2, tintLin(col, tipMul))
				b.setRGB(start+3, tintLin(col, tipMul))
				// Thick rounded lip and its shadowed underside.
				start = len(b.m.Vertices)
				b.quadRaw(lastEdge, edge, lip, lastLip, math3d.Vec3{X: 1, Y: 0.15}, shadeLin(col, 0.93))
				lipTint := tintLin(col, math3d.Vec3{X: 1.01, Y: 0.92, Z: 0.74})
				b.setRGB(start, tintLin(col, tipMul))
				b.setRGB(start+1, tintLin(col, tipMul))
				b.setRGB(start+2, lipTint)
				b.setRGB(start+3, lipTint)
				// Two uneven wisps per strip; adjacent strips vary enough to
				// avoid a regular saw-tooth canopy edge.
				for k := 0; k < 2; k++ {
					hv, hz := hash(uint64(30+k)), hash(uint64(40+k))
					axisLip := lastLip.Add(lip.Sub(lastLip).Scale(0.16 + 0.32*hz*float32(k)))
					otherLip := axisLip.Add(lip.Sub(lastLip).Scale(0.28 + 0.20*hv))
					drop := spec.fringe * (0.42 + 0.80*hv)
					out := 0.018 + 0.018*hv
					tip := axisLip.Add(otherLip).Scale(0.5).Add(math3d.Vec3{X: out, Y: -drop, Z: 0.022 * (hz - 0.5)})
					bs := len(b.m.Vertices)
					b.triRaw(axisLip, otherLip, tip, n, tintLin(col, tipMul))
					b.setRGB(bs, lipTint)
					b.setRGB(bs+1, lipTint)
					b.setRGB(bs+2, tintLin(col, math3d.Vec3{X: 1.11, Y: 1.04, Z: 0.84}))
				}
			}
			lastRoot, lastEdge, lastLip = root, edge, lip
		}
	}
	// Loose overlapping folds break up the straight weave on both the upper
	// and lower courses, just like the small tufts on the main roof.
	canopyAt := func(ci int, x, z float32) math3d.Vec3 {
		spec := courses[ci]
		edgeX := spec.edgeX + edgeWobble(ci, z)
		t := mesh.Clamp01((x - spec.rootX) / (edgeX - spec.rootX))
		droop := 0.024 * (z / halfW) * (z / halfW)
		return math3d.Vec3{X: x, Y: spec.rootY + (spec.edgeY-spec.rootY)*t + waveAt(ci, z) - 0.010*t*t - droop*t, Z: z}
	}
	cn := math3d.Vec3{X: 0.21, Y: 1}.Norm()
	for ci, spec := range courses {
		spanX := spec.edgeX - spec.rootX
		folds := 15
		if b.detail {
			folds = 75
		}
		if b.style.Roof == RoofLayered {
			folds = 12
			if b.detail {
				folds = 48
			}
		}
		for k := 0; k < folds; k++ {
			fn := func(n uint64) float32 { return mesh.Hash(seed + uint64(ci)*1777 + uint64(k)*347 + n*977) }
			h1, h2, h3 := fn(1), fn(2), fn(3)
			zc := -0.66 + 1.32*h1
			xa := spec.rootX + 0.055 + max(0.01, spanX-0.16)*h2
			xb := min(spec.edgeX-0.025, xa+0.065+0.060*h3)
			xm := (xa + xb) * 0.5
			hw := 0.028 + 0.036*h3
			base := canopyAt(ci, xa, zc).Add(cn.Scale(0.024))
			tip := canopyAt(ci, xb, zc+0.07*(h2-0.5)).Add(cn.Scale(0.032))
			left := canopyAt(ci, xm, zc-hw).Add(cn.Scale(0.012))
			right := canopyAt(ci, xm, zc+hw).Add(cn.Scale(0.012))
			tint := shadeLin(strawBase, 0.90+0.16*h1)
			rootCol := tintLin(tint, math3d.Vec3{X: 0.76, Y: 0.67, Z: 0.51})
			wingCol := tintLin(tint, math3d.Vec3{X: 0.99 + 0.04*h2, Y: 0.955 + 0.035*h2, Z: 0.84})
			tipCol := tintLin(tint, math3d.Vec3{X: 1.085, Y: 1.035, Z: 0.87})
			start := len(b.m.Vertices)
			b.triHint(base, tip, left, cn, wingCol)
			b.setRGB(start, rootCol)
			b.setRGB(start+1, tipCol)
			b.setRGB(start+2, wingCol)
			start = len(b.m.Vertices)
			b.triHint(base, right, tip, cn, wingCol)
			b.setRGB(start, rootCol)
			b.setRGB(start+1, wingCol)
			b.setRGB(start+2, tipCol)
		}
	}
	// The lean-to runs across the house, so comb these reeds along X while
	// storing the across-slope coordinate in Z.
	for i := first; i < len(b.m.Vertices); i++ {
		v := &b.m.Vertices[i]
		v.Color.W = 0.75 + 0.05*max(-1.9, min(1.9, v.Pos.Z))
	}
	// Hooped water butt under the canopy.
	center := math3d.Vec3{X: 1.69, Z: -0.37}
	ring := func(y float32) math3d.Vec3 { return center.Add(math3d.Vec3{Y: y}) }
	buttSides := 10
	if b.detail {
		buttSides = 16
		if b.style.Roof == RoofLayered {
			buttSides = 12
		}
	}
	mesh.AppendLimb(b.m, ring(-0.07), ring(0.185), 0.138, 0.163, buttSides, wood)
	mesh.AppendLimb(b.m, ring(0.185), ring(0.37), 0.163, 0.143, buttSides, wood)
	for _, y := range []float32{0.09, 0.28} {
		mesh.AppendLimb(b.m, ring(y), ring(y+0.025), 0.16, 0.16, buttSides, mesh.HexLinear(0x413126))
	}
	mesh.AppendLimb(b.m, ring(0.37), ring(0.33), 0.143, 0.002, buttSides, mesh.HexLinear(0x38271d))
}

// A low bench and planted trough flank the stone steps, leaving the yard
// itself free. All details live in the house mesh, not the vegetation layer.
func (b *structureBuilder) doorstepProps(seed uint64) {
	wood := mesh.HexLinear(0xb17a49)
	for _, s := range []float32{-1, 1} {
		for _, x := range []float32{0.62, 1.14} {
			leg := len(b.m.Vertices)
			b.box(s*x-0.038, -0.14, 0.906, s*x+0.038, 0.236, 1.073, shadeLin(wood, 0.86))
			b.gradeY(leg, len(b.m.Vertices), math3d.Vec3{X: 0.96, Y: 0.94, Z: 0.88}, math3d.Vec3{X: 0.69, Y: 0.63, Z: 0.55})
		}
	}
	for i := 0; i < 2; i++ {
		z := 0.875 + float32(i)*0.12
		start := len(b.m.Vertices)
		b.box(-1.23, 0.21, z, -0.53, 0.265, z+0.113, wood)
		b.gradeY(start, len(b.m.Vertices), math3d.Vec3{X: 0.96, Y: 0.94, Z: 0.89}, math3d.Vec3{X: 1.04, Y: 1.02, Z: 0.95})
	}
	b.box(0.554, 0.17, 0.898, 1.225, 0.319, 1.117, mesh.HexLinear(0x47321a))
	for _, x := range []float32{0.54, 1.24} {
		b.box(x-0.021, 0.152, 0.869, x+0.021, 0.355, 1.149, wood)
	}
	for _, z := range []float32{0.88, 1.131} {
		b.box(0.524, 0.152, z-0.019, 1.256, 0.355, z+0.019, wood)
	}
	plantCount := 22
	if b.detail {
		plantCount = 44
	}
	for i := 0; i < plantCount; i++ {
		v := mesh.Hash(seed + uint64(i)*73)
		p := math3d.Vec3{X: 0.61 + float32(i)*0.026, Y: 0.314, Z: 0.945 + 0.105*v}
		tip := p.Add(math3d.Vec3{X: 0.12 * (v - 0.5), Y: 0.08 + 0.13*mesh.Hash(seed+uint64(i)*31), Z: 0.13 * (v - 0.5)})
		b.triRaw(p, p.Add(math3d.Vec3{X: 0.056}), tip, math3d.Vec3Up(), shadeLin(mesh.HexLinear(0x90963b), 0.59+0.74*v))
	}
}
