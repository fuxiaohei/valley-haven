package assets

import (
	"math"
	"valleyhaven/internal/mesh"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func radial(a float32) math3d.Vec3 {
	return math3d.Vec3{X: float32(math.Cos(float64(a))), Z: float32(math.Sin(float64(a)))}
}

// A closed crown supplies the shaded mass. Four folded leaf clusters per
// sector break up its surface and silhouette within 18 triangles per sector.
func spray(m *mesh.PropMesh, rng *mesh.Rand, center math3d.Vec3, radius, height, light float32, sectors int, pine bool) {
	up := math3d.Vec3Up()
	phase := rng.Range(0, 2*math.Pi)
	lean := radial(phase).Scale(radius * rng.Range(0.04, 0.20))
	vertex := func(p, n math3d.Vec3, brightness float32) uint32 {
		shade := brightness * light
		col := math3d.Vec4{X: shade * (0.79 + 0.23*brightness), Y: shade, Z: shade * (1.18 - 0.22*brightness), W: 1}
		m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: center.Add(p), Normal: n.Norm(), Color: col})
		return uint32(len(m.Vertices) - 1)
	}
	top := vertex(up.Scale(height).Add(lean), up, 1.13)
	bottomLight := float32(0.28)
	shoulder := float32(0.80)
	innerLight := float32(0.46)
	if pine {
		bottomLight = 0.32
		shoulder = 0.51
		innerLight = 0.44
	}
	bottom := vertex(up.Scale(-radius*0.37), up.Neg(), bottomLight)
	const teeth = 2
	type bough struct {
		shoulder, edge math3d.Vec3
		shade          float32
	}
	branches := make([]bough, sectors)
	for i := 0; i < sectors; i++ {
		a := phase + 2*math.Pi*float32(i)/float32(sectors)
		dir := radial(a)
		sizeLo := float32(0.76)
		if pine {
			sizeLo = 0.84
		}
		size := rng.Range(sizeLo, 1.22)
		rise := rng.Range(-0.15, 0.15)
		shade := rng.Range(0.84, 1.09)
		p := dir.Scale(shoulder * size * radius).Add(lean.Scale(0.55))
		p.Y = height * (0.61 + rise*0.85)
		vertex(p, dir.Scale(0.86).Add(up), shade*0.96)
		for j := 0; j < teeth; j++ {
			d := radial(a + float32(j)*math.Pi/float32(sectors))
			tip := 0.86 - 0.70*float32(j) + rng.Range(-0.18, 0.18)
			extent, drop := float32(0.135), float32(0.17)
			if pine {
				extent, drop = 0.23, 0.32
			}
			q := d.Scale(radius * size * (0.92 + extent*(tip-0.55)))
			q.Y = radius * (rise + drop*(0.47-tip))
			if j == 0 {
				branches[i] = bough{p, q, shade}
			}
			n := d.Add(up.Scale(0.36 + 0.31*tip))
			vertex(q, n, shade*(0.91+0.17*tip))
			// A tucked, shaded lip under each edge casts a narrow line across
			// the layer below. Follow the notches instead of drawing a ring.
			inner := q.Scale(0.87)
			inner.Y -= radius * (0.14 + 0.05*tip)
			vertex(inner, d.Sub(up.Scale(0.6)), innerLight*shade)
		}
	}
	// Stitch the shoulder ring to the fine edge, wrapping at the last sector.
	for i := 0; i < sectors; i++ {
		s := bottom + 1 + uint32(i*(2*teeth+1))
		next := bottom + 1 + uint32(((i+1)%sectors)*(2*teeth+1))
		m.Indices = append(m.Indices, top, next, s, s, next, next+1)
		for j := uint32(0); j < teeth; j++ {
			a, b := s+1+2*j, s+3+2*j
			if j == teeth-1 {
				b = next + 1
			}
			m.Indices = append(m.Indices, s, b, a, a, b, b+1, a, b+1, a+1, bottom, a+1, b+1)
		}
	}
	// Stagger the fans from the sunlit dome to the lower rim. Sink each
	// root into the shell and lift the spine above its two shaded edges.
	for i, branch := range branches {
		angle := phase + 2*math.Pi*float32(i)/float32(sectors)
		for j := 0; j < 4; j++ {
			t := (float32(j) + rng.Range(0.05, 0.95)) / 4
			c := branch.shoulder.Scale(1 - t).Add(branch.edge.Scale(t))
			if j == 0 {
				c = branch.shoulder.Scale(0.68).Add(lean.Add(up.Scale(height)).Scale(0.32))
			}
			dir := radial(angle + rng.Range(-0.48, 0.48))
			side := math3d.Vec3{X: -dir.Z, Z: dir.X}
			length := radius * rng.Range(0.17, 0.28)
			width := radius * rng.Range(0.11, 0.20)
			lift := height*rng.Range(0.06, 0.21) - radius*0.10*t
			if pine {
				width *= 0.74
				lift = -radius * rng.Range(0.07, 0.24)
			}
			c = c.Add(side.Scale(radius * rng.Range(-0.10, 0.10)))
			n := dir.Scale(0.50 + 0.45*t).Add(up.Scale(1.15 - 0.60*t))
			shade := branch.shade * rng.Range(0.98, 1.22) * (1.08 - 0.19*t)
			root := vertex(c.Sub(dir.Scale(length*0.58)).Sub(up.Scale(height*0.09)), n, shade*0.68)
			mid := c.Add(dir.Scale(length * 0.38)).Add(up.Scale(lift*0.60 - height*0.075))
			vertex(mid.Sub(side.Scale(width)), n.Sub(side.Scale(0.48)), shade*0.86)
			vertex(c.Add(dir.Scale(length)).Add(up.Scale(lift)), n.Add(up.Scale(0.22)), shade)
			vertex(mid.Add(side.Scale(width)), n.Add(side.Scale(0.48)), shade*0.93)
			m.Indices = append(m.Indices, root, root+2, root+1, root, root+3, root+2)
		}
	}
}

