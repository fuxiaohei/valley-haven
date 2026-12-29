package character

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// Prey actor part IDs. Rabbit/deer/boar reuse the shared body/head/ear/tail
// parts plus these single-piece legs and species details. Their rigs follow
// the same Model/Pose path as residents and livestock.
const (
	PartLegFL   animation.PartID = "leg_fl"
	PartLegFR   animation.PartID = "leg_fr"
	PartLegBL   animation.PartID = "leg_bl"
	PartLegBR   animation.PartID = "leg_br"
	PartAntlerL animation.PartID = "antler_l"
	PartAntlerR animation.PartID = "antler_r"
	PartTuskL   animation.PartID = "tusk_l"
	PartTuskR   animation.PartID = "tusk_r"
)

// Prey palette: the same warm low-poly family as residents and livestock,
// with cream bellies, dark hooves and soft cheek marks from animalEyes.
var (
	colRabbitCoat  = c(0xb78764)
	colRabbitDk    = c(0x8f654a)
	colRabbitBelly = c(0xf2e3cc)
	colRabbitInner = c(0xdca39a)
	colRabbitNose  = c(0xc47f7f)
	colRabbitTail  = c(0xf6efe2)
	colDeerCoat    = c(0xa96c40)
	colDeerDk      = c(0x7f4a2c)
	colDeerBelly   = c(0xead7b8)
	colDeerAntler  = c(0xdcc9a1)
	colDeerHoof    = c(0x3b2a20)
	colDeerSpot    = c(0xf4e8cf)
	colDeerNose    = c(0x4a3329)
	colDeerCheek   = c(0xe4b293)
	colBoarCoat    = c(0x5f4a3a)
	colBoarDk      = c(0x44342a)
	colBoarMane    = c(0x352922)
	colBoarSnout   = c(0xc18272)
	colBoarTusk    = c(0xeadfc4)
	colBoarHoof    = c(0x2a201a)
	colBoarCheek   = c(0xc68f7a)
)

// Prey returns the three 0.3.1 prey actors in ASSETS §4.7 order: rabbit,
// deer, boar. Each is a fresh Model with the canonical idle → startle → run
// clip order and no mounts.
func Prey() []*Model {
	return []*Model{rabbitModel(), deerModel(), boarModel()}
}

// PreyClipIDs returns the canonical prey clip order used by the embedded
// actor descriptions in the Nodes state assets.
func PreyClipIDs() []animation.ClipID {
	return []animation.ClipID{ClipIdle, ClipStartle, ClipRun}
}

// Rabbit: shoulder about 0.22 m, body about 0.45 m. Nine parts, 276 tris.
// Long upright ears, a round rump and elongated hind feet give the silhouette.
func rabbitModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .155, 0), Mesh: rabbitBodyMesh()},
		{ID: PartHead, Parent: PartBody, Slot: SlotHead, Rest: rest(0, .045, .185), Mesh: rabbitHeadMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.040, .075, -.012), Mesh: rabbitEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.040, .075, -.012), Mesh: rabbitEarMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .015, -.185), Mesh: rabbitTailMesh()},
		{ID: PartLegFL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.075, -.075, .10), Mesh: rabbitFrontLegMesh()},
		{ID: PartLegFR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.075, -.075, .10), Mesh: rabbitFrontLegMesh()},
		{ID: PartLegBL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.088, -.060, -.105), Mesh: rabbitHindLegMesh()},
		{ID: PartLegBR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.088, -.060, -.105), Mesh: rabbitHindLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "resource-game-rabbit",
		NameKey:      "preview.asset.resource-game-rabbit",
		PreviewGroup: "game",
		Parts:        parts,
		ClipOrder:    PreyClipIDs(),
	})
	m.Clips = preyClips(m, preyMotion{
		idleDuration: 2.2, startleDuration: .6, runDuration: .6, runSpeed: 3.20,
		idleBreath: .006, earFlick: .26, startleCrouch: .038, startleLeap: .075,
		runBounce: .050, runStride: .62, hop: true,
	})
	return m
}

func rabbitBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 6,
		zSection{z: -.185, rx: .060, ry: .065, y: .006, col: colRabbitDk},
		zSection{z: -.085, rx: .105, ry: .100, col: colRabbitCoat},
		zSection{z: .055, rx: .115, ry: .104, y: -.004, col: colRabbitCoat},
		zSection{z: .165, rx: .085, ry: .084, col: colRabbitCoat},
	)
	animalBlob(m, math3d.Vec3{Y: -.092, Z: .020}, .078, .030, .110, 4, colRabbitBelly, colRabbitBelly)
	return m
}

func rabbitHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 6,
		zSection{z: -.055, rx: .052, ry: .056, y: .002, col: colRabbitCoat},
		zSection{z: -.010, rx: .075, ry: .079, y: .006, col: colRabbitCoat},
		zSection{z: .055, rx: .082, ry: .080, col: colRabbitCoat},
		zSection{z: .105, rx: .052, ry: .052, y: -.008, col: colRabbitCoat},
	)
	animalEyes(m, .066, .014, .045, .011, .95, c(0xe6ad97))
	mesh.AppendBox(m, math3d.Vec3{X: -.018, Y: -.018, Z: .100}, math3d.Vec3{X: .018, Y: .004, Z: .117}, colRabbitNose)
	return m
}

func rabbitEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{}, math3d.Vec3{X: .045}, math3d.Vec3{X: .040, Y: .175, Z: -.035}, math3d.Vec3{X: -.010, Y: .155, Z: -.020},
		.012, colRabbitCoat)
	animalLeaf(m, side,
		math3d.Vec3{X: .012, Y: .015, Z: .008}, math3d.Vec3{X: .036, Y: .015, Z: .008},
		math3d.Vec3{X: .031, Y: .150, Z: -.026}, math3d.Vec3{X: .003, Y: .135, Z: -.014},
		0, colRabbitInner)
	return m
}

func rabbitTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalBlob(m, math3d.Vec3{Y: .012, Z: -.018}, .046, .044, .042, 3, colRabbitTail, colRabbitBelly)
	return m
}

func rabbitFrontLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: -.080, Z: .012}, .032, .022, 3, colRabbitCoat)
	return m
}

func rabbitHindLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: -.060}, .050, .034, 3, colRabbitCoat)
	mesh.AppendTaperedPrism(m, math3d.Vec3{Y: -.060}, math3d.Vec3{Y: -.102, Z: .030}, .028, .020, 3, colRabbitBelly)
	return m
}

// Deer: shoulder about 0.95 m, body about 1.55 m. Twelve parts; long thin
// legs, cream rump and flank spots, upright ears and forked antlers.
func deerModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .78, 0), Mesh: deerBodyMesh()},
		{ID: PartNeck, Parent: PartBody, Slot: SlotTorso, Rest: rest(0, .18, .50), Mesh: deerNeckMesh()},
		{ID: PartHead, Parent: PartNeck, Slot: SlotHead, Rest: rest(0, .17, .20), Mesh: deerHeadMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.075, .065, -.02), Mesh: deerEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.075, .065, -.02), Mesh: deerEarMesh(1)},
		{ID: PartAntlerL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.060, .140, -.02), Mesh: deerAntlerMesh(-1)},
		{ID: PartAntlerR, Parent: PartHead, Slot: SlotOther, Rest: rest(.060, .140, -.02), Mesh: deerAntlerMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .06, -.70), Mesh: deerTailMesh()},
		{ID: PartLegFL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.150, -.20, .40), Mesh: deerLegMesh()},
		{ID: PartLegFR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.150, -.20, .40), Mesh: deerLegMesh()},
		{ID: PartLegBL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.170, -.20, -.45), Mesh: deerLegMesh()},
		{ID: PartLegBR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.170, -.20, -.45), Mesh: deerLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "resource-game-deer",
		NameKey:      "preview.asset.resource-game-deer",
		PreviewGroup: "game",
		Parts:        parts,
		ClipOrder:    PreyClipIDs(),
	})
	m.Clips = preyClips(m, preyMotion{
		idleDuration: 2.4, startleDuration: .7, runDuration: .65, runSpeed: 2.80,
		idleBreath: .012, earFlick: .20, startleCrouch: .055, startleLeap: .085,
		runBounce: .034, runStride: .42, hop: false,
	})
	return m
}

func deerBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 8,
		zSection{z: -.70, rx: .095, ry: .110, y: .018, col: colDeerDk},
		zSection{z: -.56, rx: .180, ry: .195, col: colDeerCoat},
		zSection{z: -.20, rx: .225, ry: .235, col: colDeerCoat},
		zSection{z: .18, rx: .215, ry: .225, col: colDeerCoat},
		zSection{z: .44, rx: .170, ry: .185, col: colDeerCoat},
		zSection{z: .58, rx: .100, ry: .120, y: .010, col: colDeerDk},
	)
	// Cream rump mirror plus three flank spots keep the deer readable at the
	// small preview scale without adding decal geometry.
	animalBlob(m, math3d.Vec3{Y: .010, Z: -.675}, .072, .090, .055, 5, colDeerBelly, colDeerSpot)
	animalBlob(m, math3d.Vec3{X: -.205, Y: .060, Z: -.30}, .036, .036, .048, 4, colDeerSpot, colDeerSpot)
	animalBlob(m, math3d.Vec3{X: .205, Y: .015, Z: -.08}, .036, .036, .044, 4, colDeerSpot, colDeerSpot)
	animalBlob(m, math3d.Vec3{X: -.170, Y: .110, Z: .16}, .030, .030, .040, 4, colDeerSpot, colDeerSpot)
	return m
}

func deerNeckMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: -.06, rx: .105, ry: .120, y: -.030, col: colDeerCoat},
		zSection{z: .04, rx: .095, ry: .150, y: .020, col: colDeerCoat},
		zSection{z: .14, rx: .075, ry: .110, y: .080, col: colDeerCoat},
		zSection{z: .22, rx: .055, ry: .070, y: .140, col: colDeerCoat},
	)
	return m
}

func deerHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: -.090, rx: .060, ry: .070, y: .010, col: colDeerCoat},
		zSection{z: -.010, rx: .085, ry: .095, col: colDeerCoat},
		zSection{z: .070, rx: .080, ry: .085, y: -.005, col: colDeerCoat},
		zSection{z: .150, rx: .052, ry: .058, y: -.022, col: colDeerCoat},
		zSection{z: .210, rx: .026, ry: .030, y: -.036, col: colDeerDk},
	)
	animalEyes(m, .077, .010, .055, .011, 1.0, colDeerCheek)
	animalBlob(m, math3d.Vec3{Y: -.030, Z: .215}, .020, .015, .018, 4, colDeerNose, c(0x2e2019))
	return m
}

func deerEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{Y: .020}, math3d.Vec3{X: .070, Y: -.020},
		math3d.Vec3{X: .190, Y: .060, Z: -.030}, math3d.Vec3{X: .080, Y: .130, Z: -.020},
		.018, colDeerCoat)
	animalLeaf(m, side,
		math3d.Vec3{X: .025, Y: .025, Z: .012}, math3d.Vec3{X: .070, Y: .000, Z: .012},
		math3d.Vec3{X: .155, Y: .060, Z: -.020}, math3d.Vec3{X: .080, Y: .105, Z: -.010},
		.005, colDeerCheek)
	return m
}

func deerAntlerMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	a := math3d.Vec3{X: side * .020}
	b := math3d.Vec3{X: side * .100, Y: .200, Z: -.040}
	c := math3d.Vec3{X: side * .160, Y: .330, Z: -.080}
	mesh.AppendTaperedPrism(m, a, b, .022, .016, 4, colDeerAntler)
	mesh.AppendTaperedPrism(m, b, c, .016, .007, 4, colDeerAntler)
	mesh.AppendTaperedPrism(m, b, math3d.Vec3{X: side * .030, Y: .300, Z: -.020}, .014, .005, 4, colDeerAntler)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: side * .130, Y: .260, Z: -.050}, math3d.Vec3{X: side * .240, Y: .330, Z: -.010}, .012, .005, 4, colDeerAntler)
	return m
}

func deerTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalBlob(m, math3d.Vec3{Y: .020, Z: -.025}, .055, .065, .050, 4, colDeerBelly, colDeerSpot)
	return m
}

func deerLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: -.52}, .052, .028, 4, colDeerCoat)
	mesh.AppendTaperedPrism(m, math3d.Vec3{Y: -.52}, math3d.Vec3{Y: -.58, Z: .020}, .030, .036, 4, colDeerHoof)
	return m
}

// Boar: shoulder about 0.70 m, body about 1.25 m. Fourteen parts; a barrel
// body with a dark bristle ridge, broad head, snout, upward tusks and short
// sturdy legs.
func boarModel() *Model {
	rest := restTransform
	parts := []Part{
		{ID: PartBody, Slot: SlotBody, Rest: rest(0, .50, 0), Mesh: boarBodyMesh()},
		{ID: PartHead, Parent: PartBody, Slot: SlotHead, Rest: rest(0, .0, .48), Mesh: boarHeadMesh()},
		{ID: PartSnout, Parent: PartHead, Slot: SlotOther, Rest: rest(0, -.025, .15), Mesh: boarSnoutMesh()},
		{ID: PartEarL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.105, .100, -.01), Mesh: boarEarMesh(-1)},
		{ID: PartEarR, Parent: PartHead, Slot: SlotOther, Rest: rest(.105, .100, -.01), Mesh: boarEarMesh(1)},
		{ID: PartTuskL, Parent: PartHead, Slot: SlotOther, Rest: rest(-.060, -.050, .10), Mesh: boarTuskMesh(-1)},
		{ID: PartTuskR, Parent: PartHead, Slot: SlotOther, Rest: rest(.060, -.050, .10), Mesh: boarTuskMesh(1)},
		{ID: PartTail, Parent: PartBody, Slot: SlotOther, Rest: rest(0, .08, -.56), Mesh: boarTailMesh()},
		{ID: PartLegFL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.150, -.14, .30), Mesh: boarLegMesh()},
		{ID: PartLegFR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.150, -.14, .30), Mesh: boarLegMesh()},
		{ID: PartLegBL, Parent: PartBody, Slot: SlotLeg, Rest: rest(-.170, -.14, -.32), Mesh: boarLegMesh()},
		{ID: PartLegBR, Parent: PartBody, Slot: SlotLeg, Rest: rest(.170, -.14, -.32), Mesh: boarLegMesh()},
	}
	m := NewLivestock(LivestockRig{
		ID:           "resource-game-boar",
		NameKey:      "preview.asset.resource-game-boar",
		PreviewGroup: "game",
		Parts:        parts,
		ClipOrder:    PreyClipIDs(),
	})
	m.Clips = preyClips(m, preyMotion{
		idleDuration: 2.3, startleDuration: .6, runDuration: .6, runSpeed: 2.40,
		idleBreath: .010, earFlick: .14, startleCrouch: .040, startleLeap: .045,
		runBounce: .025, runStride: .34, hop: false,
	})
	return m
}

func boarBodyMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 8,
		zSection{z: -.56, rx: .085, ry: .100, y: .010, col: colBoarDk},
		zSection{z: -.42, rx: .170, ry: .175, col: colBoarCoat},
		zSection{z: -.08, rx: .225, ry: .215, col: colBoarCoat},
		zSection{z: .24, rx: .235, ry: .225, col: colBoarCoat},
		zSection{z: .42, rx: .190, ry: .190, col: colBoarCoat},
		zSection{z: .52, rx: .125, ry: .140, col: colBoarDk},
	)
	// Shaggy dark ridge along the spine and a heavier neck ruff.
	animalBlob(m, math3d.Vec3{Y: .215, Z: .20}, .050, .055, .160, 4, colBoarMane, colBoarDk)
	animalBlob(m, math3d.Vec3{Y: .225, Z: -.10}, .060, .060, .180, 4, colBoarMane, colBoarDk)
	animalBlob(m, math3d.Vec3{Y: .200, Z: -.36}, .045, .050, .120, 4, colBoarMane, colBoarDk)
	animalBlob(m, math3d.Vec3{Y: -.050, Z: .46}, .110, .160, .090, 5, colBoarDk, colBoarMane)
	return m
}

func boarHeadMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 7,
		zSection{z: -.100, rx: .095, ry: .130, y: .020, col: colBoarDk},
		zSection{z: -.020, rx: .145, ry: .155, col: colBoarCoat},
		zSection{z: .070, rx: .125, ry: .135, y: -.010, col: colBoarCoat},
		zSection{z: .150, rx: .085, ry: .100, y: -.025, col: colBoarCoat},
	)
	animalEyes(m, .118, .020, .060, .013, 1.05, colBoarCheek)
	return m
}

func boarSnoutMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turnedZ(m, 6,
		zSection{z: 0, rx: .060, ry: .050, col: colBoarSnout},
		zSection{z: .055, rx: .057, ry: .046, col: colBoarSnout},
		zSection{z: .110, rx: .052, ry: .042, col: colBoarSnout},
	)
	for _, side := range []float32{-1, 1} {
		animalBlob(m, math3d.Vec3{X: side * .022, Y: .002, Z: .112}, .014, .018, .008, 4, c(0x5a3a32), c(0x4a2e28))
	}
	return m
}

func boarEarMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalLeaf(m, side,
		math3d.Vec3{Y: .015}, math3d.Vec3{X: .060, Y: -.010},
		math3d.Vec3{X: .100, Y: .120, Z: -.020}, math3d.Vec3{X: .030, Y: .130, Z: -.010},
		.016, colBoarDk)
	animalLeaf(m, side,
		math3d.Vec3{X: .020, Y: .030, Z: .006}, math3d.Vec3{X: .055, Y: .020, Z: .006},
		math3d.Vec3{X: .080, Y: .100, Z: -.014}, math3d.Vec3{X: .035, Y: .105, Z: -.006},
		0, colBoarCheek)
	return m
}

func boarTuskMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	a := math3d.Vec3{}
	b := math3d.Vec3{X: side * .035, Y: .060, Z: .020}
	c := math3d.Vec3{X: side * .065, Y: .130, Z: .050}
	mesh.AppendTaperedPrism(m, a, b, .022, .016, 3, colBoarTusk)
	mesh.AppendTaperedPrism(m, b, c, .016, .003, 3, colBoarTusk)
	return m
}

func boarTailMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	animalBlob(m, math3d.Vec3{Y: .020, Z: -.020}, .035, .040, .040, 4, colBoarDk, colBoarMane)
	return m
}

func boarLegMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: -.30}, .062, .045, 4, colBoarCoat)
	mesh.AppendTaperedPrism(m, math3d.Vec3{Y: -.30}, math3d.Vec3{Y: -.36, Z: .015}, .047, .055, 4, colBoarHoof)
	return m
}
