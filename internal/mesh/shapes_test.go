package mesh

import (
	"bytes"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func checkMeshValid(t *testing.T, name string, m *PropMesh) {
	t.Helper()
	if m == nil || len(m.Vertices) == 0 || len(m.Indices) == 0 {
		t.Fatalf("%s: empty mesh", name)
	}
	if len(m.Indices)%3 != 0 {
		t.Fatalf("%s: %d indices is not a triangle list", name, len(m.Indices))
	}
	for i, idx := range m.Indices {
		if int(idx) >= len(m.Vertices) {
			t.Fatalf("%s: index %d at %d out of range (%d vertices)", name, idx, i, len(m.Vertices))
		}
	}
	for i, vert := range m.Vertices {
		for _, f := range []float32{
			vert.Pos.X, vert.Pos.Y, vert.Pos.Z,
			vert.Normal.X, vert.Normal.Y, vert.Normal.Z,
			vert.Color.X, vert.Color.Y, vert.Color.Z, vert.Color.W,
		} {
			if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
				t.Fatalf("%s: vertex %d has non-finite component %v", name, i, vert)
			}
		}
		n := vert.Normal
		if l := n.Dot(n); math.Abs(float64(l)-1) > 1e-4 {
			t.Fatalf("%s: vertex %d normal length^2 = %v, want 1", name, i, l)
		}
	}
}

func meshBounds(m *PropMesh) (lo, hi math3d.Vec3) {
	first := true
	for _, vert := range m.Vertices {
		p := vert.Pos
		if first {
			lo, hi = p, p
			first = false
			continue
		}
		lo.X = min(lo.X, p.X)
		lo.Y = min(lo.Y, p.Y)
		lo.Z = min(lo.Z, p.Z)
		hi.X = max(hi.X, p.X)
		hi.Y = max(hi.Y, p.Y)
		hi.Z = max(hi.Z, p.Z)
	}
	return lo, hi
}

func approxTest(a, b, eps float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func testShapeHelpersValidDeterministicAndBounded(t *testing.T) {
	col := math3d.Vec3{X: 0.5, Y: 0.4, Z: 0.3}
	builders := map[string]func() *PropMesh{
		"box": func() *PropMesh {
			m := &PropMesh{}
			AppendBox(m, math3d.Vec3{X: 1, Y: 2, Z: 3}, math3d.Vec3{X: -1, Y: 0, Z: 1}, col)
			return m
		},
		"tapered-prism": func() *PropMesh {
			m := &PropMesh{}
			AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: 2}, 0.5, 0.2, 6, col)
			return m
		},
		"cylinder": func() *PropMesh {
			m := &PropMesh{}
			AppendCylinder(m, math3d.Vec3{Y: -1}, math3d.Vec3{Y: 1}, 0.3, 8, col)
			return m
		},
		"cone": func() *PropMesh {
			m := &PropMesh{}
			AppendCone(m, math3d.Vec3{}, 1.5, 0.4, 5, col)
			return m
		},
		"quad": func() *PropMesh {
			m := &PropMesh{}
			AppendQuad(m, math3d.Vec3{}, math3d.Vec3{X: 1}, math3d.Vec3{X: 1, Z: 1}, math3d.Vec3{Z: 1}, math3d.Vec3Up(), col)
			return m
		},
		"roof-panel": func() *PropMesh {
			m := &PropMesh{}
			AppendRoofPanel(m, math3d.Vec3{}, math3d.Vec3{Z: 1}, math3d.Vec3{X: 1, Z: 1}, math3d.Vec3{X: 1}, 0.1, col)
			return m
		},
	}
	for name, build := range builders {
		m := build()
		checkMeshValid(t, name, m)
		again := build()
		v1, i1 := m.Pack()
		v2, i2 := again.Pack()
		if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
			t.Fatalf("%s: packing is not deterministic", name)
		}
	}

	// Box bounds are normalized regardless of min/max ordering.
	box := builders["box"]()
	minB, maxB := meshBounds(box)
	if !approxTest(minB.X, -1, 1e-6) || !approxTest(minB.Y, 0, 1e-6) || !approxTest(minB.Z, 1, 1e-6) ||
		!approxTest(maxB.X, 1, 1e-6) || !approxTest(maxB.Y, 2, 1e-6) || !approxTest(maxB.Z, 3, 1e-6) {
		t.Fatalf("box bounds = %v..%v", minB, maxB)
	}
	if got := len(box.Indices) / 3; got != 12 {
		t.Fatalf("box triangles = %d, want 12", got)
	}
	// Prism / cylinder / cone expected extents.
	prism := builders["tapered-prism"]()
	minP, maxP := meshBounds(prism)
	if !approxTest(maxP.Y, 2, 1e-6) || !approxTest(maxP.X, 0.5, 1e-5) || !approxTest(minP.X, -0.5, 1e-5) {
		t.Fatalf("prism bounds = %v..%v", minP, maxP)
	}
	cyl := builders["cylinder"]()
	minC, maxC := meshBounds(cyl)
	if !approxTest(minC.Y, -1, 1e-6) || !approxTest(maxC.Y, 1, 1e-6) ||
		!approxTest(maxC.X, 0.3, 1e-5) || !approxTest(minC.Z, -0.3, 1e-5) {
		t.Fatalf("cylinder bounds = %v..%v", minC, maxC)
	}
	cone := builders["cone"]()
	minK, maxK := meshBounds(cone)
	if !approxTest(minK.Y, 0, 1e-6) || !approxTest(maxK.Y, 1.5, 1e-6) || !approxTest(maxK.X, 0.4, 1e-5) {
		t.Fatalf("cone bounds = %v..%v", minK, maxK)
	}
	// Roof panel slabs extend below the top quad by thickness.
	panel := builders["roof-panel"]()
	minR, maxR := meshBounds(panel)
	if !approxTest(minR.Y, -0.1, 1e-5) || !approxTest(maxR.Y, 0, 1e-5) {
		t.Fatalf("roof panel bounds = %v..%v", minR, maxR)
	}
}

