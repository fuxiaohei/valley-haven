package render

import "sync/atomic"

// RenderPerfStats is a diagnostic snapshot for the perf benchmark suite
// (Phase 0). Frame work counters are cheap atomics updated on the render
// goroutine; cumulative rebuild counters only change when GPU resources or
// LOD batches are rebuilt, so keeping them in production costs nothing on the
// steady-state path.
type RenderPerfStats struct {
	// Last frame work submitted to the GPU (draw calls, triangles and
	// instances across every render pass of one Draw call).
	DrawCalls int64
	Triangles int64
	Instances int64

	// Cumulative resource rebuild counters since setup / ResetPerfCounters.
	MapUploads             int64
	MapUpdates             int64
	InstanceBuffersCreated int64
	NaturalLODRebuilds     int64
	BuildingLODRebuilds    int64
	ContactRebuilds        int64
	ShadowMaskRenders      int64
	VisibilityRebuilds     int64

	// Cumulative wall time spent in the CPU-side rebuild paths.
	MapUpdateNanos          int64
	NaturalLODRebuildNanos  int64
	BuildingLODRebuildNanos int64
	ContactRebuildNanos     int64
	VisibilityRebuildNanos  int64

	// 0.2.4 falling petals/leaves: peak submitted instance count and number
	// of frames that submitted at least one falling instance since the last
	// ResetPerfCounters. Diagnostic only; the draw path does not read them.
	FallingPeak       int64
	FallingDrawFrames int64

	// 0.2.5 ambient life: per-kind peak submitted instance counts and the
	// number of frames that submitted at least one life sprite.
	LifeFireflyPeak   int64
	LifeButterflyPeak int64
	LifeBirdPeak      int64
	LifeDrawFrames    int64

	// 0.3.1 asset preview: full preview scene rebuilds (category, asset,
	// mount, seed, season or theme changes), the number of preview GPU props
	// currently uploaded (one per static batch, actor/state stage part or
	// attachment), and the peak number of single-instance dynamic part
	// updates submitted in one preview frame since ResetPerfCounters.
	PreviewBuilds      int64
	PreviewSlots       int64
	PreviewDynamicPeak int64
}

type renderPerfCounters struct {
	frameDrawCalls atomic.Int64
	frameTriangles atomic.Int64
	frameInstances atomic.Int64

	mapUploads             atomic.Int64
	mapUpdates             atomic.Int64
	instanceBuffersCreated atomic.Int64
	naturalLODRebuilds     atomic.Int64
	buildingLODRebuilds    atomic.Int64
	contactRebuilds        atomic.Int64
	shadowMaskRenders      atomic.Int64
	visibilityRebuilds     atomic.Int64

	mapUpdateNanos          atomic.Int64
	naturalLODRebuildNanos  atomic.Int64
	buildingLODRebuildNanos atomic.Int64
	contactRebuildNanos     atomic.Int64
	visibilityRebuildNanos  atomic.Int64

	fallingPeak       atomic.Int64
	fallingDrawFrames atomic.Int64

	lifeFireflyPeak   atomic.Int64
	lifeButterflyPeak atomic.Int64
	lifeBirdPeak      atomic.Int64
	lifeDrawFrames    atomic.Int64

	previewBuilds      atomic.Int64
	previewSlots       atomic.Int64
	previewDynamicPeak atomic.Int64
}

// beginFrameWork resets the per-frame submitted work counters at the start of
// a Draw call.
func (r *Renderer) beginFrameWork() {
	r.perf.frameDrawCalls.Store(0)
	r.perf.frameTriangles.Store(0)
	r.perf.frameInstances.Store(0)
}

// countDraw records one submitted draw call and its triangle/instance count.
// The perf-frame recorder reads the accumulated values after Draw returns, so
// these atomics never allocate.
func (r *Renderer) countDraw(triangles, instances int) {
	r.perf.frameDrawCalls.Add(1)
	if triangles > 0 {
		r.perf.frameTriangles.Add(int64(triangles))
	}
	if instances > 0 {
		r.perf.frameInstances.Add(int64(instances))
	}
}

// FrameWork returns the submitted draw calls, triangles and instances of the
// most recent Draw call.
func (r *Renderer) FrameWork() (drawCalls, triangles, instances int64) {
	if r == nil {
		return 0, 0, 0
	}
	return r.perf.frameDrawCalls.Load(), r.perf.frameTriangles.Load(), r.perf.frameInstances.Load()
}

