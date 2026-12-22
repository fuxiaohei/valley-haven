package assets

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mapgen"
)

// AppendYard emits world-space geometry. Each cottage has a level foundation
// at its own elevation, while the fence follows the ground all the way around.
func AppendYard(mesh *PropMesh, st *mapgen.Structure, heightAt func(float32, float32) float32) {
	b := structureBuilder{mesh}
	poly := make([][2]float32, len(st.Poly))
	for i, p := range st.Poly {
		poly[i] = [2]float32{p.X, p.Z}
	}
	b.fence(poly, heightAt, st.Huts)
	for i, h := range st.Huts {
		start := len(mesh.Vertices)
		b.cottage(h.Seed, i == 0)
		scale := h.Width / 4
		rotate := func(p math3d.Vec3) math3d.Vec3 {
			return math3d.Vec3{X: p.X*h.Right.X - p.Z*h.Right.Z, Y: p.Y, Z: p.X*h.Right.Z + p.Z*h.Right.X}
		}
		pos := math3d.Vec3{X: h.Pos.X, Y: h.Pos.Y, Z: h.Pos.Z}
		for j := start; j < len(mesh.Vertices); j++ {
			v := &mesh.Vertices[j]
			v.Pos = pos.Add(rotate(v.Pos).Scale(scale))
			v.Normal = rotate(v.Normal)
		}
	}
}

// One limewashed cottage, modelled in a four-metre roof envelope. Use broad
// light walls and sparse dark openings so it stays legible at valley scale.
func (b *structureBuilder) cottage(seed uint64, chimney bool) {
	plaster, stone := HexLinear(0xfff5da), HexLinear(0x92897a)
	oak, shadow := HexLinear(0x986039), HexLinear(0x513221)
	b.box(-1.73, -0.86, -0.93, 1.73, 0.23, 0.93, stone)
	b.box(-1.69, 0.21, -0.89, 1.69, 1.76, 0.89, plaster)
	b.box(-1.73, 1.56, -0.94, 1.73, 1.73, 0.94, shadow)
	// Recessed arch, separate timber planks, strap hinges and latch.
	const doorX = float32(-0.57)
	for j := 0; j < 9; j++ {
		x := float32(j-4) * 0.095
		top := 1.04 + float32(math.Sqrt(float64(0.44*0.44-x*x)))
		b.box(doorX+x-0.05, 0.17, 0.89, doorX+x+0.05, top, 0.922, shadow)
		if j > 0 && j < 8 {
			b.box(doorX+x-0.045, 0.17, 0.92, doorX+x+0.045, top-0.10, 0.94, shadeLin(oak, 0.88+0.22*mapgenHash(uint64(j)+seed)))
		}
	}
	for _, y := range []float32{0.4, 1.02} {
		b.box(doorX-0.33, y, 0.94, doorX-0.03, y+0.055, 0.96, shadow)
	}
	b.box(doorX+0.18, 0.7, 0.94, doorX+0.26, 0.78, 0.99, HexLinear(0xf5be55))
	b.box(doorX-0.54, -0.24, 0.92, doorX+0.54, 0.17, 1.22, HexLinear(0xbcb09a))
	// Leaded casements and deep sills on the front, back and both end walls.
	window := func(x, z, dx, dz float32) {
		part := func(l, y, r, top, depth float32, col math3d.Vec3) {
			b.box(x+l*dx, y, z+l*dz, x+r*dx+depth*dz, top, z+r*dz+depth*dx, col)
		}
		part(-0.30, 0.69, 0.30, 1.33, 0.045, shadow)
		part(-0.235, 0.75, 0.235, 1.27, 0.06, HexLinear(0x506861))
		part(-0.025, 0.73, 0.025, 1.30, 0.08, oak)
		part(-0.25, 0.98, 0.25, 1.035, 0.08, oak)
		part(-0.37, 0.65, 0.37, 0.73, 0.13, oak)
	}
	window(0.81, 0.89, 1, 0)
	window(0, -0.89, -1, 0)
	window(-1.69, 0, 0, -1)
	window(1.69, 0, 0, 1)
	b.thatch(seed)
	if chimney {
		b.box(0.79, 2.03, -0.45, 1.13, 3.09, -0.12, plaster)
		b.box(0.74, 3.07, -0.5, 1.18, 3.18, -0.07, HexLinear(0xe6d8b8))
		b.box(0.84, 3.18, -0.4, 1.08, 3.19, -0.17, shadow)
	}
}

