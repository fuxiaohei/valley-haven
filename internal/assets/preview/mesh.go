// Package preview contains experimental vegetation geometry shown only from
// the title screen's asset preview. It is intentionally separate from
// internal/assets: the in-game trees, shrubs and grass stay untouched while
// new branch + leaf-sprig designs can be reviewed in isolation.
package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

func up() math3d.Vec3 { return math3d.Vec3{Y: 1} }

func radial(a float32) math3d.Vec3 {
	return math3d.Vec3{X: float32(math.Cos(float64(a))), Z: float32(math.Sin(float64(a)))}
}

func srgbHex(hex uint32) math3d.Vec3 { return mesh.HexLinear(hex) }

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smooth01(v float32) float32 {
	v = clamp01(v)
	return v * v * (3 - 2*v)
}

func lerp3(a, b math3d.Vec3, t float32) math3d.Vec3 {
	return math3d.Vec3{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: a.Z + (b.Z-a.Z)*t,
	}
}

func safeNorm(v, fallback math3d.Vec3) math3d.Vec3 {
	// A zero-length normal would let the shader's normalize() produce NaNs.
	// Every caller supplies an explicit fallback so degenerate leaf/branch
	// directions stay valid.
	if len2 := v.X*v.X + v.Y*v.Y + v.Z*v.Z; len2 > 1e-10 {
		inv := float32(1 / math.Sqrt(float64(len2)))
		return v.Scale(inv)
	}
	if fl := fallback.X*fallback.X + fallback.Y*fallback.Y + fallback.Z*fallback.Z; fl > 1e-10 {
		inv := float32(1 / math.Sqrt(float64(fl)))
		return fallback.Scale(inv)
	}
	return math3d.Vec3{Y: 1}
}

// appendTaperedBranch extrudes a tapered tube through a curved path. The
// multi-station version keeps limbs looking like bent branches instead of
// straight cylinders; collared joints read naturally where a twig leaves a
// limb. Vertex alpha is 0 so branch wood never inherits leaf tint or lighting.
func appendTaperedBranch(m *mesh.PropMesh, points []math3d.Vec3, radii []float32, sides int, color math3d.Vec3, seed uint64) {
	if len(points) < 2 || len(radii) != len(points) || sides < 3 {
		return
	}
	const twoPi = float32(2 * math.Pi)
	base := uint32(len(m.Vertices))
	for i, p := range points {
		var tangent math3d.Vec3
		switch {
		case i == 0:
			tangent = points[1].Sub(points[0])
		case i == len(points)-1:
			tangent = points[i].Sub(points[i-1])
		default:
			tangent = points[i+1].Sub(points[i-1])
		}
		tangent = safeNorm(tangent, up())
		ref := math3d.Vec3{Z: 1}
		if math.Abs(float64(tangent.Z)) > 0.92 {
			ref = math3d.Vec3{X: 1}
		}
		u := safeNorm(tangent.Cross(ref), math3d.Vec3{X: 1})
		v := safeNorm(tangent.Cross(u), math3d.Vec3{Z: 1})
		t := float32(i) / float32(len(points)-1)
		// Lower trunk stays a touch darker; upper limbs catch more of the key.
		shade := (0.72 + 0.30*t) * (0.90 + 0.17*mesh.Hash(seed+uint64(i)*53+7))
		bark := color.Scale(shade)
		for j := 0; j <= sides; j++ {
			a := twoPi * float32(j) / float32(sides)
			dir := u.Scale(float32(math.Cos(float64(a)))).Add(v.Scale(float32(math.Sin(float64(a)))))
			// Slight radial wobble gives the limb an organic outline without
			// changing the overall taper or silhouette bounds.
			wobble := 0.94 + 0.12*mesh.Hash(seed+uint64(i)*131+uint64(j)*17+3)
			pos := p.Add(dir.Scale(radii[i] * wobble))
			m.Vertices = append(m.Vertices, mesh.PropVertex{
				Pos:    pos,
				Normal: dir,
				Color:  math3d.Vec4{X: bark.X, Y: bark.Y, Z: bark.Z, W: 0},
			})
		}
	}
	ring := sides + 1
	for i := 0; i < len(points)-1; i++ {
		for j := 0; j < sides; j++ {
			a := base + uint32(i*ring+j)
			b := base + uint32(i*ring+j+1)
			c := base + uint32((i+1)*ring+j)
			d := base + uint32((i+1)*ring+j+1)
			m.Indices = append(m.Indices, a, c, b, b, c, d)
		}
	}
}

