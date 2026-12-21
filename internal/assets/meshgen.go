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
// instance-tint weight.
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

// appendTrunk adds a tapered low-poly cylinder trunk between y0 and y1.
func appendTrunk(b *PropMesh, r0, r1, y0, y1 float32, sides int, baseColor math3d.Vec3) {
	base := uint32(len(b.Vertices))
	for i := 0; i <= sides; i++ {
		a := float32(i) / float32(sides) * 2 * math.Pi
		cs, sn := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		// Ring at the bottom (slightly underground) and the top.
		n := math3d.Vec3{X: cs, Y: 0, Z: sn}
		b.Vertices = append(b.Vertices,
			PropVertex{Pos: math3d.Vec3{X: cs * r0, Y: y0, Z: sn * r0}, Normal: n, Color: math3d.Vec4{X: baseColor.X * 0.72, Y: baseColor.Y * 0.72, Z: baseColor.Z * 0.72, W: 0}},
			PropVertex{Pos: math3d.Vec3{X: cs * r1, Y: y1, Z: sn * r1}, Normal: n, Color: math3d.Vec4{X: baseColor.X, Y: baseColor.Y, Z: baseColor.Z, W: 0}},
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

// appendFacetedBlob adds a chunky low-poly foliage puff. Every triangle gets
// its own flat normal and baked grayscale shade derived from its facing and
// height, with a little per-face variation so canopies read as clusters of
// faceted leaf clumps rather than smooth spheres. Alpha 1 means the blob is
// tinted by the instance color; alpha 0 would keep a fixed color.
func appendFacetedBlob(b *PropMesh, center math3d.Vec3, rad math3d.Vec3, subdiv int, jitter, shadeMin, shadeMax float32, seed uint64, alpha float32) {
	verts, indices := icosphere(subdiv)
	deformed := make([]math3d.Vec3, len(verts))
	for i, d := range verts {
		j := 1 + (float32(mapgenHash(seed+uint64(i)*7919+13))-0.5)*2*jitter
		// Extra downward bulge on the lower half gives each puff a heavier,
		// leafier underside like the reference canopies.
		yScale := float32(1)
		if d.Y < 0 {
			yScale = 0.92
		}
		deformed[i] = center.Add(math3d.Vec3{
			X: d.X * rad.X * j,
			Y: d.Y * rad.Y * j * yScale,
			Z: d.Z * rad.Z * j,
		})
	}
	for f := 0; f < len(indices); f += 3 {
		a := deformed[indices[f]]
		c := deformed[indices[f+1]]
		d := deformed[indices[f+2]]
		faceCenter := a.Add(c).Add(d).Scale(1.0 / 3.0)
		n := c.Sub(a).Cross(d.Sub(a)).Norm()
		if n.Dot(faceCenter.Sub(center)) < 0 {
			n = n.Neg()
		}
		// Top and upward faces catch the sky; undersides stay deeper in shadow.
		heightT := clamp01((faceCenter.Y-center.Y)/(max32(rad.Y, 0.001)*2) + 0.5)
		upT := clamp01(n.Y*0.5 + 0.5)
		shade := shadeMin + (shadeMax-shadeMin)*(0.52*heightT+0.48*upT)
		shade *= 0.93 + 0.14*float32(mapgenHash(seed+uint64(f/3)*104729+17))
		shade = clamp01(shade)
		col := math3d.Vec4{X: shade, Y: shade, Z: shade, W: alpha}
		base := uint32(len(b.Vertices))
		b.Vertices = append(b.Vertices,
			PropVertex{Pos: a, Normal: n, Color: col},
			PropVertex{Pos: c, Normal: n, Color: col},
			PropVertex{Pos: d, Normal: n, Color: col},
		)
		b.Indices = append(b.Indices, base, base+1, base+2)
	}
}

// appendConeCap adds a small flat-shaded cone used for the top of a pine.
func appendConeCap(b *PropMesh, baseY, apexY, radius float32, sides int, shadeBottom, shadeTop float32, seed uint64) {
	apex := math3d.Vec3{Y: apexY}
	ring := make([]math3d.Vec3, sides)
	for i := 0; i < sides; i++ {
		a := float32(i)/float32(sides)*2*math.Pi + (float32(mapgenHash(seed+uint64(i)*3+1))-0.5)*0.18
		r := radius * (0.90 + 0.16*float32(mapgenHash(seed+uint64(i)*13+7)))
		ring[i] = math3d.Vec3{
			X: float32(math.Cos(float64(a))) * r,
			Y: baseY + (float32(mapgenHash(seed+uint64(i)*29+5))-0.5)*radius*0.10,
			Z: float32(math.Sin(float64(a))) * r,
		}
	}
	for i := 0; i < sides; i++ {
		p0 := ring[i]
		p1 := ring[(i+1)%sides]
		n := p1.Sub(p0).Cross(apex.Sub(p0)).Norm()
		out := p0.Add(p1).Scale(0.5)
		out.Y = 1.3
		if n.Dot(out) < 0 {
			n = n.Neg()
		}
		sideShade := 0.94 + 0.12*float32(mapgenHash(seed+uint64(i)*53+11))
		cb := clamp01(shadeBottom * sideShade)
		ct := clamp01(shadeTop * sideShade)
		base := uint32(len(b.Vertices))
		b.Vertices = append(b.Vertices,
			PropVertex{Pos: p0, Normal: n, Color: math3d.Vec4{X: cb, Y: cb, Z: cb, W: 1}},
			PropVertex{Pos: p1, Normal: n, Color: math3d.Vec4{X: cb, Y: cb, Z: cb, W: 1}},
			PropVertex{Pos: apex, Normal: n, Color: math3d.Vec4{X: ct, Y: ct, Z: ct, W: 1}},
		)
		b.Indices = append(b.Indices, base, base+1, base+2)
	}
}

// BroadleafVariants creates three faceted broadleaf tree meshes with visible
// trunks and layered clusters of chunky foliage puffs. Base height ~4.2-4.8 m,
// crown width ~3 m at scale 1.
func BroadleafVariants() []*PropMesh {
	trunk := HexLinear(0x76533a)
	out := make([]*PropMesh, 0, 3)
	layouts := []struct {
		seed   uint64
		height float32
		spread float32
		ring   int
	}{
		{seed: 0x11a2, height: 4.25, spread: 1.00, ring: 5},
		{seed: 0x22b3, height: 4.75, spread: 0.87, ring: 5},
		{seed: 0x33c4, height: 3.95, spread: 1.12, ring: 6},
	}
	for _, l := range layouts {
		mesh := &PropMesh{}
		crownR := l.height * 0.235
		trunkTop := l.height * 0.42
		appendTrunk(mesh, 0.21, 0.125, -0.16, trunkTop+0.25, 6, trunk)

		rng := mapgenRand{state: l.seed ^ 0x5555}
		type clump struct {
			center math3d.Vec3
			rad    math3d.Vec3
		}
		var branches []clump

		// Main central puff.
		crownY := l.height * 0.58
		mainRad := math3d.Vec3{X: crownR * 1.04 * l.spread, Y: crownR * 1.02, Z: crownR * 1.04 * l.spread}
		appendFacetedBlob(mesh, math3d.Vec3{Y: crownY}, mainRad, 1, 0.12, 0.50, 0.98, l.seed, 1)

		// Lower ring of heavier, darker puffs that form the wide leafy skirt.
		for i := 0; i < l.ring; i++ {
			ang := float32(i)/float32(l.ring)*2*math.Pi + rng.rangeFloat(-0.30, 0.30)
			dist := crownR * l.spread * rng.rangeFloat(0.68, 0.88)
			by := l.height*0.455 + rng.rangeFloat(-0.075, 0.065)*crownR
			br := crownR * rng.rangeFloat(0.50, 0.66)
			center := math3d.Vec3{
				X: float32(math.Cos(float64(ang))) * dist,
				Y: by,
				Z: float32(math.Sin(float64(ang))) * dist,
			}
			appendFacetedBlob(mesh, center,
				math3d.Vec3{X: br * l.spread, Y: br * 0.90, Z: br * l.spread},
				1, 0.12, 0.44, 0.88, l.seed+uint64(i+1)*101, 1)
			if i < 3 {
				branches = append(branches, clump{center: center, rad: math3d.Vec3{X: br, Y: br, Z: br}})
			}
		}

		// Upper ring: smaller, lighter puffs that build the rounded peak.
		upper := l.ring - 2
		for i := 0; i < upper; i++ {
			ang := float32(i)/float32(upper)*2*math.Pi + rng.rangeFloat(-0.35, 0.35) + 0.55
			dist := crownR * l.spread * rng.rangeFloat(0.34, 0.54)
			by := l.height*0.705 + rng.rangeFloat(-0.05, 0.055)*crownR
			br := crownR * rng.rangeFloat(0.50, 0.64)
			center := math3d.Vec3{
				X: float32(math.Cos(float64(ang))) * dist,
				Y: by,
				Z: float32(math.Sin(float64(ang))) * dist,
			}
			appendFacetedBlob(mesh, center,
				math3d.Vec3{X: br * l.spread, Y: br * 0.94, Z: br * l.spread},
				1, 0.12, 0.58, 1.00, l.seed+uint64(i+17)*211, 1)
		}

		// Crown top puff.
		topR := crownR * rng.rangeFloat(0.50, 0.60)
		topOff := math3d.Vec3{
			X: rng.rangeFloat(-0.16, 0.16) * crownR * l.spread,
			Y: l.height * 0.845,
			Z: rng.rangeFloat(-0.16, 0.16) * crownR * l.spread,
		}
		appendFacetedBlob(mesh, topOff,
			math3d.Vec3{X: topR * l.spread, Y: topR * 0.88, Z: topR * l.spread},
			1, 0.11, 0.70, 1.06, l.seed+0x777, 1)

		// Visible forks from the trunk into the lower puffs.
		forkY := l.height * 0.30
		for _, br := range branches {
			end := br.center
			end.Y -= br.rad.Y * 0.30
			// Pull the branch endpoint 30% back toward the trunk so it ends
			// inside the puff instead of poking out of the canopy.
			end.X *= 0.72
			end.Z *= 0.72
			appendLimb(mesh, math3d.Vec3{Y: forkY}, end, 0.085, 0.038, 5, trunk)
		}
		out = append(out, mesh)
	}
	return out
}

// ConiferVariants creates two layered pine meshes: stacked rings of faceted
// drooping boughs around a central core, topped with a small pointed cone.
// Base height ~4.6-5.1 m at scale 1.
func ConiferVariants() []*PropMesh {
	trunk := HexLinear(0x6d4d35)
	out := make([]*PropMesh, 0, 2)
	configs := []struct {
		seed   uint64
		height float32
		tiers  int
		rad    float32
	}{
		{seed: 0x9101, height: 4.55, tiers: 5, rad: 1.26},
		{seed: 0x9202, height: 5.05, tiers: 5, rad: 1.14},
	}
	for _, c := range configs {
		mesh := &PropMesh{}
		trunkTop := c.height * 0.40
		appendTrunk(mesh, 0.20, 0.11, -0.16, trunkTop+0.20, 6, trunk)
		rng := mapgenRand{state: c.seed ^ 0x1357}
		for i := 0; i < c.tiers; i++ {
			t := float32(i) / float32(max(c.tiers-1, 1))
			y := c.height * (0.245 + 0.545*t)
			r := c.rad * (1 - 0.70*t)
			if r < 0.34 {
				r = 0.34
			}
			// Central core puff fills the tier and carries the lighter top.
			coreMin := 0.56 + 0.10*t
			coreMax := 0.93 + 0.09*t
			appendFacetedBlob(mesh, math3d.Vec3{Y: y + r*0.10},
				math3d.Vec3{X: r * 0.58, Y: r*0.42 + 0.07, Z: r * 0.58},
				0, 0.16, coreMin, coreMax, c.seed+uint64(i)*43+3, 1)
			// Ring of drooping rounded boughs forms the ruffled tier skirt.
			n := 5
			if t >= 0.45 {
				n = 4
			}
			if t >= 0.98 {
				n = 3
			}
			angOff := float32(i)*0.57 + rng.rangeFloat(-0.15, 0.15)
			for j := 0; j < n; j++ {
				ang := angOff + float32(j)/float32(n)*2*math.Pi + rng.rangeFloat(-0.16, 0.16)
				dist := r * rng.rangeFloat(0.56, 0.72)
				boughR := r * rng.rangeFloat(0.48, 0.58)
				cx := float32(math.Cos(float64(ang))) * dist
				cz := float32(math.Sin(float64(ang))) * dist
				cy := y - r*0.12 + rng.rangeFloat(-0.05, 0.06)*r
				sMin := 0.46 + 0.12*t
				sMax := 0.88 + 0.13*t
				appendFacetedBlob(mesh, math3d.Vec3{X: cx, Y: cy, Z: cz},
					math3d.Vec3{X: boughR * 1.08, Y: boughR*0.62 + 0.06, Z: boughR * 1.08},
					0, 0.20, sMin, sMax, c.seed+uint64(i)*97+uint64(j)*17+11, 1)
			}
		}
		// Pointed crown cap.
		appendConeCap(mesh, c.height*0.79, c.height, c.rad*0.27, 8, 0.72, 1.02, c.seed+0x55)
		out = append(out, mesh)
	}
	return out
}

// BushVariants creates two low faceted shrub meshes (base height ~0.9 m).
func BushVariants() []*PropMesh {
	out := make([]*PropMesh, 0, 2)
	specs := []struct {
		seed  uint64
		blobs int
		r     float32
	}{
		{seed: 0x7711, blobs: 3, r: 0.56},
		{seed: 0x7722, blobs: 4, r: 0.48},
	}
	for _, s := range specs {
		mesh := &PropMesh{}
		rng := mapgenRand{state: s.seed}
		// Center dome plus a ring of side puffs.
		appendFacetedBlob(mesh, math3d.Vec3{Y: s.r * 0.58},
			math3d.Vec3{X: s.r * 0.86, Y: s.r * 0.66, Z: s.r * 0.86},
			1, 0.17, 0.50, 0.95, s.seed+7, 1)
		for i := 1; i < s.blobs; i++ {
			ang := float32(i-1)/float32(max(s.blobs-1, 1))*2*math.Pi + rng.rangeFloat(-0.35, 0.35)
			d := s.r * rng.rangeFloat(0.62, 0.88)
			br := s.r * rng.rangeFloat(0.56, 0.78)
			center := math3d.Vec3{
				X: float32(math.Cos(float64(ang))) * d,
				Y: br * 0.64,
				Z: float32(math.Sin(float64(ang))) * d,
			}
			appendFacetedBlob(mesh, center, math3d.Vec3{X: br, Y: br * 0.76, Z: br}, 1, 0.18, 0.44, 0.90, s.seed+uint64(i)*131, 1)
		}
		out = append(out, mesh)
	}
	return out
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
			shade := 0.70 + 0.34*up + 0.10*(h-0.5)
			shade = clamp01(shade)
			col := math3d.Vec4{X: shade, Y: shade * 0.99, Z: shade * 0.965, W: 1}
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				PropVertex{Pos: a, Normal: n, Color: col},
				PropVertex{Pos: b, Normal: n, Color: col},
				PropVertex{Pos: c, Normal: n, Color: col},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		}
		out = append(out, mesh)
	}
	return out
}

// GrassTuftMesh creates a small fan of crossed grass blades.
func GrassTuftMesh() *PropMesh {
	mesh := &PropMesh{}
	const blades = 6
	for i := 0; i < blades; i++ {
		ang := float32(i)/blades*math.Pi + 0.18 + float32(mapgenHash(uint64(i)*31+9))*0.25
		dx, dz := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		width := 0.052 + float32(mapgenHash(uint64(i)*23+5))*0.028
		ox, oz := -dz*width, dx*width
		h := 0.28 + float32(mapgenHash(uint64(i)*17+5))*0.20
		lean := (float32(mapgenHash(uint64(i)*41+2)) - 0.35) * 0.16
		bl, br := math3d.Vec3{X: -ox, Y: 0, Z: -oz}, math3d.Vec3{X: ox, Y: 0, Z: oz}
		midL := math3d.Vec3{X: -ox*0.68 + dx*lean*0.4, Y: h * 0.58, Z: -oz*0.68 + dz*lean*0.4}
		midR := math3d.Vec3{X: ox*0.68 + dx*lean*0.4, Y: h * 0.58, Z: oz*0.68 + dz*lean*0.4}
		tip := math3d.Vec3{X: dx * lean, Y: h, Z: dz * lean}
		n := math3d.Vec3{X: dx * 0.35, Y: 1.0, Z: dz * 0.35}.Norm()
		colBottom := math3d.Vec4{X: 0.52, Y: 0.56, Z: 0.46, W: 1}
		colMid := math3d.Vec4{X: 0.80, Y: 0.84, Z: 0.72, W: 1}
		colTop := math3d.Vec4{X: 1.0, Y: 1.0, Z: 1.0, W: 1}
		// Front and back triangles so the blade is visible from both sides.
		for _, face := range []struct {
			a, b, c    math3d.Vec3
			ca, cb, cc math3d.Vec4
		}{
			{bl, br, midR, colBottom, colBottom, colMid},
			{bl, midR, midL, colBottom, colMid, colMid},
			{midL, midR, tip, colMid, colMid, colTop},
			{br, bl, midL, colBottom, colBottom, colMid},
			{midR, bl, midL, colMid, colBottom, colMid},
			{midR, midL, tip, colMid, colMid, colTop},
		} {
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				PropVertex{Pos: face.a, Normal: n, Color: face.ca},
				PropVertex{Pos: face.b, Normal: n, Color: face.cb},
				PropVertex{Pos: face.c, Normal: n, Color: face.cc},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		}
	}
	return mesh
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
			{base1, base0, tipL, cb, cb, ct},
			{base1, tipL, tipR, cb, ct, ct},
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
		headBaseY := h - 0.02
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

// FlowerMesh creates a small clump of three green stems with five-petal
// blossoms; the stems keep baked green (alpha 0) while the petals are tinted by
// the instance color (red, yellow, cream, pink or blue).
func FlowerMesh() *PropMesh {
	mesh := &PropMesh{}
	stem := HexLinear(0x4f8434)
	blossoms := []struct {
		ox, oz float32
		stemH  float32
		petal  float32
		phase  float32
	}{
		{ox: 0, oz: 0, stemH: 0.36, petal: 0.14, phase: 0.0},
		{ox: 0.085, oz: 0.035, stemH: 0.27, petal: 0.125, phase: 0.8},
		{ox: -0.070, oz: 0.060, stemH: 0.23, petal: 0.115, phase: 1.7},
	}
	for bi, bl := range blossoms {
		// Crossed stem quads.
		for i := 0; i < 2; i++ {
			ang := float32(i)*math.Pi/2 + 0.2
			dx, dz := float32(math.Cos(float64(ang)))*0.020, float32(math.Sin(float64(ang)))*0.020
			lean := bl.stemH * 0.16
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				PropVertex{Pos: math3d.Vec3{X: bl.ox - dx, Y: 0, Z: bl.oz - dz}, Normal: math3d.Vec3{X: 1, Y: 0, Z: 0}, Color: math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}},
				PropVertex{Pos: math3d.Vec3{X: bl.ox + dx, Y: 0, Z: bl.oz + dz}, Normal: math3d.Vec3{X: 1, Y: 0, Z: 0}, Color: math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}},
				PropVertex{Pos: math3d.Vec3{X: bl.ox + lean + dx*0.6, Y: bl.stemH, Z: bl.oz + dz*0.6}, Normal: math3d.Vec3{X: 1, Y: 0, Z: 0}, Color: math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		}
		// Five petals around a tiny center at the top of the stem.
		const petals = 5
		cx, cz := bl.ox+bl.stemH*0.16, bl.oz
		cy := bl.stemH + 0.012
		n := math3d.Vec3{X: 0.35, Y: 1, Z: 0.35}.Norm()
		colOuter := math3d.Vec4{X: 1.0, Y: 1.0, Z: 1.0, W: 1}
		colInner := math3d.Vec4{X: 0.80, Y: 0.80, Z: 0.80, W: 1}
		center := math3d.Vec3{X: cx, Y: cy + 0.015, Z: cz}
		for i := 0; i < petals; i++ {
			a0 := float32(i)/petals*2*math.Pi + bl.phase
			a1 := (float32(i)+0.5)/petals*2*math.Pi + bl.phase
			a2 := float32(i+1)/petals*2*math.Pi + bl.phase
			p0 := math3d.Vec3{
				X: cx + float32(math.Cos(float64(a0)))*bl.petal*0.32,
				Y: cy + 0.010*float32(math.Sin(float64(a0))),
				Z: cz + float32(math.Sin(float64(a0)))*bl.petal*0.32,
			}
			pTick := math3d.Vec3{
				X: cx + float32(math.Cos(float64(a1)))*bl.petal,
				Y: cy + 0.032,
				Z: cz + float32(math.Sin(float64(a1)))*bl.petal,
			}
			p2 := math3d.Vec3{
				X: cx + float32(math.Cos(float64(a2)))*bl.petal*0.32,
				Y: cy + 0.010*float32(math.Sin(float64(a2))),
				Z: cz + float32(math.Sin(float64(a2)))*bl.petal*0.32,
			}
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				PropVertex{Pos: center, Normal: n, Color: colInner},
				PropVertex{Pos: p2, Normal: n, Color: colInner},
				PropVertex{Pos: pTick, Normal: n, Color: colOuter},
				PropVertex{Pos: center, Normal: n, Color: colInner},
				PropVertex{Pos: pTick, Normal: n, Color: colOuter},
				PropVertex{Pos: p0, Normal: n, Color: colOuter},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2, base+3, base+4, base+5)
		}
		_ = bi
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

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
