// Package assets builds Valleyhaven's original low-poly prop meshes (trees, bushes, rocks, grass tufts and flowers) in code and packs them for instanced GPU drawing.
package assets

import (
	"encoding/binary"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// PropVertexLayout is the vertex layout for procedural low-poly props:
// location 0 position, 1 normal, 2 linear RGBA color whose alpha is the
// instance-tint weight (or a material tag / thatch coordinate in untinted
// yard batches).
func PropVertexLayout() gpu.VertexBufferLayout {
	return gpu.VertexBufferLayout{
		Stride:   40,
		StepMode: gpu.StepVertex,
		Attributes: []gpu.VertexAttribute{
			{Format: gpu.VertexFloat32x3, Offset: 0, Location: 0},
			{Format: gpu.VertexFloat32x3, Offset: 12, Location: 1},
			{Format: gpu.VertexFloat32x4, Offset: 24, Location: 2},
		},
	}
}

// PropVertex is one vertex of a procedural prop mesh. Color is linear RGBA.
type PropVertex struct {
	Pos    math3d.Vec3
	Normal math3d.Vec3
	Color  math3d.Vec4
}

// PropMesh is a CPU-side indexed prop mesh plus its packed GPU bytes.
type PropMesh struct {
	Vertices []PropVertex
	Indices  []uint32
}

func (m *PropMesh) Pack() (vertexBytes, indexBytes []byte) {
	vertexBytes = make([]byte, len(m.Vertices)*40)
	for i, v := range m.Vertices {
		b := vertexBytes[i*40:]
		putF32(b, 0, v.Pos.X)
		putF32(b, 4, v.Pos.Y)
		putF32(b, 8, v.Pos.Z)
		putF32(b, 12, v.Normal.X)
		putF32(b, 16, v.Normal.Y)
		putF32(b, 20, v.Normal.Z)
		putF32(b, 24, v.Color.X)
		putF32(b, 28, v.Color.Y)
		putF32(b, 32, v.Color.Z)
		putF32(b, 36, v.Color.W)
	}
	indexBytes = make([]byte, len(m.Indices)*4)
	for i, idx := range m.Indices {
		binary.LittleEndian.PutUint32(indexBytes[i*4:], idx)
	}
	return vertexBytes, indexBytes
}

func putF32(b []byte, off int, v float32) {
	binary.LittleEndian.PutUint32(b[off:], math.Float32bits(v))
}

func linearChannel(c float32) float32 {
	c = clamp01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return float32(math.Pow(float64((c+0.055)/1.055), 2.4))
}

func SRGBLinear(c [3]float32) math3d.Vec3 {
	return math3d.Vec3{X: linearChannel(c[0]), Y: linearChannel(c[1]), Z: linearChannel(c[2])}
}

func HexLinear(hex uint32) math3d.Vec3 {
	return SRGBLinear([3]float32{
		float32((hex>>16)&0xff) / 255,
		float32((hex>>8)&0xff) / 255,
		float32(hex&0xff) / 255,
	})
}

// LinearInstanceColor packs a linear RGB color into core.Color bytes so the
// shader receives linear values (the instance color attribute is UNORM8).
func LinearInstanceColor(c [3]float32) core.Color {
	lin := SRGBLinear(c)
	r := uint32(clamp01(lin.X)*255 + 0.5)
	g := uint32(clamp01(lin.Y)*255 + 0.5)
	b := uint32(clamp01(lin.Z)*255 + 0.5)
	return core.Color(r<<24 | g<<16 | b<<8 | 0xff)
}

// ---- primitive builders ---------------------------------------------------

// icosphere returns a unit icosphere: vertices on the unit sphere and
// triangle indices. subdiv 0 is 12 vertices / 20 triangles, 1 is 42 / 80.
func icosphere(subdiv int) ([]math3d.Vec3, []uint32) {
	t := float32((1 + math.Sqrt(5)) / 2)
	verts := []math3d.Vec3{
		{X: -1, Y: t, Z: 0}, {X: 1, Y: t, Z: 0}, {X: -1, Y: -t, Z: 0}, {X: 1, Y: -t, Z: 0},
		{X: 0, Y: -1, Z: t}, {X: 0, Y: 1, Z: t}, {X: 0, Y: -1, Z: -t}, {X: 0, Y: 1, Z: -t},
		{X: t, Y: 0, Z: -1}, {X: t, Y: 0, Z: 1}, {X: -t, Y: 0, Z: -1}, {X: -t, Y: 0, Z: 1},
	}
	for i := range verts {
		verts[i] = verts[i].Norm()
	}
	indices := []uint32{
		0, 11, 5, 0, 5, 1, 0, 1, 7, 0, 7, 10, 0, 10, 11,
		1, 5, 9, 5, 11, 4, 11, 10, 2, 10, 7, 6, 7, 1, 8,
		3, 9, 4, 3, 4, 2, 3, 2, 6, 3, 6, 8, 3, 8, 9,
		4, 9, 5, 2, 4, 11, 6, 2, 10, 8, 6, 7, 9, 8, 1,
	}
	for s := 0; s < subdiv; s++ {
		cache := make(map[uint64]uint32, len(indices)/2)
		next := make([]uint32, 0, len(indices)*4)
		mid := func(a, b uint32) uint32 {
			key := uint64(min(a, b))<<32 | uint64(max(a, b))
			if idx, ok := cache[key]; ok {
				return idx
			}
			m := verts[a].Add(verts[b]).Scale(0.5).Norm()
			verts = append(verts, m)
			idx := uint32(len(verts) - 1)
			cache[key] = idx
			return idx
		}
		for i := 0; i < len(indices); i += 3 {
			a, b, c := indices[i], indices[i+1], indices[i+2]
			ab, bc, ca := mid(a, b), mid(b, c), mid(c, a)
			next = append(next, a, ab, ca, b, bc, ab, c, ca, bc, ab, bc, ca)
		}
		indices = next
	}
	return verts, indices
}

// appendTrunk flares into ridged roots and tapers towards the first fork.
func appendTrunk(b *PropMesh, r0, r1, y0, y1 float32, sides int, baseColor math3d.Vec3) {
	base := uint32(len(b.Vertices))
	for i := 0; i <= sides; i++ {
		a := float32(i) / float32(sides) * 2 * math.Pi
		cs, sn := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		n := math3d.Vec3{X: cs, Z: sn}
		root := float32((i % sides) % 2)
		bark := 0.77 + 0.46*mapgenHash(uint64(i%sides)+241)
		ring := func(y, radius, brightness float32) {
			c := baseColor.Scale(bark * brightness)
			b.Vertices = append(b.Vertices, PropVertex{Pos: math3d.Vec3{X: cs * radius, Y: y, Z: sn * radius}, Normal: n, Color: math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z}})
		}
		ring(y0, r0*(1.26+root*1.18), 0.59)
		ring(0.32+root*0.1, r0, 1.14)
		ring(y1, r1, 0.86)
	}
	for i := 0; i < sides; i++ {
		for j := 0; j < 2; j++ {
			a := base + uint32(i*3+j)
			b.Indices = append(b.Indices, a, a+1, a+3, a+1, a+4, a+3)
		}
	}
}

