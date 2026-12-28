// Package items holds procedural tool and item meshes used by gameplay
// asset slots and previews. It is pure CPU mesh construction: it depends on
// internal/mesh and math3d only, never on render, theme or NSGo runtime code.
// items.go keeps the 0.3.0 axe/log builders; tools.go holds the 24 frozen
// 0.3.1 tools (12 classes x crude/upgraded).
package items

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

func v(x, y, z float32) math3d.Vec3 { return math3d.Vec3{X: x, Y: y, Z: z} }

// Axe builds the crude axe asset (item-axe-crude). Local axes: +Y runs up the
// handle from the grip, +X points toward the blade cutting edge, +Z is the
// thin blade axis. The origin is the grip centre so a character hand mount can
// place it directly; the handle extends below and above the origin and the
// iron head sits near the top. Budget: <= 120 triangles.
func Axe() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	wood := mesh.HexLinear(0x8c5a32)
	darkWood := mesh.HexLinear(0x5a3b22)
	iron := mesh.HexLinear(0x555b63)
	edge := mesh.HexLinear(0x9aa1a8)

	// Slightly tapered wooden haft.
	mesh.AppendTaperedPrism(m, v(0, -0.24, 0), v(0, 0.44, 0), 0.022, 0.028, 6, wood)
	// Leather grip wrap around the origin.
	mesh.AppendCylinder(m, v(0, -0.10, 0), v(0, 0.04, 0), 0.030, 6, darkWood)
	// Forged eye/poll block that receives the haft.
	mesh.AppendBox(m, v(-0.045, 0.31, -0.032), v(0.060, 0.43, 0.032), iron)
	// Lashing collar just under the head.
	mesh.AppendCylinder(m, v(0, 0.392, 0), v(0, 0.430, 0), 0.034, 6, darkWood)
	// Wedge blade in the XY plane, thin along Z, wider at the cutting edge.
	mesh.AppendRoofPanel(m,
		v(0.052, 0.285, 0.016),
		v(0.205, 0.235, 0.016),
		v(0.205, 0.505, 0.016),
		v(0.052, 0.435, 0.016),
		0.032, iron)
	// Lighter cutting-edge strip.
	mesh.AppendBox(m, v(0.200, 0.230, -0.018), v(0.214, 0.510, 0.018), edge)
	return m
}

// Log builds the raw log item (item-log). Local axes: the log lies along X
// with its bark body from -0.42 to +0.42 m, end grain caps out to ±0.45 m, and
// it rests on the ground plane Y=0 (centreline at Y=radius). A small bark
// branch stub rises from the upper side for silhouette readability. Budget:
// <= 160 triangles.
func Log() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	bark := mesh.HexLinear(0x6f4a2f)
	barkDark := mesh.HexLinear(0x573923)
	endGrain := mesh.HexLinear(0xc79a62)

	const radius = float32(0.105)
	cy := radius
	// Bark body and two lighter end-grain caps. Cylinders overlap slightly at
	// the seams to avoid visible gaps on low-poly silhouettes.
	mesh.AppendCylinder(m, v(-0.42, cy, 0), v(0.42, cy, 0), radius, 8, bark)
	mesh.AppendCylinder(m, v(-0.45, cy, 0), v(-0.42, cy, 0), radius, 8, endGrain)
	mesh.AppendCylinder(m, v(0.42, cy, 0), v(0.45, cy, 0), radius, 8, endGrain)
	// Small branch stub / knot for a less perfect silhouette.
	mesh.AppendTaperedPrism(m,
		v(0.06, cy+0.075, 0.035),
		v(0.17, cy+0.155, 0.105),
		0.030, 0.017, 5, barkDark)
	return m
}
