package render

import (
	"encoding/binary"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// Directional shadow receiver pipeline (0.1.6 r02). r01 drew each caster's
// swept patch directly into the screen alpha mask with a depth test against
// the terrain; because the patch's own triangles interpolated across terrain
// ridges, slope fragments dropped below the terrain depth and left moving
// holes (review R1). Subdividing every patch to match the terrain grid fixed
// the holes but multiplied the vertex/triangle workload far past budget.
//
// r02 instead rasterises all caster silhouettes once into a view-fitted,
// world-space orthographic coverage texture (shadowMaskRes²). The terrain
// mesh itself is then drawn again as a depth-equal coverage receiver that
// samples that texture at the exact world xz of each visible terrain
// triangle. The receiver is the real terrain geometry, so it can never dip
// below itself on a slope. The per-caster patch is a single quad: the vertex
// shader maps the corner coordinates affinely into world xz and clip space,
// so a subdivided grid would interpolate exactly the same fragment values
// while submitting 84x the triangles. Coverage still accumulates with MAX
// blending (in the mask texture and in the scene alpha channel together with
// the contact layer), so overlapping shadows keep the single-tint behaviour.
const (
	shadowPatchX       = 1
	shadowPatchZ       = 1
	shadowMaskRes      = 768
	shadowPostMaskRes  = 2048
	shadowMaskMinHalf  = float32(8)
	shadowMaskPadMetre = float32(4)
)

// shadowMaskCacheKey captures every input that changes the rendered contents
// of one directional shadow mask slot: world mapping, sun/shadow lighting and
// the directional caster buffers (via mapRev + casterVersion). Camera drags
// change the mapping; a frozen clock/camera reuses the retained mask textures.
type shadowMaskCacheKey struct {
	mapping       shadowMaskMapping
	sunX          float32
	sunY          float32
	sunZ          float32
	sunIntensity  float32
	dayShadow     float32
	shadowOpacity float32
	mapRev        uint64
	casterVersion uint64
}

type shadowMaskCacheEntry struct {
	valid bool
	key   shadowMaskCacheKey
}

// shadowMaskKeyFor builds the cache key for res's current season from its
// already evaluated DayLighting. It mirrors the values writeScene writes into
// the scene uniform and the mask shader actually reads (sun direction,
// intensity, daylight projection weight + shadow opacity) plus the mapping
// uniform and directional caster generation.
func (r *Renderer) shadowMaskKeyFor(res *mapResources, light environment.DayLighting) shadowMaskCacheKey {
	tune := effectiveSdanTuning(r.sdan, r.sdanSet)
	return shadowMaskCacheKey{
		mapping:       r.shadowMapWritten,
		sunX:          light.SunDir[0],
		sunY:          light.SunDir[1],
		sunZ:          light.SunDir[2],
		sunIntensity:  light.SunIntensity * tune.SunScale,
		dayShadow:     light.DayShadow,
		shadowOpacity: light.ShadowOpacity,
		mapRev:        res.rev,
		casterVersion: r.shadowCasterVersion,
	}
}

// shadowMaskMapping is the world-space rectangle the orthographic shadow mask
// covers for the current camera: a square centred at (CenterX, CenterZ) with
// half-extent Half.
type shadowMaskMapping struct {
	CenterX float32
	CenterZ float32
	Half    float32
}

// shadowMaskBoundsFor computes a world XZ square that contains every terrain
// point visible from the camera. The visible region is the intersection of the
// camera frustum, the playable world XZ box and the conservative terrain height
// slab; its XZ extrema are vertices of that convex polyhedron. Enumerating the
// intersection points of every triple of its 12 bounding planes (6 world box
// + 6 frustum planes) and keeping those inside all half-spaces gives the exact
// convex intersection bounds without relying on the four viewport corner rays
// (which can all miss the map while the map is still visible, r02 review R4).
// If the intersection is empty or degenerate we fall back to the full map.
func shadowMaskBoundsFor(cam *scene3d.Camera, w, h float32) shadowMaskMapping {
	return shadowMaskBoundsForHalf(cam, w, h, float32(mapgen.WorldHalf))
}

func shadowMaskBoundsForHalf(cam *scene3d.Camera, w, h, worldHalf float32) shadowMaskMapping {
	const (
		lowY  = float32(-10)
		highY = float32(60)
	)
	full := func() shadowMaskMapping {
		return shadowMaskMapping{CenterX: 0, CenterZ: 0, Half: worldHalf + shadowMaskPadMetre}
	}
	if cam == nil || w <= 0 || h <= 0 {
		return full()
	}
	boxPlanes := [...]math3d.Plane{
		{Normal: math3d.Vec3{X: 1}, D: worldHalf},  // x >= -worldHalf
		{Normal: math3d.Vec3{X: -1}, D: worldHalf}, // x <= worldHalf
		{Normal: math3d.Vec3{Y: 1}, D: -lowY},      // y >= lowY
		{Normal: math3d.Vec3{Y: -1}, D: highY},     // y <= highY
		{Normal: math3d.Vec3{Z: 1}, D: worldHalf},  // z >= -worldHalf
		{Normal: math3d.Vec3{Z: -1}, D: worldHalf}, // z <= worldHalf
	}
	fr := cam.Frustum()
	var planes [len(boxPlanes) + len(fr.Planes)]math3d.Plane
	copy(planes[:], boxPlanes[:])
	n := len(boxPlanes) + copy(planes[len(boxPlanes):], fr.Planes[:])
	minX, minZ := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxZ := float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	got := false
	const insideTol = float32(0.05)
	for i := 0; i < n; i++ {
		n0 := planes[i].Normal
		for j := i + 1; j < n; j++ {
			n1 := planes[j].Normal
			for k := j + 1; k < n; k++ {
				n2 := planes[k].Normal
				c12 := n1.Cross(n2)
				det := n0.Dot(c12)
				if absF32(det) < 1e-6 {
					continue
				}
				c20 := n2.Cross(n0)
				c01 := n0.Cross(n1)
				b0, b1, b2 := -planes[i].D, -planes[j].D, -planes[k].D
				px := (c12.X*b0 + c20.X*b1 + c01.X*b2) / det
				py := (c12.Y*b0 + c20.Y*b1 + c01.Y*b2) / det
				pz := (c12.Z*b0 + c20.Z*b1 + c01.Z*b2) / det
				p := math3d.Vec3{X: px, Y: py, Z: pz}
				inside := true
				for pi := 0; pi < n; pi++ {
					if planes[pi].SignedDist(p) < -insideTol {
						inside = false
						break
					}
				}
				if !inside {
					continue
				}
				got = true
				if px < minX {
					minX = px
				}
				if px > maxX {
					maxX = px
				}
				if pz < minZ {
					minZ = pz
				}
				if pz > maxZ {
					maxZ = pz
				}
			}
		}
	}
	if !got {
		return full()
	}
	cx := (minX + maxX) * 0.5
	cz := (minZ + maxZ) * 0.5
	halfX := (maxX - minX) * 0.5
	halfZ := (maxZ - minZ) * 0.5
	half := max(halfX, halfZ) + shadowMaskPadMetre
	if half < shadowMaskMinHalf {
		half = shadowMaskMinHalf
	}
	return shadowMaskMapping{CenterX: cx, CenterZ: cz, Half: half}
}

// shadowBoundsCacheKey identifies one view-fitted shadow mask rectangle. The
// bounds depend only on the camera frustum (pos, rot, projection) and the
// viewport size, so an unchanged camera reuses the previous result instead of
// re-running the 12-plane convex intersection every frame.
type shadowBoundsCacheKey struct {
	pos        math3d.Vec3
	rot        math3d.Quat
	projection scene3d.Projection
	w, h       float32
	half       float32
}

type shadowBoundsCache struct {
	valid bool
	key   shadowBoundsCacheKey
	value shadowMaskMapping
}

// shadowMaskMappingFor returns the cached mask rectangle for cam and the given
// viewport, recomputing only when the camera frustum or size changed.
func (r *Renderer) shadowMaskMappingFor(cam *scene3d.Camera, w, h, worldHalf float32) shadowMaskMapping {
	if worldHalf <= 0 {
		worldHalf = float32(mapgen.WorldHalf)
	}
	if cam == nil || w <= 0 || h <= 0 {
		return shadowMaskBoundsForHalf(cam, w, h, worldHalf)
	}
	key := shadowBoundsCacheKey{pos: cam.Pos, rot: cam.Rot, projection: cam.Projection, w: w, h: h, half: worldHalf}
	if r.shadowBounds.valid && r.shadowBounds.key == key {
		return r.shadowBounds.value
	}
	m := shadowMaskBoundsForHalf(cam, w, h, worldHalf)
	r.shadowBounds = shadowBoundsCache{valid: true, key: key, value: m}
	return m
}

// buildShadowPatchBuffers returns the minimal receiver patch used by the mask
// pass: corner coordinates -1..1 on a single cell. The mask vertex shader is
// affine in the corner coordinate, so one quad produces the same interpolated
// world position and clip coordinates as any finer grid.
func buildShadowPatchBuffers() (vertexData, indexData []byte, indexCount uint32) {
	const gx, gz = shadowPatchX + 1, shadowPatchZ + 1
	verts := make([]byte, gx*gz*8)
	for iz := 0; iz < gz; iz++ {
		for ix := 0; ix < gx; ix++ {
			i := (iz*gx + ix) * 8
			binary.LittleEndian.PutUint32(verts[i:], math.Float32bits(float32(ix)/shadowPatchX*2-1))
			binary.LittleEndian.PutUint32(verts[i+4:], math.Float32bits(float32(iz)/shadowPatchZ*2-1))
		}
	}
	indices := make([]uint32, 0, shadowPatchX*shadowPatchZ*6)
	for iz := 0; iz < shadowPatchZ; iz++ {
		for ix := 0; ix < shadowPatchX; ix++ {
			i00 := uint32(iz*gx + ix)
			i10 := i00 + 1
			i01 := i00 + uint32(gx)
			i11 := i01 + 1
			indices = append(indices, i00, i01, i10, i10, i01, i11)
		}
	}
	indexData = make([]byte, len(indices)*4)
	for i, v := range indices {
		binary.LittleEndian.PutUint32(indexData[i*4:], v)
	}
	return verts, indexData, uint32(len(indices))
}

// shadowInstanceBatch accumulates directional shadow instances before one
// upload.
type shadowInstanceBatch struct {
	transforms []math3d.Mat4
	custom     []math3d.Vec4
	colors     []core.Color
}

func (b *shadowInstanceBatch) addInstance(tf math3d.Mat4, castHeight, footU, footV, strength float32, shape, seed byte, corner float32) {
	b.transforms = append(b.transforms, tf)
	b.custom = append(b.custom, math3d.Vec4{X: castHeight, Y: footU, Z: footV, W: strength})
	b.colors = append(b.colors, shadowStyleColor(shape, seed, corner))
}

func (b *shadowInstanceBatch) addShadow(pos geom.Vec3, rotY, castHeight, footU, footV, strength float32, shape, seed byte, corner float32) {
	q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
	b.addInstance(math3d.TRS(
		math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, math3d.Vec3{X: 1, Y: 1, Z: 1}),
		castHeight, footU, footV, strength, shape, seed, corner)
}

func (b *shadowInstanceBatch) upload(cx *core.Scope, dev *gpu.Device, label string) (*render3d.InstanceBuffer, uint32, error) {
	if len(b.transforms) == 0 {
		return nil, 0, nil
	}
	buf, err := render3d.NewInstanceBuffer(cx, dev, render3d.InstanceBufferOptions{
		Label:    label,
		Capacity: len(b.transforms),
		Retained: true,
	})
	if err != nil {
		return nil, 0, err
	}
	if err := buf.Write(b.transforms, b.colors, b.custom); err != nil {
		_ = buf.Close()
		return nil, 0, err
	}
	return buf, uint32(len(b.transforms)), nil
}

func absF32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
