package environment

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"valleyhaven/internal/mapgen"
)

const (
	// DefaultTimeOfDay starts the valley in late morning, close to the
	// original fixed light direction but with enough room to see the sun move.
	// DayLengthSeconds and DefaultDayLength live in clock.go.
	DefaultTimeOfDay = 0.42
)

// DayLighting is the complete lighting state for one time-of-day and season.
// Colors marked linear are multiplied directly in the WGSL lighting model;
// Sky and ShadowTint stay in sRGB like the painted albedo texture.
type DayLighting struct {
	SunDir        [3]float32 // toward the sun by day, the moon at night
	SunColor      [3]float32 // linear direct light color
	SunIntensity  float32
	Ambient       [3]float32 // effective linear ambient vector
	Sky           [3]float32 // sRGB sky/fog color
	FogRate       float32
	ShadowTint    [3]float32 // sRGB color shadows blend toward
	ShadowOpacity float32
	// DayShadow is the daylight-only directional projection weight: 1 high in
	// the day, smoothly fading to 0 at the horizon and 0 throughout the night
	// so moonlight never draws a directional shadow.
	DayShadow  float32
	ClearColor uint32 // sRGB background clear color
}

type seasonLighting struct {
	sunColor         [3]float32
	sunIntensity     float32
	ambient          [3]float32
	ambientIntensity float32
	sky              [3]float32
	fogRate          float32
	shadowTint       [3]float32
	moonIntensity    float32
	nightIntensity   float32
}

func lightingBase(season int) seasonLighting {
	switch season {
	case mapgen.SeasonEarlyWinter:
		return seasonLighting{
			sunColor:         [3]float32{1.0, 0.95, 0.87},
			sunIntensity:     0.82,
			ambient:          [3]float32{0.80, 0.90, 1.0},
			ambientIntensity: 0.31,
			sky:              [3]float32{0.74, 0.81, 0.87},
			fogRate:          0.0010,
			shadowTint:       [3]float32{0.18, 0.24, 0.29},
			moonIntensity:    0.17,
			nightIntensity:   0.20,
		}
	case mapgen.SeasonDeepWinter:
		return seasonLighting{
			sunColor:         [3]float32{0.98, 0.97, 0.96},
			sunIntensity:     0.90,
			ambient:          [3]float32{0.78, 0.88, 1.0},
			ambientIntensity: 0.34,
			sky:              [3]float32{0.78, 0.86, 0.94},
			fogRate:          0.00115,
			shadowTint:       [3]float32{0.25, 0.35, 0.50},
			moonIntensity:    0.20,
			nightIntensity:   0.23,
		}
	case mapgen.SeasonSummer:
		// 0.1.9-2: lower cool sky ambient against a warm key lets the valley
		// read with a real dark/light span instead of flattening every leaf.
		return seasonLighting{
			sunColor:         [3]float32{1.0, 0.95, 0.80},
			sunIntensity:     1.00,
			ambient:          [3]float32{0.82, 0.94, 1.0},
			ambientIntensity: 0.31,
			sky:              [3]float32{0.72, 0.85, 0.90},
			fogRate:          0.00078,
			shadowTint:       [3]float32{0.14, 0.24, 0.20},
			moonIntensity:    0.18,
			nightIntensity:   0.20,
		}
	case mapgen.SeasonEarly:
		// Golden harvest light: warm key against cool sky fill keeps the wheat
		// fields bright while woodland interiors fall into deep green shade.
		return seasonLighting{
			sunColor:         [3]float32{1.0, 0.91, 0.75},
			sunIntensity:     0.97,
			ambient:          [3]float32{0.84, 0.92, 1.0},
			ambientIntensity: 0.30,
			sky:              [3]float32{0.80, 0.85, 0.86},
			fogRate:          0.00084,
			shadowTint:       [3]float32{0.17, 0.24, 0.19},
			moonIntensity:    0.17,
			nightIntensity:   0.20,
		}
	case mapgen.SeasonLate:
		// Cooler late-autumn light with a low peach sun and blue-grey shadows;
		// copper foliage should not overpower wooden roofs or the lane.
		return seasonLighting{
			sunColor:         [3]float32{0.98, 0.86, 0.72},
			sunIntensity:     0.87,
			ambient:          [3]float32{0.76, 0.88, 1.0},
			ambientIntensity: 0.29,
			sky:              [3]float32{0.74, 0.81, 0.88},
			fogRate:          0.00092,
			shadowTint:       [3]float32{0.16, 0.23, 0.28},
			moonIntensity:    0.17,
			nightIntensity:   0.21,
		}
	default: // SeasonSpring and unknown/legacy seasons use the 0.1.9-2 base.
		return seasonLighting{
			sunColor:         [3]float32{1.0, 0.94, 0.82},
			sunIntensity:     0.95,
			ambient:          [3]float32{0.78, 0.90, 1.0},
			ambientIntensity: 0.30,
			sky:              [3]float32{0.76, 0.86, 0.86},
			fogRate:          0.00082,
			shadowTint:       [3]float32{0.16, 0.25, 0.22},
			moonIntensity:    0.17,
			nightIntensity:   0.19,
		}
	}
}