// Swept straw bundles share edges. The eave flares out and hangs unevenly;
// a second thick rolled course caps the long ridge, including its hipped ends.
func (b *structureBuilder) thatch(seed uint64) {
	straw := shadeLin(HexLinear(0xc69551), 0.86+0.26*mapgenHash(seed))
	up := math3d.Vec3Up()
	for _, sign := range []float32{-1, 1} {
		for _, end := range []bool{false, true} {
			count := 46
			if end {
				count = 26
			}
			bundle := func(k int, t float32) math3d.Vec3 {
				u := 2*float32(k)/float32(count) - 1
				drop := 0.11 * mapgenHash(seed+uint64(k)*83) * (1 - u*u)
				y := 2.69 - 1.09*t + 0.16*t*t - drop*t*t*t*t
				w, d := 1.48+0.52*t, 1.18*t
				if end {
					return math3d.Vec3{X: sign * w, Y: y, Z: u * d}
				}
				return math3d.Vec3{X: u * w, Y: y, Z: sign * d}
			}
			for k := 0; k < count; k++ {
				tone := 0.89 + 0.20*mapgenHash(seed+uint64(k)*59)
				a, c := bundle(k, 0), bundle(k+1, 0)
				for _, t := range []float32{0.52, 1} {
					p, q := bundle(k, t), bundle(k+1, t)
					col := shadeLin(straw, tone*(1.08-0.13*t))
					if end && t < 1 {
						b.triHint(a, q, p, up, col)
					} else {
						b.quadHint(a, c, q, p, up, col)
					}
					a, c = p, q
				}
				// Short broken highlights run down the straw instead of a uniform
				// set of roof panels. Keep the strokes attached to each bundle.
				for j := 0; j < 2; j++ {
					r := mapgenHash(seed + uint64(k*13+j)*193)
					t := 0.24 + 0.34*float32(j) + r*0.17
					l := bundle(k, t)
					edge := bundle(k+1, t).Sub(l)
					start := l.Add(edge.Scale(0.36)).Add(up.Scale(0.015))
					endPoint := bundle(k, t+0.19).Add(edge.Scale(0.5)).Add(up.Scale(0.012))
					b.triRaw(start, start.Add(edge.Scale(0.29)), endPoint, up, shadeLin(straw, 0.65+0.82*r))
				}
				inset := math3d.Vec3{Y: -0.19, Z: -sign * 0.065}
				if end {
					inset.X, inset.Z = inset.Z, 0
				}
				b.quadHint(a, c, c.Add(inset), a.Add(inset), inset.Neg(), shadeLin(straw, tone*0.60))
				inside := math3d.Vec3{Y: 1.57}
				b.triHint(a.Add(inset), c.Add(inset), inside, up.Neg(), shadeLin(straw, 0.40))
			}
		}
	}
	// A soft continuous ridge with a slightly rippled straw fringe.
	for _, s := range []float32{-1, 1} {
		var last [4]math3d.Vec3
		for k := 0; k <= 32; k++ {
			x := float32(k-16) * 0.093
			ripple := 0.04 * mapgenHash(seed+uint64(k)*13)
			ring := [4]math3d.Vec3{{X: x, Y: 2.80 + ripple*0.3}, {X: x, Y: 2.73, Z: s * 0.15}, {X: x, Y: 2.52 - ripple, Z: s * 0.32}, {X: x, Y: 2.37, Z: s * 0.29}}
			if k > 0 {
				for j, tone := range [...]float32{1.27, 1.12, 0.58} {
					b.quadHint(last[j], ring[j], ring[j+1], last[j+1], math3d.Vec3{Y: 1, Z: s}, shadeLin(straw, tone*(0.94+3*ripple)))
				}
			}
			if k == 0 || k == 32 {
				tip := math3d.Vec3{X: x * 1.065, Y: 2.51}
				for j := 0; j < 3; j++ {
					b.triHint(ring[j], ring[j+1], tip, math3d.Vec3{X: x}, straw)
				}
			}
			last = ring
		}
	}
}