// sprayFar builds the low-poly overview crown used by LOD2 trees. It keeps the
// same centre, radius, height, palette and light direction as spray() so the
// distant silhouette matches the LOD1 tree, but closes the crown with two
// sparse rings (top fan + shoulder/edge strip + bottom fan) and skips the
// leaf-cluster fans and scalloped teeth. Sectors are 5 for broadleaf and
// conifer trees, keeping one crown around 20 triangles.
func sprayFar(m *mesh.PropMesh, rng *mesh.Rand, center math3d.Vec3, radius, height, light float32, sectors int, pine bool) {
	up := math3d.Vec3Up()
	phase := rng.Range(0, 2*math.Pi)
	lean := radial(phase).Scale(radius * rng.Range(0.04, 0.20))
	vertex := func(p, n math3d.Vec3, brightness float32) uint32 {
		shade := brightness * light
		col := math3d.Vec4{X: shade * (0.79 + 0.23*brightness), Y: shade, Z: shade * (1.18 - 0.22*brightness), W: 1}
		m.Vertices = append(m.Vertices, mesh.PropVertex{Pos: center.Add(p), Normal: n.Norm(), Color: col})
		return uint32(len(m.Vertices) - 1)
	}
	top := vertex(up.Scale(height).Add(lean), up, 1.13)
	bottomLight := float32(0.28)
	shoulder := float32(0.80)
	drop := float32(0.17)
	if pine {
		bottomLight = 0.32
		shoulder = 0.51
		drop = 0.32
	}
	bottom := vertex(up.Scale(-radius*0.37), up.Neg(), bottomLight)
	firstShoulder := uint32(len(m.Vertices))
	for i := 0; i < sectors; i++ {
		a := phase + 2*math.Pi*float32(i)/float32(sectors)
		dir := radial(a)
		size := rng.Range(0.80, 1.18)
		rise := rng.Range(-0.15, 0.15)
		shade := rng.Range(0.84, 1.09)
		p := dir.Scale(shoulder * size * radius).Add(lean.Scale(0.55))
		p.Y = height * (0.61 + rise*0.52)
		vertex(p, dir.Scale(0.86).Add(up), shade*0.96)
	}
	firstEdge := uint32(len(m.Vertices))
	for i := 0; i < sectors; i++ {
		a := phase + 2*math.Pi*float32(i+1)/float32(sectors)
		dir := radial(a)
		size := rng.Range(0.92, 1.10)
		rise := rng.Range(-0.12, 0.12)
		shade := rng.Range(0.84, 1.09) * 1.03
		q := dir.Scale(radius * size).Add(lean.Scale(0.72))
		q.Y = radius * (rise - drop)
		if pine {
			q.Y -= radius * 0.14
		}
		vertex(q, dir.Add(up.Scale(0.36)), shade)
	}
	for i := 0; i < sectors; i++ {
		s := firstShoulder + uint32(i)
		nextS := firstShoulder + uint32((i+1)%sectors)
		e := firstEdge + uint32(i)
		nextE := firstEdge + uint32((i+1)%sectors)
		m.Indices = append(m.Indices, top, nextS, s, s, nextS, nextE, s, nextE, e, e, nextE, bottom)
	}
}

