package buildmesh

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mesh"
)

// WheatVariants returns the three procedural wheat-clump meshes for a crop
// stage. Each clump is a small tuft of curved stalks, narrow leaves and
// feathery grain heads; the renderer scatters them densely over a farm and
// tints each clump with its stage palette. Stage geometry:
//
//	growing  short leafy green shoots with tiny emerging ears
//	full     tall green-gold stalks with formed, upright ears
//	harvest  tall dense golden wheat with heavy nodding, bearded ears
//	withered short sparse dry stalks with broken, drooping ears
func WheatVariants(stage build.CropStage) []*mesh.PropMesh {
	specs := wheatSpecs(stage)
	out := make([]*mesh.PropMesh, 0, len(specs))
	for i, sp := range specs {
		out = append(out, buildWheatMesh(sp, uint64(i)))
	}
	return out
}

type wheatSpec struct {
	stems                int
	height, spread, lean float32
	headLen, headWidth   float32
	headDroop            float32
	stemWidth            float32
	leaves               int
	leafChance           float32
	leafLen              float32
	awns                 int
	headPlanes           int
	seed                 uint64
}

func wheatSpecs(stage build.CropStage) []wheatSpec {
	switch stage {
	case build.CropGrowing:
		return []wheatSpec{
			{stems: 13, height: 0.44, spread: 0.17, lean: 0.10, headLen: 0.065, headWidth: 0.020, headDroop: 0.03, stemWidth: 0.013, leaves: 2, leafChance: 0.90, leafLen: 0.34, awns: 0, headPlanes: 2, seed: 0x1101},
			{stems: 12, height: 0.38, spread: 0.19, lean: 0.14, headLen: 0.055, headWidth: 0.018, headDroop: 0.04, stemWidth: 0.012, leaves: 2, leafChance: 0.86, leafLen: 0.38, awns: 0, headPlanes: 2, seed: 0x1202},
			{stems: 14, height: 0.42, spread: 0.16, lean: 0.17, headLen: 0.060, headWidth: 0.021, headDroop: 0.04, stemWidth: 0.012, leaves: 2, leafChance: 0.92, leafLen: 0.36, awns: 0, headPlanes: 2, seed: 0x1303},
		}
	case build.CropFull:
		return []wheatSpec{
			{stems: 11, height: 0.88, spread: 0.20, lean: 0.15, headLen: 0.150, headWidth: 0.034, headDroop: 0.09, stemWidth: 0.016, leaves: 2, leafChance: 0.55, leafLen: 0.25, awns: 1, headPlanes: 2, seed: 0x2101},
			{stems: 10, height: 0.80, spread: 0.22, lean: 0.21, headLen: 0.140, headWidth: 0.032, headDroop: 0.12, stemWidth: 0.015, leaves: 2, leafChance: 0.52, leafLen: 0.27, awns: 1, headPlanes: 2, seed: 0x2202},
			{stems: 11, height: 0.93, spread: 0.19, lean: 0.11, headLen: 0.160, headWidth: 0.036, headDroop: 0.08, stemWidth: 0.016, leaves: 2, leafChance: 0.58, leafLen: 0.23, awns: 1, headPlanes: 2, seed: 0x2303},
		}
	case build.CropHarvest:
		return []wheatSpec{
			{stems: 12, height: 1.12, spread: 0.21, lean: 0.20, headLen: 0.230, headWidth: 0.058, headDroop: 0.34, stemWidth: 0.016, leaves: 2, leafChance: 0.18, leafLen: 0.17, awns: 2, headPlanes: 2, seed: 0x3101},
			{stems: 11, height: 1.05, spread: 0.22, lean: 0.28, headLen: 0.215, headWidth: 0.054, headDroop: 0.40, stemWidth: 0.015, leaves: 2, leafChance: 0.15, leafLen: 0.18, awns: 2, headPlanes: 2, seed: 0x3202},
			{stems: 12, height: 1.19, spread: 0.20, lean: 0.16, headLen: 0.245, headWidth: 0.061, headDroop: 0.30, stemWidth: 0.017, leaves: 2, leafChance: 0.20, leafLen: 0.16, awns: 2, headPlanes: 2, seed: 0x3303},
		}
	default: // CropWithered
		return []wheatSpec{
			{stems: 7, height: 0.78, spread: 0.22, lean: 0.28, headLen: 0.130, headWidth: 0.026, headDroop: 0.65, stemWidth: 0.015, leaves: 2, leafChance: 0.25, leafLen: 0.28, awns: 1, headPlanes: 2, seed: 0x4101},
			{stems: 6, height: 0.68, spread: 0.23, lean: 0.35, headLen: 0.120, headWidth: 0.024, headDroop: 0.78, stemWidth: 0.014, leaves: 2, leafChance: 0.22, leafLen: 0.30, awns: 1, headPlanes: 2, seed: 0x4202},
			{stems: 7, height: 0.84, spread: 0.19, lean: 0.22, headLen: 0.140, headWidth: 0.028, headDroop: 0.55, stemWidth: 0.015, leaves: 2, leafChance: 0.28, leafLen: 0.26, awns: 1, headPlanes: 2, seed: 0x4303},
		}
	}
}

