package environment

import (
	"fmt"
	"math"
	"strings"
)

// WindMode is the optional developer wind override (VALLEYHAVEN_WIND). The
// zero value is the automatic, seed-derived wind; overrides are presentation
// only and never stored in saves or fed into map generation.
type WindMode uint8

const (
	WindModeAuto WindMode = iota
	WindModeCalm
	WindModeEast
	WindModeGust
)

// ParseWindMode parses the developer override names. Empty/"auto" returns
// WindModeAuto; an unknown value returns an error so the app can log it and
// fall back to automatic wind without changing session state.
func ParseWindMode(raw string) (WindMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "auto":
		return WindModeAuto, nil
	case "calm":
		return WindModeCalm, nil
	case "east":
		return WindModeEast, nil
	case "gust":
		return WindModeGust, nil
	default:
		return WindModeAuto, fmt.Errorf("wind override %q: want auto, calm, east or gust", raw)
	}
}

func (m WindMode) String() string {
	switch m {
	case WindModeCalm:
		return "calm"
	case WindModeEast:
		return "east"
	case WindModeGust:
		return "gust"
	default:
		return "auto"
	}
}

// Wind is the per-frame wind state shared by vegetation, water, precipitation
// and falling leaves. All horizontal directions are world XZ vectors pointing
// where the wind blows toward (not where it comes from).
//
// World time fixes the main axis, the slow local deflection, the base speed
// and the cloud position; animation seconds drive the travelling gust front
// and individual sway. Pausing freezes both, and camera turns never resample
// either.
type Wind struct {
	// AxisX/Z is the fixed unit main axis. Cloud shadows travel along this
	// axis (the mesh noise is sampled with the opposite offset); the slow
	// local deflection never moves the cloud field.
	AxisX, AxisZ float32
	// LocalTurn is the slow local deflection around the main axis, in
	// radians. It stays within +/- WindMaxTurn and is continuous through
	// midnight because it is evaluated from accumulated world microseconds.
	LocalTurn float32
	// Strength is the base ground-wind strength (0..1), before the travelling
	// gust envelope. It rises moderately with continuous precipitation
	// intensity and is zero for calm.
	Strength float32
	// GustSeed is the 0..1 phase offset of the travelling gust front. Auto
	// and east derive it from an independent seed hash; gust locks it to a
	// repeatable starting phase.
	GustSeed float32
}

const (
	// WindMaxTurn is the slow local deflection amplitude: about +/-10 degrees
	// around the fixed main axis.
	WindMaxTurn = float32(10 * math.Pi / 180)
	// WindGustPeriodSeconds is the interval between travelling gust fronts in
	// animation seconds (the planned first-round range is 12..20 s).
	WindGustPeriodSeconds = float32(16.0)
	// WindGustSpeed is the gust-front propagation speed in metres per
	// animation second (planned range 5..8 m/s).
	WindGustSpeed = float32(6.5)
	// windBaseResponse is the quiet-period share of the ground response; the
	// remaining windGustResponse opens only while the gust front passes.
	windBaseResponse  = float32(0.28)
	windGustResponse  = float32(0.72)
	windStrengthFloor = float32(0.34)
	windStrengthSeed  = float32(0.24)
	windStrengthRain  = float32(0.20)
	windGustBefore    = float32(0.36)
	windGustPeak      = float32(0.50)
	windGustAfter     = float32(0.64)
)

// WindAt returns the automatic, seed-derived wind at worldUS. It uses its own
// independent seed hash: no map or weather RNG sequence is consumed. The main
// axis is the reverse of the existing cloud-shadow drift direction, so the
// 0.2.3 cloud start phase, speed and map reproduction are unchanged.
func WindAt(seed uint64, worldUS int64, weather WeatherState) Wind {
	return WindAtMode(seed, worldUS, weather, WindModeAuto)
}

