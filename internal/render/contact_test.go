package render

import (
	"math"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// TestContactMeshSticksToTerrainAndWater guards the 0.1.6 contact layer: every
// baked foot patch sits exactly on the terrain surface, fades out at the
// waterline and rebuilds bit-identically for equal maps.
func testContactMeshSticksToTerrainAndWater(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	a := buildContactMesh(m, nil)
	b := buildContactMesh(m, nil)
	if len(a.Indices) == 0 || len(a.Positions) != len(a.Normals) || len(a.Positions) != len(a.UVs) {
		t.Fatalf("malformed contact mesh: %d verts, %d normals, %d uvs, %d indices",
			len(a.Positions), len(a.Normals), len(a.UVs), len(a.Indices))
	}
	if len(a.Indices) != len(b.Indices) {
		t.Fatalf("contact mesh is not deterministic: %d vs %d indices", len(a.Indices), len(b.Indices))
	}
	cast := func(n int) bool { return n > 0 }
	if !cast(len(m.Trees)) || !cast(len(m.Bushes)) || !cast(len(m.Rocks)) {
		t.Fatalf("fixture map has no natural casters: trees=%d bushes=%d rocks=%d", len(m.Trees), len(m.Bushes), len(m.Rocks))
	}
	vertsPerPatch := (contactPatchCells + 1) * (contactPatchCells + 1)
	if len(a.Positions)%vertsPerPatch != 0 {
		t.Fatalf("vertex count %d is not a whole number of %d-vertex patches", len(a.Positions), vertsPerPatch)
	}
	submerged, offSurface, badLocal := 0, 0, 0
	for i := range a.Positions {
		pos, nrm, uv := a.Positions[i], a.Normals[i], a.UVs[i]
		if a.Positions[i] != b.Positions[i] || a.Normals[i] != b.Normals[i] {
			t.Fatalf("contact mesh vertex %d differs between builds", i)
		}
		h := terrainSurfaceHeight(m, pos.X, pos.Z)
		if math.Abs(float64(pos.Y-h-0.045)) > 1e-3 {
			offSurface++
		}
		if nrm.Y > 0 && m.WaterAt(pos.X, pos.Z) > h-0.02 {
			submerged++
		}
		if uv.X < -1.0001 || uv.X > 1.0001 || uv.Y < -1.0001 || uv.Y > 1.0001 {
			badLocal++
		}
	}
	if offSurface != 0 {
		t.Fatalf("%d contact vertices off the terrain surface (lift 0.045 expected)", offSurface)
	}
	if submerged != 0 {
		t.Fatalf("%d contact vertices keep strength below the waterline", submerged)
	}
	if badLocal != 0 {
		t.Fatalf("%d contact vertices have local coordinates outside the patch", badLocal)
	}
}

// TestContactMeshSkipsRoadPostsAndOrientsHuts guards two review findings:
// roads carry a Poly rim but no fence posts, and a rotated cottage wall foot
// must follow its Right axis like the building mesh instead of staying
// axis-aligned.
func testContactMeshSkipsRoadPostsAndOrientsHuts(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	m.Trees = nil
	m.Bushes = nil
	m.Rocks = nil

	m.Structures = []build.Structure{{
		Kind: build.StructureRoad,
		Poly: []geom.Vec2{{X: 0, Z: 0}, {X: 3, Z: 0}, {X: 3, Z: 3}, {X: 0, Z: 3}},
	}}
	if mesh := buildContactMesh(m, nil); len(mesh.Indices) != 0 || len(mesh.Positions) != 0 {
		t.Fatalf("road polygon produced %d contact vertices, want no fence-post feet", len(mesh.Positions))
	}

	const cx, cz = float32(10), float32(10)
	m.Structures = []build.Structure{{
		Kind: build.StructureCottage,
		Huts: []build.Cottage{{
			Pos:   geom.Vec3{X: cx, Y: 0, Z: cz},
			Right: geom.Vec2{X: 0, Z: 1}, // ridge along +Z
			Width: 4,
			Depth: 2.36,
		}},
	}}
	mesh := buildContactMesh(m, nil)
	if len(mesh.Positions) != (contactPatchCells+1)*(contactPatchCells+1) {
		t.Fatalf("hut produced %d contact vertices, want one patch", len(mesh.Positions))
	}
	minX, maxX, minZ, maxZ := float32(1e9), float32(-1e9), float32(1e9), float32(-1e9)
	for _, pos := range mesh.Positions {
		minX, maxX = min(minX, pos.X), max(maxX, pos.X)
		minZ, maxZ = min(minZ, pos.Z), max(maxZ, pos.Z)
	}
	wantHalfX := float32(0.54 * 2.36) // depth lies along world X when Right is +Z
	wantHalfZ := float32(0.54 * 4)    // width lies along world Z
	if got := (maxX - minX) * 0.5; math.Abs(float64(got-wantHalfX)) > 1e-3 {
		t.Fatalf("hut contact X half-extent = %.3f, want %.3f (oriented along Right)", got, wantHalfX)
	}
	if got := (maxZ - minZ) * 0.5; math.Abs(float64(got-wantHalfZ)) > 1e-3 {
		t.Fatalf("hut contact Z half-extent = %.3f, want %.3f (oriented along Right)", got, wantHalfZ)
	}
	if mesh.Normals[0].X >= 0.99 {
		t.Fatalf("hut contact corner radius = %.2f, want rounded rectangle rather than a disc", mesh.Normals[0].X)
	}
}

// TestHutShadowTransformCarriesRightAndPerpendicular guards the directional
// shadow footprint frame: the WGSL shader reads matrix columns 0 and 2 as the
// U/V axes on the ground, and those must be hut.Right and its perpendicular.
func TestHutShadowTransformCarriesRightAndPerpendicular(t *testing.T) {
	diag := float32(0.70710678)
	for _, right := range []geom.Vec2{{X: 1}, {Z: 1}, {X: -1}, {X: diag, Z: -diag}} {
		h := build.Cottage{
			Pos:   geom.Vec3{X: 3, Y: 1.5, Z: -2},
			Right: right,
			Width: 4.6,
			Depth: 2.7,
		}
		m := hutShadowTransform(h)
		ux, uz := m[0], m[2]  // column 0 x/z -> local X on the ground
		vx, vz := m[8], m[10] // column 2 x/z -> local Z on the ground
		if math.Abs(float64(ux-right.X)) > 1e-5 || math.Abs(float64(uz-right.Z)) > 1e-5 {
			t.Fatalf("Right=%v: shadow U axis = (%.3f,%.3f), want Right", right, ux, uz)
		}
		if math.Abs(float64(vx+right.Z)) > 1e-5 || math.Abs(float64(vz-right.X)) > 1e-5 {
			t.Fatalf("Right=%v: shadow V axis = (%.3f,%.3f), want (%.3f,%.3f)", right, vx, vz, -right.Z, right.X)
		}
		if m[4] != 0 || m[6] != 0 {
			t.Fatalf("Right=%v: local Y column has horizontal components (%.3f,%.3f)", right, m[4], m[6])
		}
		if m[12] != h.Pos.X || m[13] != h.Pos.Y || m[14] != h.Pos.Z {
			t.Fatalf("Right=%v: translation column = (%.3f,%.3f,%.3f)", right, m[12], m[13], m[14])
		}
	}
}

func TestContactMeshRules(t *testing.T) {
	t.Run("ContactMeshSticksToTerrainAndWater", testContactMeshSticksToTerrainAndWater)
	t.Run("ContactMeshSkipsRoadPostsAndOrientsHuts", testContactMeshSkipsRoadPostsAndOrientsHuts)
}
