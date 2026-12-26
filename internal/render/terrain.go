package render

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"valleyhaven/internal/mapgen"
)

// buildTerrainMesh converts a generated map into the indexed triangle mesh used
// for the terrain pass: one vertex per height-grid sample, smooth normals from
// the heightfield gradient and map-space UVs for the painted albedo texture.
// terrainSurfaceHeight evaluates the exact piecewise-linear surface the
// terrain mesh renders at world x,z, using the same grid diagonal as
// buildTerrainMesh. m.HeightAt is bilinear and disagrees with the visible
// triangle surface on slopes; decals must use this to stay attached.
func terrainSurfaceHeight(m *mapgen.Map, x, z float32) float32 {
	l := m.Params.Layout()
	n := l.Cells
	g := l.Stride()
	fx := (x + l.Half) / l.Span() * float32(n)
	fz := (z + l.Half) / l.Span() * float32(n)
	if fx < 0 {
		fx = 0
	}
	if fz < 0 {
		fz = 0
	}
	if fx > float32(n) {
		fx = float32(n)
	}
	if fz > float32(n) {
		fz = float32(n)
	}
	ix, iz := int(fx), int(fz)
	if ix >= n {
		ix = n - 1
	}
	if iz >= n {
		iz = n - 1
	}
	tx, tz := fx-float32(ix), fz-float32(iz)
	i00 := iz*g + ix
	i10 := i00 + 1
	i01 := i00 + g
	i11 := i01 + 1
	h00, h10, h01, h11 := m.Heights[i00], m.Heights[i10], m.Heights[i01], m.Heights[i11]
	if tx+tz <= 1 {
		// Triangle i00-i01-i10.
		return h00 + (h10-h00)*tx + (h01-h00)*tz
	}
	// Triangle i10-i01-i11.
	return h11 + (h01-h11)*(1-tx) + (h10-h11)*(1-tz)
}

func buildTerrainMesh(m *mapgen.Map) render3d.Mesh {
	l := m.Params.Layout()
	n := l.Cells
	g := l.Stride()
	count := g * g
	pos := make([]math3d.Vec3, count)
	normals := make([]math3d.Vec3, count)
	uvs := make([]math3d.Vec2, count)
	cell := l.Span() / float32(n)
	for iz := 0; iz < g; iz++ {
		z := -l.Half + float32(iz)*cell
		for ix := 0; ix < g; ix++ {
			x := -l.Half + float32(ix)*cell
			i := iz*g + ix
			pos[i] = math3d.Vec3{X: x, Y: m.Heights[i], Z: z}
			nrm := m.NormalAt(x, z)
			normals[i] = math3d.Vec3{X: nrm.X, Y: nrm.Y, Z: nrm.Z}
			uvs[i] = math3d.Vec2{X: (x + l.Half) / l.Span(), Y: (z + l.Half) / l.Span()}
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

// Match the terrain triangulation exactly, including the diagonal. This keeps
// sloping water attached to both banks. Dry cells outside the stream are not
// drawn, so no horizontal sheet can peek out from under the mountain rim.
func waterPlaneMesh(m *mapgen.Map) render3d.Mesh {
	l := m.Params.Layout()
	n := l.Cells
	stride := l.Stride()
	var mesh render3d.Mesh
	ids := make([]uint32, len(m.Heights))
	vertex := func(i int) uint32 {
		if ids[i] == 0 {
			u, v := float32(i%stride)/float32(n), float32(i/stride)/float32(n)
			px, pz := (u-0.5)*l.Span(), (v-0.5)*l.Span()
			flow := m.WaterFlowAt(px, pz)
			mesh.Positions = append(mesh.Positions, math3d.Vec3{X: px, Y: m.WaterSurface[i], Z: pz})
			// Water normals are unused for lighting (face normals come from
			// derivatives); xz carries this vertex's upstream flow direction.
			mesh.Normals = append(mesh.Normals, math3d.Vec3{X: flow.X, Y: 0, Z: flow.Z})
			mesh.UVs = append(mesh.UVs, math3d.Vec2{X: u, Y: v})
			ids[i] = uint32(len(mesh.Positions))
		}
		return ids[i] - 1
	}
	wet := func(i int) bool { return m.Heights[i] < m.WaterSurface[i] }
	for z := 0; z < n; z++ {
		for x := 0; x < n; x++ {
			i := z*stride + x
			j := i + stride
			if !wet(i) && !wet(i+1) && !wet(j) && !wet(j+1) {
				continue
			}
			a, b, c, d := vertex(i), vertex(j), vertex(i+1), vertex(j+1)
			mesh.Indices = append(mesh.Indices, a, b, c, c, b, d)
		}
	}
	return mesh
}
