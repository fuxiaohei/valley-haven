package environment

import (
	"fmt"
	"math"
	"strings"

	"valleyhaven/internal/mapgen"
)

// WeatherKind is one discrete sky/precipitation state on the deterministic
// weather timeline. Snow kinds are limited to the two winter seasons.
type WeatherKind uint8

const (
	WeatherClear WeatherKind = iota
	WeatherFair
	WeatherCloudy
	WeatherOvercast
	WeatherLightRain
	WeatherHeavyRain
	WeatherLightSnow
	WeatherHeavySnow
	WeatherFog
)

// PrecipitationKind describes the falling precipitation carried by a weather
// state; Cloud and Fog can coexist with rain or snow.
type PrecipitationKind uint8

const (
	PrecipitationNone PrecipitationKind = iota
	PrecipitationRain
	PrecipitationSnow
)

// WeatherState is a continuous sample of the deterministic weather timeline.
// Cloud, precipitation and fog are already blended through the segment's
// one-game-hour transition so lighting, HUD and weather meshes read the same
// snapshot. Kind is the target kind of the active segment.
type WeatherState struct {
	Kind            WeatherKind
	Cloud           float32
	Precip          PrecipitationKind
	PrecipIntensity float32
	Fog             float32
	SegmentStartUS  int64
	SegmentEndUS    int64
	Progress        float32 // eased 0..1 transition weight from the previous segment
}

// WeatherSegment is one target segment of the deterministic weather timeline.
type WeatherSegment struct {
	Kind            WeatherKind
	StartUS         int64
	EndUS           int64
	Cloud           float32
	Fog             float32
	Precip          PrecipitationKind
	PrecipIntensity float32
}

const (
	weatherHourUS       = MicrosecondsPerMinute * 60
	weatherTransitionUS = weatherHourUS // one game hour, 15 real seconds at 1x
	weatherAnchorCount  = 3
)

var weatherAnchorMinutes = [weatherAnchorCount]int{4 * 60, 12 * 60, 20 * 60}

var weatherKindNames = [...]string{
	WeatherClear:     "clear",
	WeatherFair:      "fair",
	WeatherCloudy:    "cloudy",
	WeatherOvercast:  "overcast",
	WeatherLightRain: "light-rain",
	WeatherHeavyRain: "heavy-rain",
	WeatherLightSnow: "light-snow",
	WeatherHeavySnow: "heavy-snow",
	WeatherFog:       "fog",
}

func (k WeatherKind) String() string {
	if int(k) < len(weatherKindNames) {
		return weatherKindNames[k]
	}
	return fmt.Sprintf("weather(%d)", k)
}

// ParseWeatherKind accepts the canonical kebab-case weather names used by
// VALLEYHAVEN_WEATHER and sandbox selection plus a few common aliases.
func ParseWeatherKind(s string) (WeatherKind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "clear", "sunny":
		return WeatherClear, nil
	case "fair", "partly-cloudy":
		return WeatherFair, nil
	case "cloudy":
		return WeatherCloudy, nil
	case "overcast":
		return WeatherOvercast, nil
	case "light-rain":
		return WeatherLightRain, nil
	case "heavy-rain":
		return WeatherHeavyRain, nil
	case "light-snow":
		return WeatherLightSnow, nil
	case "heavy-snow":
		return WeatherHeavySnow, nil
	case "fog":
		return WeatherFog, nil
	default:
		return 0, fmt.Errorf("unknown weather %q", s)
	}
}

// IsWinterSeason reports whether the season allows snow states.
func IsWinterSeason(season int) bool {
	return season == mapgen.SeasonEarlyWinter || season == mapgen.SeasonDeepWinter
}

// WeatherKindAllowed reports whether kind may appear in season: winter
// precipitation is snow only, while other seasons never snow.
func WeatherKindAllowed(kind WeatherKind, season int) bool {
	if kind < WeatherClear || kind > WeatherFog {
		return false
	}
	winter := IsWinterSeason(season)
	switch kind {
	case WeatherLightSnow, WeatherHeavySnow:
		return winter
	case WeatherLightRain, WeatherHeavyRain:
		return !winter
	default:
		return true
	}
}

type weatherProfile struct {
	cloud     float32
	fog       float32
	precip    PrecipitationKind
	intensity float32
}

