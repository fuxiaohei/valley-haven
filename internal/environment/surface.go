package environment

import "sync"

// SurfaceState is the accumulated ground response to recent precipitation:
// Wetness comes from rain over the last two game hours, FreshSnow from snow
// over the last six. Both are 0..1 and never change gameplay values.
type SurfaceState struct {
	Wetness   float32
	FreshSnow float32
}

// ManualSurface is the sandbox hand-selection snapshot needed to rebuild its
// surface response from a fixed world-time origin. Kind is the selected
// weather, StartUS the world time of the latest selection origin and
// Wetness/FreshSnow the surface sampled at that origin.
type ManualSurface struct {
	Kind      WeatherKind
	StartUS   int64
	Wetness   float32
	FreshSnow float32
}

const (
	surfaceHistoryUS  = 6 * weatherHourUS
	surfaceRainWindow = 2 * weatherHourUS
	surfaceSnowWindow = 6 * weatherHourUS
	surfaceSliceUS    = 10 * MicrosecondsPerMinute
)

// SurfaceSteady returns the steady surface response for an explicit locked
// weather override: rain leaves the ground as wet as its precipitation
// intensity, snow leaves that much fresh snow, all other kinds leave dry
// ground. Developer overrides use this fixed steady state for repeatable shots.
func SurfaceSteady(kind WeatherKind) SurfaceState {
	p := weatherProfileFor(kind)
	switch p.precip {
	case PrecipitationRain:
		return SurfaceState{Wetness: clamp01(p.intensity)}
	case PrecipitationSnow:
		return SurfaceState{FreshSnow: clamp01(p.intensity)}
	default:
		return SurfaceState{}
	}
}

// ManualSurfaceAt evaluates the surface gradient from a sandbox selection
// origin toward the selected weather's steady target. Wetness moves over two
// game hours and fresh snow over six; time before StartUS clamps to the origin
// (the app resets the origin when scrubbing earlier). An invalid seasonal kind
// produces dry ground; render validates the season before using it.
func ManualSurfaceAt(m ManualSurface, worldUS int64, season int) SurfaceState {
	if !WeatherKindAllowed(m.Kind, season) {
		return SurfaceState{}
	}
	if worldUS < m.StartUS {
		worldUS = m.StartUS
	}
	elapsed := worldUS - m.StartUS
	target := SurfaceSteady(m.Kind)
	tw := float32(elapsed) / float32(surfaceRainWindow)
	ts := float32(elapsed) / float32(surfaceSnowWindow)
	if tw > 1 {
		tw = 1
	}
	if ts > 1 {
		ts = 1
	}
	wet := clamp01(m.Wetness) + (target.Wetness-clamp01(m.Wetness))*tw
	snow := clamp01(m.FreshSnow) + (target.FreshSnow-clamp01(m.FreshSnow))*ts
	if !IsWinterSeason(season) {
		// No fresh snow is tracked outside the two winter seasons, even if a
		// manual snapshot was recorded during winter.
		snow = 0
	}
	return SurfaceState{Wetness: clamp01(wet), FreshSnow: clamp01(snow)}
}

type surfaceCacheKey struct {
	seed   uint64
	season int
	minute int64
}

type surfaceCacheEntry struct {
	valid bool
	key   surfaceCacheKey
	state SurfaceState
}

var surfaceMinuteCache struct {
	mu      sync.Mutex
	entries [2]surfaceCacheEntry
	next    int
}

