package environment

import (
	"math"

	"valleyhaven/internal/mapgen"
)

// DaylightWindow returns the sunrise and sunset minutes of day for a season.
// SeasonSpring is used for unknown or legacy season values.
func DaylightWindow(season int) (sunrise, sunset int) {
	switch season {
	case mapgen.SeasonSummer:
		return 5 * 60, 19 * 60
	case mapgen.SeasonLate:
		return 6*60 + 30, 17*60 + 30
	case mapgen.SeasonEarlyWinter:
		return 7 * 60, 17 * 60
	case mapgen.SeasonDeepWinter:
		return 7*60 + 30, 16*60 + 30
	default: // SeasonSpring, SeasonEarly and unknown seasons
		return 6 * 60, 18 * 60
	}
}

// SolarState is a continuous sample of the sun/moon trajectory for a time of
// day and season. Angle runs 0 at sunrise through PI at sunset and 1.5*PI at
// midnight to 2*PI at the next sunrise.
type SolarState struct {
	Angle     float32
	Elevation float32 // solar elevation sin(Angle): -1..1
	SunDir    [3]float32
	MoonDir   [3]float32
	IsDay     bool
}

// celestialDir maps an arc angle to a normalized direction: angle 0 rises in
// the east (+X), PI/2 peaks high to the north (-Z), PI sets in the west (-X).
func celestialDir(angle float32) [3]float32 {
	c, s := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
	return normalize3([3]float32{c, 0.92 * s, -0.58 * s})
}

// SolarAt maps the day portion of tod (sunrise to sunset) onto 0..PI and the
// night portion (sunset to the next sunrise) onto PI..2*PI, using one
// continuous night arc across midnight. The daylight check is half-open
// [sunrise, sunset) so boundary icons never depend on a floating sin(PI) sign.
func SolarAt(tod float32, season int) SolarState {
	if math.IsNaN(float64(tod)) || math.IsInf(float64(tod), 0) {
		tod = 0
	}
	tod -= float32(math.Floor(float64(tod)))
	sunriseMin, sunsetMin := DaylightWindow(season)
	s := dayFraction(int64(sunriseMin) * MicrosecondsPerMinute)
	u := dayFraction(int64(sunsetMin) * MicrosecondsPerMinute)
	dayLen := u - s
	nightLen := 1 - dayLen

	isDay := tod >= s && tod < u
	var angle float32
	if isDay {
		progress := (tod - s) / dayLen
		angle = progress * float32(math.Pi)
	} else {
		elapsed := tod - u
		if elapsed < 0 {
			elapsed += 1
		}
		progress := elapsed / nightLen
		if progress < 0 {
			progress = 0
		} else if progress > 1 {
			progress = 1
		}
		angle = float32(math.Pi) * (1 + progress)
	}
	return SolarState{
		Angle:     angle,
		Elevation: float32(math.Sin(float64(angle))),
		SunDir:    celestialDir(angle),
		MoonDir:   celestialDir(angle + float32(math.Pi)),
		IsDay:     isDay,
	}
}
