package buildmesh

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mesh"
)

// structureBuilder accumulates flat-shaded, vertex-colored world/local
// geometry for player-placed structures. Vertex alpha defaults to zero.
// Untinted yard batches reuse alpha as a material tag (wood, stone, glazing)
// or as the roof coordinate of thatch, preserving it across world batching.
const (
	matDefault   = float32(0)
	matStone     = float32(0.10)
	matWood      = float32(0.20)
	matPlaster   = float32(0.28)
	matVestibule = float32(0.33)
	matPane      = float32(0.36)
	matRope      = float32(0.4375)
	matGrass     = float32(0.46875)
)

// 0.2.5 window light. Glass panes and the recessed vestibule backing keep
// their material role and additionally carry a quantized per-yard lamp onset
// step in a narrow band above the base tag. Vertex colour alpha is an exact
// float32 on the wire (the prop vertex stride is 40 bytes with a float32x4
// colour), so a 0.001 step is far above packing precision. The bands stay
// inside the existing >0.30 window branch, below the 0.4375 rope and 0.46875
// grass tags, and never touch plaster (0.28) or timber (0.20).
const (
	// LampSteps is the number of quantized per-yard window onset phases.
	LampSteps = 8
	// LampTagStep is the alpha increment per offset step.
	LampTagStep = float32(0.001)
	// LampPaneBase is the unshifted glass material tag (matPane).
	LampPaneBase = float32(0.36)
	// LampVestibuleBase is the unshifted vestibule backing tag (matVestibule).
	LampVestibuleBase = float32(0.33)
)

// LampTag encodes a quantized yard lamp step into a window or vestibule
// material tag. step is clamped to 0..LampSteps-1.
func LampTag(base float32, step int) float32 {
	if step < 0 {
		step = 0
	}
	if step >= LampSteps {
		step = LampSteps - 1
	}
	return base + float32(step)*LampTagStep
}

// YardLampStep derives a stable 0..LampSteps-1 window onset phase from fields
// of the yard itself (seed, position, kind). Adding a neighbour, changing LOD
// detail or rebuilding the mesh therefore never moves an existing house's
// lamp time.
func YardLampStep(st *build.Structure) int {
	if st == nil {
		return 0
	}
	h := uint64(0xcbf29ce484222325) ^ st.Seed
	mix := func(v uint64) {
		h ^= v
		h *= 0x100000001b3
		h ^= h >> 29
	}
	mix(uint64(st.Kind))
	mix(uint64(math.Float32bits(st.Pos.X)))
	mix(uint64(math.Float32bits(st.Pos.Z)))
	// Fixed salt chosen in the 0.2.5 first-round tuning so the review village's
	// three yards land on steps 7 / 6 / 2 (0 号院两间同 7): the first window
	// lights ~13 minutes into the hour, the last after ~45 minutes. Changing the
	// salt re-times every yard but keeps all rules and stability.
	mix(3)
	step := int(mesh.Hash(h) * LampSteps)
	if step < 0 {
		step = 0
	}
	if step >= LampSteps {
		step = LampSteps - 1
	}
	return step
}

type structureBuilder struct {
	m        *mesh.PropMesh
	detail   bool // near-camera LOD0: finer courses, boards, thatch and fence spacing
	style    YardStyle
	lampStep int // 0.2.5 quantized per-yard window onset step, stable across LODs
}

// tintLin scales linear RGB per channel, allowing warm highlights and cool
// shadows without leaving linear color space.
func tintLin(c, k math3d.Vec3) math3d.Vec3 {
	return math3d.Vec3{X: c.X * k.X, Y: c.Y * k.Y, Z: c.Z * k.Z}
}

func mixLin(a, b math3d.Vec3, t float32) math3d.Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}

// mark tags the alpha channel of a finished vertex range with a material.
func (b *structureBuilder) mark(from, to int, material float32) {
	for i := from; i < to; i++ {
		b.m.Vertices[i].Color.W = material
	}
}

// setRGB recolours one built vertex while leaving its material tag alone.
func (b *structureBuilder) setRGB(index int, c math3d.Vec3) {
	v := &b.m.Vertices[index].Color
	v.X, v.Y, v.Z = c.X, c.Y, c.Z
}

// gradeY bakes a vertical light-to-shadow transition into a finished range.
// low applies at the lowest vertex, high at the highest; values between blend.
func (b *structureBuilder) gradeY(from, to int, low, high math3d.Vec3) {
	lo, hi := b.m.Vertices[from].Pos.Y, b.m.Vertices[from].Pos.Y
	for i := from + 1; i < to; i++ {
		lo = min(lo, b.m.Vertices[i].Pos.Y)
		hi = max(hi, b.m.Vertices[i].Pos.Y)
	}
	rangeY := max(hi-lo, 1e-5)
	for i := from; i < to; i++ {
		v := &b.m.Vertices[i].Color
		t := mesh.Clamp01((b.m.Vertices[i].Pos.Y - lo) / rangeY)
		k := mixLin(low, high, t)
		v.X *= k.X
		v.Y *= k.Y
		v.Z *= k.Z
	}
}

func shadeLin(c math3d.Vec3, f float32) math3d.Vec3 {
	return math3d.Vec3{X: c.X * f, Y: c.Y * f, Z: c.Z * f}
}

