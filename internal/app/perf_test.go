package app

import (
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
)

// TestPerfRoute samples real frame intervals along the fixed 0.1.6 perf route
// (plan 性能): one independent process per round, three rounds per scene and
// layer set, every round's log kept and no slow round dropped. The app runs on
// the system clock (nsgotest.Measure) so the cadence measured is the display's
// present rate, not the manual clock's.
//
//	VALLEYHAVEN_PERF_SCENE=forest|village   route scene (art-forest / art-village)
//	VALLEYHAVEN_PERF_ROUND=<tag>            label echoed into the log
func TestPerfRoute(t *testing.T) {
	scene := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_SCENE"))
	if scene == "" {
		t.Skip("set VALLEYHAVEN_PERF_SCENE=forest|village to sample the perf route")
	}
	if scene != "forest" && scene != "village" {
		t.Fatalf("VALLEYHAVEN_PERF_SCENE must be forest or village, got %q", scene)
	}
	round := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_ROUND"))
	if round == "" {
		round = "1"
	}
	artLockEnv(t, os.TempDir()+"/valley-perf.png")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH), nsgotest.Measure())
	defer stopFrameTimes()
	if a.mapData == nil {
		t.Fatal("perf scene has no generated map")
	}
	artCheckTerrain(t, a)
	// Measure mode drains posts asynchronously as the app runs; nudge the
	// engine with short advances until the posted work reports done.
	waitPost := func(what string, work func()) {
		done := make(chan struct{})
		app.Post(func() { work(); close(done) })
		deadline := time.Now().Add(10 * time.Second)
		for {
			select {
			case <-done:
				return
			default:
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s did not complete", what)
			}
			app.Advance(20 * time.Millisecond)
		}
	}
	if scene == "village" {
		waitPost("village placement", func() {
			for _, spec := range artVillageSpecs() {
				site, ok := build.NewStructureSite(spec.kind, spec.cells)
				if !ok {
					continue
				}
				_ = a.placeStructureSite(site)
			}
		})
		if n := len(structuresOf(a.mapData, build.StructureCottage)); n < 3 {
			t.Fatalf("perf village fixture incomplete: cottages=%d", n)
		}
	}
	target := artScenes[map[string]string{"forest": "forest", "village": "village"}[scene]]
	a.cam.TargetX, a.cam.TargetZ = target.targetX, target.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = target.dist, target.yaw, target.pitch
	a.cam.Clamp()
	app.Advance(3 * time.Second) // warmup: let LOD buckets and the compositor settle

	var intervals []time.Duration
	// Sampling is explicitly started only after warmup; normal gameplay never
	// turns it on, and the deferred stop cleans up on failure.
	waitPost("frame recorder start", func() { startFrameTimes() })
	// Fixed 6 s route: slow dolly in and back out around the scene camera,
	// the same path for every scene, layer set and round.
	steps := 12
	for i := 0; i < steps; i++ {
		tPhase := float32(i) / float32(steps-1)
		a.cam.Dist = target.dist * (1 - 0.22*float32(math.Sin(float64(tPhase*math.Pi))))
		a.cam.Clamp()
		app.Advance(500 * time.Millisecond)
	}
	waitPost("frame recorder stop", func() { intervals = stopFrameTimes() })

	// CPU side: map generation and one full village placement.
	var genMs []float64
	for i := 0; i < 3; i++ {
		start := time.Now()
		_ = mapgen.Generate(a.mapData.Params)
		genMs = append(genMs, float64(time.Since(start).Microseconds())/1000)
	}
	sort.Float64s(genMs)
	layers, _ := parseLayersEnv()
	if len(intervals) < 10 {
		t.Fatalf("perf route collected only %d frame samples", len(intervals))
	}
	ms := make([]float64, len(intervals))
	sum := 0.0
	for i, d := range intervals {
		ms[i] = float64(d.Microseconds()) / 1000
		sum += ms[i]
	}
	sort.Float64s(ms)
	p := func(q float64) float64 { return ms[min(len(ms)-1, int(q*float64(len(ms))))] }
	log.Printf("PERF scene=%s round=%s layers=%s samples=%d mean=%.3fms p50=%.3fms p95=%.3fms max=%.3fms gen_median=%.2fms",
		scene, round, layers, len(ms), sum/float64(len(ms)), p(0.50), p(0.95), ms[len(ms)-1], genMs[len(genMs)/2])
}

// parseLayersEnv reports the layer set for perf logs without failing the run.
func parseLayersEnv() (string, error) {
	v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHADOW_LAYERS"))
	if v == "" {
		return "all", nil
	}
	return v, nil
}
