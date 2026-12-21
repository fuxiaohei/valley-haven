package render

import (
	"testing"

	"valleyhaven/internal/mapgen"
)

func TestWaterPlaneCoversOnlyWetRows(t *testing.T) {
	const n = mapgen.GridResolution
	m := &mapgen.Map{Heights: make([]float32, (n+1)*(n+1))}
	// A single submerged vertex touches two rows of two cells. The map
	// boundary must not be covered, and UVs must still be in world space.
	m.Heights[(n+1)*31+42] = -1
	mesh := waterPlaneMesh(m)
	if len(mesh.Positions) != 8 || len(mesh.Indices) != 12 {
		t.Fatalf("got %d vertices, %d indices for two wet rows", len(mesh.Positions), len(mesh.Indices))
	}
	for i, p := range mesh.Positions {
		u, v := mesh.UVs[i].X, mesh.UVs[i].Y
		if u*n != 41 && u*n != 43 || v*n != float32(30+i/4+i%2) {
			t.Fatalf("unexpected extent at vertex %d: %v", i, mesh.UVs[i])
		}
		if p.X != (u-0.5)*mapgen.WorldSize || p.Z != (v-0.5)*mapgen.WorldSize || p.Y != m.WaterY {
			t.Fatalf("position %v does not match UV %v", p, mesh.UVs[i])
		}
	}
}
