// Package assets builds Valleyhaven's original low-poly natural prop meshes
// (trees, bushes, rocks, grass tufts, flowers and stalks) in code. Shared
// packing and color helpers live in internal/mesh.
package assets

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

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
func appendTrunk(b *mesh.PropMesh, r0, r1, y0, y1 float32, sides int, baseColor math3d.Vec3) {
	base := uint32(len(b.Vertices))
	for i := 0; i <= sides; i++ {
		a := float32(i) / float32(sides) * 2 * math.Pi
		cs, sn := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		n := math3d.Vec3{X: cs, Z: sn}
		root := float32((i % sides) % 2)
		bark := 0.77 + 0.46*mesh.Hash(uint64(i%sides)+241)
		ring := func(y, radius, brightness float32) {
			c := baseColor.Scale(bark * brightness)
			b.Vertices = append(b.Vertices, mesh.PropVertex{Pos: math3d.Vec3{X: cs * radius, Y: y, Z: sn * radius}, Normal: n, Color: math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z}})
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

// RockVariants creates four chiselled limestone boulder meshes centered on
// the ground with base radius ~0.9 m.
func RockVariants() []*mesh.PropMesh { return rockVariants(1) }

// RockDetailedVariants is the near-camera LOD0 boulder set: the same four
// limestone shape recipes on a subdivision-2 icosphere (320 triangles each).
func RockDetailedVariants() []*mesh.PropMesh { return rockVariants(2) }

// rockPlane is a clipping half-space in the unit sphere's space: anything
// beyond dot(p, n) > d is pressed back onto the plane. Flat-shaded triangles
// that share a plane read as broad chiselled facets instead of a rounded ball.
type rockPlane struct {
	n math3d.Vec3
	d float32
}

func rockVariants(subdiv int) []*mesh.PropMesh {
	specs := []struct {
		seed  uint64
		rad   math3d.Vec3
		chips []rockPlane
	}{
		{
			seed: 0x3101,
			rad:  math3d.Vec3{X: 0.95, Y: 0.74, Z: 0.88},
			chips: []rockPlane{
				{math3d.Vec3{X: 0.82, Y: 0.36, Z: 0.44}.Norm(), 0.70},
				{math3d.Vec3{X: -0.70, Y: 0.34, Z: 0.62}.Norm(), 0.72},
				{math3d.Vec3{X: -0.25, Y: 0.86, Z: -0.44}.Norm(), 0.78},
				{math3d.Vec3{X: 0.35, Y: -0.20, Z: 0.91}.Norm(), 0.78},
				{math3d.Vec3{X: -0.45, Y: -0.05, Z: -0.89}.Norm(), 0.66},
			},
		},
		{
			seed: 0x3202,
			rad:  math3d.Vec3{X: 1.18, Y: 0.58, Z: 0.95},
			chips: []rockPlane{
				{math3d.Vec3{X: 0.15, Y: 0.97, Z: 0.16}.Norm(), 0.62},
				{math3d.Vec3{X: 0.78, Y: 0.12, Z: 0.61}.Norm(), 0.74},
				{math3d.Vec3{X: -0.80, Y: 0.14, Z: 0.58}.Norm(), 0.70},
				{math3d.Vec3{X: 0.24, Y: 0.20, Z: -0.95}.Norm(), 0.72},
				{math3d.Vec3{X: -0.35, Y: 0.30, Z: -0.88}.Norm(), 0.68},
			},
		},
		{
			seed: 0x3303,
			rad:  math3d.Vec3{X: 0.72, Y: 1.02, Z: 0.76},
			chips: []rockPlane{
				{math3d.Vec3{X: 0.92, Y: 0.15, Z: 0.36}.Norm(), 0.60},
				{math3d.Vec3{X: -0.88, Y: 0.18, Z: 0.43}.Norm(), 0.58},
				{math3d.Vec3{X: 0.16, Y: 0.25, Z: -0.95}.Norm(), 0.62},
				{math3d.Vec3{X: -0.25, Y: 0.15, Z: 0.96}.Norm(), 0.66},
				{math3d.Vec3{X: 0.30, Y: 0.92, Z: -0.25}.Norm(), 0.82},
			},
		},
		{
			seed: 0x3404,
			rad:  math3d.Vec3{X: 1.24, Y: 0.43, Z: 1.00},
			chips: []rockPlane{
				{math3d.Vec3{X: 0.10, Y: 0.95, Z: 0.30}.Norm(), 0.56},
				{math3d.Vec3{X: 0.72, Y: 0.18, Z: 0.67}.Norm(), 0.66},
				{math3d.Vec3{X: -0.75, Y: 0.10, Z: 0.65}.Norm(), 0.68},
				{math3d.Vec3{X: 0.62, Y: 0.15, Z: -0.77}.Norm(), 0.70},
				{math3d.Vec3{X: -0.60, Y: 0.20, Z: -0.77}.Norm(), 0.66},
			},
		},
	}
	out := make([]*mesh.PropMesh, 0, len(specs))
	for _, s := range specs {
		m := &mesh.PropMesh{}
		verts, indices := icosphere(subdiv)
		deformed := make([]math3d.Vec3, len(verts))
		for i, d := range verts {
			h := float32(mesh.Hash(s.seed + uint64(i)*997 + 3))
			j := 0.90 + 0.18*h
			p := d.Scale(j)
			// Press vertices outside each chip plane back onto it. Two passes
			// settle corners that belong to more than one plane.
			for pass := 0; pass < 2; pass++ {
				for _, c := range s.chips {
					over := p.Dot(c.n) - c.d
					if over > 0 {
						p = p.Sub(c.n.Scale(over))
					}
				}
			}
			px := p.X * s.rad.X
			py := p.Y * s.rad.Y
			pz := p.Z * s.rad.Z
			// A flattened, slightly sunken base beds the block into the turf.
			floorY := -0.34 * s.rad.Y
			if py < floorY {
				py = floorY
			}
			py -= 0.10 * s.rad.Y
			deformed[i] = math3d.Vec3{X: px, Y: py, Z: pz}
		}
		for i := 0; i < len(indices); i += 3 {
			a, b, c := deformed[indices[i]], deformed[indices[i+1]], deformed[indices[i+2]]
			n := b.Sub(a).Cross(c.Sub(a)).Norm()
			faceCenter := a.Add(b).Add(c).Scale(1.0 / 3.0)
			if n.Dot(faceCenter) < 0 {
				n = n.Neg()
			}
			h := float32(mesh.Hash(s.seed + uint64(i/3)*761 + 19))
			// Top faces are sun-bleached, undersides sit in cool shade; a
			// per-face step sharpens the chiselled planar contrast.
			up := mesh.Clamp01(n.Y*0.5 + 0.5)
			shade := 0.62 + 0.40*up + 0.14*(h-0.5)
			base := uint32(len(m.Vertices))
			for _, v := range [...]math3d.Vec3{a, b, c} {
				lift := mesh.Clamp01((v.Y + 0.30*s.rad.Y) / (s.rad.Y * 1.20))
				col := math3d.Vec4{X: shade * (0.53 + 0.35*lift), Y: shade * (0.57 + 0.33*lift), Z: shade * (0.62 + 0.29*lift), W: 1}
				m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: v, Normal: n, Color: col})
			}
			m.Indices = append(m.Indices, base, base+1, base+2)
		}
		out = append(out, m)
	}
	return out
}

