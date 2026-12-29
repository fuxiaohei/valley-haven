package artreview

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/preview"
)

// previewPost applies a preview selection on the app's reactive goroutine and
// flushes it with the short advance used by the other preview fixtures.
func previewPost(app *nsgotest.App, work func()) {
	app.Post(work)
	app.Advance(16 * time.Millisecond)
}

// TestPreviewAssetLifecycleKeepsMapCacheAndFreesGPU drives the title preview
// with a real GPU and checks the 0.3.1 runtime guarantees from step 15:
//   - switching action/state/pause updates dynamic parts without rebuilding;
//   - switching asset/category rebuilds exactly once and replaces, not stacks,
//     the uploaded preview resources;
//   - closing the preview releases its preview-only GPU props on the next map
//     frame and leaves the generated map and its caches untouched.
func TestPreviewAssetLifecycleKeepsMapCacheAndFreesGPU(t *testing.T) {
	if nsgotest.Target() == "" {
		// The headless software rasterizer needs minutes per preview frame at
		// this size and would time out the full suite; this check is real-GPU
		// evidence, run it with -target macos.
		t.Skip("real GPU preview lifecycle: run with -target macos")
	}
	t.Setenv("VALLEYHAVEN_TITLE", "1")
	t.Setenv("VALLEYHAVEN_SEED", "427")
	t.Setenv("VALLEYHAVEN_SEASON", "4")
	app, a := startValley(t, nsgotest.Size(640, 360))
	if a.Map() == nil {
		t.Fatal("title backdrop map missing; cannot verify the preview leaves the map cache alone")
	}
	mapBefore := a.Map()
	revBefore := a.MapRev()
	base := a.Render().PerfStats()

	app.Press("id:title-preview")
	app.Advance(180 * time.Millisecond)
	app.Find("id:preview-screen")

	// Residents: enter, then measure steady-state interaction.
	previewPost(app, func() { a.PreviewSelectCategory("residents") })
	app.Advance(160 * time.Millisecond)
	stats := a.Render().PerfStats()
	if stats.PreviewSlots <= 0 || stats.PreviewDynamicPeak <= 0 {
		t.Fatalf("residents preview stats = slots %d peak %d, want both positive", stats.PreviewSlots, stats.PreviewDynamicPeak)
	}
	residentSlots := stats.PreviewSlots

	// Walk + pause/resume only rewrite the dynamic single-instance buffers.
	before := a.Render().PerfStats()
	previewPost(app, func() { a.PreviewSelectAction("walk") })
	app.Advance(95 * time.Millisecond)
	previewPost(app, func() { a.PreviewSetPaused(true) })
	app.Advance(64 * time.Millisecond)
	previewPost(app, func() { a.PreviewSetPaused(false) })
	app.Advance(64 * time.Millisecond)
	stats = a.Render().PerfStats()
	if stats.PreviewBuilds != before.PreviewBuilds {
		t.Fatalf("action/pause switches rebuilt %d times, want 0", stats.PreviewBuilds-before.PreviewBuilds)
	}
	if stats.PreviewSlots != residentSlots {
		t.Fatalf("residents slots changed after action/pause: %d -> %d", residentSlots, stats.PreviewSlots)
	}

	// Asset switch rebuilds once and keeps the uploaded slot count bounded.
	before = a.Render().PerfStats()
	previewPost(app, func() { a.PreviewSelectAsset("resident-start-b") })
	app.Advance(160 * time.Millisecond)
	stats = a.Render().PerfStats()
	if got := stats.PreviewBuilds - before.PreviewBuilds; got != 1 {
		t.Fatalf("resident asset switch rebuilt %d times, want 1", got)
	}
	if stats.PreviewSlots != residentSlots {
		t.Fatalf("resident slots after asset switch = %d, want %d (old resources must be replaced)", stats.PreviewSlots, residentSlots)
	}

	// Nodes: category switch rebuilds once; state switches do not rebuild.
	before = a.Render().PerfStats()
	previewPost(app, func() { a.PreviewSelectCategory("nodes") })
	app.Advance(160 * time.Millisecond)
	stats = a.Render().PerfStats()
	if got := stats.PreviewBuilds - before.PreviewBuilds; got != 1 {
		t.Fatalf("nodes category switch rebuilt %d times, want 1", got)
	}
	previewPost(app, func() { a.PreviewSelectAsset("resource-mushroom-patch") })
	app.Advance(160 * time.Millisecond)
	before = a.Render().PerfStats()
	mushroomSlots := before.PreviewSlots
	if mushroomSlots <= 0 {
		t.Fatalf("mushroom preview slots = %d, want positive", mushroomSlots)
	}
	for _, state := range []string{"grow", "depleted", preview.StateAuto} {
		previewPost(app, func() { a.PreviewSelectState(state) })
		app.Advance(96 * time.Millisecond)
	}
	stats = a.Render().PerfStats()
	if got := stats.PreviewBuilds - before.PreviewBuilds; got != 0 {
		t.Fatalf("node state switches rebuilt %d times, want 0", got)
	}
	if stats.PreviewSlots != mushroomSlots {
		t.Fatalf("mushroom slots after state switches = %d, want %d", stats.PreviewSlots, mushroomSlots)
	}

	// Stockpile group switch selects stock-log-pile and rebuilds exactly once.
	before = a.Render().PerfStats()
	previewPost(app, func() { a.PreviewSelectGroup(preview.NodeGroupStockpiles) })
	app.Advance(160 * time.Millisecond)
	stats = a.Render().PerfStats()
	if got := stats.PreviewBuilds - before.PreviewBuilds; got != 1 {
		t.Fatalf("stockpile group switch rebuilt %d times, want 1", got)
	}
	stockpileSlots := stats.PreviewSlots
	if stockpileSlots <= 0 {
		t.Fatalf("stockpile preview slots = %d, want positive", stockpileSlots)
	}

	// Closing returns to the map; the next map frame releases the preview
	// GPU props and must not re-upload the map.
	app.Press("id:preview-back")
	app.Advance(180 * time.Millisecond)
	stats = a.Render().PerfStats()
	if stats.PreviewSlots != 0 {
		t.Fatalf("preview slots after close = %d, want 0 (preview GPU resources must be released)", stats.PreviewSlots)
	}
	if stats.MapUploads != base.MapUploads || stats.MapUpdates != base.MapUpdates {
		t.Fatalf("preview touched the map cache: uploads %d->%d updates %d->%d", base.MapUploads, stats.MapUploads, base.MapUpdates, stats.MapUpdates)
	}
	if a.Map() != mapBefore || a.MapRev() != revBefore {
		t.Fatal("preview replaced or re-uploaded the live map")
	}

	// Reopen/close twice: the same scene uploads the same number of slots and
	// leaves nothing behind on close (no growth across sessions).
	var reopens [2]int64
	for i := range reopens {
		app.Press("id:title-preview")
		app.Advance(160 * time.Millisecond)
		app.Find("id:preview-screen")
		reopens[i] = a.Render().PerfStats().PreviewSlots
		app.Press("id:preview-back")
		app.Advance(160 * time.Millisecond)
		if got := a.Render().PerfStats().PreviewSlots; got != 0 {
			t.Fatalf("reopen %d: preview slots after close = %d, want 0", i+1, got)
		}
		if got := a.Render().PerfStats(); got.MapUploads != base.MapUploads || got.MapUpdates != base.MapUpdates {
			t.Fatalf("reopen %d touched the map cache", i+1)
		}
	}
	if reopens[0] <= 0 || reopens[0] != reopens[1] {
		t.Fatalf("reopened preview slots = %v, want the same positive count each time", reopens)
	}
}