// mapgenHash is a cheap deterministic 0..1 hash for mesh jitter.
func mapgenHash(x uint64) float32 {
	z := x + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z ^= z >> 31
	return float32(z>>40) / float32(1<<24)
}

// appendLimb adds an angled tapered prism between two points, used for trunk
// forks and visible lower branches. Vertex color alpha stays 0 so the wood
// keeps its baked brown color instead of taking the foliage instance tint.
func appendLimb(b *PropMesh, from, to math3d.Vec3, r0, r1 float32, sides int, baseColor math3d.Vec3) {
	axis := to.Sub(from)
	if axis.Dot(axis) < 1e-8 {
		return
	}
	axis = axis.Norm()
	ref := math3d.Vec3{Z: 1}
	if abs32(axis.Z) > 0.92 {
		ref = math3d.Vec3{X: 1}
	}
	u := axis.Cross(ref).Norm()
	v := axis.Cross(u).Norm()
	base := uint32(len(b.Vertices))
	for i := 0; i <= sides; i++ {
		a := float32(i) / float32(sides) * 2 * math.Pi
		cs, sn := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		dir := u.Scale(cs).Add(v.Scale(sn))
		n := dir
		b.Vertices = append(b.Vertices,
			PropVertex{
				Pos:    from.Add(dir.Scale(r0)),
				Normal: n,
				Color:  math3d.Vec4{X: baseColor.X * 0.72, Y: baseColor.Y * 0.72, Z: baseColor.Z * 0.72, W: 0},
			},
			PropVertex{
				Pos:    to.Add(dir.Scale(r1)),
				Normal: n,
				Color:  math3d.Vec4{X: baseColor.X, Y: baseColor.Y, Z: baseColor.Z, W: 0},
			},
		)
	}
	for i := 0; i < sides; i++ {
		a := base + uint32(i*2)
		bIdx := a + 1
		c := base + uint32((i+1)*2)
		d := c + 1
		b.Indices = append(b.Indices, a, c, bIdx, bIdx, c, d)
	}
}

