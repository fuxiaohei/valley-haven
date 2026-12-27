package render

import (
	"fmt"
	"math"
	"os"
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

// TestAmbientLifeMapProbe logs the seed-427 summer/spring bird routes and
// day-0/1/2 events so the art-review fixture can target a real crossing. It
// renders nothing; set VALLEYHAVEN_LIFE_MAP_PROBE=1.
func TestAmbientLifeMapProbe(t *testing.T) {
	if os.Getenv("VALLEYHAVEN_LIFE_MAP_PROBE") == "" {
		t.Skip("set VALLEYHAVEN_LIFE_MAP_PROBE=1 to log the seed 427 route/event schedule")
	}
	for _, season := range []int{mapgen.SeasonSummer, mapgen.SeasonSpring} {
		p := mapgen.NewWorldParams()
		p.Seed = 427
		p.Season = season
		m := mapgen.Generate(p)
		c := buildLifeCache(m)
		fmt.Printf("PROBE season=%d routes=%d fireflies=%d butterflies=%d\n", season, len(c.routes), len(c.fireflies.sources), len(c.butterflies.sources))
		for ri := range c.routes {
			r := &c.routes[ri]
			minD := float32(1e9)
			for i := 0; i < lifeRouteSamples; i++ {
				dx, dz := r.xs[i]-1, r.zs[i]-25
				if d := float32(math.Sqrt(float64(dx*dx + dz*dz))); d < minD {
					minD = d
				}
			}
			fmt.Printf("PROBE route=%d len=%.1f durMin=%.1f minDistToVillage=%.1f start=(%.0f,%.0f,%.0f) mid=(%.0f,%.0f,%.0f) end=(%.0f,%.0f,%.0f)\n",
				ri, r.length, r.durationMin, minD,
				r.xs[0], r.ys[0], r.zs[0], r.xs[lifeRouteSamples/2], r.ys[lifeRouteSamples/2], r.zs[lifeRouteSamples/2],
				r.xs[lifeRouteSamples-1], r.ys[lifeRouteSamples-1], r.zs[lifeRouteSamples-1])
		}
		for day := int64(0); day < 3; day++ {
			for slot := 0; slot < 8; slot++ {
				start, ok := birdEventAt(p.Seed, day, slot, season)
				if !ok {
					continue
				}
				// Find the route index: count valid events before this slot today.
				validBefore := 0
				for s := 0; s < slot; s++ {
					if _, ok2 := birdEventAt(p.Seed, day, s, season); ok2 {
						validBefore++
					}
				}
				ri := validBefore % len(c.routes)
				r := &c.routes[ri]
				size := 3 + int(lifeHashUnit(p.Seed, uint64(day)*8+uint64(slot), 0x59)*3.0)
				midMin := start + r.durationMin*0.5
				fmt.Printf("PROBE day=%d slot=%d start=%02d:%02d mid=%02d:%02d dur=%.1fmin route=%d size=%d\n",
					day, slot, int(start)/60, int(start)%60, int(midMin)/60, int(midMin)%60, r.durationMin, ri, size)
			}
		}
		_ = environment.DaylightWindow
	}
}
