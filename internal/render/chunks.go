package render

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

// Phase 5 spatial chunking for natural props. Props are bucketed into a fixed
// world-space grid. Each camera-change frame tests the chunk AABBs against the
// view frustum and packs only the visible props into each mesh slot's
// persistent instance buffer (one draw per slot, unchanged draw-call count).
// Static cameras reuse the last visible buffers without any work.
const (
	naturalChunkGrid   = 12
	naturalChunkMargin = float32(0.75)
)

// LOD category stored per cached prop so visibility gathering can read the
// current near/far selection without a per-frame map lookup.
const (
	naturalLodNone uint8 = iota
	naturalLodTree
	naturalLodBush
	naturalLodRock
	naturalLodTuft
)

// naturalPropRecord is the immutable per-prop instance metadata kept from map
// upload. Slot/material data is pre-packed into naturalPropCache.records.
type naturalPropRecord struct {
	farSlot    int32
	nearSlot   int32 // -1 when the prop has no detailed LOD variant
	lodKind    uint8
	lodIndex   int32
	sourceKey  uint64
	posX, posZ float32
	baseColor  [3]float32
}

// naturalVisibilityKey identifies the exact camera projection used to produce
// the current visible buffers. ViewProj captures pos/rot/FOV/aspect/viewport
// dependent projection; map resource replacement starts with visKeyValid false.
type naturalVisibilityKey struct {
	vp math3d.Mat4
}

// naturalPropCache holds the CPU-side instance data for natural props, their
// spatial chunks, and reusable per-slot visibility buffers.
type naturalPropCache struct {
	ready        bool
	props        []naturalPropRecord
	records      []byte // len(props) * render3d.InstanceStride, packed once
	alive        []bool // live-stable flags so incremental placements can retire cleared props
	kindStart    [4]int // original first prop ID per kind: trees/bushes/rocks/tufts
	kindLen      [4]int // original prop count per kind
	maxSlotCount []int  // maximum simultaneous members per mesh slot
	chunkBounds  []math3d.AABB
	chunkProps   [][]int32
	visibleData  [][]byte
	chunkVisible []bool
	visKey       naturalVisibilityKey
	visKeyValid  bool
}

// appendNaturalInstanceRecord appends one packed instance record matching
// render3d.AppendInstanceData's layout (matrix, RGBA8 colour, vec4 custom).
func appendNaturalInstanceRecord(dst []byte, tf math3d.Mat4, col core.Color, mat math3d.Vec4) []byte {
	start := len(dst)
	dst = append(dst, make([]byte, render3d.InstanceStride)...)
	rec := dst[start:]
	for i, v := range tf {
		binary.LittleEndian.PutUint32(rec[i*4:], math.Float32bits(v))
	}
	c := uint32(col)
	rec[render3d.InstanceColorOffset+0] = byte(c >> 24)
	rec[render3d.InstanceColorOffset+1] = byte(c >> 16)
	rec[render3d.InstanceColorOffset+2] = byte(c >> 8)
	rec[render3d.InstanceColorOffset+3] = byte(c)
	binary.LittleEndian.PutUint32(rec[render3d.InstanceCustomOffset+0:], math.Float32bits(mat.X))
	binary.LittleEndian.PutUint32(rec[render3d.InstanceCustomOffset+4:], math.Float32bits(mat.Y))
	binary.LittleEndian.PutUint32(rec[render3d.InstanceCustomOffset+8:], math.Float32bits(mat.Z))
	binary.LittleEndian.PutUint32(rec[render3d.InstanceCustomOffset+12:], math.Float32bits(mat.W))
	return dst
}

func chunkIndexFor(x, z float32) int {
	cell := float32(mapgen.WorldSize) / float32(naturalChunkGrid)
	cx := int((x + mapgen.WorldHalf) / cell)
	cz := int((z + mapgen.WorldHalf) / cell)
	if cx < 0 {
		cx = 0
	} else if cx >= naturalChunkGrid {
		cx = naturalChunkGrid - 1
	}
	if cz < 0 {
		cz = 0
	} else if cz >= naturalChunkGrid {
		cz = naturalChunkGrid - 1
	}
	return cz*naturalChunkGrid + cx
}

