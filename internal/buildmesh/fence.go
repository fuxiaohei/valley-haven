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
	return FenceMeshStyled(poly, heightAt, false, DefaultYardStyle().Fence)
}

// FenceMeshDetailed is the near-camera LOD0 fence with closer posts, stone
// post shoes, a third rail and added cap/brace detail.
func FenceMeshDetailed(poly [][2]float32, heightAt func(float32, float32) float32) *mesh.PropMesh {
	return FenceMeshStyled(poly, heightAt, true, DefaultYardStyle().Fence)
}

// FenceMeshStyled builds a closed field fence for a review style at the
// requested LOD. Both style choices keep the same polygon and gate rules.
func FenceMeshStyled(poly [][2]float32, heightAt func(float32, float32) float32, detail bool, fence FenceStyle) *mesh.PropMesh {
	b := structureBuilder{m: &mesh.PropMesh{}, detail: detail, style: YardStyle{Fence: fence}}
	b.fence(poly, heightAt, nil)
	return b.m
}

func fenceSpacing(detail bool, fence FenceStyle) float32 {
	if fence == FenceOriginal {
		if detail {
			return 0.66
		}
		return 1.24
	}
	if detail {
		return 0.86
	}
	return 1.56
}

func fenceArcSample(poly [][2]float32, dist []float32, total, s float32, heightAt func(float32, float32) float32) math3d.Vec3 {
	s = float32(math.Mod(float64(s), float64(total)))
	if s < 0 {
		s += total
	}
	edge := 0
	for edge+1 < len(poly) && dist[edge+1] <= s {
		edge++
	}
	a, c := poly[edge], poly[(edge+1)%len(poly)]
	t := (s - dist[edge]) / max(1e-6, dist[edge+1]-dist[edge])
	x, z := a[0]+t*(c[0]-a[0]), a[1]+t*(c[1]-a[1])
	return math3d.Vec3{X: x, Y: heightAt(x, z), Z: z}
}

func fenceArcParam(poly [][2]float32, dist []float32, x, z float32) float32 {
	best := float32(math.MaxFloat32)
	bestS := float32(0)
	for i, a := range poly {
		c := poly[(i+1)%len(poly)]
		dx, dz := c[0]-a[0], c[1]-a[1]
		l2 := dx*dx + dz*dz
		t := float32(0)
		if l2 > 1e-9 {
			t = ((x-a[0])*dx + (z-a[1])*dz) / l2
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
		}
		qx, qz := a[0]+dx*t, a[1]+dz*t
		d := float32(math.Hypot(float64(x-qx), float64(z-qz)))
		if d < best {
			best = d
			bestS = dist[i] + t*(dist[i+1]-dist[i])
		}
	}
	return bestS
}