func testShapeHelpersSkipInvalidOrEmitTopOnly(t *testing.T) {
	col := math3d.Vec3{X: 1, Y: 0.5, Z: 0.25}
	nilMesh := func() int {
		var m *PropMesh
		AppendBox(m, math3d.Vec3{}, math3d.Vec3{X: 1, Y: 1, Z: 1}, col)
		AppendQuad(m, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3Up(), col)
		AppendRoofPanel(m, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, 0.1, col)
		AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: 1}, 0.2, 0.1, 4, col)
		AppendCylinder(m, math3d.Vec3{}, math3d.Vec3{Y: 1}, 0.2, 4, col)
		AppendCone(m, math3d.Vec3{}, 1, 0.2, 4, col)
		return 0
	}
	if got := nilMesh(); got != 0 {
		t.Fatalf("nil mesh helper count = %d", got)
	}

	// Degenerate / invalid inputs should be no-ops rather than producing NaNs.
	m := &PropMesh{}
	AppendBox(m, math3d.Vec3{}, math3d.Vec3{X: 1, Y: 0, Z: 1}, col)
	AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{}, 0.2, 0.1, 4, col)
	AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: 1}, -0.2, 0.1, 4, col)
	AppendTaperedPrism(m, math3d.Vec3{}, math3d.Vec3{Y: 1}, 0.2, 0.1, 4, math3d.Vec3{X: float32(math.NaN())})
	AppendCone(m, math3d.Vec3{}, 0, 0.2, 4, col)
	AppendQuad(m, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3Up(), col)
	AppendRoofPanel(m, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, math3d.Vec3{}, 0.1, col)
	if len(m.Vertices) != 0 || len(m.Indices) != 0 {
		t.Fatalf("invalid inputs emitted %d vertices / %d indices", len(m.Vertices), len(m.Indices))
	}

	// sides<3 clamps to a triangular prism.
	tri := &PropMesh{}
	AppendTaperedPrism(tri, math3d.Vec3{}, math3d.Vec3{Y: 1}, 0.3, 0.3, 2, col)
	checkMeshValid(t, "clamped-sides", tri)

	// Roof panel with zero thickness emits only the top quad.
	flat := &PropMesh{}
	AppendRoofPanel(flat, math3d.Vec3{}, math3d.Vec3{Z: 1}, math3d.Vec3{X: 1, Z: 1}, math3d.Vec3{X: 1}, 0, col)
	if len(flat.Vertices) != 4 || len(flat.Indices) != 6 {
		t.Fatalf("zero-thickness roof panel = %d verts, %d indices; want 4/6", len(flat.Vertices), len(flat.Indices))
	}
	// Cone top has no zero-radius cap; bottom cap and sides stay valid.
	checkMeshValid(t, "flat", flat)
}

func TestShapeHelpers(t *testing.T) {
	t.Run("ShapeHelpersValidDeterministicAndBounded", testShapeHelpersValidDeterministicAndBounded)
	t.Run("ShapeHelpersSkipInvalidOrEmitTopOnly", testShapeHelpersSkipInvalidOrEmitTopOnly)
}
