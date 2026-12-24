package render

import (
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
)

// TestContactMeshSticksToTerrainAndWater guards the 0.1.6 contact layer: every
// baked foot patch sits exactly on the terrain surface, fades out at the
// waterline and rebuilds bit-identically for equal maps.
func TestContactMeshSticksToTerrainAndWater(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	a := buildContactMesh(m)
	b := buildContactMesh(m)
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
		h := m.HeightAt(pos.X, pos.Z)
		if math.Abs(float64(pos.Y-h)) > 0.05 {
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
