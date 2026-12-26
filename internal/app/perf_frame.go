package app

import (
	"sync"
	"sync/atomic"
	"time"
)

// Frame-interval recorder for the perf route / benchmark fixtures
// (TestPerfRoute, TestPerfSuite). It is disabled in normal gameplay:
// noteFrame only reads one atomic flag and returns, so the production game
// never allocates interval history or calls the clock per frame. Tests
// explicitly start sampling, snapshot it and stop it (with deferred cleanup)
// so repeated runs never share samples. Values are written from the render
// goroutine (noteFrame / noteFrameWork) and copied out through Scope.Post /
// the test goroutine, guarded by mu.
type perfFrameRecorder struct {
	enabled atomic.Bool
	mu      sync.Mutex
	times   []time.Duration
	// Submitted GPU work recorded after each Draw call (aligned with the
	// frame interval that ended at the next noteFrame call).
	drawCalls []int
	triangles []int
	instances []int
	last      time.Time
}

var perfFrames perfFrameRecorder

// perfFrameReport is a snapshot of one sampling window: real frame intervals
// plus the GPU work submitted by the frames in that window.
type perfFrameReport struct {
	Times     []time.Duration
	DrawCalls []int
	Triangles []int
	Instances []int
}

// noteFrame records one real frame interval at the start of a GPU frame when
// a test has explicitly enabled sampling.
func noteFrame() {
	if !perfFrames.enabled.Load() {
		return
	}
	now := time.Now()
	perfFrames.mu.Lock()
	defer perfFrames.mu.Unlock()
	if !perfFrames.enabled.Load() {
		return
	}
	if !perfFrames.last.IsZero() {
		perfFrames.times = append(perfFrames.times, now.Sub(perfFrames.last))
	}
	perfFrames.last = now
}

// noteFrameWork records the submitted draw calls, triangles and instances of
// the frame just rendered. Production code pays only one atomic load when
// sampling is disabled.
func noteFrameWork(drawCalls, triangles, instances int) {
	if !perfFrames.enabled.Load() {
		return
	}
	perfFrames.mu.Lock()
	defer perfFrames.mu.Unlock()
	if !perfFrames.enabled.Load() {
		return
	}
	perfFrames.drawCalls = append(perfFrames.drawCalls, drawCalls)
	perfFrames.triangles = append(perfFrames.triangles, triangles)
	perfFrames.instances = append(perfFrames.instances, instances)
}

// startFrameTimes enables sampling with a clean slate. Safe to call again
// between measurement phases (e.g. after warmup) without leaking old samples.
func startFrameTimes() {
	perfFrames.mu.Lock()
	perfFrames.times = nil
	perfFrames.drawCalls = nil
	perfFrames.triangles = nil
	perfFrames.instances = nil
	perfFrames.last = time.Time{}
	perfFrames.mu.Unlock()
	perfFrames.enabled.Store(true)
}

// takeFrameTimes returns and clears the currently recorded intervals without
// stopping the sampler; the next interval still continues from the last frame.
func takeFrameTimes() []time.Duration {
	perfFrames.mu.Lock()
	defer perfFrames.mu.Unlock()
	out := perfFrames.times
	perfFrames.times = nil
	return out
}

func resetFrameRecorderLocked() perfFrameReport {
	out := perfFrameReport{
		Times:     perfFrames.times,
		DrawCalls: perfFrames.drawCalls,
		Triangles: perfFrames.triangles,
		Instances: perfFrames.instances,
	}
	perfFrames.times = nil
	perfFrames.drawCalls = nil
	perfFrames.triangles = nil
	perfFrames.instances = nil
	perfFrames.last = time.Time{}
	return out
}

// stopFrameTimes disables sampling, clears the timestamp and returns the
// remaining intervals. Callers defer it so failures cannot leave recording on.
func stopFrameTimes() []time.Duration {
	perfFrames.enabled.Store(false)
	perfFrames.mu.Lock()
	defer perfFrames.mu.Unlock()
	out := perfFrames.times
	resetFrameRecorderLocked()
	return out
}

// stopFrameReport disables sampling and returns intervals together with the
// submitted per-frame GPU work recorded by the same window.
func stopFrameReport() perfFrameReport {
	perfFrames.enabled.Store(false)
	perfFrames.mu.Lock()
	defer perfFrames.mu.Unlock()
	return resetFrameRecorderLocked()
}