// sprayCloud retains the exact base crown across LODs and adds three
// overlapping side lobes for near views.
func sprayCloud(m *mesh.PropMesh, rng *mesh.Rand, center math3d.Vec3, radius, height, light float32, sectors int, pine bool) {
	const clusters = 4
	spray(m, rng, center, radius, height, light, sectors, pine)
	phase := rng.Range(0, 2*math.Pi)
	angles := [...]float32{0.22, 2.38, 4.42}
	for i := 1; i < clusters; i++ {
		angle := phase + angles[i-1] + rng.Range(-0.30, 0.30) + float32(i-1)*0.11
		// Keep every detail lobe inside the base umbrella envelope (offset +
		// sub-radius <= ~0.90 radius): LOD0 reads as layered lobes without
		// suddenly growing wider or dropping lower than the LOD1 silhouette.
		offset := radius * rng.Range(0.26, 0.42)
		subR := radius * rng.Range(0.40, 0.54)
		subH := height * rng.Range(0.68, 0.92)
		c := center.Add(radial(angle).Scale(offset))
		c.Y -= radius * rng.Range(0.04, 0.14)
		spray(m, rng, c, subR, subH, light*(0.76+0.12*mesh.Hash(uint64(i)*97+uint64(math.Float32bits(center.X)*7%613))), sectors, pine)
	}
}

// BroadleafVariants mixes spreading oaks, slender trees and low, asymmetric
// crowns. Staggered forks carry their own side canopies below the sunlit top.
func BroadleafVariants() []*mesh.PropMesh { return broadleafVariants(1) }

// BroadleafDetailedVariants is the near-camera LOD0 canopy: same six tree
// species and palette, with roughly four times the rim triangles.
func BroadleafDetailedVariants() []*mesh.PropMesh { return broadleafVariants(2) }

// BroadleafFarVariants is the overview LOD2 canopy: same six species,
// skeleton envelope and palette, with sparse closed crowns for wide shots.
func BroadleafFarVariants() []*mesh.PropMesh { return broadleafVariants(0) }

