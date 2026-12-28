package app

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
)

// disableRender replaces the GPU view with a plain background for the duration
// of a logic test; t.Cleanup restores the previous global value.
func disableRender(t *testing.T) {
	t.Helper()
	prev := disableRenderForTest
	disableRenderForTest = true
	t.Cleanup(func() { disableRenderForTest = prev })
}

// startApp is the shared root-start path for app tests. It preserves the
// caller's Config, applies the art-review tuning hooks, and dismisses the
// first-launch overlay when present.
func startApp(t *testing.T, cfg Config, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	started := time.Now()
	if cfg.testInitialMap == nil {
		cfg.testInitialMap = cachedTestMap
	}
	var a *valleyApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return root(cx, cfg, func(v *valleyApp) { a = v })
	}, opts...)
	startCost := time.Since(started)
	if a == nil {
		t.Fatal("the app did not start")
	}
	tuneStart := time.Now()
	applyShadowLayersForTest(t, a)
	applySdanTuningForTest(t, a)
	firstLaunchCost := time.Duration(0)
	hadFirstLaunch := app.Exists("id:first-launch-continue")
	if hadFirstLaunch {
		firstLaunchStart := time.Now()
		app.Press("id:first-launch-continue")
		app.Advance(16 * time.Millisecond)
		firstLaunchCost = time.Since(firstLaunchStart)
	}
	t.Logf("[timing] app-start args=%q start=%s tune=%s first-launch=%v/%s",
		cfg.Args, startCost.Round(time.Millisecond), time.Since(tuneStart).Round(time.Millisecond),
		hadFirstLaunch, firstLaunchCost.Round(time.Millisecond))
	return app, a
}

// startValley starts a sandbox session by default. VALLEYHAVEN_TITLE switches
// the default launch to the title screen, matching the old fixture contract.
func startValley(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	cfg := Config{Args: []string{"--sandbox"}, IconPNG: testIconPNG}
	if os.Getenv("VALLEYHAVEN_TITLE") != "" {
		cfg.Args = nil
	}
	return startApp(t, cfg, opts...)
}

// startValleyWithArgs starts the app with explicit CLI arguments (nil means a
// default title-screen launch).
func startValleyWithArgs(t *testing.T, args []string, opts ...nsgotest.Option) (*nsgotest.App, *valleyApp) {
	t.Helper()
	return startApp(t, Config{Args: args, IconPNG: testIconPNG}, opts...)
}

// applyShadowLayersForTest applies the art-review ablation layer selection
// from VALLEYHAVEN_SHADOW_LAYERS inside test fixtures only. Production code
// never reads this env var and defaults to all layers on (r01 R3 / L0).
func applyShadowLayersForTest(t *testing.T, a *valleyApp) {
	t.Helper()
	layers, err := render.ParseShadowLayers(os.Getenv("VALLEYHAVEN_SHADOW_LAYERS"))
	if err != nil {
		t.Fatalf("VALLEYHAVEN_SHADOW_LAYERS: %v", err)
	}
	a.render.SetShadowLayers(layers)
}

// testMapCache keeps a few immutable full-detail maps so app tests that only
// read UI state do not re-run the ~0.7s full generator for every start. Callers
// always receive a deep clone; map-mutating tests stay isolated from each other
// and from the cached base. Set VALLEYHAVEN_TEST_MAP_CACHE=0 to disable.
const testMapCacheCapacity = 3

type testMapCacheEntry struct {
	key  string
	base *mapgen.Map
}

var testMapCache struct {
	mu      sync.Mutex
	entries []testMapCacheEntry
}

func cachedTestMap(params mapgen.Params, paint mapgen.PaintOptions) *mapgen.Map {
	if os.Getenv("VALLEYHAVEN_TEST_MAP_CACHE") == "0" || params.Sites != nil {
		return mapgen.Generate(params, paint)
	}
	params = params.Normalize()
	key := fmt.Sprintf("%d|%d|%g|%g|%g|%g|%g|%d|%s|%x",
		params.LayoutVersion, params.Seed, params.ValleySize, params.MountainHeight,
		params.WaterLevel, params.ValleyRelief, params.ForestDensity, params.Season,
		paint.ThemeID, paint.Palette.Hash())

	testMapCache.mu.Lock()
	for i := range testMapCache.entries {
		if testMapCache.entries[i].key == key {
			entry := testMapCache.entries[i]
			copy(testMapCache.entries[1:i+1], testMapCache.entries[:i])
			testMapCache.entries[0] = entry
			testMapCache.mu.Unlock()
			return entry.base.Clone()
		}
	}
	testMapCache.mu.Unlock()

	base := mapgen.Generate(params, paint)

	testMapCache.mu.Lock()
	testMapCache.entries = append([]testMapCacheEntry{{key: key, base: base}}, testMapCache.entries...)
	if len(testMapCache.entries) > testMapCacheCapacity {
		testMapCache.entries = testMapCache.entries[:testMapCacheCapacity]
	}
	testMapCache.mu.Unlock()
	return base.Clone()
}