// RockVariants creates four angular pale limestone boulder meshes centered on
// the ground with base radius ~0.9 m.
func RockVariants() []*PropMesh {
	out := make([]*PropMesh, 0, 4)
	specs := []struct {
		seed uint64
		rad  math3d.Vec3
	}{
		{seed: 0x3101, rad: math3d.Vec3{X: 0.95, Y: 0.74, Z: 0.88}},
		{seed: 0x3202, rad: math3d.Vec3{X: 1.18, Y: 0.58, Z: 0.95}},
		{seed: 0x3303, rad: math3d.Vec3{X: 0.72, Y: 1.02, Z: 0.76}},
		{seed: 0x3404, rad: math3d.Vec3{X: 1.24, Y: 0.43, Z: 1.00}},
	}
	for _, s := range specs {
		mesh := &PropMesh{}
		verts, indices := icosphere(1)
		deformed := make([]math3d.Vec3, len(verts))
		for i, d := range verts {
			h := float32(mapgenHash(s.seed + uint64(i)*997 + 3))
			j := 0.84 + 0.34*h
			// Squash some directions toward axis-aligned planes so the
			// silhouette reads as a chipped block rather than a ball.
			px := d.X * s.rad.X * j
			py := d.Y * s.rad.Y * j
			pz := d.Z * s.rad.Z * j
			if px > s.rad.X*0.52 {
				px = s.rad.X*0.52 + (px-s.rad.X*0.52)*0.55
			}
			if pz > s.rad.Z*0.52 {
				pz = s.rad.Z*0.52 + (pz-s.rad.Z*0.52)*0.55
			}
			if py < 0 {
				py *= 0.42
			}
			py -= 0.14 * s.rad.Y
			deformed[i] = math3d.Vec3{X: px, Y: py, Z: pz}
		}
		for i := 0; i < len(indices); i += 3 {
			a, b, c := deformed[indices[i]], deformed[indices[i+1]], deformed[indices[i+2]]
			n := b.Sub(a).Cross(c.Sub(a)).Norm()
			faceCenter := a.Add(b).Add(c).Scale(1.0 / 3.0)
			if n.Dot(faceCenter) < 0 {
				n = n.Neg()
			}
			h := float32(mapgenHash(s.seed + uint64(i/3)*761 + 19))
			// Top faces are sun-bleached, undersides sit in blue-grey shade.
			up := clamp01(n.Y*0.5 + 0.5)
			shade := 0.66 + 0.35*up + 0.14*(h-0.5)
			base := uint32(len(mesh.Vertices))
			for _, v := range [...]math3d.Vec3{a, b, c} {
				// Darken the damp base and cool the sides, keeping the sunlit
				// ridges pale. Varying this per vertex softens the contact line.
				lift := clamp01(v.Y / s.rad.Y * 1.75)
				col := math3d.Vec4{X: shade * (0.56 + 0.5*lift), Y: shade * (0.63 + 0.38*lift), Z: shade * (0.73 + 0.23*lift), W: 1}
				mesh.Vertices = append(mesh.Vertices, PropVertex{Pos: v, Normal: n, Color: col})
			}
			mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		}
		out = append(out, mesh)
	}
	return out
}

