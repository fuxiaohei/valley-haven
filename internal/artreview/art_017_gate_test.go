package artreview

import (
	"fmt"
	"log"
	"strings"

	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// Candidate-only formal gate logging: unlike the historical 0.1.6 mirror,
// this calls build.YardGate and the exact same FencePostPositions gate
// endpoints that LOD0/LOD1 fences, contact shadows and ground painting use.
func init() {
	art017LogGateHook = art017LogGateFormal
}

func art017LogGateFormal(prefix string, st *build.Structure, m *mapgen.Map) {
	if st == nil || m == nil {
		return
	}
	if st.Kind == build.StructureRoad {
		log.Printf("%s SEAM roadCells=%d roadCellList=%s", prefix, len(st.Cells), cellList(st.Cells))
	}
	if st.Kind == build.StructureCottage && len(st.Huts) > 0 {
		gate := build.YardGate(st)
		log.Printf("%s GATE shared valid=%v center=(%.4f,%.4f) width=%.4f inward=(%.4f,%.4f) endA=(%.4f,%.4f) endB=(%.4f,%.4f) perimeter=%.3f",
			prefix, gate.Valid, gate.Center.X, gate.Center.Z, gate.Width,
			gate.Inward.X, gate.Inward.Z, gate.EndA.X, gate.EndA.Z, gate.EndB.X, gate.EndB.Z, gate.Perimeter)
		poly := make([][2]float32, len(st.Poly))
		for i, p := range st.Poly {
			poly[i] = [2]float32{p.X, p.Z}
		}
		for _, detail := range []bool{false, true} {
			nodes := buildmesh.FencePostPositions(poly, m.HeightAt, detail, gate)
			lod := 1
			if detail {
				lod = 0
			}
			postA, postB := gate.EndA, gate.EndB
			aligned := false
			if len(nodes) >= 2 {
				a := nodes[0]
				b := nodes[len(nodes)-1]
				postA = geomVec(a.X, a.Z)
				postB = geomVec(b.X, b.Z)
				// Both post ends must sit on the shared gate endpoints (either
				// orientation depending on the opening arc direction).
				d1 := min(dist2(postA, gate.EndA), dist2(postA, gate.EndB))
				d2 := min(dist2(postB, gate.EndA), dist2(postB, gate.EndB))
				aligned = d1 < 0.002 && d2 < 0.002
			}
			log.Printf("%s GATE lod=%d detail=%v posts=%d postA=(%.4f,%.4f) postB=(%.4f,%.4f) sharedCenter=(%.4f,%.4f) sharedWidth=%.4f aligned=%v",
				prefix, lod, detail, len(nodes), postA.X, postA.Z, postB.X, postB.Z, gate.Center.X, gate.Center.Z, gate.Width, aligned)
		}
		path, pathOK := mapgen.YardGatePath(st, gate)
		pathEnd := geom.Vec2{}
		if len(path) > 0 {
			pathEnd = path[len(path)-1]
		}
		log.Printf("%s PATH shared pathOK=%v points=%d end=(%.4f,%.4f) gateInwardEnd=(%.4f,%.4f)",
			prefix, pathOK, len(path), pathEnd.X, pathEnd.Z,
			gate.Center.X+gate.Inward.X*0.58, gate.Center.Z+gate.Inward.Z*0.58)
	}
	seams := mapgen.ActiveGateSeams(m)
	log.Printf("%s SEAM active=%d", prefix, len(seams))
	for i, s := range seams {
		log.Printf("%s SEAM seam%d center=(%.4f,%.4f) outward=(%.4f,%.4f) width=%.4f cells=%s",
			prefix, i, s.Center.X, s.Center.Z, s.Outward.X, s.Outward.Z, s.Width, cellList(s.Cells))
	}
}

func geomVec(x, z float32) geom.Vec2 {
	return geom.Vec2{X: x, Z: z}
}

func dist2(a, b geom.Vec2) float32 {
	dx, dz := a.X-b.X, a.Z-b.Z
	return dx*dx + dz*dz
}

func cellList(cells []build.GridCell) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, c := range cells {
		if i > 0 {
			b.WriteByte(';')
		}
		fmt.Fprintf(&b, "%d,%d", c.X, c.Z)
	}
	b.WriteByte(']')
	return b.String()
}