// fenceWalk samples the closed fence polygon by arc length. Without a gate it
// returns n post nodes and n rail midpoints. With a valid shared yard gate the
// opening interval is left post-free, both gate posts sit exactly on the
// gate's world endpoints, and the returning gateIdx marks the closing span
// between nodes[gateIdx] and nodes[0] (where the gate leaf mesh goes).
func fenceWalk(poly [][2]float32, heightAt func(float32, float32) float32, detail bool, gate build.YardGateInfo, fence FenceStyle) (nodes, midpoints []math3d.Vec3, gateIdx int) {
	if len(poly) < 3 || heightAt == nil {
		return nil, nil, -1
	}
	dist := make([]float32, len(poly)+1)
	for i, a := range poly {
		c := poly[(i+1)%len(poly)]
		dist[i+1] = dist[i] + float32(math.Hypot(float64(c[0]-a[0]), float64(c[1]-a[1])))
	}
	total := dist[len(poly)]
	if total < 0.5 {
		return nil, nil, -1
	}
	spacing := fenceSpacing(detail, fence)
	if gate.Valid && gate.Width > 0.2 && total > gate.Width+1.2 {
		sA := fenceArcParam(poly, dist, gate.EndA.X, gate.EndA.Z)
		sB := fenceArcParam(poly, dist, gate.EndB.X, gate.EndB.Z)
		sStart, sEnd := sA, sB
		openLen := float32(math.Mod(float64(sB-sA), float64(total)))
		if openLen < 0 {
			openLen += total
		}
		// The opening is the short arc between the two endpoints. Remaining
		// fence runs forward from sEnd to sStart.
		if openLen > total/2 {
			sStart, sEnd = sB, sA
			openLen = total - openLen
		}
		remaining := total - openLen
		nIntervals := max(4, int(math.Round(float64(remaining/spacing))))
		nodes = make([]math3d.Vec3, nIntervals+1)
		midpoints = make([]math3d.Vec3, nIntervals+1)
		gateIdx = nIntervals
		for i := 0; i <= nIntervals; i++ {
			s := sEnd + remaining*float32(i)/float32(nIntervals)
			if i == 0 {
				nodes[i] = math3d.Vec3{X: gate.EndA.X, Y: heightAt(gate.EndA.X, gate.EndA.Z), Z: gate.EndA.Z}
				if openLen > 0 && sStart == sB && sEnd == sA {
					nodes[i] = math3d.Vec3{X: gate.EndB.X, Y: heightAt(gate.EndB.X, gate.EndB.Z), Z: gate.EndB.Z}
				}
				// Re-anchor the exact endpoint according to which arc is open.
				if sEnd == sA {
					nodes[i] = math3d.Vec3{X: gate.EndA.X, Y: heightAt(gate.EndA.X, gate.EndA.Z), Z: gate.EndA.Z}
				} else {
					nodes[i] = math3d.Vec3{X: gate.EndB.X, Y: heightAt(gate.EndB.X, gate.EndB.Z), Z: gate.EndB.Z}
				}
			} else if i == nIntervals {
				if sStart == sA {
					nodes[i] = math3d.Vec3{X: gate.EndA.X, Y: heightAt(gate.EndA.X, gate.EndA.Z), Z: gate.EndA.Z}
				} else {
					nodes[i] = math3d.Vec3{X: gate.EndB.X, Y: heightAt(gate.EndB.X, gate.EndB.Z), Z: gate.EndB.Z}
				}
			} else {
				nodes[i] = fenceArcSample(poly, dist, total, s, heightAt)
			}
		}
		// Midpoints for each consecutive interval; the final midpoint belongs
		// to the opening span (node[nIntervals] -> node[0]).
		for i := 0; i <= nIntervals; i++ {
			if i == nIntervals {
				sMid := sStart + openLen*0.5
				midpoints[i] = fenceArcSample(poly, dist, total, sMid, heightAt)
				continue
			}
			sMid := sEnd + remaining*(float32(i)+0.5)/float32(nIntervals)
			midpoints[i] = fenceArcSample(poly, dist, total, sMid, heightAt)
		}
		return nodes, midpoints, gateIdx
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
	return nodes, midpoints, -1
}

// FencePostPositions returns the post centres of a fence loop at the same
// spacing the fence mesh uses for the requested LOD: detail=true is the close
// LOD0 fence, false the coarse field/yard LOD1 fence. Ground-contact shadows
// use them so every visible post has a foot darkening at its real position.
func FencePostPositions(poly [][2]float32, heightAt func(float32, float32) float32, detail bool, gates ...build.YardGateInfo) []math3d.Vec3 {
	return FencePostPositionsStyled(poly, heightAt, detail, DefaultYardStyle().Fence, gates...)
}

// FencePostPositionsStyled returns the visible post centres for a review
// fence style. Contact feet and post shadows must call this with the same
// style the fence mesh uses so spacing stays in lockstep in both LODs.
func FencePostPositionsStyled(poly [][2]float32, heightAt func(float32, float32) float32, detail bool, fence FenceStyle, gates ...build.YardGateInfo) []math3d.Vec3 {
	var gate build.YardGateInfo
	if len(gates) > 0 {
		gate = gates[0]
	}
	nodes, _, _ := fenceWalk(poly, heightAt, detail, gate, fence)
	return nodes
}

func (b *structureBuilder) fence(poly [][2]float32, heightAt func(float32, float32) float32, st *build.Structure) {
	if len(poly) < 3 || heightAt == nil {
		return
	}
	var gateInfo build.YardGateInfo
	if st != nil && st.Kind == build.StructureCottage && len(st.Huts) > 0 {
		gateInfo = build.YardGate(st)
	}
	nodes, midpoints, gate := fenceWalk(poly, heightAt, b.detail, gateInfo, b.style.Fence)
	n := len(nodes)
	if n == 0 {
		return
	}
	light := b.style.Fence != FenceOriginal
	wood := mesh.HexLinear(0xa87556)
	capCol := mesh.HexLinear(0xd0aa7c)
	postShadeLo, postShadeHi := float32(0.82), float32(0.28)
	railW, railH := float32(0.067), float32(0.092)
	if light {
		// Warm rails with lighter exposed end grain.
		wood = mesh.HexLinear(0xad7245)
		capCol = mesh.HexLinear(0xeac18b)
		postShadeLo, postShadeHi = 0.84, 0.22
		railW, railH = 0.105, 0.112
		if b.detail {
			railW, railH = 0.092, 0.105
		}
	}
	for i, p := range nodes {
		tint := mesh.Hash(uint64(i)*97 + 81)
		w, top := float32(0.057), p.Y+0.71+0.07*tint
		if light {
			w, top = 0.050, p.Y+0.66+0.045*tint
		}
		if gate >= 0 && (i == gate || i == 0) {
			w = 0.08
			top += 0.09
			if light {
				w = 0.072
				top = p.Y + 0.70 + 0.05*tint
			}
		}
		b.box(p.X-w, p.Y-0.28, p.Z-w, p.X+w, top, p.Z+w, shadeLin(wood, postShadeLo+postShadeHi*tint))
		capH := float32(0.042)
		if light {
			capH = 0.036
		}
		capStart := len(b.m.Vertices)
		b.box(p.X-w, top, p.Z-w, p.X+w, top+capH, p.Z+w, capCol)
		if light {
			// Bevel the cap without changing the gate clearance or post count.
			for j := capStart; j < len(b.m.Vertices); j++ {
				v := &b.m.Vertices[j]
				if v.Pos.Y > top {
					v.Pos.X = p.X + (v.Pos.X-p.X)*0.68
					v.Pos.Z = p.Z + (v.Pos.Z-p.Z)*0.68
				}
				if v.Normal.Y == 0 {
					v.Normal.Y = 0.32 * w / capH
					v.Normal = v.Normal.Norm()
				}
			}
		}
		if b.detail {
			// Weathered stone post shoe and a small peaked cap.
			shoe := len(b.m.Vertices)
			sw := w + 0.035
			b.box(p.X-sw, p.Y-0.25, p.Z-sw, p.X+sw, p.Y+0.035, p.Z+sw, shadeLin(mesh.HexLinear(0xc0b099), 0.84+0.14*tint))
			b.mark(shoe, len(b.m.Vertices), matStone)
			capW := w * 0.78
			capShade := float32(0.74)
			if light {
				capW = w * 0.62
				capShade = 0.88
			}
			b.box(p.X-capW, top+capH, p.Z-capW, p.X+capW, top+capH+0.048, p.Z+capW, shadeLin(wood, capShade+0.16*tint))
		}
		if gate >= 0 && i == gate {
			b.yardGate(p, nodes[0])
			continue
		}
		q, mid := nodes[(i+1)%n], midpoints[i]
		bend := mid.Sub(p.Add(q).Scale(0.5))
		col := shadeLin(wood, 0.89+0.21*tint)
		if light {
			col = shadeLin(wood, 0.96+0.08*tint)
		}
		railYs := []float32{0.29, 0.57}
		if b.detail {
			railYs = []float32{0.24, 0.43, 0.63}
		}
		if light {
			// A shallow sag follows the measured midpoint on longer spans.
			span := q.Sub(p)
			mid.Y -= min(float32(0.055), 0.021*(span.X*span.X+span.Z*span.Z))
			bend = mid.Sub(p.Add(q).Scale(0.5))
			railYs = []float32{0.44}
		}
		for _, y := range railYs {
			lift := math3d.Vec3{Y: y}
			if bend.Dot(bend) > 0.035*0.035 {
				b.beam(p.Add(lift), mid.Add(lift), railW, railH, col)
				b.beam(mid.Add(lift), q.Add(lift), railW, railH, col)
			} else {
				b.beam(p.Add(lift), q.Add(lift), railW, railH, col)
			}
		}
		if b.detail && i%2 == 0 && i != 0 {
			// Alternating short knee braces stiffen the finer rail run without
			// turning the fence into a lattice.
			braceShade := float32(0.86)
			if light {
				braceShade = 0.90
			}
			b.beam(p.Add(math3d.Vec3{Y: 0.055}), p.Add(math3d.Vec3{X: (q.X - p.X) * 0.44, Y: 0.27, Z: (q.Z - p.Z) * 0.44}), 0.042, 0.048, shadeLin(wood, braceShade))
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
	plankShadeLo, plankShadeHi := float32(0.75), float32(0.30)
	braceCol := mesh.HexLinear(0xb18a64)
	latchCol := mesh.HexLinear(0x4d3d30)
	if b.style.Fence != FenceOriginal {
		oak = mesh.HexLinear(0xa98562)
		plankShadeLo, plankShadeHi = 0.86, 0.16
		braceCol = mesh.HexLinear(0xc0a281)
		latchCol = mesh.HexLinear(0x5a4b3d)
	}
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
		b.beam(at(t+0.006, 0.40), at(t+width, 0.40), 0.054, 0.51, shadeLin(oak, plankShadeLo+plankShadeHi*mesh.Hash(uint64(i))))
	}
	for _, h := range []float32{0.15, 0.66} {
		b.beam(at(0, h), at(1, h), 0.097, 0.072, oak)
	}
	b.beam(at(0, 0.16), at(1, 0.65), 0.088, 0.06, braceCol)
	b.beam(at(0.8, 0.55), at(1, 0.55), 0.112, 0.049, latchCol)
	if b.detail && b.style.Fence != FenceOriginal {
		// A small forged ring plate and pull bar give the closing leaf a clear
		// near-view catch without adding a second gate leaf or moving endpoints.
		for _, h := range []float32{0.30, 0.42} {
			b.beam(at(0.86, h), at(0.93, h), 0.064, 0.040, latchCol)
		}
	}
}
