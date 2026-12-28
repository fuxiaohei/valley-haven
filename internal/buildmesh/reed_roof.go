package buildmesh

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// The wider roof family carries local metres in a separate interval
// (.86..1), leaving the original cottage encoding untouched.
const matLongReed = float32(.93)

// Fit the cottage's reed cut, fringe and fibre coordinates to a wider
// building. Scale about the ridge so the rafters stay under the straw.
func (b *structureBuilder) reedSlope(cx, half, top, bottom, z0, z1 float32, cols int, seed uint64) {
	first := len(b.m.Vertices)
	side := float32(1)
	if z1 < z0 {
		side = -1
	}
	b.reedCourses(seed, side, mesh.HexLinear(0xe4bf82), cols, true)
	sx, sy, sz := half/1.655, (top-bottom)/(2.69-1.57), side*(z1-z0)/1.145
	for i := first; i < len(b.m.Vertices); i++ {
		v := &b.m.Vertices[i]
		x := v.Pos.X
		v.Pos = math3d.Vec3{X: cx + x*sx, Y: top + (v.Pos.Y-2.69)*sy, Z: z0 + v.Pos.Z*sz}
		v.Normal = math3d.Vec3{X: v.Normal.X / sx, Y: v.Normal.Y / sy, Z: v.Normal.Z / sz}.Norm()
		// Curl the outer corners into the verge instead of a square cut.
		t := mesh.Clamp01((mesh.Abs32(x) - 1.32) / .335)
		t = t * t * (3 - 2*t)
		run := mesh.Clamp01((v.Pos.Z - z0) / (z1 - z0))
		v.Pos.Z -= (z1 - z0) * .055 * t * run * run
		v.Pos.X -= x * .048 * t * run * run
		v.Color.W = matLongReed + .014*(v.Pos.X-cx)
	}
}
