package buildmesh

import (
	"math"
	"valleyhaven/internal/mesh"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"

	"valleyhaven/internal/build"
)

// FenceMesh is the closed version used by fields. A yard replaces one span
// facing the principal cottage with a cross-braced wooden gate.
func FenceMesh(poly [][2]float32, heightAt func(float32, float32) float32) *mesh.PropMesh {
	b := structureBuilder{m: &mesh.PropMesh{}}
	b.fence(poly, heightAt, nil)
	return b.m
}

// FenceMeshDetailed is the near-camera LOD0 fence with closer posts, stone
// post shoes, a third rail and added cap/brace detail.
func FenceMeshDetailed(poly [][2]float32, heightAt func(float32, float32) float32) *mesh.PropMesh {
	b := structureBuilder{m: &mesh.PropMesh{}, detail: true}
	b.fence(poly, heightAt, nil)
	return b.m
}

// fenceWalk samples the closed fence polygon by arc length into n post nodes
// and n rail midpoints, so posts are evenly spaced rather than sitting on each
// spline sample. detail selects the closer LOD0 post spacing.
func fenceWalk(poly [][2]float32, heightAt func(float32, float32) float32, detail bool) (nodes, midpoints []math3d.Vec3) {
	if len(poly) < 3 || heightAt == nil {
		return nil, nil
	}
	dist := make([]float32, len(poly)+1)
	for i, a := range poly {
		c := poly[(i+1)%len(poly)]
		dist[i+1] = dist[i] + float32(math.Hypot(float64(c[0]-a[0]), float64(c[1]-a[1])))
	}
	total := dist[len(poly)]
	if total < 0.5 {
		return nil, nil
	}
	spacing := float32(1.24)
	if detail {
		spacing = 0.66
	}
	n := max(6, int(math.Round(float64(total/spacing))))
	nodes = make([]math3d.Vec3, n)
	midpoints = make([]math3d.Vec3, n)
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
	return nodes, midpoints
}

// FencePostPositions returns the post centres of a fence loop at the same
// spacing the fence mesh uses for the requested LOD: detail=true is the close
// LOD0 fence, false the coarse field/yard LOD1 fence. Ground-contact shadows
// use them so every visible post has a foot darkening at its real position.
func FencePostPositions(poly [][2]float32, heightAt func(float32, float32) float32, detail bool) []math3d.Vec3 {
	nodes, _ := fenceWalk(poly, heightAt, detail)
	return nodes
}

func (b *structureBuilder) fence(poly [][2]float32, heightAt func(float32, float32) float32, huts []build.Cottage) {
	if len(poly) < 3 || heightAt == nil {
		return
	}
	nodes, midpoints := fenceWalk(poly, heightAt, b.detail)
	n := len(nodes)
	if n == 0 {
		return
	}
	gate := -1
	if len(huts) > 0 {
		h := huts[0]
		best := float32(math.MaxFloat32)
		for i, a := range nodes {
			p := a.Add(nodes[(i+1)%n]).Scale(0.5)
			x, z := p.X-h.Pos.X, p.Z-h.Pos.Z
			side := x*h.Right.X + z*h.Right.Z - h.Width*frameOffset/4
			front := z*h.Right.X - x*h.Right.Z
			if score := front + 4*mesh.Abs32(side); front > h.Depth/2 && score < best {
				best, gate = score, i
			}
		}
	}
	wood := mesh.HexLinear(0xa87556)
	for i, p := range nodes {
		tint := mesh.Hash(uint64(i)*97 + 81)
		w, top := float32(0.057), p.Y+0.71+0.07*tint
		if i == gate || (i+n-1)%n == gate {
			w = 0.08
			top += 0.09
		}
		b.box(p.X-w, p.Y-0.28, p.Z-w, p.X+w, top, p.Z+w, shadeLin(wood, 0.82+0.28*tint))
		b.box(p.X-w, top, p.Z-w, p.X+w, top+0.042, p.Z+w, mesh.HexLinear(0xd0aa7c))
		if b.detail {
			// Weathered stone post shoe and a small peaked cap.
			shoe := len(b.m.Vertices)
			sw := w + 0.035
			b.box(p.X-sw, p.Y-0.25, p.Z-sw, p.X+sw, p.Y+0.035, p.Z+sw, shadeLin(mesh.HexLinear(0xc0b099), 0.84+0.14*tint))
			b.mark(shoe, len(b.m.Vertices), matStone)
			b.box(p.X-w*0.78, top+0.042, p.Z-w*0.78, p.X+w*0.78, top+0.095, p.Z+w*0.78, shadeLin(wood, 0.74+0.20*tint))
		}
		if i == gate {
			b.yardGate(p, nodes[(i+1)%n])
			continue
		}
		q, mid := nodes[(i+1)%n], midpoints[i]
		bend := mid.Sub(p.Add(q).Scale(0.5))
		col := shadeLin(wood, 0.89+0.21*tint)
		railYs := []float32{0.29, 0.57}
		if b.detail {
			railYs = []float32{0.24, 0.43, 0.63}
		}
		for _, y := range railYs {
			lift := math3d.Vec3{Y: y}
			railW := float32(0.067)
			if b.detail {
				railW = 0.055
			}
			if bend.Dot(bend) > 0.035*0.035 {
				b.beam(p.Add(lift), mid.Add(lift), railW, 0.092, col)
				b.beam(mid.Add(lift), q.Add(lift), railW, 0.092, col)
			} else {
				b.beam(p.Add(lift), q.Add(lift), railW, 0.092, col)
			}
		}
		if b.detail && i%2 == 0 && i != 0 {
			// Alternating short knee braces stiffen the finer rail run without
			// turning the fence into a lattice.
			b.beam(p.Add(math3d.Vec3{Y: 0.055}), p.Add(math3d.Vec3{X: (q.X - p.X) * 0.44, Y: 0.27, Z: (q.Z - p.Z) * 0.44}), 0.045, 0.052, shadeLin(wood, 0.86))
		}
	}
}

func (b *structureBuilder) yardGate(a, c math3d.Vec3) {
	span := c.Sub(a)
	length := float32(math.Hypot(float64(span.X), float64(span.Z)))
	if length < 0.32 {
		return
	}
	inset := 0.096 / length
	at := func(t, h float32) math3d.Vec3 {
		p := a.Add(span.Scale(inset + (1-2*inset)*t))
		p.Y += h
		return p
	}
	oak := mesh.HexLinear(0x996b4a)
	planks := 7
	if b.detail {
		planks = 14
	}
	for i := 0; i < planks; i++ {
		t := float32(i) / float32(planks)
		width := float32(0.137)
		if b.detail {
			width = 0.067
		}
		b.beam(at(t+0.006, 0.40), at(t+width, 0.40), 0.054, 0.51, shadeLin(oak, 0.75+0.30*mesh.Hash(uint64(i))))
	}
	for _, h := range []float32{0.15, 0.66} {
		b.beam(at(0, h), at(1, h), 0.097, 0.072, oak)
	}
	b.beam(at(0, 0.16), at(1, 0.65), 0.088, 0.06, mesh.HexLinear(0xb18a64))
	b.beam(at(0.8, 0.55), at(1, 0.55), 0.112, 0.049, mesh.HexLinear(0x4d3d30))
}
