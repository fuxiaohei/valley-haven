package character

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// Livestock part IDs for the 0.3.1 cow, sheep, pig and chicken rigs. They
// share the resident Model/Pose path; only the part names and keyframed
// clips differ by species.
const (
	PartBody   animation.PartID = "body"
	PartNeck   animation.PartID = "neck"
	PartMuzzle animation.PartID = "muzzle"
	PartSnout  animation.PartID = "snout"
	PartEarL   animation.PartID = "ear_l"
	PartEarR   animation.PartID = "ear_r"
	PartHornL  animation.PartID = "horn_l"
	PartHornR  animation.PartID = "horn_r"
	PartTail   animation.PartID = "tail"
	PartUdder  animation.PartID = "udder"
	PartWingL  animation.PartID = "wing_l"
	PartWingR  animation.PartID = "wing_r"
	PartBeak   animation.PartID = "beak"
	PartComb   animation.PartID = "comb"
	PartWattle animation.PartID = "wattle"
	PartLegL   animation.PartID = "leg_l"
	PartLegR   animation.PartID = "leg_r"
)

// Quadruped limb parts. Front/back and left/right follow the +Z facing
// convention: left is -X, and "back" is the rump side (-Z).
const (
	PartLegFLUpper animation.PartID = "leg_fl_upper"
	PartLegFLLower animation.PartID = "leg_fl_lower"
	PartLegFRUpper animation.PartID = "leg_fr_upper"
	PartLegFRLower animation.PartID = "leg_fr_lower"
	PartLegBLUpper animation.PartID = "leg_bl_upper"
	PartLegBLLower animation.PartID = "leg_bl_lower"
	PartLegBRUpper animation.PartID = "leg_br_upper"
	PartLegBRLower animation.PartID = "leg_br_lower"
)

// Livestock palette: warm low-poly coats with cream patches and dark hooves,
// matching the resident palette family from ASSETS §4.1.
var (
	colCowCoat      = c(0xbb6840)
	colCowCoatDk    = c(0x914732)
	colCowCream     = c(0xf0dcc0)
	colCowMuzzle    = c(0xd8a18c)
	colCowNose      = c(0x8f5a52)
	colCowHorn      = c(0xe6d5b1)
	colCowHoof      = c(0x3b2a20)
	colCowUdder     = c(0xe9b7a4)
	colSheepWool    = c(0xf2e8d2)
	colSheepWoolDk  = c(0xd5c5a5)
	colSheepFace    = c(0x855d49)
	colSheepHoof    = c(0x34261d)
	colSheepHorn    = c(0xc8af84)
	colPigCoat      = c(0xf6b192)
	colPigCoatDk    = c(0xe58c80)
	colPigSnout     = c(0xe78272)
	colPigHoof      = c(0x4a3328)
	colChickenBody  = c(0xf4e4c4)
	colChickenDk    = c(0xc9966a)
	colChickenTail  = c(0x9d6a45)
	colChickenRed   = c(0xd94f2b)
	colChickenRedDk = c(0x9e2b22)
	colChickenBeak  = c(0xe9b04a)
	colChickenLeg   = c(0xd79a4a)
)

// zSection is one elliptical cross-section along the front/back axis. Used by
// turnedZ for animals whose bodies run along Z instead of the resident's
// upright Y axis.
type zSection struct {
	z, rx, ry, y float32
	col          math3d.Vec3
	// Optional axial offsets around an interior ring, one per sector.
	seam []float32
}

// turnedZ stacks elliptical X/Y sections along Z and caps both ends. Only the
// two end caps need flat normals; side faces keep the per-section colors.
func turnedZ(m *mesh.PropMesh, n int, rings ...zSection) {
	if m == nil || n < 3 || len(rings) < 2 {
		return
	}
	for i := 0; i < len(rings)-1; i++ {
		a, b := rings[i], rings[i+1]
		for j := 0; j < n; j++ {
			point := func(k int, s zSection) math3d.Vec3 {
				angle := 2 * math.Pi * (float64(k) + .5) / float64(n)
				z := s.z
				if len(s.seam) == n {
					z += s.seam[k%n]
				}
				return math3d.Vec3{
					X: s.rx * float32(math.Sin(angle)),
					Y: s.y + s.ry*float32(math.Cos(angle)),
					Z: z,
				}
			}
			p0, p1 := point(j, a), point(j+1, a)
			p2, p3 := point(j+1, b), point(j, b)
			normal := p3.Sub(p0).Cross(p2.Sub(p0)).Norm()
			mesh.AppendQuad(m, p0, p3, p2, p1, normal, a.col)
		}
	}
	cap := func(s zSection, front bool) {
		base := uint32(len(m.Vertices))
		nz := float32(1)
		if !front {
			nz = -1
		}
		for j := 0; j < n; j++ {
			angle := 2 * math.Pi * (float64(j) + .5) / float64(n)
			pos := math3d.Vec3{
				X: s.rx * float32(math.Sin(angle)),
				Y: s.y + s.ry*float32(math.Cos(angle)),
				Z: s.z,
			}
			m.Vertices = append(m.Vertices, mesh.PropVertex{
				Pos:    pos,
				Normal: math3d.Vec3{Z: nz},
				Color:  math3d.Vec4{X: s.col.X, Y: s.col.Y, Z: s.col.Z},
			})
		}
		for j := 1; j < n-1; j++ {
			if front {
				m.Indices = append(m.Indices, base, base+uint32(j+1), base+uint32(j))
			} else {
				m.Indices = append(m.Indices, base, base+uint32(j), base+uint32(j+1))
			}
		}
	}
	cap(rings[0], false)
	cap(rings[len(rings)-1], true)
}