// addNaturalProp registers one natural prop into the cache and its spatial
// chunk. localBounds is the union of the far/near mesh local bounds.
func (c *naturalPropCache) addNaturalProp(layouts propLayouts, farSlot, nearSlot int, lodKind uint8, lodIndex int32, tf math3d.Mat4, color core.Color, baseColor [3]float32, sourceKey uint64, localBounds math3d.AABB) int32 {
	material := layouts.naturalMaterial(farSlot)
	id := int32(len(c.props))
	c.props = append(c.props, naturalPropRecord{
		farSlot:   int32(farSlot),
		nearSlot:  int32(nearSlot),
		lodKind:   lodKind,
		lodIndex:  lodIndex,
		sourceKey: sourceKey,
		posX:      tf[12],
		posZ:      tf[14],
		baseColor: baseColor,
	})
	c.alive = append(c.alive, true)
	c.records = appendNaturalInstanceRecord(c.records, tf, color, material)
	c.maxSlotCount[farSlot]++
	if nearSlot >= 0 {
		c.maxSlotCount[nearSlot]++
	}
	ci := chunkIndexFor(tf[12], tf[14])
	c.chunkProps[ci] = append(c.chunkProps[ci], id)
	if !localBounds.Empty() {
		world := localBounds.Transform(tf)
		margin := math3d.Vec3{X: naturalChunkMargin, Y: naturalChunkMargin, Z: naturalChunkMargin}
		world = math3d.AABB{Min: world.Min.Sub(margin), Max: world.Max.Add(margin)}
		c.chunkBounds[ci] = c.chunkBounds[ci].Union(world)
	}
	return id
}

func naturalPropNear(lod *naturalLODState, kind uint8, idx int32) bool {
	if idx < 0 || lod == nil {
		return false
	}
	switch kind {
	case naturalLodTree:
		return int(idx) < len(lod.trees) && lod.trees[idx]
	case naturalLodBush:
		return int(idx) < len(lod.bushes) && lod.bushes[idx]
	case naturalLodRock:
		return int(idx) < len(lod.rocks) && lod.rocks[idx]
	case naturalLodTuft:
		return int(idx) < len(lod.tufts) && lod.tufts[idx]
	default:
		return false
	}
}

// gatherNaturalVisible packs the visible props into per-slot byte slices using
// the current LOD selection. It is pure CPU work over already-cached records.
func (c *naturalPropCache) gatherNaturalVisible(frustum math3d.Frustum, lod *naturalLODState, layouts propLayouts) {
	if len(c.visibleData) != layouts.total {
		c.visibleData = make([][]byte, layouts.total)
	}
	for slot := range c.visibleData {
		c.visibleData[slot] = c.visibleData[slot][:0]
	}
	if len(c.chunkVisible) != len(c.chunkProps) {
		c.chunkVisible = make([]bool, len(c.chunkProps))
	}
	for ci := range c.chunkProps {
		if len(c.chunkProps[ci]) == 0 || c.chunkBounds[ci].Empty() {
			c.chunkVisible[ci] = false
			continue
		}
		c.chunkVisible[ci] = frustum.IntersectsAABB(c.chunkBounds[ci])
	}
	for ci, ids := range c.chunkProps {
		if !c.chunkVisible[ci] {
			continue
		}
		for _, id := range ids {
			if c.alive != nil && (int(id) >= len(c.alive) || !c.alive[id]) {
				continue
			}
			p := &c.props[id]
			slot := int(p.farSlot)
			if p.nearSlot >= 0 && p.lodKind != naturalLodNone && naturalPropNear(lod, p.lodKind, p.lodIndex) {
				slot = int(p.nearSlot)
			}
			start := int(id) * render3d.InstanceStride
			c.visibleData[slot] = append(c.visibleData[slot], c.records[start:start+render3d.InstanceStride]...)
		}
	}
}

