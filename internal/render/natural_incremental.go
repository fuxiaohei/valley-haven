package render

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

// Phase 6 incremental natural-prop updates. Player placements only remove
// props inside the new yard/farm/road footprint and preserve the order and
// values of every surviving prop. The cache keeps stable record IDs plus the
// original source key / kind ordering so a placement can retire just the
// removed props without re-packing all ~40k instance records or recreating
// the per-slot GPU buffers.

// naturalPropChange reports which natural-prop classes lost at least one
// member during an incremental update. Trees drive the canopy shade map,
// trees/bushes/rocks drive contact patches and directional mask casters, and
// tufts only affect the visible prop instance records.
type naturalPropChange struct {
	trees, bushes, rocks, tufts                             bool
	removedTrees, removedBushes, removedRocks, removedTufts int
	// removedTuftSites carries the cleared flower/grass tufts' stable keys and
	// old positions so the 0.2.5 life caches can retire their home points
	// without scanning the whole map.
	removedTuftSites []lifeRemovedTuft
}

func (c naturalPropChange) any() bool {
	return c.trees || c.bushes || c.rocks || c.tufts
}

func (c naturalPropChange) contact() bool {
	return c.trees || c.bushes || c.rocks
}

const (
	naturalSourceSeed  uint64 = 0xcbf29ce484222325
	naturalSourcePrime uint64 = 0x100000001b3
)

func naturalKeyMix(h, v uint64) uint64 {
	h ^= v
	h *= naturalSourcePrime
	h ^= h >> 29
	return h
}

func naturalKeyFloat(h uint64, v float32) uint64 {
	return naturalKeyMix(h, uint64(math.Float32bits(v)))
}

func naturalKeyVec3(h uint64, v mapgen.Vec3) uint64 {
	h = naturalKeyFloat(h, v.X)
	h = naturalKeyFloat(h, v.Y)
	return naturalKeyFloat(h, v.Z)
}

func naturalKeyColor(h uint64, c [3]float32) uint64 {
	h = naturalKeyFloat(h, c[0])
	h = naturalKeyFloat(h, c[1])
	return naturalKeyFloat(h, c[2])
}

func cachedSourceTint(color, source [3]float32) [3]float32 {
	if source == ([3]float32{}) {
		return color
	}
	return source
}

func treeSourceKey(t *mapgen.Tree) uint64 {
	h := naturalKeyMix(naturalSourceSeed, uint64(t.Kind))
	h = naturalKeyVec3(h, t.Pos)
	h = naturalKeyFloat(h, t.Scale)
	h = naturalKeyFloat(h, t.RotY)
	return naturalKeyColor(h, cachedSourceTint(t.Color, t.SourceColor))
}

func bushSourceKey(b *mapgen.Bush) uint64 {
	h := naturalKeyVec3(naturalSourceSeed, b.Pos)
	h = naturalKeyFloat(h, b.Scale)
	h = naturalKeyFloat(h, b.RotY)
	return naturalKeyColor(h, cachedSourceTint(b.Color, b.SourceColor))
}

func rockSourceKey(rk *mapgen.Rock) uint64 {
	h := naturalKeyMix(naturalSourceSeed, uint64(rk.Variant))
	h = naturalKeyVec3(h, rk.Pos)
	h = naturalKeyFloat(h, rk.Scale)
	h = naturalKeyFloat(h, rk.RotY)
	h = naturalKeyColor(h, cachedSourceTint(rk.Color, rk.SourceColor))
	return h
}

func tuftSourceKey(tf *mapgen.Tuft) uint64 {
	h := naturalKeyMix(naturalSourceSeed, uint64(tf.Kind))
	h = naturalKeyVec3(h, tf.Pos)
	h = naturalKeyFloat(h, tf.Scale)
	h = naturalKeyFloat(h, tf.RotY)
	return naturalKeyColor(h, cachedSourceTint(tf.Color, tf.SourceColor))
}

// writeNaturalRecordColor overwrites the packed RGBA8 colour of one cached
// compact instance record with the same byte order as the packer.
func writeNaturalRecordColor(rec []byte, col core.Color) {
	writePropInstanceColor(rec, col)
}