func smoothstepF(lo, hi, v float32) float32 {
	if hi <= lo {
		return 0
	}
	t := (v - lo) / (hi - lo)
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func mix3(a, b [3]float32, t float32) [3]float32 {
	return [3]float32{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

func scale3(a [3]float32, s float32) [3]float32 {
	return [3]float32{a[0] * s, a[1] * s, a[2] * s}
}

func add3(a, b [3]float32) [3]float32 {
	return [3]float32{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}

func normalize3(v [3]float32) [3]float32 {
	l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
	if l < 1e-6 {
		return [3]float32{0, 1, 0}
	}
	return [3]float32{v[0] / l, v[1] / l, v[2] / l}
}

func rgbHex(c [3]float32) uint32 {
	b := func(v float32) uint32 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 255
		}
		return uint32(v*255 + 0.5)
	}
	return b(c[0])<<16 | b(c[1])<<8 | b(c[2])
}

// LightingAt evaluates sunlight, moonlight, ambient, sky, shadows and clear
// color for a time of day (0..1) and season, consuming the shared SolarAt
// trajectory and the season's sunrise/sunset window.
func LightingAt(tod float32, season int) DayLighting {
	tod = tod - float32(math.Floor(float64(tod)))
	base := lightingBase(season)
	solar := SolarAt(tod, season)
	e := solar.Elevation // solar elevation -1..1

	sunDir := solar.SunDir
	moonDir := solar.MoonDir
	sunrise, sunset := DaylightWindow(season)
	noonMin := float32(sunrise+sunset) / 2
	noon := noonMin / float32(MinutesPerDay)
	morning := tod < noon
	nowMin := tod * float32(MinutesPerDay)
	// Warmth follows the clock as well as elevation so 10:05 keeps a distinct
	// golden morning light while noon returns to the neutral season key; the
	// afternoon warms gradually toward the existing sunset treatment.
	morningGold := smoothstepF(float32(sunrise), float32(sunrise)+60, nowMin) *
		(1 - smoothstepF(10*60+30, noonMin, nowMin))
	afternoonWarm := smoothstepF(noonMin+120, float32(sunset), nowMin)

	// Direct light fades out at the horizon; the moon only ramps in once the
	// sun is clearly below it, leaving a brief bright-ambient twilight.
	sunVis := smoothstepF(0.0, 0.16, e)
	moonVis := 1 - smoothstepF(-0.20, -0.02, e)
	nightW := moonVis
	dayW := smoothstepF(0.12, 0.52, e)
	twilightW := 1 - nightW - dayW
	if twilightW < 0 {
		twilightW = 0
	}

	morningWarm := [3]float32{1.0, 0.57, 0.35}
	eveningWarm := [3]float32{1.0, 0.42, 0.18}
	warmSun := eveningWarm
	if morning {
		warmSun = morningWarm
	}
	lowSunW := 1 - smoothstepF(0.03, 0.42, e)
	sunDayW := smoothstepF(0.03, 0.42, e)
	baseSunColor := mix3(warmSun, base.sunColor, sunDayW)
	// Keep the season base hue intact; only the direct light leans golden in
	// the morning and amber in the afternoon.
	morningGoldTint := [3]float32{1.0, 0.84, 0.58}
	afternoonTint := [3]float32{1.0, 0.62, 0.32}
	baseSunColor = mix3(baseSunColor, morningGoldTint, 0.38*morningGold)
	baseSunColor = mix3(baseSunColor, afternoonTint, 0.28*afternoonWarm)
	sunIntensity := base.sunIntensity * sunVis * (0.80 + 0.20*sunDayW)

	moonColor := [3]float32{0.62, 0.76, 1.0}
	moonIntensity := base.moonIntensity * moonVis

	var sunDirActive [3]float32
	var sunColor [3]float32
	var sunIntensityActive float32
	if solar.IsDay {
		sunDirActive, sunColor, sunIntensityActive = sunDir, baseSunColor, sunIntensity
	} else {
		sunDirActive, sunColor, sunIntensityActive = moonDir, moonColor, moonIntensity
	}

	// Ambient: bright neutral/warm by day, rose/peach at twilight, deep blue
	// moonlight at night.
	dayAmbient := scale3(base.ambient, base.ambientIntensity)
	morningDayAmbient := scale3([3]float32{1.0, 0.86, 0.68}, base.ambientIntensity)
	afternoonDayAmbient := scale3([3]float32{1.0, 0.82, 0.64}, base.ambientIntensity)
	dayAmbient = mix3(dayAmbient, morningDayAmbient, 0.22*morningGold)
	dayAmbient = mix3(dayAmbient, afternoonDayAmbient, 0.16*afternoonWarm)
	morningAmbient := [3]float32{0.88, 0.62, 0.68}
	eveningAmbient := [3]float32{0.98, 0.55, 0.40}
	ambientTint := eveningAmbient
	if morning {
		ambientTint = morningAmbient
	}
	twilightAmbient := scale3(mix3(base.ambient, ambientTint, 0.55), base.ambientIntensity*1.0)
	// Keep night shadows readable (review P3-3): lift night ambient ~7%
	// without flattening the daytime/moonlight contrast.
	nightAmbient := scale3([3]float32{0.30, 0.42, 0.78}, base.nightIntensity*1.07)
	ambient := add3(add3(scale3(dayAmbient, dayW), scale3(twilightAmbient, twilightW)), scale3(nightAmbient, nightW))

	// Sky/fog and background follow the same day/twilight/night weights.
	nightSky := [3]float32{0.08, 0.12, 0.21}
	morningSky := [3]float32{0.95, 0.72, 0.76}
	eveningSky := [3]float32{0.96, 0.58, 0.42}
	twilightSky := eveningSky
	if morning {
		twilightSky = morningSky
	}
	sky := add3(add3(scale3(base.sky, dayW), scale3(twilightSky, twilightW)), scale3(nightSky, nightW))
	fogRate := base.fogRate * (dayW + twilightW*1.25 + nightW*0.90)

	// Shadows blend toward a season-tinted cool color; at dusk they turn
	// lavender, and under moonlight they become a muted navy version of the
	// daytime tint.
	dayTint := base.shadowTint
	twilightTint := mix3(dayTint, [3]float32{0.27, 0.22, 0.42}, 0.45)
	nightTint := add3(scale3(dayTint, 0.50), [3]float32{0.03, 0.05, 0.12})
	shadowTint := add3(add3(scale3(dayTint, dayW), scale3(twilightTint, twilightW)), scale3(nightTint, nightW))
	directVis := sunVis
	if moonVis*0.62 > directVis {
		directVis = moonVis * 0.62
	}
	shadowOpacity := 0.30 + 0.80*directVis
	if shadowOpacity > 0.90 {
		shadowOpacity = 0.90
	}
	_ = lowSunW

	return DayLighting{
		SunDir:        sunDirActive,
		SunColor:      sunColor,
		SunIntensity:  sunIntensityActive,
		Ambient:       ambient,
		Sky:           sky,
		FogRate:       fogRate,
		ShadowTint:    shadowTint,
		ShadowOpacity: shadowOpacity,
		DayShadow:     sunVis,
		ClearColor:    rgbHex(sky),
	}
}

// IsDayTime reports whether tod falls in the season's half-open daylight
// interval [sunrise, sunset).
func IsDayTime(tod float32, season int) bool {
	tod -= float32(math.Floor(float64(tod)))
	sunrise, sunset := DaylightWindow(season)
	return tod >= float32(sunrise)/float32(MinutesPerDay) &&
		tod < float32(sunset)/float32(MinutesPerDay)
}

// IsDayTimeMinute reports whether an integer clock minute is in the season's
// half-open daylight interval [sunrise, sunset), matching the HUD clock
// minute and sky icon without relying on a floating sin(PI) sign.
func IsDayTimeMinute(minute int, season int) bool {
	minute %= MinutesPerDay
	if minute < 0 {
		minute += MinutesPerDay
	}
	sunrise, sunset := DaylightWindow(season)
	return minute >= sunrise && minute < sunset
}

// FormatClock renders 0..1 time-of-day as a 24-hour HH:MM clock.
func FormatClock(tod float32) string {
	tod = tod - float32(math.Floor(float64(tod)))
	minutes := int(math.Round(float64(tod)*24*60)) % (24 * 60)
	if minutes < 0 {
		minutes += 24 * 60
	}
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// ParseTimeOfDay accepts either a float in 0..1 or an HH:MM clock string.
func ParseTimeOfDay(s string) (float32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty time")
	}
	if strings.Contains(s, ":") {
		parts := strings.SplitN(s, ":", 2)
		h, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, err
		}
		m, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, err
		}
		if h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, fmt.Errorf("time out of range: %q", s)
		}
		return dayFraction(int64(h*60+m) * MicrosecondsPerMinute), nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
		return 0, fmt.Errorf("time must be 0..1 or HH:MM: %q", s)
	}
	if f == 1 {
		f = 0
	}
	return float32(f), nil
}

