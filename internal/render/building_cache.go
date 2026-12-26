package render

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
)

// yardMeshCache holds the cached GPU meshes for one cottage structure. Both
// LOD variants are built lazily and kept until the map resources are closed,
// so crossing the 95/72 px threshold only swaps which cached prop is active
// instead of regenerating and re-uploading every yard.
type yardMeshCache struct {
	fingerprint uint64
	lod0        *customProp
	lod1        *customProp
}

func (y *yardMeshCache) close() {
	if y == nil {
		return
	}
	if y.lod0 != nil {
		y.lod0.close()
		y.lod0 = nil
	}
	if y.lod1 != nil {
		y.lod1.close()
		y.lod1 = nil
	}
	y.fingerprint = 0
}

// postShadowEntry caches the fence-post positions of one structure for the
// current fence style and LOD spacing. A yard LOD toggle only recomputes that
// yard's entry; every other structure reuses its cached posts.
type postShadowEntry struct {
	fingerprint uint64
	detail      bool
	style       buildmesh.FenceStyle
	posts       []geom.Vec3
	valid       bool
}

// structureFingerprint hashes the fields that affect yard geometry, fence post
// placement and shading. It lets the caches detect a replaced or mutated
// structure without dropping entries for unchanged ones.
func structureFingerprint(st *build.Structure) uint64 {
	const (
		offset64 = uint64(14695981039346656037)
		prime64  = uint64(1099511628211)
	)
	h := offset64
	mixU := func(v uint64) {
		h ^= v
		h *= prime64
	}
	mixF := func(v float32) { mixU(uint64(math.Float32bits(v))) }
	mixI := func(v int) { mixU(uint64(uint32(v))) }
	mixU(uint64(st.Kind))
	mixU(st.Seed)
	mixF(st.Pos.X)
	mixF(st.Pos.Y)
	mixF(st.Pos.Z)
	mixF(st.Width)
	mixF(st.Depth)
	mixF(st.Rot)
	if st.Boundary.Smooth {
		mixU(1)
	} else {
		mixU(0)
	}
	if st.Boundary.Organic {
		mixU(2)
	} else {
		mixU(0)
	}
	mixI(st.Boundary.CornerCuts)
	mixF(st.Boundary.Simplify)
	mixI(len(st.Cells))
	for _, c := range st.Cells {
		mixI(c.X)
		mixI(c.Z)
	}
	mixI(len(st.Poly))
	for _, p := range st.Poly {
		mixF(p.X)
		mixF(p.Z)
	}
	mixI(len(st.Huts))
	for _, hut := range st.Huts {
		mixF(hut.Pos.X)
		mixF(hut.Pos.Y)
		mixF(hut.Pos.Z)
		mixF(hut.Right.X)
		mixF(hut.Right.Z)
		mixF(hut.Width)
		mixF(hut.Depth)
		mixU(hut.Seed)
	}
	return h
}

// closeYardCache releases every cached cottage yard mesh (both LOD variants).
// res.buildings only holds pointers into this cache and is not closed
// separately.
func (m *mapResources) closeYardCache() {
	for i := range m.yards {
		m.yards[i].close()
	}
	m.yards = nil
	m.buildings = nil
}