// StalkMesh creates a clump of tall dry grass / grain stalks (like the yellow
// vertical accents in the references). The whole mesh is tinted by the
// instance color, so one mesh covers golden, straw and green-yellow stalks.
func StalkMesh() *PropMesh {
	mesh := &PropMesh{}
	const stems = 4
	for i := 0; i < stems; i++ {
		ang := float32(i)/float32(stems)*2*math.Pi + 0.5
		dx, dz := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		ox, oz := -dz*0.022, dx*0.022
		baseOff := float32(0.055)
		bx, bz := dx*baseOff, dz*baseOff
		h := 0.66 + float32(mapgenHash(uint64(i)*53+11))*0.28
		lean := 0.08 + float32(mapgenHash(uint64(i)*37+3))*0.09
		base0 := math3d.Vec3{X: bx - ox, Y: 0, Z: bz - oz}
		base1 := math3d.Vec3{X: bx + ox, Y: 0, Z: bz + oz}
		tipL := math3d.Vec3{X: bx + dx*lean - ox*0.35, Y: h, Z: bz + dz*lean - oz*0.35}
		tipR := math3d.Vec3{X: bx + dx*lean + ox*0.35, Y: h, Z: bz + dz*lean + oz*0.35}
		n := math3d.Vec3{X: dx * 0.3, Y: 1.0, Z: dz * 0.3}.Norm()
		cb := math3d.Vec4{X: 0.58, Y: 0.60, Z: 0.48, W: 1}
		ct := math3d.Vec4{X: 1.0, Y: 1.0, Z: 1.0, W: 1}
		for _, tri := range []struct {
			a, b, c    math3d.Vec3
			ca, cb, cc math3d.Vec4
		}{
			{base0, base1, tipR, cb, cb, ct},
			{base0, tipR, tipL, cb, ct, ct},
		} {
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				PropVertex{Pos: tri.a, Normal: n, Color: tri.ca},
				PropVertex{Pos: tri.b, Normal: n, Color: tri.cb},
				PropVertex{Pos: tri.c, Normal: n, Color: tri.cc},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		}
		// Small grain head at the tip, crossed planes.
		headCol := math3d.Vec4{X: 0.95, Y: 0.92, Z: 0.70, W: 1}
		headBaseY := h - 0.055
		headTopY := h + 0.14
		headW := float32(0.065)
		hx, hz := dx*lean, dz*lean
		for q := 0; q < 2; q++ {
			qang := float32(q)*math.Pi/2 + 0.35
			ux, uz := float32(math.Cos(float64(qang)))*headW, float32(math.Sin(float64(qang)))*headW
			mx := bx + hx
			mz := bz + hz
			p0 := math3d.Vec3{X: mx - ux, Y: headBaseY + 0.04, Z: mz - uz}
			p1 := math3d.Vec3{X: mx + ux, Y: headBaseY + 0.04, Z: mz + uz}
			p2 := math3d.Vec3{X: mx + ux*0.45, Y: headTopY, Z: mz + uz*0.45}
			p3 := math3d.Vec3{X: mx - ux*0.45, Y: headTopY, Z: mz - uz*0.45}
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				PropVertex{Pos: p0, Normal: n, Color: headCol},
				PropVertex{Pos: p1, Normal: n, Color: headCol},
				PropVertex{Pos: p2, Normal: n, Color: headCol},
				PropVertex{Pos: p3, Normal: n, Color: headCol},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
		}
	}
	return mesh
}

// mapgenRand mirrors mapgen's deterministic RNG for mesh variation without
// exporting it.
type mapgenRand struct{ state uint64 }

func (r *mapgenRand) nextUint64() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func (r *mapgenRand) rangeFloat(lo, hi float32) float32 {
	f := float32(r.nextUint64()>>40) / float32(1<<24)
	return lo + (hi-lo)*f
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
