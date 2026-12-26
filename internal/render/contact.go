package render

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/mapgen"
)

// contactPatchCells is the grid subdivision of one contact patch. Four cells
// per half-axis let a patch bend with the terrain under a cottage footprint
// instead of bridging a slope on one flat quad.
const contactPatchCells = 4

// contactMeshBuilder accumulates terrain-conforming contact patches. Natural
// props (trees, bushes, rocks) and structures (hut walls, fence posts) are
// emitted by separate methods so the renderer can keep the large natural mesh
// stable while rebuilding only the small structure half when building LOD or
// placement changes.
type contactMeshBuilder struct {
	m   *mapgen.Map
	out render3d.Mesh
}

const contactLift = float32(0.045)

// addPatch lays a local grid along the basis U (world xz) and its perpendicular
// V. corner is the normalized rounded-box corner radius (1 = disc, smaller =
// rounded rectangle); it rides normal.x to the contact shader, while normal.y
// carries the strength.
func (b *contactMeshBuilder) addPatch(x, z, ux, uz, radU, radV, corner, strength float32) {
	out := &b.out
	base := len(out.Positions)
	n := contactPatchCells
	g := n + 1
	for iz := 0; iz <= n; iz++ {
		for ix := 0; ix <= n; ix++ {
			lx := float32(ix)/float32(n)*2 - 1
			lz := float32(iz)/float32(n)*2 - 1
			px := x + lx*radU*ux - lz*radV*uz
			pz := z + lx*radU*uz + lz*radV*ux
			h := terrainSurfaceHeight(b.m, px, pz)
			s := strength
			if b.m.WaterAt(px, pz) > h-0.02 {
				s = 0 // submerged foot fades at the waterline
			}
			out.Positions = append(out.Positions, math3d.Vec3{X: px, Y: h + contactLift, Z: pz})
			out.Normals = append(out.Normals, math3d.Vec3{X: corner, Y: s})
			out.UVs = append(out.UVs, math3d.Vec2{X: lx, Y: lz})
		}
	}
	for iz := 0; iz < n; iz++ {
		for ix := 0; ix < n; ix++ {
			i00 := uint32(base + iz*g + ix)
			i10 := i00 + 1
			i01 := i00 + uint32(g)
			i11 := i01 + 1
			// CCW seen from above, matching the terrain triangulation.
			out.Indices = append(out.Indices, i00, i01, i10, i10, i01, i11)
		}
	}
}

func (b *contactMeshBuilder) addDisc(x, z, radius, strength float32) {
	b.addPatch(x, z, 1, 0, radius, radius, 1, strength)
}

// addNatural emits the foot patches of every natural prop in map order.
func (b *contactMeshBuilder) addNatural() {
	m := b.m
	for i := range m.Trees {
		t := &m.Trees[i]
		ts := treeInstanceScale(t)
		ws := float32(math.Sqrt(float64((ts.X*ts.X + ts.Z*ts.Z) * 0.5)))
		// The foot hugs the trunk and root flare, not the crown the cast
		// ellipse covers.
		if t.Kind == mapgen.TreeConifer {
			b.addDisc(t.Pos.X, t.Pos.Z, 0.52*ws, 0.22)
		} else {
			b.addDisc(t.Pos.X, t.Pos.Z, 0.66*ws, 0.22)
		}
	}
	for i := range m.Bushes {
		bush := &m.Bushes[i]
		b.addDisc(bush.Pos.X, bush.Pos.Z, 0.52*bush.Scale, 0.17)
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		b.addDisc(rk.Pos.X, rk.Pos.Z, 0.62*rk.Scale, 0.24)
	}
}

// addStructures emits hut wall-base patches and fence-post feet. Road plots
// carry a Poly rim but no fence posts and must not cast a foot along their
// edge. The fence spacing follows cottageNear exactly like the visible fence
// mesh (farms always use the coarse spacing).
func (b *contactMeshBuilder) addStructures(cottageNear []bool, fence buildmesh.FenceStyle) {
	m := b.m
	for i := range m.Structures {
		st := &m.Structures[i]
		for _, h := range st.Huts {
			// Wall bases: a rounded footprint slightly beyond the walls,
			// oriented along the hut's own Right axis like the building mesh.
			rx, rz := h.Right.X, h.Right.Z
			if l := float32(math.Hypot(float64(rx), float64(rz))); l > 1e-6 {
				rx, rz = rx/l, rz/l
			} else {
				rx, rz = 1, 0
			}
			b.addPatch(h.Pos.X, h.Pos.Z, rx, rz, h.Width*0.54, h.Depth*0.54, 0.30, 0.42)
		}
		if st.Kind != build.StructureCottage && st.Kind != build.StructureFarm {
			continue
		}
		if len(st.Poly) == 0 {
			continue
		}
		poly := make([][2]float32, len(st.Poly))
		for j, p := range st.Poly {
			poly[j] = [2]float32{p.X, p.Z}
		}
		// Yard fences render detailed LOD0 only while the yard is near; field
		// fences always use the coarse spacing, so match the spacing each kind
		// actually draws at its current LOD.
		detail := st.Kind == build.StructureCottage && i < len(cottageNear) && cottageNear[i]
		var gate build.YardGateInfo
		if st.Kind == build.StructureCottage {
			gate = build.YardGate(st)
		}
		for _, p := range buildmesh.FencePostPositionsStyled(poly, m.HeightAt, detail, fence, gate) {
			b.addDisc(p.X, p.Z, 0.22, 0.30)
		}
	}
}

// buildContactMesh bakes the 0.1.6 contact layer: one small, terrain-conforming
// darkening patch per caster foot (tree roots, shrub and rock bases, cottage
// wall bases and fence posts). Every vertex sits on the exact terrain surface
// the terrain mesh renders — HeightAt is the same bilinear grid the mesh is
// built from — so patches neither float on slopes nor cut into hills, and
// submerged vertices fade to zero strength at the waterline instead of
// crossing it. The mesh is pure map data: rebuilding it never moves props and
// it is bit-identical for equal maps.
func buildContactMesh(m *mapgen.Map, cottageNear []bool) render3d.Mesh {
	return buildContactMeshStyled(m, cottageNear, buildmesh.DefaultYardStyle().Fence)
}

// buildContactMeshStyled is the combined natural + structure contact mesh used
// by tests and validation; the renderer keeps the two halves separate so LOD
// changes never rebuild the natural props half.
func buildContactMeshStyled(m *mapgen.Map, cottageNear []bool, fence buildmesh.FenceStyle) render3d.Mesh {
	b := contactMeshBuilder{m: m}
	b.addNatural()
	b.addStructures(cottageNear, fence)
	return b.out
}

// buildNaturalContactMesh builds only the natural-prop contact patch mesh.
func buildNaturalContactMesh(m *mapgen.Map) render3d.Mesh {
	b := contactMeshBuilder{m: m}
	b.addNatural()
	return b.out
}

// buildStructureContactMeshStyled builds only the structure contact patch mesh
// (hut wall bases and fence-post feet).
func buildStructureContactMeshStyled(m *mapgen.Map, cottageNear []bool, fence buildmesh.FenceStyle) render3d.Mesh {
	b := contactMeshBuilder{m: m}
	b.addStructures(cottageNear, fence)
	return b.out
}