// uploadNaturalVisible republishes the gathered visible bytes into each slot's
// persistent instance buffer and updates instCounts.
func (r *Renderer) uploadNaturalVisible(dev *gpu.Device, res *mapResources) error {
	nc := &res.natural
	if len(res.instances) != r.layouts.total {
		res.instances = make([]*render3d.InstanceBuffer, r.layouts.total)
		res.instCounts = make([]uint32, r.layouts.total)
	}
	for slot := range nc.visibleData {
		data := nc.visibleData[slot]
		n := len(data) / render3d.InstanceStride
		if n == 0 {
			res.instCounts[slot] = 0
			continue
		}
		buf := res.instances[slot]
		if buf == nil {
			capWant := nc.maxSlotCount[slot]
			if capWant < n {
				capWant = n
			}
			r.perf.instanceBuffersCreated.Add(1)
			created, err := render3d.NewInstanceBuffer(r.cx, dev, render3d.InstanceBufferOptions{
				Label:    fmt.Sprintf("valley.inst%d", slot),
				Capacity: capWant,
				Retained: true,
			})
			if err != nil {
				return fmt.Errorf("natural visible slot %d: %w", slot, err)
			}
			res.instances[slot] = created
			buf = created
		}
		if err := buf.UploadBytes(data); err != nil {
			return fmt.Errorf("natural visible slot %d: %w", slot, err)
		}
		res.instCounts[slot] = uint32(n)
	}
	return nil
}

// rebuildNaturalVisibility culls the natural-prop chunks against cam's frustum
// and re-uploads only the visible instances. The camera ViewProj is the cache
// key, so static cameras pay nothing after the first frame.
func (r *Renderer) rebuildNaturalVisibility(dev *gpu.Device, res *mapResources, cam *scene3d.Camera) error {
	if dev == nil || res == nil || cam == nil || !res.natural.ready || len(res.instances) != r.layouts.total {
		return nil
	}
	key := naturalVisibilityKey{vp: cam.ViewProj()}
	nc := &res.natural
	if nc.visKeyValid && nc.visKey == key {
		return nil
	}
	start := time.Now()
	frustum := math3d.FrustumFromMat4(key.vp)
	if cam.Projection.ReversedZ {
		frustum.Planes[math3d.FrustumNear], frustum.Planes[math3d.FrustumFar] = frustum.Planes[math3d.FrustumFar], frustum.Planes[math3d.FrustumNear]
	}
	nc.gatherNaturalVisible(frustum, &res.lod, r.layouts)
	if err := r.uploadNaturalVisible(dev, res); err != nil {
		return err
	}
	nc.visKey, nc.visKeyValid = key, true
	r.perf.visibilityRebuilds.Add(1)
	r.perf.visibilityRebuildNanos.Add(time.Since(start).Nanoseconds())
	return nil
}

// updateNaturalLOD recomputes the near/far LOD selection when the camera/map
// key changes, then refreshes the frustum-culled visible instance buffers.
func (r *Renderer) updateNaturalLOD(dev *gpu.Device, m *mapgen.Map, res *mapResources, cam *scene3d.Camera, viewH int) error {
	if dev == nil || m == nil || res == nil || !res.lod.ready || len(res.instances) != r.layouts.total {
		return nil
	}
	var key lodCacheKey
	keyValid := cam != nil
	lodChanged := false
	if keyValid {
		key = makeLODCacheKey(cam, viewH, res.rev)
	}
	if !keyValid || !r.lod.naturalKeyValid || r.lod.naturalKey != key {
		selectStart := time.Now()
		changed := selectNaturalLODInto(m, cam, viewH, res.lod, &r.lod.naturalScratch)
		if changed {
			old := res.lod
			res.lod = r.lod.naturalScratch
			r.lod.naturalScratch = old
			lodChanged = true
			r.perf.naturalLODRebuilds.Add(1)
			r.perf.naturalLODRebuildNanos.Add(time.Since(selectStart).Nanoseconds())
		}
		if keyValid {
			r.lod.naturalKey, r.lod.naturalKeyValid = key, true
		}
	}
	if lodChanged {
		res.natural.visKeyValid = false
	}
	return r.rebuildNaturalVisibility(dev, res, cam)
}