// samplePath samples a polyline at t in [0,1] by segment index, preserving the
// corner positions of curved limbs so twigs can attach to the real limb.
func samplePath(points []math3d.Vec3, t float32) math3d.Vec3 {
	if len(points) == 0 {
		return math3d.Vec3{}
	}
	if len(points) == 1 {
		return points[0]
	}
	t = clamp01(t)
	f := t * float32(len(points)-1)
	i := int(f)
	if i >= len(points)-1 {
		return points[len(points)-1]
	}
	u := f - float32(i)
	return lerp3(points[i], points[i+1], u)
}

type leafParams struct {
	length    float32
	halfWidth float32
	fold      float32
	droop     float32
	light     float32
	base      math3d.Vec3
	tip       math3d.Vec3
	seed      uint64
}

// appendLeaf emits a broad, pointed leaf with a narrow petiole base, a raised
// midrib and a pointed tip (six triangles). The base row, belly row and tip
// give the silhouette a more leaf-like shoulder than a simple kite while
// keeping the per-leaf cost low enough to show many leaves on a crown.
func appendLeaf(m *mesh.PropMesh, root, dir, face math3d.Vec3, p leafParams) {
	rz := func(k uint64) float32 { return mesh.Hash(p.seed ^ (k * 0x9e3779b97f4a7c15)) }
	fd := safeNorm(dir, up())
	f := face.Sub(fd.Scale(face.Dot(fd)))
	f = safeNorm(f, up())
	if f.Dot(up()) < 0.30 {
		f = safeNorm(f.Add(up().Scale(0.58)), up())
	}
	side := safeNorm(f.Cross(fd), radial(0))
	length := p.length * (0.88 + 0.24*rz(1))
	halfW := p.halfWidth * (0.86 + 0.28*rz(2))
	droop := clamp01(p.droop)
	fold := clamp01(p.fold)

	midT := 0.44 + 0.08*rz(3)
	baseW := halfW * 0.26
	baseRidge := halfW * (0.05 + 0.04*fold)
	midBase := root.Add(fd.Scale(length * midT)).Add(f.Scale(length * (0.055 + 0.045*rz(4))))
	ridge := halfW * (0.20 + 0.14*fold)
	tip := root.Add(fd.Scale(length)).Add(f.Scale(-length * 0.14 * droop))

	baseN := safeNorm(f.Add(fd.Scale(0.05)), up())
	edgeN := safeNorm(f.Scale(0.88).Add(fd.Scale(0.10)), up())
	nL := safeNorm(edgeN.Sub(side.Scale(0.34)), up())
	nC := safeNorm(f.Scale(0.94).Add(fd.Scale(0.08)), up())
	nR := safeNorm(edgeN.Add(side.Scale(0.34)), up())
	nTip := safeNorm(f.Scale(0.74).Add(fd.Scale(0.38)), up())

	leafTint := p.light * (0.86 + 0.24*rz(5))
	colAt := func(k, bright float32) math3d.Vec4 {
		c := lerp3(p.base, p.tip, smooth01(k))
		if k > 0.55 {
			warm := (rz(6) - 0.5) * 0.15 * (k - 0.55)
			c = math3d.Vec3{X: c.X * (1 + warm), Y: c.Y * (1 + warm*0.5), Z: c.Z * (1 - warm*0.3)}
		}
		b := bright * leafTint
		return math3d.Vec4{X: c.X * b, Y: c.Y * b, Z: c.Z * b, W: 1}
	}
	idx := uint32(len(m.Vertices))
	m.Vertices = append(m.Vertices,
		mesh.PropVertex{Pos: root.Sub(side.Scale(baseW)).Sub(f.Scale(baseRidge * 0.35)), Normal: nL, Color: colAt(0.04, 0.62)},
		mesh.PropVertex{Pos: root.Add(f.Scale(baseRidge)), Normal: baseN, Color: colAt(0.04, 0.72)},
		mesh.PropVertex{Pos: root.Add(side.Scale(baseW)).Sub(f.Scale(baseRidge * 0.35)), Normal: nR, Color: colAt(0.04, 0.62)},
		mesh.PropVertex{Pos: midBase.Sub(side.Scale(halfW)).Sub(f.Scale(ridge * 0.42)), Normal: nL, Color: colAt(midT, 0.90)},
		mesh.PropVertex{Pos: midBase.Add(f.Scale(ridge)), Normal: nC, Color: colAt(midT+0.05, 1.08)},
		mesh.PropVertex{Pos: midBase.Add(side.Scale(halfW)).Sub(f.Scale(ridge * 0.42)), Normal: nR, Color: colAt(midT, 0.90)},
		mesh.PropVertex{Pos: tip, Normal: nTip, Color: colAt(0.98, 1.12)},
	)
	m.Indices = append(m.Indices,
		idx, idx+1, idx+4, idx, idx+4, idx+3,
		idx+1, idx+2, idx+5, idx+1, idx+5, idx+4,
		idx+3, idx+4, idx+6, idx+4, idx+5, idx+6,
	)
}