func floorDiv64(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// surfaceWeightedAccumulate integrates one precipitation kind over its linear
// decay window using fixed ten-game-minute slices. Each slice takes the actual
// WeatherAt midpoint intensity (so weather transitions accumulate at their
// real strength) times the overlap length and the linear age weight. The
// denominator is the complete theoretical window ending at now, so a full
// window of constant precipitation converges exactly to its intensity while a
// fresh world starts from dry ground instead of filling immediately.
func surfaceWeightedAccumulate(seed uint64, nowUS int64, season int, want PrecipitationKind, windowUS int64) float32 {
	if nowUS <= 0 || windowUS <= 0 {
		return 0
	}
	var num, den float64
	start := nowUS - windowUS
	if start < 0 {
		start = 0
	}
	first := floorDiv64(start, surfaceSliceUS)
	last := floorDiv64(nowUS-1, surfaceSliceUS)
	for i := first; i <= last; i++ {
		a := i * surfaceSliceUS
		b := a + surfaceSliceUS
		if a < start {
			a = start
		}
		if b > nowUS {
			b = nowUS
		}
		if b <= a {
			continue
		}
		mid := a + (b-a)/2
		age := nowUS - mid
		weight := float32(1) - float32(age)/float32(windowUS)
		if weight <= 0 {
			continue
		}
		w := WeatherAt(seed, mid, season)
		if w.Precip != want || w.PrecipIntensity <= 0 {
			continue
		}
		num += float64(w.PrecipIntensity) * float64(b-a) * float64(weight)
	}

	// Theoretical full-window denominator, independent of day-0 clipping.
	dStart := nowUS - windowUS
	dFirst := floorDiv64(dStart, surfaceSliceUS)
	for i := dFirst; i <= last; i++ {
		a := i * surfaceSliceUS
		b := a + surfaceSliceUS
		if a < dStart {
			a = dStart
		}
		if b > nowUS {
			b = nowUS
		}
		if b <= a {
			continue
		}
		mid := a + (b-a)/2
		age := nowUS - mid
		weight := float32(1) - float32(age)/float32(windowUS)
		if weight <= 0 {
			continue
		}
		den += float64(b-a) * float64(weight)
	}
	if den <= 0 {
		return 0
	}
	return clamp01(float32(num / den))
}

// surfaceAtUS is the uncached surface evaluation for one absolute world time.
func surfaceAtUS(seed uint64, worldUS int64, season int) SurfaceState {
	if worldUS < 0 {
		worldUS = 0
	}
	wet := surfaceWeightedAccumulate(seed, worldUS, season, PrecipitationRain, surfaceRainWindow)
	var snow float32
	if IsWinterSeason(season) {
		snow = surfaceWeightedAccumulate(seed, worldUS, season, PrecipitationSnow, surfaceSnowWindow)
	}
	return SurfaceState{Wetness: wet, FreshSnow: snow}
}

func surfaceAtMinute(seed uint64, season int, minute int64) SurfaceState {
	key := surfaceCacheKey{seed: seed, season: season, minute: minute}
	surfaceMinuteCache.mu.Lock()
	for i := range surfaceMinuteCache.entries {
		e := &surfaceMinuteCache.entries[i]
		if e.valid && e.key == key {
			st := e.state
			surfaceMinuteCache.mu.Unlock()
			return st
		}
	}
	surfaceMinuteCache.mu.Unlock()

	st := surfaceAtUS(seed, minute*MicrosecondsPerMinute, season)

	surfaceMinuteCache.mu.Lock()
	surfaceMinuteCache.entries[surfaceMinuteCache.next] = surfaceCacheEntry{valid: true, key: key, state: st}
	surfaceMinuteCache.next = (surfaceMinuteCache.next + 1) % len(surfaceMinuteCache.entries)
	surfaceMinuteCache.mu.Unlock()
	return st
}

// SurfaceAt returns the automatic ground response at worldUS for seed and
// season. It caches only the two adjacent whole game minutes needed for the
// current interpolation (keyed by seed, season and absolute minute), so jumps,
// time scrubs and save loads evaluate the target directly and normal playback
// samples history once per game minute rather than every frame.
func SurfaceAt(seed uint64, worldUS int64, season int) SurfaceState {
	if worldUS < 0 {
		worldUS = 0
	}
	minute := worldUS / MicrosecondsPerMinute
	rem := worldUS - minute*MicrosecondsPerMinute
	a := surfaceAtMinute(seed, season, minute)
	if rem == 0 {
		return a
	}
	b := surfaceAtMinute(seed, season, minute+1)
	t := float32(rem) / float32(MicrosecondsPerMinute)
	return SurfaceState{
		Wetness:   clamp01(a.Wetness + (b.Wetness-a.Wetness)*t),
		FreshSnow: clamp01(a.FreshSnow + (b.FreshSnow-a.FreshSnow)*t),
	}
}