func (b *structureBuilder) quadRaw(p0, p1, p2, p3 math3d.Vec3, n math3d.Vec3, c math3d.Vec3) {
	base := uint32(len(b.m.Vertices))
	n = n.Norm()
	col := math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0}
	for _, p := range [...]math3d.Vec3{p0, p1, p2, p3} {
		b.m.Vertices = append(b.m.Vertices, mesh.PropVertex{Pos: p, Normal: n, Color: col})
	}
	b.m.Indices = append(b.m.Indices, base, base+1, base+2, base, base+2, base+3)
}

// quadGrad emits an indexed quad with a linear colour at each corner.
func (b *structureBuilder) quadGrad(p0, p1, p2, p3 math3d.Vec3, n math3d.Vec3, c0, c1, c2, c3 math3d.Vec3) {
	base := uint32(len(b.m.Vertices))
	n = n.Norm()
	for i, p := range [...]math3d.Vec3{p0, p1, p2, p3} {
		c := [...]math3d.Vec3{c0, c1, c2, c3}[i]
		b.m.Vertices = append(b.m.Vertices, mesh.PropVertex{Pos: p, Normal: n, Color: math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0}})
	}
	b.m.Indices = append(b.m.Indices, base, base+1, base+2, base, base+2, base+3)
}

func (b *structureBuilder) triRaw(p0, p1, p2, n math3d.Vec3, c math3d.Vec3) {
	base := uint32(len(b.m.Vertices))
	n = n.Norm()
	col := math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0}
	for _, p := range [...]math3d.Vec3{p0, p1, p2} {
		b.m.Vertices = append(b.m.Vertices, mesh.PropVertex{Pos: p, Normal: n, Color: col})
	}
	b.m.Indices = append(b.m.Indices, base, base+1, base+2)
}

func faceNormal(p0, p1, p2 math3d.Vec3) math3d.Vec3 {
	return p1.Sub(p0).Cross(p2.Sub(p0)).Norm()
}

// quadHint adds a quad whose normal is flipped to agree with hint.
func (b *structureBuilder) quadHint(p0, p1, p2, p3 math3d.Vec3, hint math3d.Vec3, c math3d.Vec3) {
	n := faceNormal(p0, p1, p2)
	if n.Dot(hint) < 0 {
		n = n.Neg()
	}
	b.quadRaw(p0, p1, p2, p3, n, c)
}

// triHint adds a triangle whose normal is flipped to agree with hint.
func (b *structureBuilder) triHint(p0, p1, p2 math3d.Vec3, hint math3d.Vec3, c math3d.Vec3) {
	n := faceNormal(p0, p1, p2)
	if n.Dot(hint) < 0 {
		n = n.Neg()
	}
	b.triRaw(p0, p1, p2, n, c)
}

// box adds an axis-aligned box with a slight baked face shading difference so
// small forms read under flat ambient light.
func (b *structureBuilder) box(x0, y0, z0, x1, y1, z1 float32, c math3d.Vec3) {
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	if z1 < z0 {
		z0, z1 = z1, z0
	}
	top := shadeLin(c, 1.04)
	front := c
	back := shadeLin(c, 0.88)
	right := shadeLin(c, 0.96)
	left := shadeLin(c, 0.91)
	bottom := shadeLin(c, 0.72)
	b.quadRaw(math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3Up(), top)
	b.quadRaw(math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3{Z: 1}, front)
	b.quadRaw(math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{Z: -1}, back)
	b.quadRaw(math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: 1}, right)
	b.quadRaw(math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: -1}, left)
	b.quadRaw(math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: 0, Y: -1, Z: 0}, bottom)
}

// beam adds an oriented rectangular beam between a and b, with width across
// the horizontal perpendicular and height along the local up-ish direction.
func (b *structureBuilder) beam(a, bEnd math3d.Vec3, width, height float32, c math3d.Vec3) {
	axis := bEnd.Sub(a)
	if axis.Dot(axis) < 1e-8 {
		return
	}
	f := axis.Norm()
	up := math3d.Vec3Up()
	side := up.Cross(f)
	if side.Dot(side) < 1e-6 {
		side = math3d.Vec3{X: 1}
	}
	side = side.Norm()
	up2 := f.Cross(side).Norm()
	hw, hh := width*0.5, height*0.5
	corner := func(p math3d.Vec3, s, u float32) math3d.Vec3 {
		return p.Add(side.Scale(s * hw)).Add(up2.Scale(u * hh))
	}
	a0 := corner(a, -1, -1)
	a1 := corner(a, 1, -1)
	a2 := corner(a, 1, 1)
	a3 := corner(a, -1, 1)
	b0 := corner(bEnd, -1, -1)
	b1 := corner(bEnd, 1, -1)
	b2 := corner(bEnd, 1, 1)
	b3 := corner(bEnd, -1, 1)
	sd := shadeLin(c, 0.88)
	su := shadeLin(c, 1.04)
	b.quadRaw(a0, b0, b1, a1, up2.Neg(), sd)
	b.quadRaw(a1, b1, b2, a2, side, c)
	b.quadRaw(a2, b2, b3, a3, up2, su)
	b.quadRaw(a3, b3, b0, a0, side.Neg(), shadeLin(c, 0.94))
	b.quadRaw(a0, a1, a2, a3, f.Neg(), shadeLin(c, 0.86))
	b.quadRaw(b0, b1, b2, b3, f, c)
}
