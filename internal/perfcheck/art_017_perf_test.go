package perfcheck

import (
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
	arreview "valleyhaven/internal/artreview"

	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
)

// TestArt017Perf measures the 0.1.7 performance baseline in an independent
// process: full mapgen.Generate plus incremental single placements for a
// cottage, farm, and road (and a one-cell road stamp). The recipe runs it on
// both the 0.1.6 baseline worktree and the candidate with the same fixture
// cells and reports medians/P95 plus refreshed tile counts.
func TestArt017Perf(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_PERF")) == "" {
		t.Skip("set VALLEYHAVEN_ART017_PERF=1 to run the 0.1.7 perf fixture")
	}
	round := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_PERF_ROUND"))
	if round == "" {
		round = "1"
	}
	p := arreview.Params(arreview.SeasonSpring)

	// Full generation (terrain + props + albedo), 5 runs.
	var gen []float64
	for i := 0; i < 5; i++ {
		start := time.Now()
		if m := mapgen.Generate(p); m == nil {
			t.Fatal("mapgen.Generate returned nil")
		}
		gen = append(gen, float64(time.Since(start).Microseconds())/1000)
	}

	specs := arreview.VillageSpecs()
	var cottageSpec, farmSpec, roadSpec *arreview.StructureSpec
	for i := range specs {
		switch specs[i].Kind() {
		case build.StructureCottage:
			if cottageSpec == nil {
				cottageSpec = &specs[i]
			}
		case build.StructureFarm:
			if farmSpec == nil {
				farmSpec = &specs[i]
			}
		case build.StructureRoad:
			if roadSpec == nil {
				roadSpec = &specs[i]
			}
		}
	}
	if cottageSpec == nil || farmSpec == nil || roadSpec == nil {
		t.Fatalf("0.1.7 perf fixture missing structure kinds: cottage=%v farm=%v road=%v", cottageSpec != nil, farmSpec != nil, roadSpec != nil)
	}
	singleRoadCells := []build.GridCell{roadSpec.Cells()[0]}

	type placeResult struct {
		median, p95 float64
		tiles       int
	}
	measure := func(site build.StructureSite, runs int) placeResult {
		var times []float64
		tiles := 0
		for i := 0; i < runs; i++ {
			m := mapgen.Generate(p)
			if m == nil {
				t.Fatal("mapgen.Generate returned nil")
			}
			start := time.Now()
			_, dirty, ok := m.PlaceStructure(site)
			ms := float64(time.Since(start).Microseconds()) / 1000
			if !ok {
				t.Fatalf("0.1.7 perf placement rejected for kind %v cells=%d", site.Kind, len(site.Cells))
			}
			tiles = len(dirty)
			times = append(times, ms)
		}
		sort.Float64s(times)
		return placeResult{
			median: times[len(times)/2],
			p95:    times[min(len(times)-1, int(math.Ceil(0.95*float64(len(times))))-1)],
			tiles:  tiles,
		}
	}
	makeSite := func(kind build.StructureKind, cells []build.GridCell) build.StructureSite {
		site, ok := build.NewStructureSite(kind, cells)
		if !ok {
			t.Fatalf("invalid perf site kind=%v cells=%d", kind, len(cells))
		}
		return site
	}
	cottageRes := measure(makeSite(build.StructureCottage, cottageSpec.Cells()), 3)
	farmRes := measure(makeSite(build.StructureFarm, farmSpec.Cells()), 3)
	roadRes := measure(makeSite(build.StructureRoad, roadSpec.Cells()), 3)
	singleRoadRes := measure(makeSite(build.StructureRoad, singleRoadCells), 3)

	sort.Float64s(gen)
	genMed := gen[len(gen)/2]
	genP95 := gen[min(len(gen)-1, int(math.Ceil(0.95*float64(len(gen))))-1)]
	log.Printf("PERF017 round=%s generate_median_ms=%.3f generate_p95_ms=%.3f "+
		"place_cottage_median_ms=%.3f place_cottage_p95_ms=%.3f place_cottage_tiles=%d "+
		"place_farm_median_ms=%.3f place_farm_p95_ms=%.3f place_farm_tiles=%d "+
		"place_road_median_ms=%.3f place_road_p95_ms=%.3f place_road_tiles=%d "+
		"place_road_single_median_ms=%.3f place_road_single_p95_ms=%.3f place_road_single_tiles=%d "+
		"gen_runs=%d placement_runs=3",
		round, genMed, genP95,
		cottageRes.median, cottageRes.p95, cottageRes.tiles,
		farmRes.median, farmRes.p95, farmRes.tiles,
		roadRes.median, roadRes.p95, roadRes.tiles,
		singleRoadRes.median, singleRoadRes.p95, singleRoadRes.tiles,
		len(gen))
}