// WindAtMode returns WindAt with a developer override applied. Auto keeps
// the seed's fixed axis and slow local deflection; calm zeroes the ground
// strength and local turn; east/gust fix the main axis to +X with no local
// deflection. Gust also pins the gust phase so screenshots can target a
// repeatable front. Cloud direction for east/gust is handled by
// CloudOffsetAtMode, not by changing the cloud seed phase.
func WindAtMode(seed uint64, worldUS int64, weather WeatherState, mode WindMode) Wind {
	if worldUS < 0 {
		worldUS = 0
	}
	driftAngle := cloudDriftAngle(seed)
	axisX := float32(-math.Cos(driftAngle))
	axisZ := float32(-math.Sin(driftAngle))
	strength := windBaseStrength(seed, weather)
	localTurn := windLocalTurn(seed, worldUS)
	gustSeed := float32(atmosphereUnit(atmosphereLattice(seed, 0x5d)))
	switch mode {
	case WindModeCalm:
		axisX, axisZ, localTurn, strength = 1, 0, 0, 0
	case WindModeEast:
		axisX, axisZ, localTurn = 1, 0, 0
	case WindModeGust:
		axisX, axisZ, localTurn, gustSeed = 1, 0, 0, 0
		// Keep the seed's base strength (still deterministic and weather
		// responsive) but make the gust phase repeatable from animation 0.
	}
	return Wind{
		AxisX:     axisX,
		AxisZ:     axisZ,
		LocalTurn: localTurn,
		Strength:  strength,
		GustSeed:  gustSeed,
	}
}

// windBaseStrength combines a seed-varying calm-weather base with a moderate
// continuous precipitation boost. It never branches on weather kind, so
// transitioning weather changes speed smoothly; calm still gets zero.
func windBaseStrength(seed uint64, weather WeatherState) float32 {
	base := windStrengthFloor + windStrengthSeed*float32(atmosphereUnit(atmosphereLattice(seed, 0x6b)))
	base += windStrengthRain * clamp01(weather.PrecipIntensity)
	return clamp01(base)
}

// windLocalTurn is the slow, seed-phased deflection around the main axis. It
// uses accumulated world time (3..5 game hour period) and near-sinusoidal
// harmonics so it never wraps around 0 degrees; at the midnight boundary the
// value is continuous because worldUS is accumulated, not a time-of-day.
func windLocalTurn(seed uint64, worldUS int64) float32 {
	periodHours := 3 + 2*float64(atmosphereUnit(atmosphereLattice(seed, 0x71)))
	// World time at the fixed 1x day length: 1 real second = 4 game minutes.
	seconds := float64(worldUS) / float64(atmosphereUSPerRealSecond)
	phase := 2 * math.Pi * (seconds/(periodHours*15.0) + float64(atmosphereUnit(atmosphereLattice(seed, 0x83))))
	turn := 0.74*math.Sin(phase) + 0.26*math.Sin(1.73*phase+0.9)
	return WindMaxTurn * float32(turn)
}

// LocalDir returns the unit direction after the slow local deflection. The
// shader mirrors these exact operations with cos/sin of scene.day_shadow.z.
func (w Wind) LocalDir() (float32, float32) {
	c, s := float32(math.Cos(float64(w.LocalTurn))), float32(math.Sin(float64(w.LocalTurn)))
	return w.AxisX*c - w.AxisZ*s, w.AxisX*s + w.AxisZ*c
}

// WindGustAt returns the 0..1 travelling gust envelope at world position XZ
// and animation time elapsed. The front moves on the fixed main axis, so a
// slowly turning local deflection cannot make distant wavefronts jump. A
// point at +s along the axis sees a peak s/WindGustSpeed seconds later than
// the origin. Phase is periodic so local peaks recur about every 16 s, each
// noticeably stronger for roughly 2..4 s.
func WindGustAt(w Wind, elapsed, x, z float32) float32 {
	along := x*w.AxisX + z*w.AxisZ
	phase := (elapsed-along/WindGustSpeed)/WindGustPeriodSeconds + w.GustSeed
	phase -= float32(math.Floor(float64(phase)))
	return smoothstepF(windGustBefore, windGustPeak, phase) *
		(1 - smoothstepF(windGustPeak, windGustAfter, phase))
}

// WindEnvelopeAt returns the ground response for one point: base strength
// scaled by the quiet-period share plus the passing gust. It is zero for calm
// and is the amplitude factor shared by the CPU particle/water helpers and
// the WGSL wind functions.
func WindEnvelopeAt(w Wind, elapsed, x, z float32) float32 {
	strength := clamp01(w.Strength)
	if strength <= 0.0005 {
		return 0
	}
	return strength * (windBaseResponse + windGustResponse*WindGustAt(w, elapsed, x, z))
}
