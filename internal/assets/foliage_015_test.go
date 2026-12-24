package assets

import (
	"math"
	"testing"

	"valleyhaven/internal/mesh"
)

func variantBounds(m *mesh.PropMesh) (min, max [3]float32) {
	min = [3]float32{1e9, 1e9, 1e9}
	max = [3]float32{-1e9, -1e9, -1e9}
	for _, v := range m.Vertices {
		p := v.Pos
		if p.X < min[0] {
			min[0] = p.X
		}
		if p.Y < min[1] {
			min[1] = p.Y
		}
		if p.Z < min[2] {
			min[2] = p.Z
		}
		if p.X > max[0] {
			max[0] = p.X
		}
		if p.Y > max[1] {
			max[1] = p.Y
		}
		if p.Z > max[2] {
			max[2] = p.Z
		}
	}
	return
}

func woodVertices(m *mesh.PropMesh) [][3]float32 {
	var out [][3]float32
	for _, v := range m.Vertices {
		if v.Color.W < 0.5 {
			out = append(out, [3]float32{v.Pos.X, v.Pos.Y, v.Pos.Z})
		}
	}
	return out
}

// TestLODCanopyVariantsShareSkeletonAndEnvelope guards the 0.1.5 r02 R1 fix:
// LOD1 and LOD0 must keep the same branch/tier skeleton (same wood vertices)
// and a close crown envelope while only the small leaf-edge detailing differs.
func TestLODCanopyVariantsShareSkeletonAndEnvelope(t *testing.T) {
	groups := []struct {
		name         string
		base, detail []*mesh.PropMesh
		compareWood  bool
	}{
		{"broadleaf", BroadleafVariants(), BroadleafDetailedVariants(), true},
		{"conifer", ConiferVariants(), ConiferDetailedVariants(), true},
		{"bush", BushVariants(), BushDetailedVariants(), false},
	}
	for _, g := range groups {
		if len(g.base) != len(g.detail) {
			t.Fatalf("%s: variant count %d vs %d", g.name, len(g.base), len(g.detail))
		}
		for i := range g.base {
			b, d := g.base[i], g.detail[i]
			if g.compareWood {
				bw, dw := woodVertices(b), woodVertices(d)
				if len(bw) == 0 || len(bw) != len(dw) {
					t.Fatalf("%s[%d]: wood vertices %d vs %d", g.name, i, len(bw), len(dw))
				}
				for k := range bw {
					for axis := 0; axis < 3; axis++ {
						if math.Abs(float64(bw[k][axis]-dw[k][axis])) > 1e-5 {
							t.Fatalf("%s[%d]: branch/trunk skeleton moved at wood vertex %d: %v vs %v", g.name, i, k, bw[k], dw[k])
						}
					}
				}
			}
			bmin, bmax := variantBounds(b)
			dmin, dmax := variantBounds(d)
			bw, dw := bmax[0]-bmin[0], dmax[0]-dmin[0]
			bd, dd := bmax[2]-bmin[2], dmax[2]-dmin[2]
			bh, dh := bmax[1]-bmin[1], dmax[1]-dmin[1]
			for _, dim := range []struct {
				name      string
				base, det float32
			}{
				{"width", bw, dw}, {"depth", bd, dd}, {"height", bh, dh},
			} {
				ratio := dim.det / dim.base
				if ratio < 0.68 || ratio > 1.28 {
					t.Fatalf("%s[%d]: LOD0/LOD1 %s ratio %.2f outside envelope (base %.2f, detail %.2f)", g.name, i, dim.name, ratio, dim.base, dim.det)
				}
			}
			// Crown top height is anchored by the shared core; detail must not
			// pop the silhouette upward or collapse the top.
			if math.Abs(float64(dmax[1]-bmax[1])) > 0.05 {
				t.Fatalf("%s[%d]: crown top moved between LODs: %.3f vs %.3f", g.name, i, bmax[1], dmax[1])
			}
			// Horizontal centre drift stays bounded (small leaf-edge asymmetry).
			bcx, dcx := (bmin[0]+bmax[0])*0.5, (dmin[0]+dmax[0])*0.5
			bcz, dcz := (bmin[2]+bmax[2])*0.5, (dmin[2]+dmax[2])*0.5
			shift := math.Hypot(float64(dcx-bcx), float64(dcz-bcz))
			if shift > 0.45 {
				t.Fatalf("%s[%d]: crown centre shifted %.2f m between LODs", g.name, i, shift)
			}
		}
	}
}