// StalkMesh creates a clump of tall dry grass / grain stalks (like the yellow
// vertical accents in the references). The whole mesh is tinted by the
// instance color, so one mesh covers golden, straw and green-yellow stalks.
func StalkMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	const stems = 4
	for i := 0; i < stems; i++ {
		ang := float32(i)/float32(stems)*2*math.Pi + 0.5
		dx, dz := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		ox, oz := -dz*0.022, dx*0.022
		baseOff := float32(0.055)
		bx, bz := dx*baseOff, dz*baseOff
		h := 0.66 + float32(mesh.Hash(uint64(i)*53+11))*0.28
		lean := 0.08 + float32(mesh.Hash(uint64(i)*37+3))*0.09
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
			base := uint32(len(m.Vertices))
			m.Vertices = append(m.Vertices,
				mesh.PropVertex{Pos: tri.a, Normal: n, Color: tri.ca},
				mesh.PropVertex{Pos: tri.b, Normal: n, Color: tri.cb},
				mesh.PropVertex{Pos: tri.c, Normal: n, Color: tri.cc},
			)
			m.Indices = append(m.Indices, base, base+1, base+2)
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
			base := uint32(len(m.Vertices))
			m.Vertices = append(m.Vertices,
				mesh.PropVertex{Pos: p0, Normal: n, Color: headCol},
				mesh.PropVertex{Pos: p1, Normal: n, Color: headCol},
				mesh.PropVertex{Pos: p2, Normal: n, Color: headCol},
				mesh.PropVertex{Pos: p3, Normal: n, Color: headCol},
			)
			m.Indices = append(m.Indices, base, base+1, base+2, base, base+2, base+3)
		}
	}
	return m
}