func weatherProfileFor(kind WeatherKind) weatherProfile {
	switch kind {
	case WeatherFair:
		return weatherProfile{cloud: 0.22, fog: 0.03}
	case WeatherCloudy:
		return weatherProfile{cloud: 0.58, fog: 0.08}
	case WeatherOvercast:
		return weatherProfile{cloud: 0.90, fog: 0.16}
	case WeatherLightRain:
		return weatherProfile{cloud: 0.84, fog: 0.12, precip: PrecipitationRain, intensity: 0.38}
	case WeatherHeavyRain:
		return weatherProfile{cloud: 0.98, fog: 0.20, precip: PrecipitationRain, intensity: 0.85}
	case WeatherLightSnow:
		return weatherProfile{cloud: 0.86, fog: 0.14, precip: PrecipitationSnow, intensity: 0.42}
	case WeatherHeavySnow:
		return weatherProfile{cloud: 1.0, fog: 0.22, precip: PrecipitationSnow, intensity: 0.90}
	case WeatherFog:
		return weatherProfile{cloud: 0.48, fog: 0.86}
	default: // WeatherClear
		return weatherProfile{}
	}
}

// WeatherLocked returns the steady state for an explicit weather override
// (developer env or sandbox hand selection). No transition is applied.
func WeatherLocked(kind WeatherKind) WeatherState {
	p := weatherProfileFor(kind)
	return WeatherState{
		Kind:            kind,
		Cloud:           p.cloud,
		Precip:          p.precip,
		PrecipIntensity: p.intensity,
		Fog:             p.fog,
		Progress:        1,
	}
}

// IconKind chooses the HUD icon from the continuous state: precipitation
// first, then clearly visible fog, then cloud amount.
func (w WeatherState) IconKind() WeatherKind {
	if w.Precip != PrecipitationNone && w.PrecipIntensity > 0.06 {
		if w.Precip == PrecipitationSnow {
			if w.PrecipIntensity >= 0.65 {
				return WeatherHeavySnow
			}
			return WeatherLightSnow
		}
		if w.PrecipIntensity >= 0.60 {
			return WeatherHeavyRain
		}
		return WeatherLightRain
	}
	if w.Fog >= 0.42 {
		return WeatherFog
	}
	if w.Cloud >= 0.72 {
		return WeatherOvercast
	}
	if w.Cloud >= 0.38 {
		return WeatherCloudy
	}
	if w.Cloud >= 0.12 {
		return WeatherFair
	}
	return WeatherClear
}