var (
	wheatStemBase = math3d.Vec3{X: 0.40, Y: 0.50, Z: 0.25}
	wheatStemMid  = math3d.Vec3{X: 0.54, Y: 0.61, Z: 0.30}
	wheatStemTop  = math3d.Vec3{X: 0.67, Y: 0.69, Z: 0.35}
	wheatLeafBase = math3d.Vec3{X: 0.47, Y: 0.60, Z: 0.28}
	wheatLeafTip  = math3d.Vec3{X: 0.72, Y: 0.80, Z: 0.40}
	wheatHeadBase = math3d.Vec3{X: 0.72, Y: 0.66, Z: 0.40}
	wheatHeadMid  = math3d.Vec3{X: 0.96, Y: 0.91, Z: 0.68}
	wheatHeadPale = math3d.Vec3{X: 0.99, Y: 0.95, Z: 0.75}
	wheatHeadTip  = math3d.Vec3{X: 1.01, Y: 0.97, Z: 0.80}
	wheatAwn      = math3d.Vec3{X: 1.00, Y: 0.96, Z: 0.76}
)

func wheatColor(c math3d.Vec3, shade float32) math3d.Vec4 {
	return math3d.Vec4{X: c.X * shade, Y: c.Y * shade, Z: c.Z * shade, W: 1}
}

func addWheatStrip(m *mesh.PropMesh, pts []math3d.Vec3, halfWidths []float32, side, normal math3d.Vec3, cols []math3d.Vec4) {
	if len(pts) < 2 || len(pts) != len(halfWidths) || len(pts) != len(cols) {
		return
	}
	base := uint32(len(m.Vertices))
	for i, p := range pts {
		l := p.Add(side.Scale(-halfWidths[i]))
		r := p.Add(side.Scale(halfWidths[i]))
		m.Vertices = append(m.Vertices,
			mesh.PropVertex{Pos: l, Normal: normal, Color: cols[i]},
			mesh.PropVertex{Pos: r, Normal: normal, Color: cols[i]},
		)
	}
	for i := 0; i+1 < len(pts); i++ {
		a := base + uint32(i*2)
		m.Indices = append(m.Indices, a, a+1, a+3, a, a+3, a+2)
	}
}

func stemPoint(p0, p1, p2 math3d.Vec3, t float32) math3d.Vec3 {
	if t <= 0.56 {
		return p0.Add(p1.Sub(p0).Scale(t / 0.56))
	}
	return p1.Add(p2.Sub(p1).Scale((t - 0.56) / 0.44))
}

