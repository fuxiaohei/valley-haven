package assets

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// The prop pipeline is two-sided. Share the five vertices along each bent
// blade and splay the roots so a tuft has a footprint even from directly above.
func GrassTuftMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	rng := mesh.Rand{State: 0xabe}
	for i := 0; i < 13; i++ {
		d := radial(float32(i) * 2.4)
		width := math3d.Vec3{X: -d.Z, Z: d.X}.Scale(rng.Range(0.028, 0.060))
		root := d.Scale(rng.Range(0.01, 0.18))
		root.Y = -0.045
		tip := d.Scale(rng.Range(0.15, 0.39))
		tip.Y = rng.Range(0.24, 0.55) - 0.22*(tip.X*tip.X+tip.Z*tip.Z)
		mid := root.Scale(0.65).Add(tip.Scale(0.35))
		mid.Y = tip.Y * 0.65
		n := d.Scale(0.5).Add(math3d.Vec3Up()).Norm()
		base := uint32(len(m.Vertices))
		lo := math3d.Vec4{X: 0.28, Y: 0.39, Z: 0.26, W: 1}
		hi := math3d.Vec4{X: 1.18, Y: 1.12, Z: 0.88, W: 1}
		green := math3d.Vec4{X: 0.84, Y: 0.90, Z: 0.70, W: 1}
		m.Vertices = append(m.Vertices,
			mesh.PropVertex{Pos: root.Sub(width), Normal: n, Color: lo}, mesh.PropVertex{Pos: root.Add(width), Normal: n, Color: lo},
			mesh.PropVertex{Pos: mid.Sub(width.Scale(0.65)), Normal: n, Color: green}, mesh.PropVertex{Pos: mid.Add(width.Scale(0.65)), Normal: n, Color: green},
			mesh.PropVertex{Pos: tip, Normal: n, Color: hi})
		m.Indices = append(m.Indices, base, base+1, base+2, base+1, base+3, base+2, base+2, base+3, base+4)
	}
	return m
}

// FlowerMesh makes a small group of daisies. Disc and stalk colors stay fixed
// while instance tint selects the petal color of the whole patch.
func FlowerMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	stem := mesh.HexLinear(0x649238)
	up := math3d.Vec3Up()
	for j := 0; j < 4; j++ {
		d := radial(float32(j) * 2.4)
		end := d.Scale(0.09 + float32(j)*0.051)
		end.Y = 0.37 - float32(j)*0.044
		mesh.AppendLimb(m, math3d.Vec3{Y: -0.04}, end, 0.014, 0.01, 3, stem)
		n := up.Add(d.Scale(0.32)).Norm()
		center := uint32(len(m.Vertices))
		gold := math3d.Vec4{X: 1, Y: 0.53, Z: 0.04}
		m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: end.Add(up.Scale(0.029)), Normal: n, Color: gold})
		const petals = 6
		for k := 0; k < petals; k++ {
			v := radial(float32(k)*1.047198 + float32(j))
			v.Y = -0.32 * v.Dot(d)
			side := math3d.Vec3{X: -v.Z, Z: v.X}.Scale(0.052)
			tip := end.Add(v.Scale(0.112)).Add(up.Scale(0.028))
			white := math3d.Vec4{X: 1.18, Y: 1.15, Z: 1.15, W: 1}
			a := uint32(len(m.Vertices))
			b := center + 1 + uint32((k+1)%petals)*3
			m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: end.Add(v.Scale(0.036)), Normal: n, Color: gold},
				mesh.PropVertex{Pos: tip.Sub(side), Normal: n, Color: white}, mesh.PropVertex{Pos: tip.Add(side), Normal: n, Color: white})
			m.Indices = append(m.Indices, center, a, b, a, a+1, a+2, a, a+2, b)
		}
	}
	return m
}