// animalBlob appends a low-poly rounded lump (wool tuft, rump, tuft) with a
// flat bottom and top cap. It is built along Y like the resident torso.
func animalBlob(m *mesh.PropMesh, center math3d.Vec3, rx, ry, rz float32, sides int, col, shade math3d.Vec3) {
	start := len(m.Vertices)
	turned(m, sides,
		section{center.Y - ry, rx * .55, rz * .55, center.Z, shade},
		section{center.Y, rx, rz, center.Z, col},
		section{center.Y + ry, rx * .55, rz * .55, center.Z, col},
	)
	// turned revolves about X=0. Translate only this lock or eye, not earlier geometry.
	for i := start; i < len(m.Vertices); i++ {
		m.Vertices[i].Pos.X += center.X
	}
}

// Match variantHeadMesh's dark rectangular eyes, cuff-coloured catchlight
// and short cheek mark. The eye's local +Z points out of the cheek. A
// shallow inset back keeps the edges attached as the muzzle turns away.
func animalEyes(m *mesh.PropMesh, x, y, z, w, yaw float32, cheek math3d.Vec3) {
	for _, side := range []float32{-1, 1} {
		n := math3d.Vec3{X: side * float32(math.Sin(float64(yaw))), Z: float32(math.Cos(float64(yaw)))}
		right := math3d.Vec3{X: n.Z, Z: -n.X}
		center := math3d.Vec3{X: side * x, Y: y, Z: z}
		frame := func(v math3d.Vec3) math3d.Vec3 {
			return right.Scale(v.X).Add(math3d.Vec3{Y: v.Y}).Add(n.Scale(v.Z))
		}
		first := len(m.Vertices)
		mesh.AppendBox(m, math3d.Vec3{X: -w, Y: -1.22 * w, Z: -w}, math3d.Vec3{X: w, Y: 1.22 * w}, colHairDk)
		for i := first; i < len(m.Vertices); i++ {
			v := &m.Vertices[i]
			v.Pos = center.Add(frame(v.Pos))
			v.Normal = frame(v.Normal)
		}
		mark := func(dx, dy, depth, rx, ry float32, col math3d.Vec3) {
			mid := center.Add(frame(math3d.Vec3{X: dx * w, Y: dy * w, Z: depth * w}))
			a, b := right.Scale(rx*w), math3d.Vec3{Y: ry * w}
			mesh.AppendQuad(m, mid.Sub(a).Sub(b), mid.Add(a).Sub(b), mid.Add(a).Add(b), mid.Sub(a).Add(b), n, col)
		}
		mark(-.28, .51, .06, .28, .29, colCuff)
		mark(side*.46, -1.94, 0, 1.09, .31, cheek)
	}
}

// Livestock returns the 0.3.1 livestock models in ASSETS §4.4
// order: dairy, beef, sheep, pig, hen, rooster. Every model is freshly built so callers
// own their part/clip slices.
func Livestock() []*Model {
	return []*Model{cowModel(false), cowModel(true), sheepModel(), pigModel(), chickenModel(false), chickenModel(true)}
}

// ---------------------------------------------------------------------------
// Both builds share the same joint heights, hoof contacts and five clips.
type cattleCoat struct{ main, dark, sock math3d.Vec3 }