type sprigParams struct {
	origin  math3d.Vec3
	dir     math3d.Vec3
	leafLen float32
	halfW   float32
	leaves  int
	light   float32
	base    math3d.Vec3
	tip     math3d.Vec3
	seed    uint64
}

// appendSprig grows a fan of individual leaves from a twig tip. Leaves radiate
// around the shoot direction with staggered heights and roll, so the sprig has
// a leafy pointed silhouette (unlike the old radial umbrella shells).
func appendSprig(m *mesh.PropMesh, p sprigParams) {
	if p.leaves < 1 {
		return
	}
	md := safeNorm(p.dir, up())
	u := md.Cross(up())
	u = safeNorm(u, math3d.Vec3{X: 1})
	v := safeNorm(u.Cross(md), up())
	phase := mesh.Hash(p.seed) * 2 * math.Pi
	for k := 0; k < p.leaves; k++ {
		hz := func(n uint64) float32 { return mesh.Hash(p.seed ^ (n * 0x9e3779b97f4a7c15)) }
		var tilt, az float32
		if k == 0 {
			tilt = 0.14
			az = phase
		} else {
			az = phase + float32(k)*2.3999632
			tilt = 0.40 + 0.52*hz(uint64(k*7+1))
		}
		perp := u.Scale(float32(math.Cos(float64(az)))).Add(v.Scale(float32(math.Sin(float64(az)))))
		leafDir := md.Scale(float32(math.Cos(float64(tilt)))).Add(perp.Scale(float32(math.Sin(float64(tilt)))))
		leafDir.Y += 0.16
		leafDir = safeNorm(leafDir, up())
		face := up().Scale(0.84).Add(perp.Scale(0.28)).Add(md.Scale(0.14))
		face = safeNorm(face, up())
		root := p.origin.
			Add(md.Scale(p.leafLen * 0.08 * hz(uint64(k*11+2)))).
			Add(perp.Scale(p.leafLen * 0.07 * (hz(uint64(k*13+3)) - 0.5)))
		appendLeaf(m, root, leafDir, face, leafParams{
			length:    p.leafLen * (0.78 + 0.42*hz(uint64(k*17+4))),
			halfWidth: p.halfW * (0.84 + 0.30*hz(uint64(k*19+5))),
			fold:      0.55 + 0.35*hz(uint64(k*23+6)),
			droop:     0.35 + 0.75*hz(uint64(k*29+7)),
			light:     p.light * (0.88 + 0.20*hz(uint64(k*31+8))),
			base:      p.base,
			tip:       p.tip,
			seed:      p.seed + uint64(k+1)*7919,
		})
	}
}

