package render

import (
	"testing"

	"valleyhaven/internal/mapgen"
)

func TestWaterMeshFollowsLocalSurface(t *testing.T) {
	const n = mapgen.GridResolution
	m := &mapgen.Map{Heights: make([]float32, (n+1)*(n+1)), WaterSurface: make([]float32, (n+1)*(n+1))}
	// One wet vertex above the lake datum touches four cells. Adjacent
	// dry corners bound the mesh and must retain their own water levels.
	center := (n+1)*31 + 42
	m.Heights[center] = 2
	m.WaterSurface[center] = 2.4
	mesh := waterPlaneMesh(m)
	if len(mesh.Positions) != 9 || len(mesh.Indices) != 24 {
		t.Fatalf("got %d vertices, %d indices", len(mesh.Positions), len(mesh.Indices))
	}
	for i, p := range mesh.Positions {
		u, v := mesh.UVs[i].X, mesh.UVs[i].Y
		if u*n < 41 || u*n > 43 || v*n < 30 || v*n > 32 {
			t.Fatalf("unexpected extent at vertex %d: %v", i, mesh.UVs[i])
		}
		if p.X != (u-0.5)*mapgen.WorldSize || p.Z != (v-0.5)*mapgen.WorldSize || p.Y != m.WaterAt(p.X, p.Z) {
			t.Fatalf("position %v does not match UV %v", p, mesh.UVs[i])
		}
	}
}
