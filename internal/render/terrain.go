package render

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"valleyhaven/internal/mapgen"
)

// buildTerrainMesh converts a generated map into the indexed triangle mesh used
// for the terrain pass: one vertex per height-grid sample, smooth normals from
// the heightfield gradient and map-space UVs for the painted albedo texture.
func buildTerrainMesh(m *mapgen.Map) render3d.Mesh {
	n := mapgen.GridResolution
	g := n + 1
	count := g * g
	pos := make([]math3d.Vec3, count)
	normals := make([]math3d.Vec3, count)
	uvs := make([]math3d.Vec2, count)
	cell := mapgen.WorldSize / float32(n)
	for iz := 0; iz < g; iz++ {
		z := -mapgen.WorldHalf + float32(iz)*cell
		for ix := 0; ix < g; ix++ {
			x := -mapgen.WorldHalf + float32(ix)*cell
			i := iz*g + ix
			pos[i] = math3d.Vec3{X: x, Y: m.Heights[i], Z: z}
			nrm := m.NormalAt(x, z)
			normals[i] = math3d.Vec3{X: nrm.X, Y: nrm.Y, Z: nrm.Z}
			uvs[i] = math3d.Vec2{X: (x + mapgen.WorldHalf) / mapgen.WorldSize, Y: (z + mapgen.WorldHalf) / mapgen.WorldSize}
		}
	}
	indices := make([]uint32, 0, n*n*6)
	for iz := 0; iz < n; iz++ {
		for ix := 0; ix < n; ix++ {
			i00 := uint32(iz*g + ix)
			i10 := i00 + 1
			i01 := i00 + uint32(g)
			i11 := i01 + 1
			// CCW seen from above (+Y normal).
			indices = append(indices, i00, i01, i10, i10, i01, i11)
		}
	}
	return render3d.Mesh{Positions: pos, Normals: normals, UVs: uvs, Indices: indices}
}

// waterPlaneMesh is a flat quad at the map's water level. The terrain depth
// buffer hides it wherever the ground is higher, so the true shoreline is the
// intersection of this plane with the heightfield.
func waterPlaneMesh(waterY float32) render3d.Mesh {
	h := float32(mapgen.WorldHalf)
	y := waterY + 0.015
	pos := []math3d.Vec3{
		{X: -h, Y: y, Z: -h},
		{X: -h, Y: y, Z: h},
		{X: h, Y: y, Z: -h},
		{X: h, Y: y, Z: h},
	}
	normals := []math3d.Vec3{
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 1, Z: 0},
	}
	uvs := []math3d.Vec2{
		{X: 0, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
	}
	// CCW from above.
	indices := []uint32{0, 1, 2, 2, 1, 3}
	return render3d.Mesh{Positions: pos, Normals: normals, UVs: uvs, Indices: indices}
}
