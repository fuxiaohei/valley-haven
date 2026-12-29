package items

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// 0.3.1 step 11 prey habitat props. Each is a small ground dressing (≤40
// triangles) shown with the reused Natural grass tuft under the embedded
// rabbit/deer/boar actor. They stay visible while the actor is hidden in the
// depleted state, so an empty habitat still reads as the same spot.

var colBurrowMouth = mesh.HexLinear(0x241a14)

// RabbitHabitat builds a low earthen burrow with a dark mouth and two grass
// blades, placed behind the rabbit at the preview origin. Budget: <= 40
// triangles.
func RabbitHabitat() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, math3d.Vec3{Y: .030, Z: -.20}, .22, .055, .17, 5, colNodeSoil)
	appendGem(m, math3d.Vec3{Y: .040, Z: -.085}, .070, .045, .030, 4, colBurrowMouth)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: .21, Z: -.28}, math3d.Vec3{X: .25, Y: .15, Z: -.31}, .020, 0, 3, colNodeHerb)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: -.19, Z: -.30}, math3d.Vec3{X: -.22, Y: .12, Z: -.33}, .018, 0, 3, colNodeHerbDark)
	return m
}

// DeerHabitat builds a mossy bedding patch with three tall reeds and one
// low stone. Budget: <= 40 triangles.
func DeerHabitat() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendFlatDisc(m, math3d.Vec3{Y: .004, Z: -.15}, .55, 7, mesh.HexLinear(0x4f5d36), true)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: -.32, Z: -.35}, math3d.Vec3{X: -.36, Y: .42, Z: -.38}, .022, 0, 3, colNodeHerb)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: -.26, Z: -.30}, math3d.Vec3{X: -.25, Y: .30, Z: -.34}, .018, 0, 3, colNodeHerbLight)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: .30, Z: -.40}, math3d.Vec3{X: .34, Y: .34, Z: -.44}, .020, 0, 3, colNodeHerbDark)
	appendGem(m, math3d.Vec3{X: .22, Y: .030, Z: -.22}, .090, .040, .070, 4, colNodeStone)
	return m
}

// BoarHabitat builds a dark mud wallow with two reeds and a small stone,
// placed under and behind the boar. Budget: <= 40 triangles.
func BoarHabitat() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendFlatDisc(m, math3d.Vec3{Y: .004, Z: -.10}, .50, 7, mesh.HexLinear(0x4a392b), true)
	appendGem(m, math3d.Vec3{X: -.28, Y: .030, Z: -.32}, .100, .040, .080, 4, colNodeStoneDark)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: .28, Z: -.34}, math3d.Vec3{X: .32, Y: .34, Z: -.37}, .020, 0, 3, colNodeHerbDark)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: .22, Z: -.28}, math3d.Vec3{X: .24, Y: .24, Z: -.32}, .017, 0, 3, colNodeHerb)
	return m
}
