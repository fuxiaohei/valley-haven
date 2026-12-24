package app

import (
	"testing"
	"time"
)

// TestPerfFrameRecorderRequiresExplicitStart guards r01 R3: the production
// game must not record frame intervals, sampling only happens while a test
// explicitly enabled it, and stopping clears state so a later measurement
// cannot inherit stale samples.
func TestPerfFrameRecorderRequiresExplicitStart(t *testing.T) {
	stopFrameTimes()
	defer stopFrameTimes()

	// Disabled by default: noteFrame must not accumulate anything.
	for i := 0; i < 8; i++ {
		noteFrame()
	}
	if got := len(takeFrameTimes()); got != 0 {
		t.Fatalf("disabled recorder accumulated %d samples, want 0", got)
	}

	startFrameTimes()
	time.Sleep(2 * time.Millisecond)
	noteFrame() // seeds the baseline timestamp
	time.Sleep(2 * time.Millisecond)
	noteFrame()
	time.Sleep(2 * time.Millisecond)
	noteFrame()
	if got := len(takeFrameTimes()); got != 2 {
		t.Fatalf("enabled recorder collected %d samples, want 2", got)
	}
	// Snapshot must not leak into a fresh measurement.
	stopFrameTimes()
	startFrameTimes()
	time.Sleep(2 * time.Millisecond)
	noteFrame()
	time.Sleep(2 * time.Millisecond)
	noteFrame()
	if got := stopFrameTimes(); len(got) != 1 {
		t.Fatalf("fresh measurement collected %d samples, want 1", len(got))
	}

	// Stopped recorder stays silent again.
	for i := 0; i < 8; i++ {
		noteFrame()
	}
	if got := len(takeFrameTimes()); got != 0 {
		t.Fatalf("stopped recorder accumulated %d samples, want 0", got)
	}
}
