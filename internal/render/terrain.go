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

// waterPlaneMesh covers only rows of wet cells. A full-world quad would peek
// out from below the mountain rim when zoomed out. One dry vertex on either
// side lets the depth buffer cut the exact shoreline through the end cells.
func waterPlaneMesh(m *mapgen.Map) render3d.Mesh {
	const n = mapgen.GridResolution
	var mesh render3d.Mesh
	for z := 0; z < n; z++ {
		lo, hi := n, 0
		for x := 0; x <= n; x++ {
			i := z*(n+1) + x
			if min(m.Heights[i], m.Heights[i+n+1]) < m.WaterY {
				lo, hi = min(lo, x-1), max(hi, x+1)
			}
		}
		if hi <= lo {
			continue
		}
		base := uint32(len(mesh.Positions))
		for _, x := range [...]int{max(0, lo), min(n, hi)} {
			for _, row := range [...]int{z, z + 1} {
				u, v := float32(x)/n, float32(row)/n
				mesh.Positions = append(mesh.Positions, math3d.Vec3{X: (u - 0.5) * mapgen.WorldSize, Y: m.WaterY, Z: (v - 0.5) * mapgen.WorldSize})
				mesh.Normals = append(mesh.Normals, math3d.Vec3Up())
				mesh.UVs = append(mesh.UVs, math3d.Vec2{X: u, Y: v})
			}
		}
		mesh.Indices = append(mesh.Indices, base, base+1, base+2, base+2, base+1, base+3)
	}
	return mesh
}
