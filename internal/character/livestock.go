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
	colCowCoat      = c(0x9a5b3f)
	colCowCoatDk    = c(0x6b3b28)
	colCowCream     = c(0xf0dcc0)
	colCowMuzzle    = c(0xd8a18c)
	colCowNose      = c(0x8f5a52)
	colCowHorn      = c(0xe6d5b1)
	colCowHoof      = c(0x3b2a20)
	colCowUdder     = c(0xe9b7a4)
	colSheepWool    = c(0xf2e8d2)
	colSheepWoolDk  = c(0xd5c5a5)
	colSheepFace    = c(0x6b4a38)
	colSheepHoof    = c(0x34261d)
	colSheepHorn    = c(0xc8af84)
	colPigCoat      = c(0xe6a28b)
	colPigCoatDk    = c(0xc47f6b)
	colPigSnout     = c(0xd98f7d)
	colPigHoof      = c(0x4a3328)
	colChickenBody  = c(0xf4e4c4)
	colChickenDk    = c(0xc9966a)
	colChickenTail  = c(0x9d6a45)
	colChickenRed   = c(0xc93a2c)
	colChickenRedDk = c(0x9e2b22)
	colChickenBeak  = c(0xe9b04a)
	colChickenLeg   = c(0xd79a4a)
	colChickenEye   = c(0x2e2119)
)

// zSection is one elliptical cross-section along the front/back axis. Used by
// turnedZ for animals whose bodies run along Z instead of the resident's
// upright Y axis.
type zSection struct {
	z, rx, ry, y float32
	col          math3d.Vec3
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
				return math3d.Vec3{
					X: s.rx * float32(math.Sin(angle)),
					Y: s.y + s.ry*float32(math.Cos(angle)),
					Z: s.z,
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
	turned(m, sides,
		section{center.Y - ry, rx * .55, rz * .55, center.Z, shade},
		section{center.Y, rx, rz, center.Z, col},
		section{center.Y + ry, rx * .55, rz * .55, center.Z, col},
	)
}

// Livestock returns the four required 0.3.1 livestock models in ASSETS §4.4
// order: cow, sheep, pig, chicken. Every model is freshly built so callers
// own their part/clip slices.
func Livestock() []*Model {
	return []*Model{cowModel(), sheepModel(), pigModel(), chickenModel()}
}

// ---------------------------------------------------------------------------
// Cow: shoulder ~1.35 m, body ~2.1 m. Eighteen parts and 6 clips.

func cowModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, 1.00, 0), Mesh: cowBodyMesh()},
		{ID: PartNeck, Parent: PartBody, Slot: SlotTorso, Rest: rest(0, .15, .56), Mesh: cowNeckMesh()},
		{ID: PartHead, Parent: PartNeck, Slot: SlotHead, Rest: rest(0, .12, .26), Mesh: cowHeadMesh()},
		{ID: PartMuzzle, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.05, .31), Mesh: cowMuzzleMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.15, .10, .01), Mesh: cowEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.15, .10, .01), Mesh: cowEarMesh(1)},
		{ID: PartHornL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.10, .15, .02), Mesh: cowHornMesh(-1)},
		{ID: PartHornR, Parent: PartHead, Slot: SlotOther, Rest: rest(.10, .15, .02), Mesh: cowHornMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .28, -.84), Mesh: cowTailMesh()},
		{ID: PartUdder, Parent: PartBody, Slot: SlotOther, Rest: rest(0, -.35, -.30), Mesh: cowUdderMesh()},
		{ID: PartLegFLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.24, -.34, .46), Mesh: cowUpperLegMesh()},
		{ID: PartLegFLLower, Parent: PartLegFLUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: cowLowerLegMesh()},
		{ID: PartLegFRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.24, -.34, .46), Mesh: cowUpperLegMesh()},
		{ID: PartLegFRLower, Parent: PartLegFRUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: cowLowerLegMesh()},
		{ID: PartLegBLUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.26, -.34, -.50), Mesh: cowUpperLegMesh()},
		{ID: PartLegBLLower, Parent: PartLegBLUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: cowLowerLegMesh()},
		{ID: PartLegBRUpper, Parent: PartBody, Slot: SlotLeg, Rest: rest(.26, -.34, -.50), Mesh: cowUpperLegMesh()},
		{ID: PartLegBRLower, Parent: PartLegBRUpper, Slot: SlotLeg, Rest: rest(0, -.34, 0), Mesh: cowLowerLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "animal-cow",
		NameKey:      "preview.asset.animal-cow",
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

func cowBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// A belted coat: the four middle sections are cream, rump and shoulders
	// dark rust. The section color paints the segment toward +Z.
	turnedZ(m, 9,
		zSection{z: -.84, rx: .17, ry: .21, y: -.02, col: colCowCoatDk},
		zSection{z: -.68, rx: .30, ry: .35, col: colCowCoat},
		zSection{z: -.36, rx: .365, ry: .385, col: colCowCoat},
		zSection{z: -.16, rx: .375, ry: .395, col: colCowCream},
		zSection{z: .20, rx: .37, ry: .395, col: colCowCream},
		zSection{z: .42, rx: .325, ry: .36, y: .015, col: colCowCoat},
		zSection{z: .58, rx: .23, ry: .27, y: .035, col: colCowCoat},
	)
	return m
}

func cowNeckMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: 0, rx: .21, ry: .27, col: colCowCoatDk},
		zSection{z: .12, rx: .20, ry: .255, y: .035, col: colCowCoat},
		zSection{z: .26, rx: .155, ry: .205, y: .075, col: colCowCoat},
	)
	return m
}

func cowHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 8,
		zSection{z: -.10, rx: .14, ry: .17, y: .02, col: colCowCoatDk},
		zSection{z: -.01, rx: .17, ry: .20, y: .01, col: colCowCoat},
		zSection{z: .13, rx: .165, ry: .19, col: colCowCoat},
		zSection{z: .26, rx: .135, ry: .155, y: -.025, col: colCowCoat},
		zSection{z: .32, rx: .10, ry: .11, y: -.04, col: colCowCream},
	)
	// Cream blaze down the forehead, dark eyes and a small brow highlight.
	mesh.AppendBox(m, math3d.Vec3{X: -.035, Y: .075, Z: .255}, math3d.Vec3{X: .035, Y: .205, Z: .315}, colCowCream)
	for _, side := range []float32{-1, 1} {
		mesh.AppendBox(m, math3d.Vec3{X: side * .115, Y: .055, Z: .09}, math3d.Vec3{X: side * .175, Y: .115, Z: .155}, colCowHoof)
		mesh.AppendBox(m, math3d.Vec3{X: side * .125, Y: .095, Z: .15}, math3d.Vec3{X: side * .162, Y: .12, Z: .158}, colCowCream)
	}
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
		mesh.AppendBox(m, math3d.Vec3{X: side * .075, Y: -.035, Z: .187}, math3d.Vec3{X: side * .025, Y: .01, Z: .20}, colCowHoof)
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

func cowEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{X: 0, Y: .045, Z: 0},
		math3d.Vec3{X: .11, Y: -.10, Z: 0},
		math3d.Vec3{X: .29, Y: -.03, Z: 0},
		math3d.Vec3{X: .11, Y: .11, Z: 0},
		.025, colCowCoat,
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

func cowTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{},
		math3d.Vec3{Y: -.50, Z: -.20},
		.045, .022, 4, colCowCoatDk,
	)
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{Y: -.47, Z: -.19},
		math3d.Vec3{Y: -.68, Z: -.27},
		.055, 0, 5, colCowCoatDk,
	)
	return m
}

func cowUpperLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{.06, .10, .115, 0, colCowCoat},
		section{-.10, .11, .125, 0, colCowCoat},
		section{-.34, .075, .09, 0, colCowCoatDk},
	)
	return m
}

func cowLowerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{.04, .078, .09, 0, colCowCoatDk},
		section{-.20, .06, .07, 0, colCowCoatDk},
		section{-.28, .068, .076, 0, colCowHoof},
		section{-.32, .082, .09, 0, colCowHoof},
	)
	return m
}

func cowUdderMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{.04, .10, .11, 0, colCowUdder},
		section{-.07, .125, .14, 0, colCowUdder},
		section{-.16, .09, .10, 0, colCowMuzzle},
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
	// Fluffy locks break up the barrel silhouette: top back, flanks and rump.
	animalBlob(m, math3d.Vec3{X: -.06, Y: .24, Z: -.17}, .13, .08, .14, 5, colSheepWool, colSheepWoolDk)
	animalBlob(m, math3d.Vec3{X: .10, Y: .24, Z: .03}, .12, .075, .13, 5, colSheepWool, colSheepWoolDk)
	animalBlob(m, math3d.Vec3{X: -.14, Y: .10, Z: .10}, .085, .11, .11, 5, colSheepWool, colSheepWoolDk)
	animalBlob(m, math3d.Vec3{X: .13, Y: .12, Z: -.20}, .09, .10, .12, 5, colSheepWool, colSheepWoolDk)
	animalBlob(m, math3d.Vec3{X: 0, Y: .10, Z: -.33}, .12, .11, .10, 5, colSheepWool, colSheepWoolDk)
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
	// Nose and eyes.
	mesh.AppendBox(m, math3d.Vec3{X: -.05, Y: -.075, Z: .155}, math3d.Vec3{X: .05, Y: -.035, Z: .20}, colSheepHoof)
	for _, side := range []float32{-1, 1} {
		mesh.AppendBox(m, math3d.Vec3{X: side * .075, Y: .025, Z: .06}, math3d.Vec3{X: side * .125, Y: .07, Z: .115}, colSheepHoof)
	}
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
		mesh.AppendTaperedPrism(m, pts[i], pts[i+1], radii[i], radii[i+1], 4, colSheepHorn)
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
		section{.05, .075, .085, 0, colSheepWool},
		section{-.07, .07, .08, 0, colSheepWoolDk},
		section{-.18, .05, .055, 0, colSheepFace},
	)
	return m
}

func sheepLowerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{.03, .052, .06, 0, colSheepFace},
		section{-.14, .04, .045, 0, colSheepFace},
		section{-.20, .046, .052, 0, colSheepHoof},
		section{-.24, .06, .065, 0, colSheepHoof},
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
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.13, .15, .02), Mesh: pigEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.13, .15, .02), Mesh: pigEarMesh(1)},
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
		zSection{z: -.34, rx: .24, ry: .21, col: colPigCoat},
		zSection{z: -.06, rx: .275, ry: .235, col: colPigCoat},
		zSection{z: .16, rx: .255, ry: .225, col: colPigCoat},
		zSection{z: .30, rx: .20, ry: .19, y: .01, col: colPigCoat},
		zSection{z: .38, rx: .135, ry: .145, y: .02, col: colPigCoatDk},
	)
	// A darker ridge along the spine and a pale belly help the barrel read.
	animalBlob(m, math3d.Vec3{X: 0, Y: .22, Z: -.05}, .11, .035, .21, 5, colPigCoatDk, colPigCoatDk)
	animalBlob(m, math3d.Vec3{X: 0, Y: -.19, Z: .02}, .17, .06, .22, 6, colPigCoat, colPigCoatDk)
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
	// Cheeks, eyes and forehead crease.
	for _, side := range []float32{-1, 1} {
		mesh.AppendBox(m, math3d.Vec3{X: side * .125, Y: .035, Z: .07}, math3d.Vec3{X: side * .178, Y: .085, Z: .125}, colCowHoof)
		mesh.AppendBox(m, math3d.Vec3{X: side * .14, Y: .04, Z: .05}, math3d.Vec3{X: side * .18, Y: .10, Z: .11}, colPigCoatDk)
	}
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
		mesh.AppendBox(m, math3d.Vec3{X: side * .055, Y: -.03, Z: .088}, math3d.Vec3{X: side * .015, Y: .015, Z: .10}, colCowHoof)
	}
	return m
}

func pigEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{X: 0, Y: -.02, Z: 0},
		math3d.Vec3{X: .10, Y: -.02, Z: .03},
		math3d.Vec3{X: .16, Y: .15, Z: .02},
		math3d.Vec3{X: .02, Y: .10, Z: 0},
		.025, colPigCoatDk,
	)
	animalLeaf(m, side,
		math3d.Vec3{X: .025, Y: .005, Z: .022},
		math3d.Vec3{X: .085, Y: .005, Z: .042},
		math3d.Vec3{X: .125, Y: .11, Z: .032},
		math3d.Vec3{X: .035, Y: .075, Z: .018},
		.012, colPigSnout,
	)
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
		section{.04, .085, .09, 0, colPigCoat},
		section{-.06, .075, .085, 0, colPigCoat},
		section{-.12, .06, .068, 0, colPigCoatDk},
	)
	return m
}

func pigLowerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{.03, .06, .068, 0, colPigCoatDk},
		section{-.10, .048, .055, 0, colPigCoatDk},
		section{-.15, .052, .06, 0, colPigHoof},
		section{-.19, .07, .078, 0, colPigHoof},
	)
	return m
}

// ---------------------------------------------------------------------------
// Chicken: ~0.42 m tall, ~0.48 m long. Eleven parts and 5 clips.

func chickenModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .20, 0), Mesh: chickenBodyMesh()},
		{ID: PartNeck, Parent: PartBody, Slot: SlotTorso, Rest: rest(0, .05, .12), Mesh: chickenNeckMesh()},
		{ID: PartHead, Parent: PartNeck, Slot: SlotHead, Rest: rest(0, .06, .01), Mesh: chickenHeadMesh()},
		{ID: PartBeak, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.005, .055), Mesh: chickenBeakMesh()},
		{ID: PartComb, Parent: PartHead, Slot: SlotOther, Rest: rest(0, .055, .0), Mesh: chickenCombMesh()},
		{ID: PartWattle, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.065, .045), Mesh: chickenWattleMesh()},
		{ID: PartWingL, Parent: PartBody, Slot: SlotArm, Rest: rest(-.13, .055, .02), Mesh: chickenWingMesh(-1)},
		{ID: PartWingR, Parent: PartBody, Slot: SlotArm, Rest: rest(.13, .055, .02), Mesh: chickenWingMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .075, -.13), Mesh: chickenTailMesh()},
		{ID: PartLegL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.055, -.045, .02), Mesh: chickenLegMesh()},
		{ID: PartLegR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.055, -.045, .02), Mesh: chickenLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "animal-chicken",
		NameKey:      "preview.asset.animal-chicken",
		PreviewGroup: "livestock",
		Parts:        parts,
		ClipOrder:    PoultryClipIDs(),
	})
	m.Clips = chickenClips(m)
	return m
}

func chickenBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: -.15, rx: .07, ry: .08, y: .01, col: colChickenDk},
		zSection{z: -.08, rx: .12, ry: .12, y: .01, col: colChickenBody},
		zSection{z: .06, rx: .135, ry: .13, col: colChickenBody},
		zSection{z: .175, rx: .075, ry: .085, y: .025, col: colChickenDk},
	)
	// Breast and wing-cover feathers.
	animalBlob(m, math3d.Vec3{X: 0, Y: .10, Z: .09}, .09, .05, .08, 5, colChickenBody, colChickenDk)
	return m
}

func chickenNeckMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.02, .055, .06, 0, colChickenDk},
		section{.04, .048, .05, 0, colChickenBody},
		section{.08, .045, .047, 0, colChickenBody},
	)
	return m
}

func chickenHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.055, .045, .045, .005, colChickenBody},
		section{-.005, .065, .06, .01, colChickenBody},
		section{.045, .055, .05, 0, colChickenDk},
	)
	for _, side := range []float32{-1, 1} {
		// Small rounded eyes sit half-embedded in the head facets. A flat
		// patch leaves the skull at close preview range; a box reads as a
		// dark bar across the narrow head.
		animalBlob(m, math3d.Vec3{X: side * .052, Y: .02, Z: .045}, .014, .016, .014, 4, colChickenEye, colChickenEye)
	}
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
		math3d.Vec3{Y: -.02},
		math3d.Vec3{Z: .05, Y: -.032},
		.03, 0, 3, colPigCoatDk,
	)
	return m
}

func chickenCombMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	for i, z := range []float32{-.04, .01, .05} {
		h := float32(.032)
		if i == 1 {
			h = .05
		}
		if i == 0 || i == 2 {
			h = .026
		}
		mesh.AppendTaperedPrism(m,
			math3d.Vec3{Z: z, Y: -.015},
			math3d.Vec3{Z: z + .006, Y: h},
			.022, .008, 4, colChickenRed,
		)
	}
	return m
}

func chickenWattleMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m,
		math3d.Vec3{},
		math3d.Vec3{Y: -.075, Z: .012},
		.028, .018, 4, colChickenRedDk,
	)
	return m
}

func chickenWingMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Folded wing along the flank: shoulder at the pivot, feathers trailing
	// back and down. Flipping the side mirrors the panel and restores winding.
	animalLeaf(m, side,
		math3d.Vec3{X: 0, Y: .055, Z: .025},
		math3d.Vec3{X: .035, Y: -.075, Z: .02},
		math3d.Vec3{X: .035, Y: -.075, Z: -.15},
		math3d.Vec3{X: 0, Y: .02, Z: -.11},
		.028, colChickenDk,
	)
	return m
}

func chickenTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Three long tail feathers fan up and back from the rump.
	feathers := []struct {
		x, y, z float32
		col     math3d.Vec3
	}{
		{-.07, .12, -.10, colChickenTail},
		{0, .16, -.11, colChickenDk},
		{.07, .11, -.10, colChickenTail},
	}
	for _, f := range feathers {
		animalLeaf(m, 1,
			math3d.Vec3{X: 0, Y: .01, Z: .02},
			math3d.Vec3{X: -.02, Y: .0, Z: -.03},
			math3d.Vec3{X: f.x, Y: f.y, Z: f.z},
			math3d.Vec3{X: .02, Y: .022, Z: -.04},
			.018, f.col,
		)
	}
	return m
}

func chickenLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{.02, .038, .04, 0, colChickenDk},
		section{-.05, .022, .022, 0, colChickenLeg},
		section{-.145, .018, .018, 0, colChickenBeak},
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