func broadleafVariants(detail int) []*mesh.PropMesh {
	wood := mesh.HexLinear(0x87694c)
	var out []*mesh.PropMesh
	for i, spec := range []struct {
		height, width float32
		forks, tiers  int
	}{
		{8.2, 2.35, 3, 3}, {9.2, 2.05, 3, 3}, {7.4, 2.55, 4, 2}, {8.6, 2.2, 3, 2},
		{7.8, 2.78, 4, 3}, {9.8, 1.90, 3, 3},
	} {
		m := &mesh.PropMesh{}
		rng := mesh.Rand{State: uint64(117 + i*319)}
		h, w := spec.height, spec.width
		trunkSides, peakSides, branchSides := 8, 7, 5
		if detail == 0 {
			trunkSides, peakSides, branchSides = 5, 4, 4
		}
		fork := math3d.Vec3{Y: h * 0.34}
		appendTrunk(m, 0.265, 0.16, -0.19, fork.Y+0.1, trunkSides, wood)
		peak := radial(float32(i) * 1.8).Scale(0.21 * w)
		peak.Y = h * 0.69
		mesh.AppendLimb(m, fork, peak, 0.18, 0.085, peakSides, wood)
		for j := 0; j < spec.forks; j++ {
			d := radial(2*math.Pi*float32(j)/float32(spec.forks) + rng.Range(-0.32, 0.32))
			branch := d.Scale(w * rng.Range(0.54, 0.76))
			branch.Y = h * rng.Range(0.46, 0.65)
			mesh.AppendLimb(m, fork, branch, 0.13, 0.058, branchSides, wood)
			br, bh, bl := w*rng.Range(0.54, 0.71), h*0.16, float32(0.82)
			// Canopy detail uses a copy of the stream. The shared skeleton
			// stream (next branch angle/height/radius, tier centre) therefore
			// stays identical between LOD1 spray and LOD0 sprayCloud, even
			// though the two canopy builders consume different draw counts.
			canopyRng := rng
			switch {
			case detail > 1:
				sprayCloud(m, &canopyRng, branch, br, bh, bl, 7, false)
			case detail == 0:
				sprayFar(m, &canopyRng, branch, br, bh, bl, 5, false)
			default:
				spray(m, &canopyRng, branch, br, bh, bl, 7, false)
			}
		}
		for j := 0; j < spec.tiers; j++ {
			t := float32(j) / float32(spec.tiers-1)
			// Stagger the tiers sideways more on the lower crown so the big
			// leaf masses overlap as separate layers instead of one symmetrical
			// stack. The top tier stays close to the peak to keep a clear crown.
			side := w * (0.11 + 0.10*t) * (1 - 0.35*t)
			center := peak.Add(radial(float32(i)*1.7 + float32(j)*2.65 + 0.4).Scale(side))
			center.Y = h*(0.63+0.265*t) + rng.Range(-0.062, 0.062)
			radius, height := w*(1-0.41*t), h*(0.174-0.069*t)
			if spec.tiers == 2 {
				// A low spreading crown with two offset, overlapping lobes.
				center.Y -= h * 0.086 * t
				radius += w * 0.23 * t
				height += h * 0.065
			}
			sectors := 12 - j*2
			if detail == 0 {
				sectors = 5
			}
			light := 0.82 + 0.24*t
			canopyRng := rng
			switch {
			case detail > 1:
				sprayCloud(m, &canopyRng, center, radius, height, light, sectors, false)
			case detail == 0:
				sprayFar(m, &canopyRng, center, radius, height, light, sectors, false)
			default:
				spray(m, &canopyRng, center, radius, height, light, sectors, false)
			}
		}
		out = append(out, m)
	}
	return out
}

func ConiferVariants() []*mesh.PropMesh { return coniferVariants(1) }

// ConiferDetailedVariants is the near-camera LOD0 pine/spruce silhouette with
// finer tier rim scallops.
func ConiferDetailedVariants() []*mesh.PropMesh { return coniferVariants(2) }

// ConiferFarVariants is the overview LOD2 pine/spruce silhouette: the same
// tier stack and height, with sparse closed tiers for wide shots.
func ConiferFarVariants() []*mesh.PropMesh { return coniferVariants(0) }

