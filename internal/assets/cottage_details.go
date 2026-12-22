package assets

import "github.com/nsgo-dev/nsgo-game/pkg/math3d"

// A shallow reed canopy on the work end of the house. Posts sit on stone
// shoes; knee braces meet the outer beam in both directions.
func (b *structureBuilder) leanTo(seed uint64) {
	wood := HexLinear(0x86512d)
	for _, s := range []float32{-1, 1} {
		z := s * 0.644
		b.box(1.91, -0.15, z-0.067, 2.045, 0.14, z+0.067, HexLinear(0xb7a88e))
		b.box(1.928, 0.12, z-0.043, 2.018, 1.29, z+0.043, wood)
		joint := math3d.Vec3{X: 1.97, Y: 0.94, Z: z}
		b.beam(joint, math3d.Vec3{X: 1.97, Y: 1.26, Z: z * 0.53}, 0.055, 0.055, wood)
		b.beam(joint, math3d.Vec3{X: 1.65, Y: 1.34, Z: z}, 0.055, 0.055, wood)
		b.beam(math3d.Vec3{X: 1.35, Y: 1.4, Z: z}, math3d.Vec3{X: 2.09, Y: 1.245, Z: z}, 0.074, 0.078, wood)
	}
	b.box(1.93, 1.238, -0.76, 2.01, 1.31, 0.76, wood)
	b.beam(math3d.Vec3{X: 1.35, Y: 1.43, Z: 0}, math3d.Vec3{X: 2.06, Y: 1.28, Z: 0}, 1.50, 0.065, HexLinear(0x754424))
	first := len(b.m.Vertices)
	var lastRoot, lastEdge math3d.Vec3
	for i := 0; i <= 60; i++ {
		z := float32(i-30) * 0.0255
		v := mapgenHash(seed + uint64(i)*137)
		root := math3d.Vec3{X: 1.35, Y: 1.49, Z: z}
		edge := math3d.Vec3{X: 2.055 + v*0.038, Y: 1.35 - v*0.022, Z: z}
		if i > 0 {
			straw := shadeLin(HexLinear(0xd9a45c), 0.79+0.27*v)
			n := math3d.Vec3{X: 0.2, Y: 1}
			b.quadRaw(lastRoot, lastEdge, edge, root, n, straw)
			down := math3d.Vec3{Y: -0.069}
			b.quadRaw(lastEdge, edge, edge.Add(down), lastEdge.Add(down), math3d.Vec3{X: 1}, shadeLin(straw, 0.63))
			tip := edge.Add(math3d.Vec3{X: 0.026, Y: -0.025 * v, Z: -0.012})
			b.triRaw(lastEdge, edge, tip, n, straw)
		}
		lastRoot, lastEdge = root, edge
	}
	// The lean-to runs across the house, so comb these reeds along X.
	for i := first; i < len(b.m.Vertices); i++ {
		v := &b.m.Vertices[i]
		v.Color.W = 0.5 + 0.25*v.Pos.Z
	}
	// Hooped water butt under the canopy.
	center := math3d.Vec3{X: 1.69, Z: -0.37}
	ring := func(y float32) math3d.Vec3 { return center.Add(math3d.Vec3{Y: y}) }
	appendLimb(b.m, ring(-0.07), ring(0.185), 0.138, 0.163, 10, wood)
	appendLimb(b.m, ring(0.185), ring(0.37), 0.163, 0.143, 10, wood)
	for _, y := range []float32{0.09, 0.28} {
		appendLimb(b.m, ring(y), ring(y+0.025), 0.16, 0.16, 10, HexLinear(0x413126))
	}
	appendLimb(b.m, ring(0.37), ring(0.33), 0.143, 0.002, 10, HexLinear(0x38271d))
}

// A low bench and planted trough flank the stone steps, leaving the yard
// itself free. All details live in the house mesh, not the vegetation layer.
func (b *structureBuilder) doorstepProps(seed uint64) {
	wood := HexLinear(0xa46e3d)
	for _, s := range []float32{-1, 1} {
		for _, x := range []float32{0.62, 1.14} {
			b.box(s*x-0.038, -0.14, 0.906, s*x+0.038, 0.236, 1.073, wood)
		}
	}
	for i := 0; i < 2; i++ {
		z := 0.875 + float32(i)*0.12
		b.box(-1.23, 0.21, z, -0.53, 0.265, z+0.113, wood)
	}
	b.box(0.554, 0.17, 0.898, 1.225, 0.319, 1.117, HexLinear(0x47321a))
	for _, x := range []float32{0.54, 1.24} {
		b.box(x-0.021, 0.152, 0.869, x+0.021, 0.355, 1.149, wood)
	}
	for _, z := range []float32{0.88, 1.131} {
		b.box(0.524, 0.152, z-0.019, 1.256, 0.355, z+0.019, wood)
	}
	for i := 0; i < 22; i++ {
		v := mapgenHash(seed + uint64(i)*73)
		p := math3d.Vec3{X: 0.61 + float32(i)*0.026, Y: 0.314, Z: 0.945 + 0.105*v}
		tip := p.Add(math3d.Vec3{X: 0.12 * (v - 0.5), Y: 0.08 + 0.13*mapgenHash(seed+uint64(i)*31), Z: 0.13 * (v - 0.5)})
		b.triRaw(p, p.Add(math3d.Vec3{X: 0.056}), tip, math3d.Vec3Up(), shadeLin(HexLinear(0x90963b), 0.59+0.74*v))
	}
}