func weatherHash(seed uint64, day int64, idx int, salt uint64) uint64 {
	x := seed + 0x9e3779b97f4a7c15
	x ^= uint64(day) * 0xbf58476d1ce4e5b9
	x ^= uint64(int64(idx)+4) * 0x94d049bb133111eb
	x ^= salt * 0xd6e8feb86659fd93
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func weatherAnchorStart(seed uint64, day int64, anchor int) int64 {
	if day < 0 {
		day = 0
	}
	if day > (math.MaxInt64-MicrosecondsPerDay)/MicrosecondsPerDay {
		return math.MaxInt64
	}
	base := day * MicrosecondsPerDay
	var offsetMin int64
	if anchor >= 0 && anchor < weatherAnchorCount {
		// +-1 game hour around 04:00, 12:00 and 20:00. Time offset and kind
		// choice use independent hash salts.
		offsetMin = int64(weatherHash(seed, day, anchor, 0x11)%121) - 60
		offsetMin += int64(weatherAnchorMinutes[anchor])
	}
	offset := offsetMin * MicrosecondsPerMinute
	if offset > 0 && base > math.MaxInt64-offset {
		return math.MaxInt64
	}
	return base + offset
}

func weatherKindFor(seed uint64, day int64, idx int, season int) WeatherKind {
	h := weatherHash(seed, day, idx, 0x57)
	if IsWinterSeason(season) {
		// Winter pool: snow only (no rain), weighted toward mixed cloud.
		const total = 14
		switch v := h % total; {
		case v < 2:
			return WeatherClear
		case v < 5:
			return WeatherFair
		case v < 8:
			return WeatherCloudy
		case v < 10:
			return WeatherOvercast
		case v < 12:
			return WeatherLightSnow
		case v < 13:
			return WeatherHeavySnow
		default:
			return WeatherFog
		}
	}
	const total = 16
	switch v := h % total; {
	case v < 3:
		return WeatherClear
	case v < 7:
		return WeatherFair
	case v < 10:
		return WeatherCloudy
	case v < 12:
		return WeatherOvercast
	case v < 14:
		return WeatherLightRain
	case v < 15:
		return WeatherHeavyRain
	default:
		return WeatherFog
	}
}

type rawWeatherSegment struct {
	day     int64
	idx     int // -1 is the deterministic day-0 opening segment before anchor 0
	startUS int64
	endUS   int64
	kind    WeatherKind
}

func weatherRawSegment(seed uint64, day int64, idx int, season int) rawWeatherSegment {
	if idx < 0 {
		day, idx = 0, -1
	}
	var start, end int64
	switch {
	case idx < 0:
		start = 0
		end = weatherAnchorStart(seed, 0, 0)
	case idx == 0:
		start = weatherAnchorStart(seed, day, 0)
		end = weatherAnchorStart(seed, day, 1)
	case idx == 1:
		start = weatherAnchorStart(seed, day, 1)
		end = weatherAnchorStart(seed, day, 2)
	default:
		start = weatherAnchorStart(seed, day, 2)
		end = weatherAnchorStart(seed, day+1, 0)
	}
	if end < start {
		end = start
	}
	return rawWeatherSegment{
		day:     day,
		idx:     idx,
		startUS: start,
		endUS:   end,
		kind:    weatherKindFor(seed, day, idx, season),
	}
}

func weatherRawAt(seed uint64, worldUS int64, season int) rawWeatherSegment {
	if worldUS < 0 {
		worldUS = 0
	}
	day := worldUS / MicrosecondsPerDay
	if day == 0 && worldUS < weatherAnchorStart(seed, 0, 0) {
		return weatherRawSegment(seed, 0, -1, season)
	}
	for i := weatherAnchorCount - 1; i >= 0; i-- {
		if worldUS >= weatherAnchorStart(seed, day, i) {
			return weatherRawSegment(seed, day, i, season)
		}
	}
	if day == 0 {
		return weatherRawSegment(seed, 0, -1, season)
	}
	return weatherRawSegment(seed, day-1, weatherAnchorCount-1, season)
}

func weatherPrevRaw(seed uint64, seg rawWeatherSegment, season int) (rawWeatherSegment, bool) {
	switch {
	case seg.idx < 0:
		return rawWeatherSegment{}, false
	case seg.idx == 0 && seg.day == 0:
		return weatherRawSegment(seed, 0, -1, season), true
	case seg.idx == 0:
		return weatherRawSegment(seed, seg.day-1, weatherAnchorCount-1, season), true
	default:
		return weatherRawSegment(seed, seg.day, seg.idx-1, season), true
	}
}

func weatherNextRaw(seed uint64, seg rawWeatherSegment, season int) (rawWeatherSegment, bool) {
	if seg.idx < 0 {
		return weatherRawSegment(seed, 0, 0, season), true
	}
	if seg.idx < weatherAnchorCount-1 {
		return weatherRawSegment(seed, seg.day, seg.idx+1, season), true
	}
	if seg.day+1 > (math.MaxInt64-MicrosecondsPerDay)/MicrosecondsPerDay {
		return rawWeatherSegment{}, false
	}
	return weatherRawSegment(seed, seg.day+1, 0, season), true
}

func smoothstep01(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func lerpF32(a, b, t float32) float32 { return a + (b-a)*t }

func mixWeatherProfiles(prev, next weatherProfile, rawP float32, rainPhase bool, rainStart bool, stopping bool) (WeatherState, weatherProfile) {
	rawP = clamp01(rawP)
	ease := smoothstep01(rawP)
	// Sub-phases use the linear transition progress so they do not compound
	// with the whole-transition smoothstep: cloud builds in the first half of
	// a rain start, precipitation rises in the second half, and a stop clears
	// precipitation before the cloud deck disperses.
	fast := smoothstep01(clamp01(rawP / 0.55))
	slow := smoothstep01(clamp01((rawP - 0.45) / 0.55))
	cloudW, fogW, precipW := ease, ease, ease
	if rainPhase {
		if rainStart {
			cloudW, precipW = fast, slow
		} else if stopping {
			precipW, cloudW = 1-fast, slow
		}
	}
	cloud := lerpF32(prev.cloud, next.cloud, cloudW)
	fog := lerpF32(prev.fog, next.fog, fogW)
	var kind PrecipitationKind
	var intensity float32
	prevHas := prev.intensity > 0 && prev.precip != PrecipitationNone
	nextHas := next.intensity > 0 && next.precip != PrecipitationNone
	switch {
	case prevHas && nextHas && prev.precip == next.precip:
		kind = next.precip
		intensity = lerpF32(prev.intensity, next.intensity, precipW)
	case prevHas && nextHas:
		// Cross-type precipitation is not produced inside one season (winter
		// only snows, other seasons only rain); keep the outgoing type fading
		// out until the incoming one dominates rather than popping.
		if precipW < 0.5 {
			kind = prev.precip
			intensity = prev.intensity * (1 - 2*precipW)
		} else {
			kind = next.precip
			intensity = next.intensity * (2*precipW - 1)
		}
	case prevHas:
		kind = prev.precip
		intensity = prev.intensity * precipW
	case nextHas:
		kind = next.precip
		intensity = next.intensity * precipW
	}
	if intensity <= 0 {
		kind = PrecipitationNone
		intensity = 0
	}
	return WeatherState{
		Cloud:           clamp01(cloud),
		Precip:          kind,
		PrecipIntensity: clamp01(intensity),
		Fog:             clamp01(fog),
	}, weatherProfile{cloud: clamp01(cloud), fog: clamp01(fog), precip: kind, intensity: clamp01(intensity)}
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// WeatherAt evaluates the deterministic weather timeline at an absolute
// accumulated world time. The same seed, world time and season always yield
// the same state, whether reached by playback, a time jump or a save load.
// Segments are anchored around 04:00, 12:00 and 20:00 (+-1 game hour) and
// blend through a one-game-hour smoothstep transition; adjacent equal kinds
// are merged into one run. Only the active and neighbouring segments are read,
// never a replay from day 0.
func WeatherAt(seed uint64, worldUS int64, season int) WeatherState {
	if worldUS < 0 {
		worldUS = 0
	}
	seg := weatherRawAt(seed, worldUS, season)
	runFirst := seg
	runStart := seg.startUS
	for i := 0; i < 32; i++ {
		prev, ok := weatherPrevRaw(seed, runFirst, season)
		if !ok || prev.kind != seg.kind {
			break
		}
		runStart = prev.startUS
		runFirst = prev
	}
	runEnd := seg.endUS
	runLast := seg
	for i := 0; i < 32; i++ {
		next, ok := weatherNextRaw(seed, runLast, season)
		if !ok || next.kind != seg.kind {
			break
		}
		runEnd = next.endUS
		runLast = next
	}
	nextProfile := weatherProfileFor(seg.kind)
	if runFirst.idx < 0 && runFirst.day == 0 {
		// Day 0 midnight opens with a deterministic steady state; there is no
		// negative-day segment to transition from.
		p := nextProfile
		return WeatherState{
			Kind:            seg.kind,
			Cloud:           p.cloud,
			Precip:          p.precip,
			PrecipIntensity: p.intensity,
			Fog:             p.fog,
			SegmentStartUS:  runStart,
			SegmentEndUS:    runEnd,
			Progress:        1,
		}
	}
	prevKind := weatherKindFor(seed, seg.day, seg.idx, season)
	if prevRaw, ok := weatherPrevRaw(seed, runFirst, season); ok {
		prevKind = prevRaw.kind
	} else {
		return WeatherLocked(seg.kind)
	}
	prevProfile := weatherProfileFor(prevKind)
	rawP := float32(0)
	if worldUS > runStart {
		rawP = float32(worldUS-runStart) / float32(weatherTransitionUS)
	}
	ease := smoothstep01(clamp01(rawP))
	rainPhase := (prevProfile.precip != PrecipitationNone) != (nextProfile.precip != PrecipitationNone)
	rainStart := prevProfile.precip == PrecipitationNone && nextProfile.precip != PrecipitationNone
	stopping := prevProfile.precip != PrecipitationNone && nextProfile.precip == PrecipitationNone
	state, _ := mixWeatherProfiles(prevProfile, nextProfile, rawP, rainPhase, rainStart, stopping)
	state.Kind = seg.kind
	state.SegmentStartUS = runStart
	state.SegmentEndUS = runEnd
	state.Progress = ease
	if ease >= 1 {
		state.Cloud = nextProfile.cloud
		state.Fog = nextProfile.fog
		state.Precip = nextProfile.precip
		state.PrecipIntensity = nextProfile.intensity
	}
	return state
}

// WeatherSegments returns the target weather segments covering [fromUS,toUS]
// clipped to that interval, with adjacent equal kinds merged. It reuses the
// same raw segment lookup as WeatherAt and is intended for recent-history
// queries (for example the last 6 game hours in 0.2.2).
func WeatherSegments(seed uint64, fromUS, toUS int64, season int) []WeatherSegment {
	if toUS < fromUS {
		return nil
	}
	if toUS < 0 {
		return nil
	}
	if fromUS < 0 {
		fromUS = 0
	}
	seg := weatherRawAt(seed, fromUS, season)
	var out []WeatherSegment
	for steps := 0; steps < 512; steps++ {
		start, end := seg.startUS, seg.endUS
		if start < fromUS {
			start = fromUS
		}
		if end > toUS {
			end = toUS
		}
		if end > start {
			p := weatherProfileFor(seg.kind)
			if n := len(out); n > 0 && out[n-1].Kind == seg.kind && out[n-1].EndUS == start {
				out[n-1].EndUS = end
			} else {
				out = append(out, WeatherSegment{
					Kind: seg.kind, StartUS: start, EndUS: end,
					Cloud: p.cloud, Fog: p.fog, Precip: p.precip, PrecipIntensity: p.intensity,
				})
			}
		}
		if seg.endUS >= toUS || seg.endUS == math.MaxInt64 {
			break
		}
		next, ok := weatherNextRaw(seed, seg, season)
		if !ok {
			break
		}
		seg = next
	}
	return out
}
