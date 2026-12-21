package main

import (
	"encoding/binary"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

// propVertexLayout is the vertex layout for procedural low-poly props:
// location 0 position, 1 normal, 2 linear RGBA color whose alpha is the
// instance-tint weight.
func propVertexLayout() gpu.VertexBufferLayout {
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

// propVertex is one vertex of a procedural prop mesh. Color is linear RGBA.
type propVertex struct {
	Pos    math3d.Vec3
	Normal math3d.Vec3
	Color  math3d.Vec4
}

// propMeshCPU is a CPU-side indexed prop mesh plus its packed GPU bytes.
type propMeshCPU struct {
	Vertices []propVertex
	Indices  []uint32
}

func (m *propMeshCPU) pack() (vertexBytes, indexBytes []byte) {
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

func srgbLinear(c [3]float32) math3d.Vec3 {
	return math3d.Vec3{X: linearChannel(c[0]), Y: linearChannel(c[1]), Z: linearChannel(c[2])}
}

func hexLinear(hex uint32) math3d.Vec3 {
	return srgbLinear([3]float32{
		float32((hex>>16)&0xff) / 255,
		float32((hex>>8)&0xff) / 255,
		float32(hex&0xff) / 255,
	})
}

// linearInstanceColor packs a linear RGB color into core.Color bytes so the
// shader receives linear values (the instance color attribute is UNORM8).
func linearInstanceColor(c [3]float32) core.Color {
	lin := srgbLinear(c)
	r := uint32(clamp01(lin.X)*255 + 0.5)
	g := uint32(clamp01(lin.Y)*255 + 0.5)
	b := uint32(clamp01(lin.Z)*255 + 0.5)
	return core.Color(r<<24 | g<<16 | b<<8 | 0xff)
}

// ---- terrain and water meshes --------------------------------------------

func buildTerrainMesh(m *mapgen.Map) render3d.Mesh {
	n := mapgen.GridResolution
	g := n + 1
	count := g * g
	pos := make([]math3d.Vec3, count)
	normals := make([]math3d.Vec3, count)
	uvs := make([]math3d.Vec2, count)
	cell := mapgen.WorldSize / float32(n)
	for iz := 0; iz < g; iz++ {
		z := -mapgen.WorldHalf + float32(iz)*cell
		for ix := 0; ix < g; ix++ {
			x := -mapgen.WorldHalf + float32(ix)*cell
			i := iz*g + ix
			pos[i] = math3d.Vec3{X: x, Y: m.Heights[i], Z: z}
			nrm := m.NormalAt(x, z)
			normals[i] = math3d.Vec3{X: nrm.X, Y: nrm.Y, Z: nrm.Z}
			uvs[i] = math3d.Vec2{X: (x + mapgen.WorldHalf) / mapgen.WorldSize, Y: (z + mapgen.WorldHalf) / mapgen.WorldSize}
		}
	}
	indices := make([]uint32, 0, n*n*6)
	for iz := 0; iz < n; iz++ {
		for ix := 0; ix < n; ix++ {
			i00 := uint32(iz*g + ix)
			i10 := i00 + 1
			i01 := i00 + uint32(g)
			i11 := i01 + 1
			// CCW seen from above (+Y normal).
			indices = append(indices, i00, i01, i10, i10, i01, i11)
		}
	}
	return render3d.Mesh{Positions: pos, Normals: normals, UVs: uvs, Indices: indices}
}

func waterPlaneMesh(waterY float32) render3d.Mesh {
	h := float32(mapgen.WorldHalf)
	y := waterY + 0.015
	pos := []math3d.Vec3{
		{X: -h, Y: y, Z: -h},
		{X: -h, Y: y, Z: h},
		{X: h, Y: y, Z: -h},
		{X: h, Y: y, Z: h},
	}
	normals := []math3d.Vec3{
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 1, Z: 0},
	}
	uvs := []math3d.Vec2{
		{X: 0, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
	}
	// CCW from above.
	indices := []uint32{0, 1, 2, 2, 1, 3}
	return render3d.Mesh{Positions: pos, Normals: normals, UVs: uvs, Indices: indices}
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
func appendTrunk(b *propMeshCPU, r0, r1, y0, y1 float32, sides int, baseColor math3d.Vec3) {
	base := uint32(len(b.Vertices))
	for i := 0; i <= sides; i++ {
		a := float32(i) / float32(sides) * 2 * math.Pi
		cs, sn := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		// Ring at the bottom (slightly underground) and the top.
		n := math3d.Vec3{X: cs, Y: 0, Z: sn}
		b.Vertices = append(b.Vertices,
			propVertex{Pos: math3d.Vec3{X: cs * r0, Y: y0, Z: sn * r0}, Normal: n, Color: math3d.Vec4{X: baseColor.X * 0.72, Y: baseColor.Y * 0.72, Z: baseColor.Z * 0.72, W: 0}},
			propVertex{Pos: math3d.Vec3{X: cs * r1, Y: y1, Z: sn * r1}, Normal: n, Color: math3d.Vec4{X: baseColor.X, Y: baseColor.Y, Z: baseColor.Z, W: 0}},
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

// appendSmoothBlob adds a lumpy ellipsoid blob with smooth normals and a baked
// vertical grayscale gradient (alpha 1 = foliage tinted by instance color).
func appendSmoothBlob(b *propMeshCPU, center math3d.Vec3, rad math3d.Vec3, subdiv int, jitter, shadeMin, shadeMax float32, seed uint64, alpha float32) {
	verts, indices := icosphere(subdiv)
	base := uint32(len(b.Vertices))
	for i, d := range verts {
		j := 1 + (float32(mapgenHash(seed+uint64(i)*7919))-0.5)*2*jitter
		// Keep the bottom from collapsing into the ground: bias y less down.
		p := math3d.Vec3{X: d.X * rad.X * j, Y: d.Y * rad.Y * j, Z: d.Z * rad.Z * j}
		pos := center.Add(p)
		nrm := math3d.Vec3{X: d.X / max32(rad.X, 0.001), Y: d.Y / max32(rad.Y, 0.001), Z: d.Z / max32(rad.Z, 0.001)}.Norm()
		t := clamp01(d.Y*0.5 + 0.5)
		shade := shadeMin + (shadeMax-shadeMin)*t
		// A little side-to-side variation breaks the perfectly smooth gradient.
		shade *= 0.97 + 0.06*float32(mapgenHash(seed+uint64(i)*104729+17))
		b.Vertices = append(b.Vertices, propVertex{
			Pos:    pos,
			Normal: nrm,
			Color:  math3d.Vec4{X: shade, Y: shade, Z: shade, W: alpha},
		})
	}
	for _, idx := range indices {
		b.Indices = append(b.Indices, base+idx)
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

// appendConeTier adds one flat-shaded low-poly cone skirt with baked vertical
// shading. Normals are per-face; winding does not matter because the prop
// pipeline renders without back-face culling.
func appendConeTier(b *propMeshCPU, baseY, apexY, radius float32, sides int, shadeBottom, shadeTop float32, seed uint64) {
	apex := math3d.Vec3{X: 0, Y: apexY, Z: 0}
	// Per-side jitter of radius and angle makes the silhouettes less regular.
	ring := make([]math3d.Vec3, sides)
	for i := 0; i < sides; i++ {
		a := float32(i)/float32(sides)*2*math.Pi + (float32(mapgenHash(seed+uint64(i)*3))-0.5)*0.22
		r := radius * (0.88 + 0.24*float32(mapgenHash(seed+uint64(i)*13+7)))
		ring[i] = math3d.Vec3{X: float32(math.Cos(float64(a))) * r, Y: baseY, Z: float32(math.Sin(float64(a))) * r}
	}
	for i := 0; i < sides; i++ {
		p0 := ring[i]
		p1 := ring[(i+1)%sides]
		// Leave a small unevenness on the base height too.
		p0.Y = baseY + (float32(mapgenHash(seed+uint64(i)*29))-0.5)*radius*0.10
		p1.Y = baseY + (float32(mapgenHash(seed+uint64((i+1)%sides)*29))-0.5)*radius*0.10
		edge1 := p1.Sub(p0)
		edge2 := apex.Sub(p0)
		n := edge1.Cross(edge2).Norm()
		outward := p0.Add(p1).Scale(0.5)
		outward.Y = 1.2
		if n.Dot(outward) < 0 {
			n = n.Neg()
		}
		sideShade := 0.94 + 0.12*float32(mapgenHash(seed+uint64(i)*53+11))
		cb := shadeBottom * sideShade
		ct := shadeTop * sideShade
		base := uint32(len(b.Vertices))
		b.Vertices = append(b.Vertices,
			propVertex{Pos: p0, Normal: n, Color: math3d.Vec4{X: cb, Y: cb, Z: cb, W: 1}},
			propVertex{Pos: p1, Normal: n, Color: math3d.Vec4{X: cb, Y: cb, Z: cb, W: 1}},
			propVertex{Pos: apex, Normal: n, Color: math3d.Vec4{X: ct, Y: ct, Z: ct, W: 1}},
		)
		b.Indices = append(b.Indices, base, base+1, base+2)
	}
}

// buildBroadleafVariants creates three round-canopy tree meshes differing in
// blob layout. Base height ~3.5 m, width ~3.6 m at scale 1.
func buildBroadleafVariants() []*propMeshCPU {
	trunk := hexLinear(0x7b5334)
	out := make([]*propMeshCPU, 0, 3)
	layouts := []struct {
		seed   uint64
		height float32
		spread float32
		blobs  int
	}{
		{seed: 0x11a2, height: 3.55, spread: 1.0, blobs: 5},
		{seed: 0x22b3, height: 3.95, spread: 0.86, blobs: 6},
		{seed: 0x33c4, height: 3.25, spread: 1.12, blobs: 6},
	}
	for _, l := range layouts {
		mesh := &propMeshCPU{}
		trunkH := l.height * 0.42
		appendTrunk(mesh, 0.22, 0.14, -0.12, trunkH+0.25, 6, trunk)

		// Main crown centroid.
		crownY := l.height * 0.58
		mainR := l.height * 0.37
		appendSmoothBlob(mesh, math3d.Vec3{X: 0, Y: crownY, Z: 0},
			math3d.Vec3{X: mainR * l.spread, Y: mainR * 0.86, Z: mainR * l.spread},
			1, 0.10, 0.58, 1.0, l.seed, 1)

		// Ring of side clumps around the crown.
		rng := mapgenRand{state: l.seed ^ 0x5555}
		for i := 0; i < l.blobs; i++ {
			ang := float32(i)/float32(l.blobs)*2*math.Pi + rng.rangeFloat(-0.35, 0.35)
			dist := mainR * l.spread * rng.rangeFloat(0.55, 0.78)
			by := crownY + rng.rangeFloat(-0.38, 0.10)*mainR
			br := mainR * rng.rangeFloat(0.50, 0.68)
			center := math3d.Vec3{X: float32(math.Cos(float64(ang))) * dist, Y: by, Z: float32(math.Sin(float64(ang))) * dist}
			appendSmoothBlob(mesh, center,
				math3d.Vec3{X: br * l.spread, Y: br * 0.86, Z: br * l.spread},
				1, 0.12, 0.54, 0.98, l.seed+uint64(i+1)*101, 1)
		}
		// Top clump to give the crown a rounded peak.
		topR := mainR * rng.rangeFloat(0.58, 0.72)
		topOff := math3d.Vec3{X: rng.rangeFloat(-0.2, 0.2) * mainR, Y: crownY + mainR*0.72, Z: rng.rangeFloat(-0.2, 0.2) * mainR}
		appendSmoothBlob(mesh, topOff,
			math3d.Vec3{X: topR * l.spread, Y: topR * 0.82, Z: topR * l.spread},
			1, 0.10, 0.68, 1.04, l.seed+0x777, 1)
		out = append(out, mesh)
	}
	return out
}

// buildConiferVariants creates two stacked-tier pine meshes. Base height ~4.3 m.
func buildConiferVariants() []*propMeshCPU {
	trunk := hexLinear(0x6b4a30)
	out := make([]*propMeshCPU, 0, 2)
	configs := []struct {
		seed   uint64
		height float32
		tiers  int
		rad    float32
	}{
		{seed: 0x9101, height: 4.3, tiers: 4, rad: 1.25},
		{seed: 0x9202, height: 4.9, tiers: 5, rad: 1.10},
	}
	for _, c := range configs {
		mesh := &propMeshCPU{}
		trunkH := c.height * 0.26
		appendTrunk(mesh, 0.18, 0.10, -0.12, trunkH+0.25, 6, trunk)
		top := c.height
		bottom := c.height * 0.20
		for i := 0; i < c.tiers; i++ {
			t := float32(i) / float32(max(c.tiers-1, 1))
			baseY := bottom + (top-bottom)*t*0.72
			apexY := baseY + (top-bottom)*0.42
			if apexY > top {
				apexY = top
			}
			radius := c.rad * (1 - 0.74*t)
			if radius < 0.24 {
				radius = 0.24
			}
			appendConeTier(mesh, baseY, apexY, radius, 8, 0.50+0.08*t, 0.98, c.seed+uint64(i)*97)
		}
		out = append(out, mesh)
	}
	return out
}

// buildBushVariants creates two low shrub meshes (base height ~0.9 m).
func buildBushVariants() []*propMeshCPU {
	out := make([]*propMeshCPU, 0, 2)
	specs := []struct {
		seed  uint64
		blobs int
		r     float32
	}{
		{seed: 0x7711, blobs: 3, r: 0.52},
		{seed: 0x7722, blobs: 4, r: 0.46},
	}
	for _, s := range specs {
		mesh := &propMeshCPU{}
		rng := mapgenRand{state: s.seed}
		for i := 0; i < s.blobs; i++ {
			ang := float32(i)/float32(s.blobs)*2*math.Pi + rng.rangeFloat(-0.3, 0.3)
			d := float32(0)
			if i > 0 {
				d = s.r * rng.rangeFloat(0.55, 0.85)
			}
			br := s.r * rng.rangeFloat(0.62, 0.95)
			center := math3d.Vec3{X: float32(math.Cos(float64(ang))) * d, Y: br * 0.72, Z: float32(math.Sin(float64(ang))) * d}
			appendSmoothBlob(mesh, center, math3d.Vec3{X: br, Y: br * 0.78, Z: br}, 1, 0.14, 0.50, 0.98, s.seed+uint64(i)*131, 1)
		}
		out = append(out, mesh)
	}
	return out
}

// buildRockVariants creates three angular boulder meshes centered on the
// ground with base radius ~0.85 m.
func buildRockVariants() []*propMeshCPU {
	out := make([]*propMeshCPU, 0, 3)
	specs := []struct {
		seed uint64
		rad  math3d.Vec3
		flat float32
	}{
		{seed: 0x3101, rad: math3d.Vec3{X: 0.95, Y: 0.78, Z: 0.88}, flat: 0.0},
		{seed: 0x3202, rad: math3d.Vec3{X: 1.15, Y: 0.62, Z: 0.92}, flat: 0.0},
		{seed: 0x3303, rad: math3d.Vec3{X: 0.78, Y: 1.05, Z: 0.82}, flat: 0.0},
	}
	for _, s := range specs {
		mesh := &propMeshCPU{}
		verts, indices := icosphere(1)
		// Deform the unit sphere into a chunky faceted boulder.
		deformed := make([]math3d.Vec3, len(verts))
		for i, d := range verts {
			h := float32(mapgenHash(s.seed+uint64(i)*997+3))
			j := 0.82 + 0.38*h
			p := math3d.Vec3{X: d.X * s.rad.X * j, Y: d.Y * s.rad.Y * j, Z: d.Z * s.rad.Z * j}
			// Flatten the bottom so it sits on the terrain.
			if p.Y < 0 {
				p.Y *= 0.45
			}
			p.Y -= 0.16 * s.rad.Y
			deformed[i] = p
		}
		// Flat-shade each face with a unique normal and baked shade.
		rockBase := math3d.Vec3{X: 1.0, Y: 1.0, Z: 1.0}
		for i := 0; i < len(indices); i += 3 {
			a, b, c := deformed[indices[i]], deformed[indices[i+1]], deformed[indices[i+2]]
			n := b.Sub(a).Cross(c.Sub(a)).Norm()
			if n.Y < 0 {
				n = n.Neg()
			}
			h := float32(mapgenHash(s.seed+uint64(i/3)*761+19))
			shade := 0.74 + 0.26*h
			// Faces pointing up are a little lighter than the sides.
			shade *= 0.88 + 0.18*clamp01(n.Y)
			col := math3d.Vec4{X: rockBase.X * shade, Y: rockBase.Y * shade, Z: rockBase.Z * shade, W: 1}
			base := uint32(len(mesh.Vertices))
			mesh.Vertices = append(mesh.Vertices,
				propVertex{Pos: a, Normal: n, Color: col},
				propVertex{Pos: b, Normal: n, Color: col},
				propVertex{Pos: c, Normal: n, Color: col},
			)
			mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		}
		out = append(out, mesh)
	}
	return out
}

// buildGrassTuftMesh creates a small clump of crossed grass blades.
func buildGrassTuftMesh() *propMeshCPU {
	mesh := &propMeshCPU{}
	const blades = 4
	for i := 0; i < blades; i++ {
		ang := float32(i) / blades * math.Pi + 0.25
		dx, dz := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		ox, oz := -dz*0.07, dx*0.07
		h := 0.34 + float32(mapgenHash(uint64(i)*17+5))*0.16
		lean := float32(0.10)
		bl, br := math3d.Vec3{X: -ox, Y: 0, Z: -oz}, math3d.Vec3{X: ox, Y: 0, Z: oz}
		tip := math3d.Vec3{X: dx * lean, Y: h, Z: dz * lean}
		n := math3d.Vec3{X: dx * 0.4, Y: 1.0, Z: dz * 0.4}.Norm()
		colBottom := math3d.Vec4{X: 0.46, Y: 0.46, Z: 0.46, W: 1}
		colTop := math3d.Vec4{X: 0.98, Y: 0.98, Z: 0.98, W: 1}
		base := uint32(len(mesh.Vertices))
		mesh.Vertices = append(mesh.Vertices,
			propVertex{Pos: bl, Normal: n, Color: colBottom},
			propVertex{Pos: br, Normal: n, Color: colBottom},
			propVertex{Pos: tip, Normal: n, Color: colTop},
		)
		mesh.Indices = append(mesh.Indices, base, base+1, base+2)
		// Back side so the blade is visible from both directions.
		base2 := uint32(len(mesh.Vertices))
		mesh.Vertices = append(mesh.Vertices,
			propVertex{Pos: bl, Normal: n, Color: colBottom},
			propVertex{Pos: tip, Normal: n, Color: colTop},
			propVertex{Pos: br, Normal: n, Color: colBottom},
		)
		mesh.Indices = append(mesh.Indices, base2, base2+1, base2+2)
	}
	return mesh
}

// buildFlowerMesh creates a small stem with a white blossom; the stem vertices
// have tint weight 0 and keep baked green, while the blossom is tinted by the
// instance color (yellow, cream, gold or pink).
func buildFlowerMesh() *propMeshCPU {
	mesh := &propMeshCPU{}
	stem := hexLinear(0x4f8434)
	// Two crossed thin stem quads/triangles.
	for i := 0; i < 2; i++ {
		ang := float32(i) * math.Pi / 2
		dx, dz := float32(math.Cos(float64(ang)))*0.025, float32(math.Sin(float64(ang)))*0.025
		base := uint32(len(mesh.Vertices))
		mesh.Vertices = append(mesh.Vertices,
			propVertex{Pos: math3d.Vec3{X: -dx, Y: 0, Z: -dz}, Normal: math3d.Vec3{X: 1, Y: 0, Z: 0}, Color: math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}},
			propVertex{Pos: math3d.Vec3{X: dx, Y: 0, Z: dz}, Normal: math3d.Vec3{X: 1, Y: 0, Z: 0}, Color: math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}},
			propVertex{Pos: math3d.Vec3{X: dx * 0.5, Y: 0.32, Z: dz * 0.5}, Normal: math3d.Vec3{X: 1, Y: 0, Z: 0}, Color: math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}},
		)
		mesh.Indices = append(mesh.Indices, base, base+1, base+2)
	}
	// Two crossed petal diamonds at the top.
	for i := 0; i < 2; i++ {
		ang := float32(i) * math.Pi / 2 + 0.4
		dx, dz := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		ox, oz := -dz*0.12, dx*0.12
		cy := float32(0.36)
		y0, y1 := cy-0.11, cy+0.11
		n := math3d.Vec3{X: 0.3, Y: 1, Z: 0.3}.Norm()
		col := math3d.Vec4{X: 1, Y: 1, Z: 1, W: 1}
		base := uint32(len(mesh.Vertices))
		mesh.Vertices = append(mesh.Vertices,
			propVertex{Pos: math3d.Vec3{X: -ox, Y: cy, Z: -oz}, Normal: n, Color: col},
			propVertex{Pos: math3d.Vec3{X: ox, Y: cy, Z: oz}, Normal: n, Color: col},
			propVertex{Pos: math3d.Vec3{X: dx * 0.10, Y: y1, Z: dz * 0.10}, Normal: n, Color: col},
			propVertex{Pos: math3d.Vec3{X: ox, Y: cy, Z: oz}, Normal: n, Color: col},
			propVertex{Pos: math3d.Vec3{X: -dx * 0.10, Y: y0, Z: -dz * 0.10}, Normal: n, Color: col},
			propVertex{Pos: math3d.Vec3{X: -ox, Y: cy, Z: -oz}, Normal: n, Color: col},
		)
		mesh.Indices = append(mesh.Indices, base, base+1, base+2, base+3, base+4, base+5)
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