// GrassTuftDetailedMesh is the near-camera LOD0 grass clump: 22 narrow blades
// instead of 13, each bent through three segments with a tapered root and a
// pointed tip (7 triangles per blade, ~4x the base clump). The clump keeps a
// similar spread and height so switching from LOD1 does not change its
// silhouette scale.
func GrassTuftDetailedMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	rng := mesh.Rand{State: 0xacf}
	up := math3d.Vec3Up()
	lo := math3d.Vec4{X: 0.28, Y: 0.39, Z: 0.26, W: 1}
	green := math3d.Vec4{X: 0.84, Y: 0.90, Z: 0.70, W: 1}
	hi := math3d.Vec4{X: 1.18, Y: 1.12, Z: 0.88, W: 1}
	mixCol := func(a, b math3d.Vec4, t float32) math3d.Vec4 {
		return math3d.Vec4{X: a.X + (b.X-a.X)*t, Y: a.Y + (b.Y-a.Y)*t, Z: a.Z + (b.Z-a.Z)*t, W: 1}
	}
	const blades = 22
	for i := 0; i < blades; i++ {
		angle := float32(i)*2.3999632 + rng.Range(-0.28, 0.28)
		d := radial(angle)
		rootR := rng.Range(0.01, 0.17)
		root := d.Scale(rootR)
		root.Y = -0.045
		height := rng.Range(0.26, 0.58)
		reach := rng.Range(0.14, 0.38)
		leanAngle := angle + rng.Range(-0.62, 0.62)
		ld := radial(leanAngle)
		sideDir := math3d.Vec3{X: -ld.Z, Z: ld.X}
		w := rng.Range(0.028, 0.056)
		p1 := root.Add(ld.Scale(reach * 0.24)).Add(up.Scale(height * 0.36))
		p2 := root.Add(ld.Scale(reach * 0.64)).Add(up.Scale(height * 0.78))
		tip := root.Add(ld.Scale(reach)).Add(up.Scale(height))
		tip.Y -= 0.12 * reach * reach
		// Cubic-ish curve sampled at four width stations and a pointed tip.
		at := func(t float32) math3d.Vec3 {
			u := 1 - t
			p := root.Scale(u * u * u).
				Add(p1.Scale(3 * u * u * t)).
				Add(p2.Scale(3 * u * t * t)).
				Add(tip.Scale(t * t * t))
			return p
		}
		levels := [...]float32{0, 0.27, 0.52, 0.76}
		widths := [...]float32{0.62, 1.0, 0.80, 0.46}
		colors := [...]math3d.Vec4{
			lo,
			mixCol(lo, green, 0.70),
			green,
			mixCol(green, hi, 0.78),
		}
		n := d.Scale(0.45).Add(up).Norm()
		base := uint32(len(m.Vertices))
		for k, t := range levels {
			p := at(t)
			hw := sideDir.Scale(w * widths[k])
			m.Vertices = append(m.Vertices,
				mesh.PropVertex{Pos: p.Sub(hw), Normal: n, Color: colors[k]},
				mesh.PropVertex{Pos: p.Add(hw), Normal: n, Color: colors[k]},
			)
		}
		tipBase := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: tip, Normal: n, Color: hi})
		for k := uint32(0); k < uint32(len(levels)-1); k++ {
			a, b := base+k*2, base+(k+1)*2
			m.Indices = append(m.Indices, a, a+1, b+1, a, b+1, b)
		}
		last := base + uint32(len(levels)-1)*2
		m.Indices = append(m.Indices, last, last+1, tipBase)
	}
	return m
}