// matchNaturalKind matches the new map props of one kind against the cache's
// stable records. newProps is always a subsequence of the previous alive
// props for placement updates; missing old props are retired and surviving
// records get their lodIndex remapped to the new map slice index. On false the
// caller falls back to a full instance rebuild (the cache may be partially
// mutated, which the fallback discards).
func (c *naturalPropCache) matchNaturalKind(kind, newLen int, keyAt func(int) uint64, onRemoved func(*naturalPropRecord)) (removed int, ok bool) {
	if kind < 0 || kind >= len(c.kindStart) {
		return 0, false
	}
	start := c.kindStart[kind]
	end := start + c.kindLen[kind]
	if start < 0 || end < start || end > len(c.props) || len(c.alive) != len(c.props) {
		return 0, false
	}
	aliveBefore := 0
	for i := start; i < end; i++ {
		if c.alive[i] {
			aliveBefore++
		}
	}
	i := start
	matched := 0
	for j := 0; j < newLen; j++ {
		key := keyAt(j)
		for i < end {
			if !c.alive[i] {
				i++
				continue
			}
			if c.props[i].sourceKey == key {
				break
			}
			// This old prop is not in the new map: retire it before matching
			// the next surviving prop in order.
			if c.alive[i] && onRemoved != nil {
				onRemoved(&c.props[i])
			}
			c.alive[i] = false
			i++
		}
		if i >= end {
			return 0, false
		}
		c.props[i].prevLodIndex = c.props[i].lodIndex
		c.props[i].lodIndex = int32(j)
		i++
		matched++
	}
	for ; i < end; i++ {
		if c.alive[i] {
			if onRemoved != nil {
				onRemoved(&c.props[i])
			}
			c.alive[i] = false
		}
	}
	if matched != aliveBefore {
		removed = aliveBefore - matched
	}
	return removed, true
}

// applyNaturalRemovals incrementally retires the natural props cleared by a
// placement and remaps LOD indices for the surviving records. It is pure CPU
// work over the cached record metadata; instance bytes and chunk membership
// stay stable (gather skips retired IDs).
func (c *naturalPropCache) applyNaturalRemovals(m *mapgen.Map) (naturalPropChange, bool) {
	var change naturalPropChange
	if c == nil || !c.ready || m == nil || len(c.alive) != len(c.props) {
		return change, false
	}
	var ok bool
	change.removedTrees, ok = c.matchNaturalKind(0, len(m.Trees), func(j int) uint64 { return treeSourceKey(&m.Trees[j]) }, nil)
	if !ok {
		return naturalPropChange{}, false
	}
	change.removedBushes, ok = c.matchNaturalKind(1, len(m.Bushes), func(j int) uint64 { return bushSourceKey(&m.Bushes[j]) }, nil)
	if !ok {
		return naturalPropChange{}, false
	}
	change.removedRocks, ok = c.matchNaturalKind(2, len(m.Rocks), func(j int) uint64 { return rockSourceKey(&m.Rocks[j]) }, nil)
	if !ok {
		return naturalPropChange{}, false
	}
	var removedSites []lifeRemovedTuft
	change.removedTufts, ok = c.matchNaturalKind(3, len(m.Tufts), func(j int) uint64 { return tuftSourceKey(&m.Tufts[j]) }, func(rec *naturalPropRecord) {
		removedSites = append(removedSites, lifeRemovedTuft{key: rec.sourceKey, x: rec.posX, z: rec.posZ})
	})
	if !ok {
		return naturalPropChange{}, false
	}
	change.removedTuftSites = removedSites
	change.trees = change.removedTrees > 0
	change.bushes = change.removedBushes > 0
	change.rocks = change.removedRocks > 0
	change.tufts = change.removedTufts > 0
	return change, true
}

// recolorTuftsForShade updates every surviving tuft's packed instance colour
// from its stored base palette colour and the current canopy shade grid. It
// matches the colour a full upload computes for the same map/shade state.
func (c *naturalPropCache) recolorTuftsForShade(shade []float32) {
	if c == nil || len(c.alive) != len(c.props) {
		return
	}
	start := c.kindStart[3]
	end := start + c.kindLen[3]
	if start < 0 || end < start || end > len(c.props) {
		return
	}
	for id := start; id < end; id++ {
		if !c.alive[id] {
			continue
		}
		rec := &c.props[id]
		col := shadeTuftColor(rec.baseColor, shadeAtLayout(shade, rec.posX, rec.posZ, c.layout))
		off := id * propInstanceStride
		if off >= 0 && off+propInstanceStride <= len(c.records) {
			writeNaturalRecordColor(c.records[off:off+propInstanceStride], col)
		}
	}
}

