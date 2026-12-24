package app

import (
	"sync"
	"sync/atomic"
	"time"
)

// Frame-interval recorder for the 0.1.6 perf route fixtures (TestPerfRoute).
// It is disabled in normal gameplay: noteFrame only reads one atomic flag and
// returns, so the production game never allocates interval history or calls
// the clock per frame. Tests explicitly start sampling, snapshot it and stop
// it (with deferred cleanup) so repeated runs never share samples.
// Values are written from the render goroutine (noteFrame) and copied out
// through Scope.Post / the test goroutine, guarded by mu.
type perfFrameRecorder struct {
	enabled atomic.Bool
	mu      sync.Mutex
	times   []time.Duration
	last    time.Time
}

var perfFrames perfFrameRecorder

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

// startFrameTimes enables sampling with a clean slate. Safe to call again
// between measurement phases (e.g. after warmup) without leaking old samples.
func startFrameTimes() {
	perfFrames.mu.Lock()
	perfFrames.times = nil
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

// stopFrameTimes disables sampling, clears the timestamp and returns the
// remaining intervals. Callers defer it so failures cannot leave recording on.
func stopFrameTimes() []time.Duration {
	perfFrames.enabled.Store(false)
	perfFrames.mu.Lock()
	defer perfFrames.mu.Unlock()
	out := perfFrames.times
	perfFrames.times = nil
	perfFrames.last = time.Time{}
	return out
}
