package perfcheck

import (
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
	vapp "valleyhaven/internal/app"
	arreview "valleyhaven/internal/artreview"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

// TestPerfSuite is the Phase 0 performance benchmark suite. It extends the
// legacy TestPerfRoute (forest/village dolly cadence) with the scenarios called
// out by the optimization plan:
//
//	forest_far     forest framing, far camera, paused clock
//	forest_near    forest framing, close camera, paused clock
//	village_dense  dense village (extra cottages), wide framing, paused clock
//	orbit          continuous zoom + rotate + pan around the village
//	building_zoom  continuous dolly crossing the 95/72 px yard LOD thresholds
//	build          continuous incremental building + road placement
//	time_flow      static village camera with the clock running
//	season_switch  static village camera with one live season transition
//	paused_static  static village camera, paused clock (idle steady state)
//
// Each scenario logs frame interval quantiles (P50/P95/P99/max), submitted
// draw calls/triangles/instances, renderer resource rebuild counts and CPU
// allocation per frame. Run one scenario per independent process for clean
// numbers:
//
//	VALLEYHAVEN_PERF_SUITE=orbit VALLEYHAVEN_PERF_ROUND=1 \
//	  go tool nsgo test -target macos -run TestPerfSuite ./internal/perfcheck
//
// VALLEYHAVEN_PERF_SUITE=all runs every scenario sequentially.
func TestPerfSuite(t *testing.T) {
	scene := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_SUITE"))
	if scene == "" {
		t.Skip("set VALLEYHAVEN_PERF_SUITE=forest_far|forest_near|village_dense|building_zoom|orbit|build|time_flow|season_switch|paused_static|all")
	}
	round := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_ROUND"))
	if round == "" {
		round = "1"
	}
	scenes := []string{"forest_far", "forest_near", "village_dense", "orbit", "building_zoom", "build", "time_flow", "season_switch", "paused_static"}
	if scene == "all" {
		for _, name := range scenes {
			name := name
			t.Run(name, func(t *testing.T) {
				runPerfSuiteScene(t, name, round)
			})
		}
		return
	}
	valid := false
	for _, name := range scenes {
		if scene == name {
			valid = true
			break
		}
	}
	if !valid {
		t.Fatalf("VALLEYHAVEN_PERF_SUITE=%q is not a known scenario (%s)", scene, strings.Join(scenes, "|"))
	}
	runPerfSuiteScene(t, scene, round)
}

const (
	perfSuiteWarmup = 2 * time.Second
	perfSuiteSample = 3 * time.Second
)

func runPerfSuiteScene(t *testing.T, scene, round string) {
	t.Helper()
	// Optional test-only starting clock/season for the 0.2.5 summer-night
	// firefly sampling: VALLEYHAVEN_PERF_SEASON=1 VALLEYHAVEN_PERF_TIME=21:00
	// VALLEYHAVEN_PERF_WEATHER=clear. Defaults keep the 10:05 spring baseline.
	shotPath := filepath.Join(t.TempDir(), "perf-suite.png")
	if timeOverride := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_TIME")); timeOverride != "" {
		if season := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_SEASON")); season != "" {
			t.Setenv("VALLEYHAVEN_ART_SEASON", season)
		}
		arreview.LockEnvAt(t, shotPath, timeOverride)
	} else {
		arreview.LockEnv(t, shotPath)
	}
	if scene == "time_flow" {
		// 0.2.2 performance acceptance locks heavy rain after LockEnv so the
		// time_flow scene exercises wet ground, rain ripples and particles.
		// 0.2.3 keeps that default and lets a sampling run explicitly pass
		// VALLEYHAVEN_PERF_WEATHER=cloudy so the same scene exercises the
		// moving cloud shadow. Both baseline and candidate read the same value.
		weather := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PERF_WEATHER"))
		if weather == "" {
			weather = "heavy-rain"
		}
		if _, err := environment.ParseWeatherKind(weather); err != nil {
			t.Fatalf("VALLEYHAVEN_PERF_WEATHER=%q: %v", weather, err)
		}
		t.Setenv("VALLEYHAVEN_WEATHER", weather)
	}
	app, a := arreview.StartValley(t, nsgotest.Size(arreview.WindowW, arreview.WindowH), nsgotest.Measure())
	defer vapp.TestStopFrameTimes()
	if a.Map() == nil {
		t.Fatal("perf suite scene has no generated map")
	}
	arreview.CheckTerrain(t, a)

	waitPost := func(what string, work func()) {
		done := make(chan struct{})
		app.Post(func() {
			work()
			close(done)
		})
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

	withVillage := scene == "village_dense" || scene == "orbit" || scene == "building_zoom" || scene == "build" || scene == "time_flow" || scene == "season_switch" || scene == "paused_static"
	extraVillage := 0
	if withVillage {
		arreview.PlaceSpecs(t, app, a, arreview.VillageSpecs())
		waitPost("dense village", func() {
			// Add a few more small cottages on free cells around the main
			// village so the scene exercises dense structure batches.
			for _, off := range [][2]int{{-14, 14}, {-16, 8}, {-8, 8}, {0, 18}, {-12, 20}, {2, 14}, {-4, 4}} {
				if extraVillage >= 3 {
					break
				}
				cells := arreview.BrushCells(arreview.SmallCottageAnchors(), off[0], off[1])
				site, ok := build.NewStructureSite(build.StructureCottage, cells)
				if !ok || !a.Map().CanPlaceStructure(site) {
					continue
				}
				if a.PlaceStructureSite(site) {
					extraVillage++
				}
			}
		})
		// Let the incremental uploads settle before warmup.
		app.Advance(200 * time.Millisecond)
	}

	setCam := func(tx, tz, dist, yaw, pitch float32) {
		a.Cam().TargetX, a.Cam().TargetZ = tx, tz
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = dist, yaw, pitch
		a.Cam().Clamp()
	}

	// Road cells / extra cottage sites for the continuous build scenario are
	// chosen from the settled map before sampling starts.
	var buildActions []build.StructureSite
	if scene == "build" {
		view := arreview.SceneByKey("village")
		// Prefer two extra cottage footprints near the view first, then a long
		// list of single-cell road stamps.
		for _, off := range [][2]int{{2, 20}, {-14, 2}, {-18, 18}} {
			cells := arreview.BrushCells(arreview.SmallCottageAnchors(), off[0], off[1])
			site, ok := build.NewStructureSite(build.StructureCottage, cells)
			if ok && a.Map().CanPlaceStructure(site) {
				buildActions = append(buildActions, site)
				if len(buildActions) >= 2 {
					break
				}
			}
		}
		seen := map[build.GridCell]bool{}
		for r := float32(0); r <= 42 && len(buildActions) < 30; r += 3 {
			for ang := 0.0; ang < 2*math.Pi && len(buildActions) < 30; ang += math.Pi / 8 {
				c := build.BuildingCellAt(view.TargetX()+r*float32(math.Cos(ang)), view.TargetZ()+r*float32(math.Sin(ang)))
				if seen[c] {
					continue
				}
				seen[c] = true
				site, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{c})
				if ok && a.Map().CanPlaceStructure(site) {
					buildActions = append(buildActions, site)
				}
			}
		}
		if len(buildActions) < 6 {
			t.Fatalf("build scenario found only %d valid placements", len(buildActions))
		}
	}

	// Initial framing and clock state per scenario.
	startTimePlaying := false
	switch scene {
	case "forest_far":
		setCam(-48, 22, 110, -0.62, 0.86)
	case "forest_near":
		setCam(-48, 22, 30, -0.62, 0.86)
	case "village_dense":
		setCam(-2, 19, 84, -0.62, 0.78)
	case "orbit":
		setCam(-2, 19, 56, -0.62, 0.78)
	case "building_zoom":
		setCam(-2, 19, 170, -0.62, 0.78)
	case "build":
		setCam(-2, 19, 56, -0.62, 0.78)
	case "time_flow":
		setCam(-2, 19, 56, -0.62, 0.78)
		startTimePlaying = true
	case "season_switch":
		setCam(-2, 19, 56, -0.62, 0.78)
	case "paused_static":
		setCam(-2, 19, 56, -0.62, 0.78)
	}
	if startTimePlaying {
		waitPost("time play", func() {
			if !a.IsTimePlaying() {
				a.ToggleTimePlay()
			}
		})
	}

	// Warm up: let LOD buckets, shadow masks and incremental uploads settle.
	app.Advance(perfSuiteWarmup)

	waitPost("perf counters reset", func() {
		a.Render().ResetPerfCounters()
	})
	var timeBefore float32
	var weatherStart, weatherEnd string
	var cloudStart, cloudEnd, fogStart, fogEnd, precipStart, precipEnd float32
	var wetStart, wetEnd, freshStart, freshEnd float32
	var cloudShadowStart, cloudShadowEnd, lowFogStart, lowFogEnd float32
	var cloudOffsetXStart, cloudOffsetZStart, cloudOffsetXEnd, cloudOffsetZEnd float32
	atmosphereNow := func() environment.Atmosphere {
		m := a.Map()
		season := m.Params.Season
		return environment.AtmosphereAt(m.Params.Seed, a.ClockMicroseconds(), season, a.WeatherState(),
			environment.LightingAt(a.TimeOfDay(), season))
	}
	waitPost("read clock start", func() {
		timeBefore = a.TimeOfDay()
		ws := a.WeatherState()
		st := a.SurfaceState()
		weatherStart, cloudStart, fogStart, precipStart = ws.Kind.String(), ws.Cloud, ws.Fog, ws.PrecipIntensity
		wetStart, freshStart = st.Wetness, st.FreshSnow
		atm := atmosphereNow()
		cloudShadowStart, lowFogStart = atm.CloudShadow, atm.LowFog
		cloudOffsetXStart, cloudOffsetZStart = atm.CloudOffsetX, atm.CloudOffsetZ
	})
	perfBefore := a.Render().PerfStats()
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	vapp.TestStartFrameTimes()

	switch scene {
	case "orbit":
		base := arreview.SceneByKey("village")
		start := time.Now()
		for time.Since(start) < perfSuiteSample {
			phase := float32(time.Since(start).Seconds() / perfSuiteSample.Seconds())
			a.Cam().Dist = base.Dist() * (0.72 + 0.34*float32(math.Sin(float64(phase*2*math.Pi*0.75))))
			a.Cam().Yaw = base.Yaw() + 0.62*float32(math.Sin(float64(phase*2*math.Pi*0.5)))
			a.Cam().TargetX = base.TargetX() + 4.0*float32(math.Sin(float64(phase*2*math.Pi*0.5)))
			a.Cam().TargetZ = base.TargetZ() + 3.0*float32(math.Cos(float64(phase*2*math.Pi*0.5)))
			a.Cam().Clamp()
			app.Advance(16 * time.Millisecond)
		}
	case "building_zoom":
		base := arreview.SceneByKey("village")
		start := time.Now()
		for time.Since(start) < perfSuiteSample {
			phase := float32(time.Since(start).Seconds() / perfSuiteSample.Seconds())
			// Oscillate across the building LOD enter/exit band (95/72 px)
			// twice per window: 170 +/- 110 m, clamped to 28..330 m.
			a.Cam().Dist = 170 + 110*float32(math.Sin(float64(phase*2*math.Pi*2)))
			a.Cam().TargetX, a.Cam().TargetZ = base.TargetX(), base.TargetZ()
			a.Cam().Yaw, a.Cam().Pitch = base.Yaw(), base.Pitch()
			a.Cam().Clamp()
			app.Advance(16 * time.Millisecond)
		}
	case "build":
		start := time.Now()
		step := 0
		iter := 0
		for time.Since(start) < perfSuiteSample {
			if iter%10 == 0 && step < len(buildActions) {
				site := buildActions[step]
				step++
				app.Post(func() {
					a.PlaceStructureSite(site)
				})
			}
			app.Advance(16 * time.Millisecond)
			iter++
		}
	case "season_switch":
		mid := perfSuiteSample * 2 / 5
		app.Advance(mid)
		waitPost("season switch", func() { a.SwitchSeason(mapgen.SeasonSummer) })
		app.Advance(perfSuiteSample - mid)
	default:
		app.Advance(perfSuiteSample)
	}

	report := vapp.TestStopFrameReport()
	var timeAfter float32
	waitPost("read clock end", func() {
		timeAfter = a.TimeOfDay()
		ws := a.WeatherState()
		st := a.SurfaceState()
		weatherEnd, cloudEnd, fogEnd, precipEnd = ws.Kind.String(), ws.Cloud, ws.Fog, ws.PrecipIntensity
		wetEnd, freshEnd = st.Wetness, st.FreshSnow
		atm := atmosphereNow()
		cloudShadowEnd, lowFogEnd = atm.CloudShadow, atm.LowFog
		cloudOffsetXEnd, cloudOffsetZEnd = atm.CloudOffsetX, atm.CloudOffsetZ
	})
	perfAfter := a.Render().PerfStats()
	var memAfter runtime.MemStats
	runtime.ReadMemStats(&memAfter)

	if len(report.Times) < 10 {
		t.Fatalf("perf suite scene %s collected only %d frame samples", scene, len(report.Times))
	}
	frames := len(report.Times)
	ms := make([]float64, frames)
	sum := 0.0
	for i, d := range report.Times {
		ms[i] = float64(d.Microseconds()) / 1000
		sum += ms[i]
	}
	sort.Float64s(ms)
	quantile := func(q float64) float64 {
		return ms[min(frames-1, int(q*float64(frames)))]
	}
	medianInt := func(v []int) int {
		if len(v) == 0 {
			return 0
		}
		cp := append([]int(nil), v...)
		sort.Ints(cp)
		return cp[len(cp)/2]
	}
	maxInt := func(v []int) int {
		m := 0
		for _, x := range v {
			if x > m {
				m = x
			}
		}
		return m
	}
	allocPerFrame := float64(memAfter.TotalAlloc-memBefore.TotalAlloc) / float64(frames)
	allocsPerFrame := float64(memAfter.Mallocs-memBefore.Mallocs) / float64(frames)
	gcDelta := memAfter.NumGC - memBefore.NumGC
	msDelta := func(after, before int64) float64 { return float64(after-before) / 1e6 }
	trisMed := medianInt(report.Triangles)
	drawMed := medianInt(report.DrawCalls)
	instMed := medianInt(report.Instances)
	trisMax := maxInt(report.Triangles)
	log.Printf("PERFSUITE scene=%s round=%s frames=%d mean_ms=%.3f p50_ms=%.3f p95_ms=%.3f p99_ms=%.3f max_ms=%.3f "+
		"drawcalls_med=%d triangles_med=%d triangles_max=%d instances_med=%d "+
		"alloc_bytes_per_frame=%.0f allocs_per_frame=%.1f gc=%d "+
		"map_uploads=%d map_updates=%d inst_buffers=%d natural_lod=%d building_lod=%d contact=%d shadow_masks=%d visibility=%d "+
		"map_update_ms=%.2f natural_lod_ms=%.2f building_lod_ms=%.2f contact_ms=%.2f visibility_ms=%.2f "+
		"village_extra_cottages=%d falling_peak=%d falling_draw_frames=%d life_firefly_peak=%d life_butterfly_peak=%d life_bird_peak=%d life_draw_frames=%d time_delta=%.5f weather_start=%s weather_end=%s "+
		"cloud_start=%.2f cloud_end=%.2f fog_start=%.2f fog_end=%.2f precip_start=%.2f precip_end=%.2f wet_start=%.2f wet_end=%.2f fresh_start=%.2f fresh_end=%.2f "+
		"cloud_shadow_start=%.3f cloud_shadow_end=%.3f low_fog_start=%.3f low_fog_end=%.3f cloud_offset_start=(%.2f,%.2f) cloud_offset_end=(%.2f,%.2f)",
		scene, round, frames, sum/float64(frames), quantile(0.50), quantile(0.95), quantile(0.99), ms[frames-1],
		drawMed, trisMed, trisMax, instMed,
		allocPerFrame, allocsPerFrame, gcDelta,
		perfAfter.MapUploads-perfBefore.MapUploads,
		perfAfter.MapUpdates-perfBefore.MapUpdates,
		perfAfter.InstanceBuffersCreated-perfBefore.InstanceBuffersCreated,
		perfAfter.NaturalLODRebuilds-perfBefore.NaturalLODRebuilds,
		perfAfter.BuildingLODRebuilds-perfBefore.BuildingLODRebuilds,
		perfAfter.ContactRebuilds-perfBefore.ContactRebuilds,
		perfAfter.ShadowMaskRenders-perfBefore.ShadowMaskRenders,
		perfAfter.VisibilityRebuilds-perfBefore.VisibilityRebuilds,
		msDelta(perfAfter.MapUpdateNanos, perfBefore.MapUpdateNanos),
		msDelta(perfAfter.NaturalLODRebuildNanos, perfBefore.NaturalLODRebuildNanos),
		msDelta(perfAfter.BuildingLODRebuildNanos, perfBefore.BuildingLODRebuildNanos),
		msDelta(perfAfter.ContactRebuildNanos, perfBefore.ContactRebuildNanos),
		msDelta(perfAfter.VisibilityRebuildNanos, perfBefore.VisibilityRebuildNanos),
		extraVillage, perfAfter.FallingPeak, perfAfter.FallingDrawFrames,
		perfAfter.LifeFireflyPeak, perfAfter.LifeButterflyPeak, perfAfter.LifeBirdPeak, perfAfter.LifeDrawFrames, float32(timeAfter-timeBefore),
		weatherStart, weatherEnd, cloudStart, cloudEnd, fogStart, fogEnd, precipStart, precipEnd,
		wetStart, wetEnd, freshStart, freshEnd,
		cloudShadowStart, cloudShadowEnd, lowFogStart, lowFogEnd,
		cloudOffsetXStart, cloudOffsetZStart, cloudOffsetXEnd, cloudOffsetZEnd)
}
