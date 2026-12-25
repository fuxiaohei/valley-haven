package render

import "sync/atomic"

// RenderResourceStats is a test/diagnostic snapshot of offscreen target and
// previous-map resource lifecycles. Production code never displays it; resize,
// season transition and shutdown tests use it to prove old resources are closed
// instead of leaking across target/device rebuilds.
type RenderResourceStats struct {
	PostTargetCreated       int64
	PostTargetClosed        int64
	TransitionTargetCreated int64
	TransitionTargetClosed  int64
	PreviousMapClosed       int64
}

type renderResourceCounters struct {
	postCreated       atomic.Int64
	postClosed        atomic.Int64
	transitionCreated atomic.Int64
	transitionClosed  atomic.Int64
	previousClosed    atomic.Int64
}

// ResourceStats returns the current renderer resource lifecycle counters.
func (r *Renderer) ResourceStats() RenderResourceStats {
	if r == nil {
		return RenderResourceStats{}
	}
	return RenderResourceStats{
		PostTargetCreated:       r.resourceStats.postCreated.Load(),
		PostTargetClosed:        r.resourceStats.postClosed.Load(),
		TransitionTargetCreated: r.resourceStats.transitionCreated.Load(),
		TransitionTargetClosed:  r.resourceStats.transitionClosed.Load(),
		PreviousMapClosed:       r.resourceStats.previousClosed.Load(),
	}
}