// PerfStats returns a snapshot of the renderer perf counters.
func (r *Renderer) PerfStats() RenderPerfStats {
	if r == nil {
		return RenderPerfStats{}
	}
	return RenderPerfStats{
		DrawCalls:               r.perf.frameDrawCalls.Load(),
		Triangles:               r.perf.frameTriangles.Load(),
		Instances:               r.perf.frameInstances.Load(),
		MapUploads:              r.perf.mapUploads.Load(),
		MapUpdates:              r.perf.mapUpdates.Load(),
		InstanceBuffersCreated:  r.perf.instanceBuffersCreated.Load(),
		NaturalLODRebuilds:      r.perf.naturalLODRebuilds.Load(),
		BuildingLODRebuilds:     r.perf.buildingLODRebuilds.Load(),
		ContactRebuilds:         r.perf.contactRebuilds.Load(),
		ShadowMaskRenders:       r.perf.shadowMaskRenders.Load(),
		VisibilityRebuilds:      r.perf.visibilityRebuilds.Load(),
		MapUpdateNanos:          r.perf.mapUpdateNanos.Load(),
		NaturalLODRebuildNanos:  r.perf.naturalLODRebuildNanos.Load(),
		BuildingLODRebuildNanos: r.perf.buildingLODRebuildNanos.Load(),
		ContactRebuildNanos:     r.perf.contactRebuildNanos.Load(),
		VisibilityRebuildNanos:  r.perf.visibilityRebuildNanos.Load(),
		FallingPeak:             r.perf.fallingPeak.Load(),
		FallingDrawFrames:       r.perf.fallingDrawFrames.Load(),
		LifeFireflyPeak:         r.perf.lifeFireflyPeak.Load(),
		LifeButterflyPeak:       r.perf.lifeButterflyPeak.Load(),
		LifeBirdPeak:            r.perf.lifeBirdPeak.Load(),
		LifeDrawFrames:          r.perf.lifeDrawFrames.Load(),
		PreviewBuilds:           r.perf.previewBuilds.Load(),
		PreviewSlots:            r.perf.previewSlots.Load(),
		PreviewDynamicPeak:      r.perf.previewDynamicPeak.Load(),
	}
}

// recordFalling notes one submitted falling batch for the perf counters.
// recordLife notes one submitted ambient-life batch for the perf counters.
func (r *Renderer) recordLife(c lifeCounts) {
	r.perf.lifeDrawFrames.Add(1)
	bump := func(counter *atomic.Int64, v int) {
		for {
			cur := counter.Load()
			if int64(v) <= cur || counter.CompareAndSwap(cur, int64(v)) {
				return
			}
		}
	}
	bump(&r.perf.lifeFireflyPeak, c.fireflies)
	bump(&r.perf.lifeButterflyPeak, c.butterflies)
	bump(&r.perf.lifeBirdPeak, c.birds)
}

func (r *Renderer) recordFalling(count int) {
	if r == nil || count <= 0 {
		return
	}
	r.perf.fallingDrawFrames.Add(1)
	for {
		cur := r.perf.fallingPeak.Load()
		if int64(count) <= cur || r.perf.fallingPeak.CompareAndSwap(cur, int64(count)) {
			return
		}
	}
}

// ResetPerfCounters clears the cumulative rebuild counters so a benchmark
// scenario can measure deltas. Per-frame work counters always reset per Draw.
func (r *Renderer) ResetPerfCounters() {
	if r == nil {
		return
	}
	r.perf.mapUploads.Store(0)
	r.perf.mapUpdates.Store(0)
	r.perf.instanceBuffersCreated.Store(0)
	r.perf.naturalLODRebuilds.Store(0)
	r.perf.buildingLODRebuilds.Store(0)
	r.perf.contactRebuilds.Store(0)
	r.perf.shadowMaskRenders.Store(0)
	r.perf.visibilityRebuilds.Store(0)
	r.perf.mapUpdateNanos.Store(0)
	r.perf.naturalLODRebuildNanos.Store(0)
	r.perf.buildingLODRebuildNanos.Store(0)
	r.perf.contactRebuildNanos.Store(0)
	r.perf.visibilityRebuildNanos.Store(0)
	r.perf.fallingPeak.Store(0)
	r.perf.fallingDrawFrames.Store(0)
	r.perf.lifeFireflyPeak.Store(0)
	r.perf.lifeButterflyPeak.Store(0)
	r.perf.lifeBirdPeak.Store(0)
	r.perf.lifeDrawFrames.Store(0)
	r.perf.previewBuilds.Store(0)
	r.perf.previewDynamicPeak.Store(0)
}