// updateNaturalPropsIncremental applies natural-prop removals after a
// placement without rebuilding the full instance cache. It updates derived
// layers only for the affected classes (tree shade + tuft colour, mask
// casters and the caller-scheduled contact patch rebuild) and leaves GPU slot
// buffers untouched so the next visibility pass rewrites them in place.
func (r *Renderer) updateNaturalPropsIncremental(dev *gpu.Device, m *mapgen.Map, res *mapResources) (naturalPropChange, bool, error) {
	if dev == nil || m == nil || res == nil || !res.natural.ready || len(res.instances) != r.layouts.total {
		return naturalPropChange{}, false, nil
	}
	change, ok := res.natural.applyNaturalRemovals(m)
	if !ok {
		return naturalPropChange{}, false, nil
	}
	// 0.2.4: every successful incremental placement refreshes falling state.
	// Cleared trees drop their sources (and therefore every in-flight petal or
	// leaf from them) immediately; a new cottage, yard or road refreshes the
	// occupied cell cache even when no tree was removed, so a previously open
	// landing path now ends/fades at the structure.
	if res.falling.ready {
		if change.trees {
			res.falling.retainSources(m)
		}
		res.falling.refreshOccupancy(m)
	}
	// 0.2.5: every successful placement retires cleared grass/flower home
	// points (promoting a surviving candidate in the same 5 m cell where one
	// exists) and refreshes structure-cell occupancy for the current-position
	// water/yard/road checks.
	if res.life.ready {
		if len(change.removedTuftSites) > 0 {
			res.life.removeTufts(change.removedTuftSites)
		}
		res.life.refreshOccupancy(m)
	}
	if !change.any() {
		return change, true, nil
	}
	if change.trees {
		shade := r.buildShadeGridForMap(m)
		if err := r.uploadShadeMap(dev, m, res, shade); err != nil {
			return naturalPropChange{}, false, err
		}
		res.natural.recolorTuftsForShade(shade)
	}
	if change.contact() {
		if err := r.uploadNaturalShadowBatches(dev, m, res); err != nil {
			return naturalPropChange{}, false, err
		}
		r.shadowCasterVersion++
	}
	// Preserve per-prop LOD and far-cull hysteresis across the index shift
	// instead of starting every surviving prop as "freshly visible".
	res.lod = res.natural.remapNaturalLOD(res.lod, m)
	r.lod.naturalKeyValid = false
	res.natural.visKeyValid = false
	return change, true, nil
}

// remapNaturalLOD maps the previous map-indexed LOD/cull flags onto the new
// surviving prop indices after removals. Retired props vanish with their
// flags; every surviving prop keeps its exact near-LOD and hide-hysteresis
// state so a placement cannot flash far vegetation back into view.
func (c *naturalPropCache) remapNaturalLOD(prev naturalLODState, m *mapgen.Map) naturalLODState {
	next := naturalLODState{
		ready:      prev.ready,
		trees:      make([]bool, len(m.Trees)),
		treeCoarse: make([]bool, len(m.Trees)),
		bushes:     make([]bool, len(m.Bushes)),
		rocks:      make([]bool, len(m.Rocks)),
		tufts:      make([]bool, len(m.Tufts)),
		hideTrees:  make([]bool, len(m.Trees)),
		hideBushes: make([]bool, len(m.Bushes)),
		hideRocks:  make([]bool, len(m.Rocks)),
		hideTufts:  make([]bool, len(m.Tufts)),
	}
	if c == nil || len(c.alive) != len(c.props) {
		return next
	}
	copyKind := func(kind int, oldNear, oldCoarse, oldHide, newNear, newCoarse, newHide []bool) {
		if kind < 0 || kind >= len(c.kindStart) {
			return
		}
		start := c.kindStart[kind]
		end := start + c.kindLen[kind]
		if start < 0 || end < start || end > len(c.props) {
			return
		}
		for id := start; id < end; id++ {
			if !c.alive[id] {
				continue
			}
			rec := &c.props[id]
			oldIdx, newIdx := int(rec.prevLodIndex), int(rec.lodIndex)
			if oldIdx >= 0 && oldIdx < len(oldNear) && newIdx >= 0 && newIdx < len(newNear) {
				newNear[newIdx] = oldNear[oldIdx]
			}
			if oldIdx >= 0 && oldIdx < len(oldCoarse) && newIdx >= 0 && newIdx < len(newCoarse) {
				newCoarse[newIdx] = oldCoarse[oldIdx]
			}
			if oldIdx >= 0 && oldIdx < len(oldHide) && newIdx >= 0 && newIdx < len(newHide) {
				newHide[newIdx] = oldHide[oldIdx]
			}
		}
	}
	copyKind(0, prev.trees, prev.treeCoarse, prev.hideTrees, next.trees, next.treeCoarse, next.hideTrees)
	copyKind(1, prev.bushes, nil, prev.hideBushes, next.bushes, nil, next.hideBushes)
	copyKind(2, prev.rocks, nil, prev.hideRocks, next.rocks, nil, next.hideRocks)
	copyKind(3, prev.tufts, nil, prev.hideTufts, next.tufts, nil, next.hideTufts)
	return next
}
