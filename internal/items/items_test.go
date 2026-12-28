package items

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/mesh"
)

func checkItemMesh(t *testing.T, name string, m *mesh.PropMesh) {
	t.Helper()
	if m == nil || len(m.Vertices) == 0 || len(m.Indices) == 0 {
		t.Fatalf("%s: empty mesh", name)
	}
	if len(m.Indices)%3 != 0 {
		t.Fatalf("%s: index count %d is not a triangle list", name, len(m.Indices))
	}
	for _, idx := range m.Indices {
		if int(idx) >= len(m.Vertices) {
			t.Fatalf("%s: index %d out of range (%d vertices)", name, idx, len(m.Vertices))
		}
	}
	for i, vert := range m.Vertices {
		for _, f := range []float32{
			vert.Pos.X, vert.Pos.Y, vert.Pos.Z,
			vert.Normal.X, vert.Normal.Y, vert.Normal.Z,
			vert.Color.X, vert.Color.Y, vert.Color.Z, vert.Color.W,
		} {
			if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
				t.Fatalf("%s: vertex %d non-finite: %+v", name, i, vert)
			}
		}
		if l := vert.Normal.Dot(vert.Normal); math.Abs(float64(l)-1) > 1e-4 {
			t.Fatalf("%s: vertex %d normal length^2 = %v", name, i, l)
		}
	}
}

func bounds(m *mesh.PropMesh) (lo, hi [3]float32) {
	first := true
	for _, vert := range m.Vertices {
		p := [3]float32{vert.Pos.X, vert.Pos.Y, vert.Pos.Z}
		if first {
			lo, hi = p, p
			first = false
			continue
		}
		for i := 0; i < 3; i++ {
			lo[i] = min(lo[i], p[i])
			hi[i] = max(hi[i], p[i])
		}
	}
	return lo, hi
}

func testAxeAndLogValidBudgetAndDeterministic(t *testing.T) {
	for _, tc := range []struct {
		name   string
		build  func() *mesh.PropMesh
		budget int
	}{
		{"axe", Axe, 120},
		{"log", Log, 160},
	} {
		first, second := tc.build(), tc.build()
		checkItemMesh(t, tc.name, first)
		checkItemMesh(t, tc.name, second)
		tris := len(first.Indices) / 3
		if tris <= 0 || tris > tc.budget {
			t.Fatalf("%s triangles = %d, want 1..%d", tc.name, tris, tc.budget)
		}
		v1, i1 := first.Pack()
		v2, i2 := second.Pack()
		if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
			t.Fatalf("%s: build is not byte-deterministic", tc.name)
		}
	}
}

func testAxeGripOriginAndProportions(t *testing.T) {
	m := Axe()
	minB, maxB := bounds(m)
	// Grip origin at (0,0,0): haft extends below and above; blade extends +X.
	if minB[1] > -0.2 || maxB[1] < 0.45 {
		t.Fatalf("axe Y range = [%v,%v], want haft from below -0.2 to above 0.45", minB[1], maxB[1])
	}
	if minB[0] < -0.06 || maxB[0] < 0.20 {
		t.Fatalf("axe X range = [%v,%v], want poll behind ±0.06 and blade past +0.20", minB[0], maxB[0])
	}
	if minB[2] > -0.03 || maxB[2] < 0.03 {
		t.Fatalf("axe Z thickness range = [%v,%v], want around ±0.03", minB[2], maxB[2])
	}
	if maxB[0]-minB[0] > 0.45 {
		t.Fatalf("axe length %v exceeds 0.45 m", maxB[0]-minB[0])
	}
	// Returned mesh is independent of later builds.
	before, beforeIdx := m.Pack()
	m.Vertices[0].Pos.X += 99
	after, afterIdx := Axe().Pack()
	if !bytes.Equal(before, after) || !bytes.Equal(beforeIdx, afterIdx) {
		t.Fatalf("mutating one Axe mesh affected a later build")
	}
}

func testLogRestsOnGroundAndSpansOneMetre(t *testing.T) {
	m := Log()
	minB, maxB := bounds(m)
	if math.Abs(float64(minB[1])) > 0.005 {
		t.Fatalf("log min Y = %v, want resting on ground at 0", minB[1])
	}
	if maxB[1] < 0.20 || maxB[1] > 0.35 {
		t.Fatalf("log max Y = %v, want body/knot around 0.21..0.30", maxB[1])
	}
	if !almost(minB[0], -0.45, 0.01) || !almost(maxB[0], 0.45, 0.01) {
		t.Fatalf("log X range = [%v,%v], want ±0.45 (0.9 m)", minB[0], maxB[0])
	}
	if !almost(minB[2], -0.105, 0.01) || !almost(maxB[2], 0.105, 0.15) {
		t.Fatalf("log Z range = [%v,%v], want roughly ±0.105 plus stub", minB[2], maxB[2])
	}
	// The log stays below resident height (1.7 m) and the 0.70–0.74 m capped
	// fence posts (FenceLight's 1.56 m is post spacing, not height).
	if maxB[1] > 0.80 {
		t.Fatalf("log max height %v too tall for a raw log prop", maxB[1])
	}
}

func almost(a, b, eps float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func TestItemMeshes(t *testing.T) {
	t.Run("AxeAndLogValidBudgetAndDeterministic", testAxeAndLogValidBudgetAndDeterministic)
	t.Run("AxeGripOriginAndProportions", testAxeGripOriginAndProportions)
	t.Run("LogRestsOnGroundAndSpansOneMetre", testLogRestsOnGroundAndSpansOneMetre)
}