func buildWheatMesh(spec wheatSpec, variant uint64) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	rng := mesh.Rand{State: spec.seed ^ variant*0x9e3779b1 + 0x51ed}
	up := math3d.Vec3Up()
	down := math3d.Vec3{Y: -1}
	for si := 0; si < spec.stems; si++ {
		// Golden-angle distribution keeps the clump evenly filled from all
		// view angles while the RNG jitters heights, leans and colours.
		angle := float32(si)*2.3999632 + rng.Range(-0.35, 0.35)
		baseDir := math3d.Vec3{X: float32(math.Cos(float64(angle))), Z: float32(math.Sin(float64(angle)))}
		baseRad := spec.spread * float32(math.Sqrt(float64(rng.Range(0, 1))))
		base := geoXZ(baseDir, baseRad).Add(math3d.Vec3{Y: -0.025})

		h := spec.height * rng.Range(0.80, 1.14)
		leanAngle := angle + rng.Range(-0.70, 0.70)
		leanDir := math3d.Vec3{X: float32(math.Cos(float64(leanAngle))), Z: float32(math.Sin(float64(leanAngle)))}
		leanAmt := spec.lean * h * rng.Range(0.45, 1.10)
		p0 := base
		p1 := base.Add(leanDir.Scale(leanAmt * 0.30)).Add(up.Scale(h * 0.56))
		p2 := base.Add(leanDir.Scale(leanAmt)).Add(up.Scale(h))
		shade := rng.Range(0.82, 1.06)

		// Stem: two crossed narrow ribbons.
		stemSide := math3d.Vec3{X: -leanDir.Z, Z: leanDir.X}
		stemPts := []math3d.Vec3{p0, p1, p2}
		stemW := []float32{spec.stemWidth * 1.15, spec.stemWidth * 0.88, spec.stemWidth * 0.56}
		stemCols := []math3d.Vec4{
			wheatColor(wheatStemBase, shade),
			wheatColor(wheatStemMid, shade),
			wheatColor(wheatStemTop, shade),
		}
		stemN := up.Scale(0.75).Add(stemSide.Scale(0.30)).Add(baseDir.Scale(0.15)).Norm()
		addWheatStrip(m, stemPts, stemW, stemSide, stemN, stemCols)
		secondW := []float32{stemW[0] * 0.72, stemW[1] * 0.72, stemW[2] * 0.72}
		side2 := leanDir
		addWheatStrip(m, stemPts, secondW, side2, stemN, stemCols)

		// Leaves: curved blades attached along the stalk.
		for li := 0; li < spec.leaves; li++ {
			if rng.Range(0, 1) > spec.leafChance {
				continue
			}
			t := rng.Range(0.22, 0.62)
			if li == 1 {
				t = rng.Range(0.40, 0.78)
			}
			q0 := stemPoint(p0, p1, p2, t)
			leafAngle := angle + rng.Range(-1.9, 1.9)
			leafDir := math3d.Vec3{X: float32(math.Cos(float64(leafAngle))), Z: float32(math.Sin(float64(leafAngle)))}
			// Leaves reach outward from the stem and bend down under their own
			// weight; dry/harvest leaves droop further.
			droop := 0.10 + spec.headDroop*0.42
			L := spec.height * spec.leafLen * rng.Range(0.75, 1.15)
			q1 := q0.Add(leafDir.Scale(L * 0.56)).Add(up.Scale(L * (0.20 - droop*0.18)))
			q2 := q0.Add(leafDir.Scale(L)).Add(up.Scale(-L * (0.08 + droop*0.62)))
			leafSide := math3d.Vec3{X: -leafDir.Z, Z: leafDir.X}
			leafN := up.Scale(0.78).Add(leafDir.Scale(0.28)).Add(leafSide.Scale(0.12)).Norm()
			lshade := shade * rng.Range(0.88, 1.06)
			addWheatStrip(m,
				[]math3d.Vec3{q0, q1, q2},
				[]float32{0.013, 0.010, 0.0},
				leafSide, leafN,
				[]math3d.Vec4{
					wheatColor(wheatLeafBase, lshade*0.82),
					wheatColor(wheatLeafBase, lshade),
					wheatColor(wheatLeafTip, lshade*1.04),
				})
		}

		// Grain ear: tapered feathery spindle built from crossed ribbons
		// around a drooping head axis.
		tangent := p2.Sub(p1).Norm()
		headDir := tangent.Add(leanDir.Scale(spec.headDroop * 0.70)).Add(down.Scale(spec.headDroop * 0.95)).Norm()
		headLen := spec.headLen * rng.Range(0.84, 1.16)
		headW := spec.headWidth * rng.Range(0.84, 1.16)
		headShade := rng.Range(0.90, 1.06)
		ref := up
		if mesh.Abs32(headDir.Dot(ref)) > 0.92 {
			ref = math3d.Vec3{X: 1}
		}
		u := headDir.Cross(ref).Norm()
		v := headDir.Cross(u).Norm()
		rowsT := [...]float32{0, 0.20, 0.48, 0.78, 1}
		rowsW := [...]float32{0.22, 0.46, 0.52, 0.32, 0}
		planes := spec.headPlanes
		if planes < 2 {
			planes = 2
		}
		for pi := 0; pi < planes; pi++ {
			pa := float32(pi)*math.Pi/float32(planes) + rng.Range(-0.18, 0.18)
			side := u.Scale(float32(math.Cos(float64(pa)))).Add(v.Scale(float32(math.Sin(float64(pa))))).Norm()
			pts := make([]math3d.Vec3, 0, len(rowsT))
			ws := make([]float32, 0, len(rowsT))
			cols := make([]math3d.Vec4, 0, len(rowsT))
			rowCols := [...]math3d.Vec3{wheatHeadBase, wheatHeadMid, wheatHeadMid, wheatHeadPale, wheatHeadTip}
			for ri, t := range rowsT {
				center := p2.Add(headDir.Scale(headLen * t))
				center = center.Add(down.Scale(headLen * spec.headDroop * 0.10 * t * t))
				pts = append(pts, center)
				ws = append(ws, headW*rowsW[ri])
				cols = append(cols, wheatColor(rowCols[ri], headShade*float32(0.94+0.08*t)))
			}
			headN := up.Scale(0.78).Add(side.Scale(0.22)).Add(headDir.Scale(0.16)).Norm()
			addWheatStrip(m, pts, ws, side, headN, cols)
		}

		// Fine awns out of the ear give the feathery grain silhouette.
		for ai := 0; ai < spec.awns; ai++ {
			t := rng.Range(0.32, 0.82)
			center := p2.Add(headDir.Scale(headLen * t))
			offAngle := rng.Range(0, 2*math.Pi)
			sideDir := u.Scale(float32(math.Cos(float64(offAngle)))).Add(v.Scale(float32(math.Sin(float64(offAngle)))))
			awnDir := headDir.Scale(0.78).Add(sideDir.Scale(0.42)).Add(up.Scale(0.16)).Norm()
			awnLen := headLen * rng.Range(0.22, 0.42)
			basePt := center.Add(sideDir.Scale(headW * 0.18))
			tip := basePt.Add(awnDir.Scale(awnLen))
			awnSide := headDir.Cross(sideDir)
			if awnSide.Dot(awnSide) < 1e-5 {
				awnSide = u
			}
			awnSide = awnSide.Norm()
			ashade := headShade * rng.Range(0.94, 1.06)
			addWheatStrip(m, []math3d.Vec3{basePt, tip}, []float32{0.0055, 0}, awnSide,
				up.Scale(0.80).Add(awnDir.Scale(0.22)).Norm(),
				[]math3d.Vec4{wheatColor(wheatHeadPale, ashade), wheatColor(wheatAwn, ashade)})
		}
	}
	return m
}

func geoXZ(dir math3d.Vec3, radius float32) math3d.Vec3 {
	return math3d.Vec3{X: dir.X * radius, Z: dir.Z * radius}
}