// buildYardMeshProp generates and uploads one cottage yard geometry variant.
func (r *Renderer) buildYardMeshProp(dev *gpu.Device, st *build.Structure, heightAt func(float32, float32) float32, detail bool, label string) (*customProp, error) {
	yardMesh := &mesh.PropMesh{}
	buildmesh.AppendYardStyled(yardMesh, st, heightAt, detail, r.yardStyle)
	if len(yardMesh.Indices) == 0 {
		return nil, nil
	}
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	// W: yard flag + material/roof codes; Z: snow receiver.
	structureMaterial := math3d.Vec4{Z: 1, W: 1}
	identity := math3d.TRS(math3d.Vec3{}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
	return r.uploadCustomProp(dev, label, yardMesh, []math3d.Mat4{identity}, []core.Color{white}, []math3d.Vec4{structureMaterial})
}

// updateBuildingYardLOD reconciles the per-yard mesh cache with the current
// structure list and publishes the active LOD variant of each cottage into
// res.buildings. Existing cached meshes are reused; only a new or changed yard
// generates geometry, and the LOD0 mesh is built lazily on first approach.
func (r *Renderer) updateBuildingYardLOD(dev *gpu.Device, m *mapgen.Map, res *mapResources, near []bool) error {
	if len(res.yards) < len(m.Structures) {
		res.yards = append(res.yards, make([]yardMeshCache, len(m.Structures)-len(res.yards))...)
	}
	if len(res.yards) > len(m.Structures) {
		for i := len(m.Structures); i < len(res.yards); i++ {
			res.yards[i].close()
		}
		res.yards = res.yards[:len(m.Structures)]
	}
	active := res.buildings[:0]
	for i := range m.Structures {
		st := &m.Structures[i]
		entry := &res.yards[i]
		if st.Kind != build.StructureCottage {
			entry.close()
			continue
		}
		fp := structureFingerprint(st)
		if entry.fingerprint != fp {
			entry.close()
			entry.fingerprint = fp
		}
		detail := i < len(near) && near[i]
		var cp *customProp
		if detail {
			if entry.lod0 == nil {
				built, err := r.buildYardMeshProp(dev, st, m.HeightAt, true, fmt.Sprintf("valley.yard_%d_lod0", i))
				if err != nil {
					res.buildings = active
					return err
				}
				entry.lod0 = built
			}
			cp = entry.lod0
		} else {
			if entry.lod1 == nil {
				built, err := r.buildYardMeshProp(dev, st, m.HeightAt, false, fmt.Sprintf("valley.yard_%d_lod1", i))
				if err != nil {
					res.buildings = active
					return err
				}
				entry.lod1 = built
			}
			cp = entry.lod1
		}
		if cp != nil {
			active = append(active, cp)
		}
	}
	res.buildings = active
	return nil
}

// buildPostShadowBatchCached is buildPostShadowBatchStyled with a per-structure
// cache: only structures whose geometry, LOD spacing or fence style changed
// recompute their fence-post positions.
func (r *Renderer) buildPostShadowBatchCached(m *mapgen.Map, res *mapResources, near []bool) (shadowInstanceBatch, int) {
	if len(res.postShadowCache) < len(m.Structures) {
		res.postShadowCache = append(res.postShadowCache, make([]postShadowEntry, len(m.Structures)-len(res.postShadowCache))...)
	}
	if len(res.postShadowCache) > len(m.Structures) {
		res.postShadowCache = res.postShadowCache[:len(m.Structures)]
	}
	var batch shadowInstanceBatch
	posts := 0
	style := r.yardStyle.Fence
	for i := range m.Structures {
		b := &m.Structures[i]
		entry := &res.postShadowCache[i]
		if (b.Kind != build.StructureCottage && b.Kind != build.StructureFarm) || len(b.Poly) == 0 {
			entry.valid = false
			entry.posts = entry.posts[:0]
			continue
		}
		fp := structureFingerprint(b)
		detail := b.Kind == build.StructureCottage && i < len(near) && near[i]
		if !entry.valid || entry.fingerprint != fp || entry.detail != detail || entry.style != style {
			poly := make([][2]float32, len(b.Poly))
			for j, p := range b.Poly {
				poly[j] = [2]float32{p.X, p.Z}
			}
			var gate build.YardGateInfo
			if b.Kind == build.StructureCottage {
				gate = build.YardGate(b)
			}
			nodes := buildmesh.FencePostPositionsStyled(poly, m.HeightAt, detail, style, gate)
			entry.posts = entry.posts[:0]
			for _, p := range nodes {
				entry.posts = append(entry.posts, geom.Vec3{X: p.X, Y: p.Y, Z: p.Z})
			}
			entry.fingerprint = fp
			entry.detail = detail
			entry.style = style
			entry.valid = true
		}
		for _, p := range entry.posts {
			batch.addShadow(p, 0, fencePostShadowHeight, fencePostShadowRadius, fencePostShadowRadius, fencePostShadowStrength, 1, 0, 0)
			posts++
		}
	}
	return batch, posts
}

// uploadShadowBatch writes batch into buf, reusing the existing instance buffer
// when it is valid instead of allocating a new one on every LOD switch.
func (r *Renderer) uploadShadowBatch(dev *gpu.Device, buf **render3d.InstanceBuffer, count *uint32, label string, batch shadowInstanceBatch) error {
	n := len(batch.transforms)
	if n == 0 {
		if *buf != nil {
			_ = (*buf).Close()
			*buf = nil
		}
		*count = 0
		return nil
	}
	if *buf != nil && (*buf).Valid() {
		if err := (*buf).Write(batch.transforms, batch.colors, batch.custom); err != nil {
			return err
		}
		*count = uint32(n)
		return nil
	}
	r.perf.instanceBuffersCreated.Add(1)
	uploaded, uploadedCount, err := batch.upload(r.cx, dev, label)
	if err != nil {
		return err
	}
	*buf = uploaded
	*count = uploadedCount
	return nil
}