func lum3(c [3]float32) float32 {
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

func tintPreserveLum(c, tint [3]float32, t float32) [3]float32 {
	if t <= 0 {
		return c
	}
	if t > 1 {
		t = 1
	}
	lumC := lum3(c)
	lumT := lum3(tint)
	if lumT < 1e-5 {
		return c
	}
	scaled := scale3(tint, lumC/lumT)
	return mix3(c, scaled, t)
}

func tintAtLum(tint [3]float32, lum float32) [3]float32 {
	lumT := lum3(tint)
	if lumT < 1e-5 {
		return tint
	}
	return scale3(tint, lum/lumT)
}

// ApplyWeather overlays the weather state's light character on the 0.2.0
// time-of-day lighting. Clear weather returns base unchanged so the existing
// clock grading stays exact. Cloud cover scatters and cools direct light,
// raises diffuse ambient slightly while preserving contact shadows, and
// shifts the sky/fog/water reflection toward a desaturated overcast tone;
// night receives only a limited extra dimming so roads and yards stay readable.
func ApplyWeather(base DayLighting, w WeatherState) DayLighting {
	cloud := clamp01(w.Cloud)
	fog := clamp01(w.Fog)
	precip := clamp01(w.PrecipIntensity)
	if cloud <= 0 && fog <= 0 && precip <= 0 {
		return base
	}
	cloudSoft := smoothstepF(0.10, 0.90, cloud)
	fogW := smoothstepF(0.05, 0.80, fog)
	precipW := precip
	dayW := smoothstepF(0.05, 0.55, base.DayShadow)
	nightW := 1 - dayW

	out := base
	directRaw := 1 - 0.72*cloudSoft - 0.10*precipW - 0.08*fogW
	if directRaw < 0.16 {
		directRaw = 0.16
	}
	minDirect := 0.16 + 0.40*nightW
	direct := directRaw
	if direct < minDirect {
		direct = minDirect
	}
	out.SunIntensity = base.SunIntensity * direct
	out.SunColor = tintPreserveLum(base.SunColor, [3]float32{0.84, 0.92, 1.0}, 0.10*cloudSoft+0.05*fogW)

	// Directional projection softens under cloud while ShadowOpacity (shared
	// with the contact layer) keeps foot/contact darkening intact.
	shadowSoft := 1 - 0.70*cloudSoft - 0.20*precipW - 0.15*fogW
	if shadowSoft < 0.08 {
		shadowSoft = 0.08
	}
	out.DayShadow = base.DayShadow * shadowSoft

	ambGain := 1 + (0.22*cloudSoft+0.10*fogW)*(0.45+0.55*dayW)
	amb := scale3(base.Ambient, ambGain)
	out.Ambient = tintPreserveLum(amb, [3]float32{0.82, 0.90, 1.0}, 0.14*cloudSoft+0.08*fogW)

	skyLum := lum3(base.Sky)
	skyTargetLum := skyLum * (1 - 0.28*cloudSoft - 0.12*fogW)
	if skyTargetLum < 0.015 {
		skyTargetLum = 0.015
	}
	skyTinted := tintAtLum([3]float32{0.80, 0.88, 1.0}, skyTargetLum)
	out.Sky = mix3(base.Sky, skyTinted, clamp01(0.68*cloudSoft+0.30*fogW))
	out.FogRate = base.FogRate * (1 + 0.35*cloudSoft + 2.3*fogW + 0.35*precipW)
	out.ShadowTint = tintPreserveLum(base.ShadowTint, [3]float32{0.80, 0.88, 1.0}, 0.22*cloudSoft+0.10*fogW)
	out.ClearColor = rgbHex(out.Sky)
	return out
}