func coniferVariants(detail int) []*mesh.PropMesh {
	var out []*mesh.PropMesh
	for i, spec := range []struct {
		height, width float32
		tiers         int
	}{
		// 0.1.9-2: tall narrow spruce silhouettes (h/(2w) ≈ 3.7–4.4) with
		// tightly overlapping tier skirts and a dark lower canopy.
		{12.8, 1.72, 8}, {14.2, 1.62, 9}, {11.6, 1.60, 7}, {13.6, 1.80, 8},
	} {
		h := spec.height
		m := &mesh.PropMesh{}
		trunkSides := 7
		if detail == 0 {
			trunkSides = 4
		}
		appendTrunk(m, 0.235, 0.085, -0.20, h*0.85, trunkSides, mesh.HexLinear(0x7d6950))
		for j := 0; j < spec.tiers; j++ {
			t := float32(j) / float32(spec.tiers-1)
			tierHash := mesh.Hash(uint64(i*53+j*17+7) ^ 0x9e3779b9)
			// Alternate each tier's width/droop slightly and lean the centre a
			// touch so the stack reads as layered branches, not one uniform cone
			// with identical radial saw-teeth.
			y := h*(0.24+0.58*t) + h*0.022*(tierHash-0.5)
			w := spec.width * (1 - 0.68*t) * (0.92 + 0.16*mesh.Hash(uint64(i*31+j*11+3)))
			lean := radial(float32(j)*2.15 + float32(i)*1.37).Scale(w * 0.10 * (0.35 + 0.65*t))
			sectors := 11 - j/2
			if detail == 0 {
				sectors = 5
			}
			light := 0.64 + 0.46*t + 0.06*(tierHash-0.5)
			height := h * (0.165 - 0.035*t) * (0.88 + 0.24*mesh.Hash(uint64(i*19+j*7+1)))
			center := math3d.Vec3{X: lean.X, Y: y, Z: lean.Z}
			canopyRng := mesh.Rand{State: uint64(9101+i*131) + uint64(j)*997}
			switch {
			case detail > 1:
				sprayCloud(m, &canopyRng, center, w, height, light, sectors, true)
			case detail == 0:
				sprayFar(m, &canopyRng, center, w, height, light, sectors, true)
			default:
				spray(m, &canopyRng, center, w, height, light, sectors, true)
			}
		}
		out = append(out, m)
	}
	return out
}

func BushVariants() []*mesh.PropMesh { return bushVariants(1) }

// BushDetailedVariants is the near-camera LOD0 shrub with the same four-lobed
// layout and a finer scalloped leaf edge.
func BushDetailedVariants() []*mesh.PropMesh { return bushVariants(2) }

func bushVariants(detail int) []*mesh.PropMesh {
	var out []*mesh.PropMesh
	for i := 0; i < 2; i++ {
		m := &mesh.PropMesh{}
		rng := mesh.Rand{State: uint64(7701 + i)}
		for j := 0; j < 3; j++ {
			p := radial(float32(j) * 2.1).Scale(0.32)
			p.Y = 0.19 + 0.10*float32((j+i)%3)
			r, ht := rng.Range(0.42, 0.65), rng.Range(0.41, 0.75)
			canopyRng := rng
			if detail > 1 {
				sprayCloud(m, &canopyRng, p, r, ht, 0.83, 6, false)
			} else {
				spray(m, &canopyRng, p, r, ht, 0.83, 6, false)
			}
		}
		ht := 0.47 + float32(i)*0.24
		canopyRng := rng
		if detail > 1 {
			sprayCloud(m, &canopyRng, math3d.Vec3{X: 0.12, Y: 0.53, Z: -0.09}, 0.57, ht, 1.1, 8, false)
		} else {
			spray(m, &canopyRng, math3d.Vec3{X: 0.12, Y: 0.53, Z: -0.09}, 0.57, ht, 1.1, 8, false)
		}
		out = append(out, m)
	}
	return out
}