func cowModel(beef bool) *Model {
	id := "animal-cow"
	coat := cattleCoat{c(0x55453d), c(0x392f2c), colCowCream}
	if beef {
		id = "animal-beef"
		coat = cattleCoat{colCowCoat, colCowCoatDk, colCowCoatDk}
	}
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, 1.00, 0), Mesh: coat.cowBodyMesh(beef)},
		{ID: PartNeck, Parent: PartBody, Slot: SlotTorso, Rest: rest(0, .15, .56), Mesh: coat.cowNeckMesh(beef)},
		{ID: PartHead, Parent: PartNeck, Slot: SlotHead, Rest: rest(0, .12, .26), Mesh: coat.cowHeadMesh()},
		{ID: PartMuzzle, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.05, .31), Mesh: cowMuzzleMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.15, .10, .01), Mesh: coat.cowEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.15, .10, .01), Mesh: coat.cowEarMesh(1)},
		{ID: PartHornL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.10, .15, .02), Mesh: cowHornMesh(-1)},
		{ID: PartHornR, Parent: PartHead, Slot: SlotOther, Rest: rest(.10, .15, .02), Mesh: cowHornMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .28, -.84), Mesh: coat.cowTailMesh()},
		{ID: PartLegFLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.24, -.34, .46), Mesh: coat.cowUpperLegMesh(beef)},
		{ID: PartLegFLLower, Parent: PartLegFLUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: coat.cowLowerLegMesh()},
		{ID: PartLegFRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.24, -.34, .46), Mesh: coat.cowUpperLegMesh(beef)},
		{ID: PartLegFRLower, Parent: PartLegFRUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: coat.cowLowerLegMesh()},
		{ID: PartLegBLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.26, -.34, -.50), Mesh: coat.cowUpperLegMesh(beef)},
		{ID: PartLegBLLower, Parent: PartLegBLUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: coat.cowLowerLegMesh()},
		{ID: PartLegBRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.26, -.34, -.50), Mesh: coat.cowUpperLegMesh(beef)},
		{ID: PartLegBRLower, Parent: PartLegBRUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: coat.cowLowerLegMesh()},
	}
	if !beef {
		parts = append(parts, Part{ID: PartUdder, Parent: PartBody, Slot: SlotOther, Rest: rest(0, -.35, -.30), Mesh: cowUdderMesh()})
	}
	m := NewLivestock(LivestockRig{
		ID: id, NameKey: "preview.asset." + id,
		PreviewGroup: "livestock",
		Parts:        parts,
		ClipOrder:    GrazerClipIDs(),
	})
	m.Clips = grazerClips(m, livestockMotion{
		walkSpeed:  cowWalkRootSpeed,
		stride:     .34,
		grazePitch: .10,
		grazeNeck:  1.12,
		grazeHead:  .52,
		restDrop:   .40,
		foldFront:  -1.24,
		foldBack:   1.16,
	})
	return m
}

func (coat cattleCoat) cowBodyMesh(beef bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	if beef {
		// Deep brisket and broad hindquarters, with a raised shoulder.
		turnedZ(m, 12,
			zSection{z: -.84, rx: .245, ry: .288, col: coat.dark},
			zSection{z: -.68, rx: .446, ry: .46, col: coat.main},
			zSection{z: -.40, rx: .47, ry: .481, col: coat.main},
			zSection{z: .04, rx: .443, ry: .471, col: coat.main},
			zSection{z: .34, rx: .476, ry: .51, y: .026, col: coat.main},
			zSection{z: .54, rx: .419, ry: .453, y: .012, col: coat.dark},
			zSection{z: .68, rx: .278, ry: .312, col: coat.dark})
		return m
	}
	// The dairy cow tapers from hips to shoulder. Vary the boundaries
	// of the dark saddle on each flank without extra decal geometry.
	turnedZ(m, 12,
		zSection{z: -.84, rx: .17, ry: .21, y: -.02, col: coat.dark},
		zSection{z: -.68, rx: .35, ry: .375, col: coat.main},
		zSection{z: -.36, rx: .39, ry: .405, col: colCowCream,
			seam: []float32{-.11, -.08, .076, .12, -.06, -.12, -.08, .09, .11, -.036, -.14, -.12}},
		zSection{z: -.06, rx: .375, ry: .395, col: coat.main,
			seam: []float32{-.12, -.09, .018, -.04, .08, .12, .13, .09, -.036, -.08, .01, -.14}},
		zSection{z: .24, rx: .35, ry: .395, col: colCowCream,
			seam: []float32{.09, .06, -.03, -.105, -.025, .046, .075, .026, -.09, -.064, .036, .11}},
		zSection{z: .44, rx: .325, ry: .36, y: .015, col: coat.main},
		zSection{z: .58, rx: .23, ry: .27, y: .035, col: coat.main},
	)
	return m
}

func (coat cattleCoat) cowNeckMesh(beef bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	if beef {
		turnedZ(m, 10, zSection{z: -.15, rx: .349, ry: .366, col: coat.main},
			zSection{z: .12, rx: .288, ry: .337, y: .012, col: coat.main},
			zSection{z: .28, rx: .193, ry: .23, y: .069, col: coat.dark})
		return m
	}
	turnedZ(m, 7,
		zSection{z: 0, rx: .21, ry: .27, col: coat.dark},
		zSection{z: .12, rx: .20, ry: .255, y: .035, col: coat.main},
		zSection{z: .26, rx: .155, ry: .205, y: .075, col: coat.main},
	)
	return m
}

func (coat cattleCoat) cowHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 8,
		zSection{z: -.10, rx: .14, ry: .17, y: .02, col: coat.dark},
		zSection{z: -.01, rx: .17, ry: .20, y: .01, col: coat.main},
		zSection{z: .13, rx: .182, ry: .205, col: coat.main},
		zSection{z: .26, rx: .151, ry: .167, y: -.025, col: coat.main},
		zSection{z: .32, rx: .10, ry: .11, y: -.04, col: colCowCream},
	)
	// A tapered blaze follows the brow and bridges to the pink muzzle.
	animalBlob(m, math3d.Vec3{Y: .125, Z: .155}, .092, .066, .09, 6, colCowCream, colCowCream)
	animalBlob(m, math3d.Vec3{Y: .069, Z: .259}, .060, .066, .073, 6, colCowCream, colCowCream)
	animalEyes(m, .166, .04, .171, .026, 1.33, c(0xc27d63))
	return m
}

func cowMuzzleMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: 0, rx: .115, ry: .105, col: colCowMuzzle},
		zSection{z: .08, rx: .14, ry: .115, y: -.01, col: colCowMuzzle},
		zSection{z: .16, rx: .13, ry: .10, y: -.02, col: colCowMuzzle},
		zSection{z: .19, rx: .105, ry: .08, y: -.022, col: colCowNose},
	)
	for _, side := range []float32{-1, 1} {
		animalBlob(m, math3d.Vec3{X: side * .056, Y: -.008, Z: .19}, .023, .025, .012, 5, c(0x653844), c(0x532934))
	}
	return m
}

// animalLeaf builds a thin leaf-shaped panel, mirrored by side while keeping
// the +Z-facing winding. It is used for cow ears and the sheep's ear/face
// accents. Callers pass right-side coordinates.
func animalLeaf(m *mesh.PropMesh, side float32, p0, p1, p2, p3 math3d.Vec3, thickness float32, color math3d.Vec3) {
	flip := func(p math3d.Vec3) math3d.Vec3 { return math3d.Vec3{X: side * p.X, Y: p.Y, Z: p.Z} }
	a, b, c, d := flip(p0), flip(p1), flip(p2), flip(p3)
	if side < 0 {
		b, d = d, b
	}
	mesh.AppendRoofPanel(m, a, b, c, d, thickness, color)
}

func (coat cattleCoat) cowEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{X: 0, Y: .045, Z: 0},
		math3d.Vec3{X: .11, Y: -.10, Z: 0},
		math3d.Vec3{X: .29, Y: -.03, Z: 0},
		math3d.Vec3{X: .11, Y: .11, Z: 0},
		.025, coat.main,
	)
	animalLeaf(m, side,
		math3d.Vec3{X: .035, Y: -.03, Z: .02},
		math3d.Vec3{X: .115, Y: -.065, Z: .02},
		math3d.Vec3{X: .22, Y: -.03, Z: .02},
		math3d.Vec3{X: .115, Y: .055, Z: .02},
		.012, colCowMuzzle,
	)
	return m
}

func cowHornMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{X: 0, Y: 0, Z: 0},
		math3d.Vec3{X: side * .09, Y: .13, Z: .0},
		.045, .032, 4, colCowHorn,
	)
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{X: side * .09, Y: .13, Z: .0},
		math3d.Vec3{X: side * .11, Y: .23, Z: .055},
		.032, .008, 4, colCowHorn,
	)
	return m
}

func (coat cattleCoat) cowTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{},
		math3d.Vec3{Y: -.50, Z: -.20},
		.045, .022, 4, coat.dark,
	)
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{Y: -.47, Z: -.19},
		math3d.Vec3{Y: -.68, Z: -.27},
		.055, 0, 5, coat.dark,
	)
	return m
}

func (coat cattleCoat) cowUpperLegMesh(beef bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	if beef {
		turned(m, 8, section{-.34, .085, .095, 0, coat.dark}, section{-.18, .144, .162, 0, coat.main}, section{.036, .219, .238, 0, coat.main}, section{.34, .199, .199, 0, coat.main})
		return m
	}
	turned(m, 6,
		section{-.34, .075, .09, 0, coat.dark},
		section{-.10, .125, .14, 0, coat.main},
		section{.20, .145, .165, 0, coat.main},
	)
	return m
}

func (coat cattleCoat) cowLowerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.32, .082, .09, 0, colCowHoof},
		section{-.28, .068, .076, 0, colCowHoof},
		section{-.20, .069, .078, 0, coat.sock},
		section{.04, .078, .09, 0, coat.dark},
	)
	return m
}

func cowUdderMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.16, .09, .10, 0, colCowMuzzle},
		section{-.07, .125, .14, 0, colCowUdder},
		section{.04, .10, .11, 0, colCowUdder},
	)
	for _, x := range []float32{-.07, .07} {
		for _, z := range []float32{-.06, .06} {
			mesh.AppendTaperedPrism(m,
				math3d.Vec3{X: x, Y: -.15, Z: z},
				math3d.Vec3{X: x, Y: -.24, Z: z},
				.022, .017, 4, colCowMuzzle,
			)
		}
	}
	return m
}

// ---------------------------------------------------------------------------
// Sheep: shoulder ~0.75 m, body ~1.15 m. Sixteen parts, woolly body.

func sheepModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .55, 0), Mesh: sheepBodyMesh()},
		{ID: PartNeck, Parent: PartBody, Slot: SlotTorso, Rest: rest(0, .13, .32), Mesh: sheepNeckMesh()},
		{ID: PartHead, Parent: PartNeck, Slot: SlotHead, Rest: rest(0, .08, .14), Mesh: sheepHeadMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.12, .06, .02), Mesh: sheepEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.12, .06, .02), Mesh: sheepEarMesh(1)},
		{ID: PartHornL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.10, .12, -.02), Mesh: sheepHornMesh(-1)},
		{ID: PartHornR, Parent: PartHead, Slot: SlotOther, Rest: rest(.10, .12, -.02), Mesh: sheepHornMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .14, -.42), Mesh: sheepTailMesh()},
		{ID: PartLegFLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.13, -.14, .22), Mesh: sheepUpperLegMesh()},
		{ID: PartLegFLLower, Parent: PartLegFLUpper, Slot: SlotLeg, Rest: rest(0, -.18, 0), Mesh: sheepLowerLegMesh()},
		{ID: PartLegFRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.13, -.14, .22), Mesh: sheepUpperLegMesh()},
		{ID: PartLegFRLower, Parent: PartLegFRUpper, Slot: SlotLeg, Rest: rest(0, -.18, 0), Mesh: sheepLowerLegMesh()},
		{ID: PartLegBLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.14, -.14, -.26), Mesh: sheepUpperLegMesh()},
		{ID: PartLegBLLower, Parent: PartLegBLUpper, Slot: SlotLeg, Rest: rest(0, -.18, 0), Mesh: sheepLowerLegMesh()},
		{ID: PartLegBRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.14, -.14, -.26), Mesh: sheepUpperLegMesh()},
		{ID: PartLegBRLower, Parent: PartLegBRUpper, Slot: SlotLeg, Rest: rest(0, -.18, 0), Mesh: sheepLowerLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "animal-sheep",
		NameKey:      "preview.asset.animal-sheep",
		PreviewGroup: "livestock",
		Parts:        parts,
		ClipOrder:    GrazerClipIDs(),
	})
	m.Clips = grazerClips(m, livestockMotion{
		walkSpeed:  sheepWalkRootSpeed,
		stride:     .33,
		grazePitch: .075,
		grazeNeck:  1.02,
		grazeHead:  .48,
		restDrop:   .23,
		foldFront:  -1.18,
		foldBack:   1.12,
	})
	return m
}

func sheepBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 9,
		zSection{z: -.44, rx: .165, ry: .17, y: -.01, col: colSheepWoolDk},
		zSection{z: -.34, rx: .215, ry: .225, col: colSheepWool},
		zSection{z: -.08, rx: .23, ry: .235, col: colSheepWool},
		zSection{z: .14, rx: .22, ry: .23, col: colSheepWool},
		zSection{z: .26, rx: .175, ry: .19, y: .01, col: colSheepWool},
		zSection{z: .32, rx: .13, ry: .14, y: .02, col: colSheepWoolDk},
	)
	firstLock := len(m.Vertices)
	// Stagger the locks across both flanks so the fleece reads in silhouette.
	for _, side := range []float32{-1, 1} {
		for i, z := range []float32{-.29, -.066, .145} {
			y := float32(.042)
			if i == 1 {
				y = .083
			}
			animalBlob(m, math3d.Vec3{X: .147 * side, Y: y, Z: z}, .14, .145, .166, 6, colSheepWool, colSheepWoolDk)
		}
	}
	for i, z := range []float32{-.205, .085} {
		animalBlob(m, math3d.Vec3{X: float32(i%2)*.077 - .04, Y: .18, Z: z}, .181, .107, .18, 5, c(0xfff4da), colSheepWool)
	}
	// Let the locks share the light of the underlying barrel while retaining
	// the individual facets. Otherwise each tuft casts a dark-looking wedge.
	for i := firstLock; i < len(m.Vertices); i++ {
		v := &m.Vertices[i]
		radial := math3d.Vec3{X: v.Pos.X, Y: v.Pos.Y, Z: (v.Pos.Z + .06) * .38}.Norm()
		v.Normal = v.Normal.Scale(.56).Add(radial.Scale(.44)).Norm()
	}
	return m
}

func sheepNeckMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 6,
		zSection{z: 0, rx: .13, ry: .15, col: colSheepWoolDk},
		zSection{z: .07, rx: .12, ry: .145, y: .02, col: colSheepWool},
		zSection{z: .14, rx: .10, ry: .12, y: .04, col: colSheepWool},
	)
	return m
}

func sheepHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: -.06, rx: .10, ry: .12, col: colSheepFace},
		zSection{z: .0, rx: .125, ry: .15, col: colSheepFace},
		zSection{z: .10, rx: .11, ry: .135, y: -.02, col: colSheepFace},
		zSection{z: .18, rx: .085, ry: .10, y: -.04, col: colSheepFace},
	)
	// Wool cap over the crown and down the back of the head.
	animalBlob(m, math3d.Vec3{X: 0, Y: .13, Z: -.02}, .12, .075, .13, 5, colSheepWool, colSheepWoolDk)
	animalBlob(m, math3d.Vec3{Y: -.057, Z: .18}, .044, .027, .025, 5, colSheepHoof, colSheepHoof)
	animalEyes(m, .104, .009, .124, .019, 1.18, c(0xd78967))
	return m
}

func sheepEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{X: 0, Y: .04, Z: 0},
		math3d.Vec3{X: .07, Y: -.065, Z: 0},
		math3d.Vec3{X: .19, Y: -.035, Z: 0},
		math3d.Vec3{X: .08, Y: .085, Z: 0},
		.022, colSheepFace,
	)
	animalLeaf(m, side,
		math3d.Vec3{X: .03, Y: -.02, Z: .016},
		math3d.Vec3{X: .085, Y: -.04, Z: .016},
		math3d.Vec3{X: .15, Y: -.025, Z: .016},
		math3d.Vec3{X: .085, Y: .035, Z: .016},
		.01, colCowMuzzle,
	)
	return m
}

func sheepHornMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Curled ram horn: up and out from the crown, then curling down and back.
	pts := []math3d.Vec3{
		{X: side * .03, Y: 0, Z: 0},
		{X: side * .12, Y: .10, Z: -.02},
		{X: side * .17, Y: .06, Z: -.10},
		{X: side * .10, Y: -.04, Z: -.14},
		{X: side * .02, Y: -.06, Z: -.09},
	}
	radii := []float32{.05, .042, .034, .026, .016}
	for i := 0; i < len(pts)-1; i++ {
		mesh.AppendTaperedPrism(m, pts[i], pts[i+1], radii[i], radii[i+1], 3, colSheepHorn)
	}
	return m
}

func sheepTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{},
		math3d.Vec3{Y: -.14, Z: -.10},
		.065, .05, 5, colSheepWoolDk,
	)
	animalBlob(m, math3d.Vec3{Y: -.18, Z: -.12}, .075, .075, .075, 5, colSheepWool, colSheepWoolDk)
	return m
}

func sheepUpperLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.18, .05, .055, 0, colSheepFace},
		section{-.07, .07, .08, 0, colSheepWoolDk},
		section{.05, .075, .085, 0, colSheepWool},
	)
	return m
}

func sheepLowerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.24, .06, .065, 0, colSheepHoof},
		section{-.20, .046, .052, 0, colSheepHoof},
		section{-.14, .04, .045, 0, colSheepFace},
		section{.03, .052, .06, 0, colSheepFace},
	)
	return m
}

// ---------------------------------------------------------------------------
// Pig: shoulder ~0.60 m, body ~1.10 m. Fifteen parts, barrel body.

func pigModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .40, 0), Mesh: pigBodyMesh()},
		{ID: PartHead, Parent: PartBody, Slot: SlotHead, Rest: rest(0, .05, .34), Mesh: pigHeadMesh()},
		{ID: PartSnout, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.04, .20), Mesh: pigSnoutMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.109, .105, .02), Mesh: pigEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.109, .105, .02), Mesh: pigEarMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .10, -.44), Mesh: pigTailMesh()},
		{ID: PartLegFLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.15, -.09, .24), Mesh: pigUpperLegMesh()},
		{ID: PartLegFLLower, Parent: PartLegFLUpper, Slot: SlotLeg, Rest: rest(0, -.12, 0), Mesh: pigLowerLegMesh()},
		{ID: PartLegFRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.15, -.09, .24), Mesh: pigUpperLegMesh()},
		{ID: PartLegFRLower, Parent: PartLegFRUpper, Slot: SlotLeg, Rest: rest(0, -.12, 0), Mesh: pigLowerLegMesh()},
		{ID: PartLegBLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.16, -.09, -.26), Mesh: pigUpperLegMesh()},
		{ID: PartLegBLLower, Parent: PartLegBLUpper, Slot: SlotLeg, Rest: rest(0, -.12, 0), Mesh: pigLowerLegMesh()},
		{ID: PartLegBRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.16, -.09, -.26), Mesh: pigUpperLegMesh()},
		{ID: PartLegBRLower, Parent: PartLegBRUpper, Slot: SlotLeg, Rest: rest(0, -.12, 0), Mesh: pigLowerLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "animal-pig",
		NameKey:      "preview.asset.animal-pig",
		PreviewGroup: "livestock",
		Parts:        parts,
		ClipOrder:    GrazerClipIDs(),
	})
	m.Clips = grazerClips(m, livestockMotion{
		walkSpeed:  pigWalkRootSpeed,
		stride:     .30,
		grazePitch: .06,
		grazeHead:  .44,
		grazeSnout: .12,
		restDrop:   .16,
		foldFront:  -1.26,
		foldBack:   1.22,
	})
	return m
}

func pigBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 9,
		zSection{z: -.44, rx: .16, ry: .15, y: -.01, col: colPigCoatDk},
		zSection{z: -.34, rx: .265, ry: .245, col: colPigCoat},
		zSection{z: -.06, rx: .312, ry: .279, col: colPigCoat},
		zSection{z: .16, rx: .285, ry: .26, col: colPigCoat},
		zSection{z: .30, rx: .20, ry: .19, y: .01, col: colPigCoat},
		zSection{z: .38, rx: .135, ry: .145, y: .02, col: colPigCoatDk},
	)
	return m
}

func pigHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 8,
		zSection{z: -.04, rx: .15, ry: .16, col: colPigCoatDk},
		zSection{z: .05, rx: .19, ry: .185, col: colPigCoat},
		zSection{z: .14, rx: .17, ry: .17, y: -.01, col: colPigCoat},
		zSection{z: .20, rx: .125, ry: .13, y: -.02, col: colPigCoat},
	)
	animalEyes(m, .145, .033, .169, .024, .96, c(0xee7963))
	return m
}

func pigSnoutMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: 0, rx: .085, ry: .075, col: colPigCoatDk},
		zSection{z: .05, rx: .105, ry: .09, y: -.005, col: colPigSnout},
		zSection{z: .09, rx: .10, ry: .085, y: -.006, col: colPigSnout},
	)
	for _, side := range []float32{-1, 1} {
		animalBlob(m, math3d.Vec3{X: side * .044, Y: -.008, Z: .09}, .018, .025, .012, 5, c(0x653844), c(0x532934))
	}
	return m
}

func pigEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Keep the pink inset parallel to the ear, including on its mirrored side.
	ear := func(x, y, depth float32) math3d.Vec3 {
		return math3d.Vec3{X: x, Y: y, Z: .30*x + .34*(y+.02) + depth}
	}
	animalLeaf(m, side, ear(0, -.02, 0), ear(.10, -.02, 0), ear(.132, .16, 0), ear(-.02, .10, 0), .025, colPigCoatDk)
	animalLeaf(m, side, ear(.02, .008, .002), ear(.082, .008, .002), ear(.104, .119, .002), ear(.005, .082, .002), 0, colPigSnout)
	return m
}

func pigTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	pts := []math3d.Vec3{
		{},
		{Y: .06, Z: -.10},
		{Y: .16, Z: -.09},
		{Y: .20, Z: -.02},
		{Y: .13, Z: .01},
	}
	radii := []float32{.035, .028, .025, .022, .016}
	for i := 0; i < len(pts)-1; i++ {
		mesh.AppendTaperedPrism(m, pts[i], pts[i+1], radii[i], radii[i+1], 4, colPigCoatDk)
	}
	return m
}

func pigUpperLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.12, .06, .068, 0, colPigCoatDk},
		section{-.06, .075, .085, 0, colPigCoat},
		section{.04, .085, .09, 0, colPigCoat},
	)
	return m
}

func pigLowerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.19, .07, .078, 0, colPigHoof},
		section{-.15, .052, .06, 0, colPigHoof},
		section{-.10, .048, .055, 0, colPigCoatDk},
		section{.03, .06, .068, 0, colPigCoatDk},
	)
	return m
}

// ---------------------------------------------------------------------------
func chickenModel(rooster bool) *Model {
	rest := restTransform
	id := "animal-chicken"
	coat, breast, neck, wing := colChickenBody, colChickenDk, c(0xffedbf), c(0xdf9956)
	height, comb, wattle := float32(.085), float32(.031), float32(.027)
	if rooster {
		id = "animal-rooster"
		coat, breast, neck, wing = c(0x22494a), c(0x9e4024), c(0xf2b64c), c(0xc85b2c)
		height, comb, wattle = .123, .085, .066
	}
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .20, 0), Mesh: chickenBodyMesh(coat, breast)},
		{ID: PartNeck, Parent: PartBody, Slot: SlotTorso, Rest: rest(0, .05, .12), Mesh: chickenNeckMesh(height, neck)},
		{ID: PartHead, Parent: PartNeck, Slot: SlotHead, Rest: rest(0, height, .025), Mesh: chickenHeadMesh(neck)},
		{ID: PartBeak, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.005, .055), Mesh: chickenBeakMesh()},
		{ID: PartComb, Parent: PartHead, Slot: SlotOther, Rest: rest(0, .057, .0), Mesh: chickenCombMesh(comb)},
		{ID: PartWattle, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.03, .053), Mesh: chickenWattleMesh(wattle)},
		{ID: PartWingL, Parent: PartBody, Slot: SlotArm, Rest: rest(-.11, .023, .02), Mesh: chickenWingMesh(-1, wing)},
		{ID: PartWingR, Parent: PartBody, Slot: SlotArm, Rest: rest(.11, .023, .02), Mesh: chickenWingMesh(1, wing)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .049, -.113), Mesh: chickenTailMesh(rooster)},
		{ID: PartLegL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.055, -.045, .02), Mesh: chickenLegMesh()},
		{ID: PartLegR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.055, -.045, .02), Mesh: chickenLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           id,
		NameKey:      "preview.asset." + id,
		PreviewGroup: "livestock",
		Parts:        parts,
		ClipOrder:    PoultryClipIDs(),
	})
	m.Clips = chickenClips(m)
	return m
}