// roundCrown bends foliage normals outward from a low crown centre so many
// small leaves read as one rounded volume (the same lighting principle as
// TreeGen's leafRounding). The colours are already baked with interior shade.
func roundCrown(m *mesh.PropMesh, from int, lowFrac, amount float32) {
	if from < 0 || from >= len(m.Vertices) || amount <= 0 {
		return
	}
	lo := m.Vertices[from].Pos
	hi := lo
	for i := from; i < len(m.Vertices); i++ {
		p := m.Vertices[i].Pos
		lo.X, lo.Y, lo.Z = min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)
		hi.X, hi.Y, hi.Z = max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)
	}
	cx, cz := (lo.X+hi.X)*0.5, (lo.Z+hi.Z)*0.5
	cy := lo.Y + (hi.Y-lo.Y)*lowFrac
	rx := max((hi.X-lo.X)*0.5, 0.001)
	ry := max(hi.Y-cy, 0.001)
	rz := max((hi.Z-lo.Z)*0.5, 0.001)
	for i := from; i < len(m.Vertices); i++ {
		p := m.Vertices[i].Pos
		dx := (p.X - cx) / rx
		dy := (p.Y - cy) / ry
		if dy < 0 {
			dy *= 0.35
		}
		dz := (p.Z - cz) / rz
		out := safeNorm(math3d.Vec3{X: dx, Y: dy, Z: dz}, up())
		n := m.Vertices[i].Normal.Scale(1 - amount).Add(out.Scale(amount))
		m.Vertices[i].Normal = safeNorm(n, out)
	}
}

// appendBlossom emits a tiny five-petal cream flower for flowering shrubs.
// Petals are single folded diamonds oriented mostly upward so the cluster
// reads like the pale blossom dots in the S_Dan meadow reference.
func appendBlossom(m *mesh.PropMesh, center, dir math3d.Vec3, size float32, color math3d.Vec3, seed uint64) {
	fd := safeNorm(dir, up())
	u := safeNorm(fd.Cross(up()), math3d.Vec3{X: 1})
	v := safeNorm(u.Cross(fd), up())
	phase := mesh.Hash(seed) * 2 * math.Pi
	shade := 0.92 + 0.20*mesh.Hash(seed+7)
	for i := 0; i < 5; i++ {
		a := phase + float32(i)*2*math.Pi/5
		out := u.Scale(float32(math.Cos(float64(a)))).Add(v.Scale(float32(math.Sin(float64(a)))))
		side := safeNorm(fd.Cross(out), u)
		root := center.Add(out.Scale(size * 0.10))
		mid := center.Add(out.Scale(size * 0.62)).Add(fd.Scale(size * 0.07))
		tip := center.Add(out.Scale(size)).Add(fd.Scale(size * 0.04))
		hw := size * 0.34
		n := safeNorm(fd.Add(up().Scale(0.35)), up())
		col := math3d.Vec4{X: color.X * shade, Y: color.Y * shade, Z: color.Z * shade, W: 1}
		idx := uint32(len(m.Vertices))
		m.Vertices = append(m.Vertices,
			mesh.PropVertex{Pos: root, Normal: n, Color: col},
			mesh.PropVertex{Pos: mid.Sub(side.Scale(hw)), Normal: n, Color: col},
			mesh.PropVertex{Pos: mid.Add(side.Scale(hw)), Normal: n, Color: col},
			mesh.PropVertex{Pos: tip, Normal: n, Color: col},
		)
		m.Indices = append(m.Indices,
			idx, idx+1, idx+3, idx, idx+3, idx+2,
		)
	}
	// Warm golden eye at the centre.
	c := center.Add(fd.Scale(size * 0.11))
	eye := math3d.Vec4{X: 0.62 * shade, Y: 0.38 * shade, Z: 0.08 * shade, W: 1}
	idx := uint32(len(m.Vertices))
	for k := 0; k < 3; k++ {
		a := phase + float32(k)*2*math.Pi/3
		p := c.Add(u.Scale(float32(math.Cos(float64(a)))).Scale(size * 0.17)).Add(v.Scale(float32(math.Sin(float64(a)))).Scale(size * 0.17))
		m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: p, Normal: fd, Color: eye})
	}
	m.Indices = append(m.Indices, idx, idx+1, idx+2)
}