// FenceMesh is the closed version used by fields. Yards omit one span in
// front of the principal cottage as a pedestrian entrance.
func FenceMesh(poly [][2]float32, heightAt func(float32, float32) float32) *PropMesh {
	b := structureBuilder{&PropMesh{}}
	b.fence(poly, heightAt, nil)
	return b.m
}

func (b *structureBuilder) fence(poly [][2]float32, heightAt func(float32, float32) float32, huts []mapgen.Cottage) {
	if len(poly) < 3 || heightAt == nil {
		return
	}
	// Walk by arc length rather than putting a post on each spline sample.
	dist := make([]float32, len(poly)+1)
	for i, a := range poly {
		c := poly[(i+1)%len(poly)]
		dist[i+1] = dist[i] + float32(math.Hypot(float64(c[0]-a[0]), float64(c[1]-a[1])))
	}
	total := dist[len(poly)]
	if total < 0.5 {
		return
	}
	n := max(6, int(math.Round(float64(total/1.24))))
	nodes := make([]math3d.Vec3, n)
	midpoints := make([]math3d.Vec3, n)
	edge := 0
	for i := range 2 * n {
		s := total * float32(i) / float32(2*n)
		for edge+1 < len(poly) && dist[edge+1] <= s {
			edge++
		}
		a, c := poly[edge], poly[(edge+1)%len(poly)]
		t := (s - dist[edge]) / max(1e-6, dist[edge+1]-dist[edge])
		x, z := a[0]+t*(c[0]-a[0]), a[1]+t*(c[1]-a[1])
		p := math3d.Vec3{X: x, Y: heightAt(x, z), Z: z}
		if i%2 == 0 {
			nodes[i/2] = p
		} else {
			midpoints[i/2] = p
		}
	}
	gate := -1
	if len(huts) > 0 {
		h := huts[0]
		best := float32(math.MaxFloat32)
		for i, a := range nodes {
			p := a.Add(nodes[(i+1)%n]).Scale(0.5)
			x, z := p.X-h.Pos.X, p.Z-h.Pos.Z
			side := x*h.Right.X + z*h.Right.Z + h.Width*0.14
			front := z*h.Right.X - x*h.Right.Z
			if score := front + 4*abs32(side); front > h.Depth/2 && score < best {
				best, gate = score, i
			}
		}
	}
	wood := HexLinear(0x985635)
	for i, p := range nodes {
		tint := mapgenHash(uint64(i)*97 + 81)
		w, top := float32(0.057), p.Y+0.71+0.07*tint
		if i == gate || (i+n-1)%n == gate {
			w = 0.08
			top += 0.09
		}
		b.box(p.X-w, p.Y-0.28, p.Z-w, p.X+w, top, p.Z+w, shadeLin(wood, 0.82+0.28*tint))
		b.box(p.X-w, top, p.Z-w, p.X+w, top+0.042, p.Z+w, HexLinear(0xdfb675))
		if i == gate {
			continue
		}
		q, mid := nodes[(i+1)%n], midpoints[i]
		bend := mid.Sub(p.Add(q).Scale(0.5))
		col := shadeLin(wood, 0.89+0.21*tint)
		for _, y := range []float32{0.29, 0.57} {
			lift := math3d.Vec3{Y: y}
			if bend.Dot(bend) > 0.035*0.035 {
				b.beam(p.Add(lift), mid.Add(lift), 0.067, 0.092, col)
				b.beam(mid.Add(lift), q.Add(lift), 0.067, 0.092, col)
			} else {
				b.beam(p.Add(lift), q.Add(lift), 0.067, 0.092, col)
			}
		}
	}
}