func chickenBodyMesh(coat, breast math3d.Vec3) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: -.164, rx: .061, ry: .073, y: .034, col: coat},
		zSection{z: -.09, rx: .133, ry: .121, col: coat},
		zSection{z: .043, rx: .149, ry: .139, col: breast},
		zSection{z: .14, rx: .109, ry: .115, y: .018, col: breast},
		zSection{z: .184, rx: .051, ry: .056, y: .036, col: breast})
	return m
}

func chickenNeckMesh(h float32, col math3d.Vec3) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5, section{-.035, .096, .094, -.025, col}, section{h * .51, .082, .083, .009, col}, section{h, .053, .053, .023, col})
	return m
}

func chickenHeadMesh(col math3d.Vec3) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// A vertical cheek facet between the two middle rings keeps both
	// the eye and blush flush, even when pecking. Its normal is at 45°.
	turned(m, 8, section{-.066, .044, .044, 0, col}, section{-.021, .078, .078, 0, col},
		section{.027, .078, .078, 0, col}, section{.066, .043, .043, 0, col})
	animalEyes(m, .052, .008, .052, .010, math.Pi/4, c(0xe98968))
	return m
}

func chickenBeakMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{},
		math3d.Vec3{Z: .07, Y: -.012},
		.04, 0, 4, colChickenBeak,
	)
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{Y: -.012},
		math3d.Vec3{Z: .05, Y: -.02},
		.03, 0, 3, colPigCoatDk,
	)
	return m
}

func chickenCombMesh(h float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	for i, z := range []float32{-.038, 0, .038} {
		rise := h
		if i != 1 {
			rise *= .69
		}
		mesh.AppendTaperedPrism(m, math3d.Vec3{Y: -.015, Z: z}, math3d.Vec3{Y: rise, Z: z - .018}, .031, .014, 3, colChickenRed)
	}
	return m
}

func chickenWattleMesh(h float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: -h, Z: .014}, .016, .023, 3, colChickenRedDk)
	return m
}

func chickenWingMesh(side float32, col math3d.Vec3) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 5, zSection{z: -.178, rx: .01, ry: .014, y: .018, col: colChickenTail},
		zSection{z: -.081, rx: .046, ry: .068, col: col},
		zSection{z: .014, rx: .053, ry: .084, col: col},
		zSection{z: .08, rx: .017, ry: .034, col: col})
	for i := range m.Vertices {
		m.Vertices[i].Pos.X += side * .012
	}
	return m
}

func chickenTailMesh(rooster bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Broad overlapping vanes share the animated tail pivot. The outside
	// pair splays sideways, leaving the central sickle visible in profile.
	for _, side := range []float32{-1, 0, 1} {
		u := side * side
		color := colChickenTail
		path := []math3d.Vec3{{Z: .032}, {X: side * .039, Y: .056, Z: -.052}, {X: side * .061, Y: .125 - u*.023, Z: -.109 + u*.016}}
		if rooster {
			color = c(0x306260)
			if side == 0 {
				color = c(0x153746)
			}
			path = []math3d.Vec3{{Z: .03}, {X: side * .043, Y: .124 - u*.045, Z: -.071}, {X: side * .068, Y: .193 - u*.055, Z: -.165 + u*.028}, {X: side * .085, Y: .096 - u*.068, Z: -.222 + u*.034}}
		}
		edge := func(i int) math3d.Vec3 {
			w := float32(.037)
			if i == len(path)-1 {
				w = .019
				if rooster {
					w = .004
				}
			}
			return math3d.Vec3{X: w, Y: -side * w * .56, Z: -side * w * .4}
		}
		for i, b := range path[1:] {
			a := path[i]
			l, r := a.Sub(edge(i)), a.Add(edge(i))
			p, q := b.Sub(edge(i+1)), b.Add(edge(i+1))
			// The preview draws both sides. Fold the vane along a raised
			// shaft instead of drawing coplanar front and back faces.
			n := r.Sub(l).Cross(p.Sub(l)).Norm()
			midA, midB := a.Add(math3d.Vec3{Z: .013}), b.Add(math3d.Vec3{Z: .013})
			mesh.AppendQuad(m, l, midA, midB, p, n.Add(math3d.Vec3{X: -.28}).Norm(), color)
			mesh.AppendQuad(m, midA, r, q, midB, n.Add(math3d.Vec3{X: .28}).Norm(), color)
		}
	}
	return m
}

func chickenLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 4,
		section{-.145, .015, .015, 0, colChickenBeak},
		section{-.022, .023, .023, 0, colChickenLeg},
	)
	// Two forward toes and a short rear toe.
	for _, toe := range []struct {
		x, z float32
	}{
		{.03, .07}, {-.03, .07},
	} {
		mesh.AppendTaperedPrism(m,
			math3d.Vec3{Y: -.145},
			math3d.Vec3{X: toe.x, Y: -.155, Z: toe.z},
			.013, .006, 3, colChickenBeak,
		)
	}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{Y: -.145},
		math3d.Vec3{Z: -.045, Y: -.155},
		.012, .006, 3, colChickenBeak,
	)
	return m
}