// FlowerDetailedMesh is the near-camera LOD0 daisy clump: four curved stems
// with two small leaves each, a domed gold centre, eight broad outer petals
// and six shorter inner petals. Petals use two width spans (base -> belly ->
// rounded lip) instead of a single triangle.
func FlowerDetailedMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	stem := mesh.HexLinear(0x649238)
	stemCol := math3d.Vec4{X: stem.X, Y: stem.Y, Z: stem.Z, W: 0}
	leafTipCol := math3d.Vec4{X: stem.X * 1.5, Y: stem.Y * 1.35, Z: stem.Z * 1.3, W: 0}
	gold := math3d.Vec4{X: 1, Y: 0.53, Z: 0.04, W: 0}
	up := math3d.Vec3Up()
	appendLeaf := func(from, dir math3d.Vec3, length, lift, halfW float32, n math3d.Vec3) {
		side := up.Cross(dir)
		if side.Dot(side) < 1e-6 {
			side = math3d.Vec3{X: 1}
		}
		side = side.Norm()
		mid := from.Add(dir.Scale(length * 0.56)).Add(up.Scale(lift * 0.55))
		tip := from.Add(dir.Scale(length)).Add(up.Scale(lift))
		base := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices,
			mesh.PropVertex{Pos: from.Sub(side.Scale(halfW * 0.22)), Normal: n, Color: stemCol},
			mesh.PropVertex{Pos: from.Add(side.Scale(halfW * 0.22)), Normal: n, Color: stemCol},
			mesh.PropVertex{Pos: mid.Sub(side.Scale(halfW)), Normal: n, Color: stemCol},
			mesh.PropVertex{Pos: mid.Add(side.Scale(halfW)), Normal: n, Color: stemCol},
			mesh.PropVertex{Pos: tip, Normal: n, Color: leafTipCol},
		)
		m.Indices = append(m.Indices, base, base+1, base+3, base, base+3, base+2, base+2, base+3, base+4)
	}
	appendPetal := func(center, fwd, side, n math3d.Vec3, r0, w0, l0, r1, w1, l1, r2, w2, l2 float32, base, belly, tip math3d.Vec4) {
		p0 := center.Add(fwd.Scale(r0)).Add(n.Scale(l0))
		p1 := center.Add(fwd.Scale(r1)).Add(n.Scale(l1))
		p2 := center.Add(fwd.Scale(r2)).Add(n.Scale(l2))
		b := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices,
			mesh.PropVertex{Pos: p0.Sub(side.Scale(w0)), Normal: n, Color: base},
			mesh.PropVertex{Pos: p0.Add(side.Scale(w0)), Normal: n, Color: base},
			mesh.PropVertex{Pos: p1.Sub(side.Scale(w1)), Normal: n, Color: belly},
			mesh.PropVertex{Pos: p1.Add(side.Scale(w1)), Normal: n, Color: belly},
			mesh.PropVertex{Pos: p2.Sub(side.Scale(w2)), Normal: n, Color: tip},
			mesh.PropVertex{Pos: p2.Add(side.Scale(w2)), Normal: n, Color: tip},
		)
		m.Indices = append(m.Indices,
			b, b+1, b+3, b, b+3, b+2,
			b+2, b+3, b+5, b+2, b+5, b+4,
		)
	}
	for j := 0; j < 4; j++ {
		d := radial(float32(j) * 2.4)
		end := d.Scale(0.09 + float32(j)*0.051)
		end.Y = 0.37 - float32(j)*0.044
		// Curved stem: three tapered four-sided segments along a gentle arc.
		s0 := math3d.Vec3{Y: -0.04}
		s3 := end
		curl := radial(float32(j)*2.4 + 1.1).Scale(0.028)
		s1 := s0.Add(s3.Sub(s0).Scale(0.36)).Add(curl.Scale(0.55))
		s2 := s0.Add(s3.Sub(s0).Scale(0.72)).Add(curl)
		stemAt := func(t float32) math3d.Vec3 {
			u := 1 - t
			return s0.Scale(u * u * u).Add(s1.Scale(3 * u * u * t)).Add(s2.Scale(3 * u * t * t)).Add(s3.Scale(t * t * t))
		}
		sides := [...]math3d.Vec3{{X: 1}, {Z: 1}, {X: -1}, {Z: -1}}
		ring := func(t, r float32) uint32 {
			p := stemAt(t)
			start := uint32(len(m.Vertices))
			for _, sd := range sides {
				n := sd.Add(up.Scale(0.18)).Norm()
				m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: p.Add(sd.Scale(r)), Normal: n, Color: stemCol})
			}
			return start
		}
		r0 := ring(0, 0.015)
		r1 := ring(0.34, 0.013)
		r2 := ring(0.68, 0.010)
		r3 := ring(1.0, 0.008)
		for s := 0; s < 4; s++ {
			a, b := uint32(s), uint32((s+1)%4)
			m.Indices = append(m.Indices,
				r0+a, r0+b, r1+b, r0+a, r1+b, r1+a,
				r1+a, r1+b, r2+b, r1+a, r2+b, r2+a,
				r2+a, r2+b, r3+b, r2+a, r3+b, r3+a,
			)
		}
		// A pair of small leaves low on the stem.
		midStem := stemAt(0.32)
		for _, sideSign := range []float32{-1, 1} {
			ld := radial(float32(j)*2.4 + sideSign*1.15)
			leafN := up.Add(ld.Scale(0.25)).Norm()
			appendLeaf(midStem, ld, 0.075+0.012*float32(j%2), 0.018, 0.014, leafN)
		}
		// Flower head plane tilts slightly away from the clump direction.
		n := up.Add(d.Scale(0.32)).Norm()
		head := end.Add(up.Scale(0.006))
		// Domed gold centre.
		centerTop := head.Add(n.Scale(0.052))
		rimBase := uint32(len(m.Vertices))
		const rimSegs = 10
		for k := 0; k < rimSegs; k++ {
			a := float32(k) * 2 * math.Pi / rimSegs
			radialDir := math3d.Vec3{X: float32(math.Cos(float64(a))), Z: float32(math.Sin(float64(a)))}
			radialDir = radialDir.Sub(n.Scale(radialDir.Dot(n))).Norm()
			pos := head.Add(radialDir.Scale(0.041)).Add(n.Scale(0.028))
			m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: pos, Normal: n, Color: gold})
		}
		centerIdx := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: centerTop, Normal: n, Color: gold})
		for k := 0; k < rimSegs; k++ {
			m.Indices = append(m.Indices, centerIdx, rimBase+uint32(k), rimBase+uint32((k+1)%rimSegs))
		}
		white := math3d.Vec4{X: 1.18, Y: 1.15, Z: 1.15, W: 1}
		whiteMid := math3d.Vec4{X: 1.22, Y: 1.19, Z: 1.20, W: 1}
		whiteTip := math3d.Vec4{X: 1.10, Y: 1.07, Z: 1.04, W: 1}
		inner := math3d.Vec4{X: 1.16, Y: 1.12, Z: 0.98, W: 1}
		innerTip := math3d.Vec4{X: 1.22, Y: 1.16, Z: 1.02, W: 1}
		flowerDir := float32(j)
		for k := 0; k < 8; k++ {
			a := float32(k)*(2*math.Pi/8) + flowerDir
			fwd := radial(a)
			fwd = fwd.Sub(n.Scale(fwd.Dot(n))).Norm()
			side := n.Cross(fwd).Norm()
			appendPetal(head, fwd, side, n, 0.018, 0.014, 0.004, 0.080, 0.043, 0.026, 0.146, 0.008, 0.012, white, whiteMid, whiteTip)
		}
		for k := 0; k < 6; k++ {
			a := float32(k)*(2*math.Pi/6) + flowerDir + 0.52
			fwd := radial(a)
			fwd = fwd.Sub(n.Scale(fwd.Dot(n))).Norm()
			side := n.Cross(fwd).Norm()
			appendPetal(head, fwd, side, n, 0.016, 0.012, 0.016, 0.050, 0.027, 0.044, 0.092, 0.005, 0.058, white, inner, innerTip)
		}
	}
	return m
}
