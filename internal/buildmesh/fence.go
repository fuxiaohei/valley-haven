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
	b := structureBuilder{&mesh.PropMesh{}}
	b.fence(poly, heightAt, nil)
	return b.m
}

func (b *structureBuilder) fence(poly [][2]float32, heightAt func(float32, float32) float32, huts []build.Cottage) {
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
			side := x*h.Right.X + z*h.Right.Z - h.Width*frameOffset/4
			front := z*h.Right.X - x*h.Right.Z
			if score := front + 4*mesh.Abs32(side); front > h.Depth/2 && score < best {
				best, gate = score, i
			}
		}
	}
	wood := mesh.HexLinear(0x985635)
	for i, p := range nodes {
		tint := mesh.Hash(uint64(i)*97 + 81)
		w, top := float32(0.057), p.Y+0.71+0.07*tint
		if i == gate || (i+n-1)%n == gate {
			w = 0.08
			top += 0.09
		}
		b.box(p.X-w, p.Y-0.28, p.Z-w, p.X+w, top, p.Z+w, shadeLin(wood, 0.82+0.28*tint))
		b.box(p.X-w, top, p.Z-w, p.X+w, top+0.042, p.Z+w, mesh.HexLinear(0xdfb675))
		if i == gate {
			b.yardGate(p, nodes[(i+1)%n])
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
	oak := mesh.HexLinear(0x90522b)
	for i := 0; i < 7; i++ {
		t := float32(i) / 7
		b.beam(at(t+0.006, 0.40), at(t+0.137, 0.40), 0.054, 0.51, shadeLin(oak, 0.75+0.30*mesh.Hash(uint64(i))))
	}
	for _, h := range []float32{0.15, 0.66} {
		b.beam(at(0, h), at(1, h), 0.097, 0.072, oak)
	}
	b.beam(at(0, 0.16), at(1, 0.65), 0.088, 0.06, mesh.HexLinear(0xc08a4a))
	b.beam(at(0.8, 0.55), at(1, 0.55), 0.112, 0.049, mesh.HexLinear(0x413325))
}
