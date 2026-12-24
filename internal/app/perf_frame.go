package app

import "time"

// Frame-interval recorder for the 0.1.6 perf route fixtures (TestPerfRoute).
// It lives in package state instead of valleyApp so the same two files patch
// onto a base worktree for paired measurement; gameplay never reads it and it
// is never a player setting or a save field. Values are written from the
// render goroutine (noteFrame) and copied out through Scope.Post
// (takeFrameTimes).
var perfFrames struct {
	times []time.Duration
	last  time.Time
}

// noteFrame records one real frame interval at the start of a GPU frame.
func noteFrame() {
	now := time.Now()
	if !perfFrames.last.IsZero() {
		perfFrames.times = append(perfFrames.times, now.Sub(perfFrames.last))
	}
	perfFrames.last = now
}

// takeFrameTimes returns and clears the recorded frame intervals.
func takeFrameTimes() []time.Duration {
	out := perfFrames.times
	perfFrames.times = nil
	return out
}
