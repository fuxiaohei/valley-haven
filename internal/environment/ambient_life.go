package environment

import (
	"fmt"
	"math"
	"strings"

	"valleyhaven/internal/mapgen"
)

// FaunaKind identifies one ambient-life species class. These are atmosphere
// only: no hitbox, no population, no save data and no interaction.
type FaunaKind uint8

const (
	FaunaBirds FaunaKind = iota + 1
	FaunaButterflies
	FaunaFireflies
)

// FaunaMode is the optional developer override (VALLEYHAVEN_FAUNA). The zero
// value is automatic and lets every species class follow its season/time and
// weather rules. A specific class keeps only that class; off suppresses all
// three. Overrides are presentation only and never touch saves or generation.
type FaunaMode uint8

const (
	FaunaModeAuto FaunaMode = iota
	FaunaModeOff
	FaunaModeBirds
	FaunaModeButterflies
	FaunaModeFireflies
)

// ParseFaunaMode parses the VALLEYHAVEN_FAUNA override names. Empty and auto
// return FaunaModeAuto; an unknown value returns an error so the app can log
// it and fall back to automatic life.
func ParseFaunaMode(raw string) (FaunaMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "auto":
		return FaunaModeAuto, nil
	case "off":
		return FaunaModeOff, nil
	case "birds":
		return FaunaModeBirds, nil
	case "butterflies":
		return FaunaModeButterflies, nil
	case "fireflies":
		return FaunaModeFireflies, nil
	default:
		return FaunaModeAuto, fmt.Errorf("fauna override %q: want auto, off, birds, butterflies or fireflies", raw)
	}
}

func (m FaunaMode) String() string {
	switch m {
	case FaunaModeOff:
		return "off"
	case FaunaModeBirds:
		return "birds"
	case FaunaModeButterflies:
		return "butterflies"
	case FaunaModeFireflies:
		return "fireflies"
	default:
		return "auto"
	}
}

// Allows reports whether the override lets the given species class render.
// Auto admits every class; a single-class override filters only the species
// and leaves time, weather and placement rules untouched.
func (m FaunaMode) Allows(kind FaunaKind) bool {
	switch m {
	case FaunaModeOff:
		return false
	case FaunaModeBirds:
		return kind == FaunaBirds
	case FaunaModeButterflies:
		return kind == FaunaButterflies
	case FaunaModeFireflies:
		return kind == FaunaFireflies
	default:
		return true
	}
}

// NightMode is the optional developer override (VALLEYHAVEN_NIGHT). Off only
// removes the new window light and star/moon visibility for same-frame
// comparison; fauna keeps its own season/time/weather rules.
type NightMode uint8

const (
	NightModeAuto NightMode = iota
	NightModeOff
)

// ParseNightMode parses VALLEYHAVEN_NIGHT=auto|off.
func ParseNightMode(raw string) (NightMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "auto":
		return NightModeAuto, nil
	case "off":
		return NightModeOff, nil
	default:
		return NightModeAuto, fmt.Errorf("night override %q: want auto or off", raw)
	}
}

func (m NightMode) String() string {
	if m == NightModeOff {
		return "off"
	}
	return "auto"
}

// AmbientLife is one pure evaluation of the 0.2.5 ambient-life schedule for a
// world time, season and weather state. Every value is a continuous 0..1
// weight; rendering turns them into window light and the three fauna classes.
//
// Time-of-day rules use the same DaylightWindow/SolarAt trajectory as the
// clock and lighting, so a season change never desynchronises birds, windows
// or fireflies from the sun. Midnight is continuous (no dusk replay at 00:00)
// because every window is evaluated from the signed minute offset from the
// relevant sunrise/sunset anchor rather than from the day-phase fraction.
type AmbientLife struct {
	// WindowDusk is the global 0..1 progress through the sunset window
	// [sunset-30, sunset+30] game minutes; WindowDawn is the matching progress
	// through [sunrise-30, sunrise+30]. Per-house staggering and 15-minute
	// fades happen in the window shader using the per-yard lamp offset.
	WindowDusk float32
	WindowDawn float32
	// RainWarm is the rainy-night weight (0..1) that shifts window light a
	// little warmer toward amber without opening lights in daytime rain.
	RainWarm float32
	// Starlight is the clear-night star/moon visibility weight: zero by day,
	// reduced by cloud, fog and precipitation.
	Starlight float32
	// BirdActivity, ButterflyActivity and FireflyActivity are the 0..1
	// presence weights after the season, time window and continuous weather
	// suppression rules. They scale counts/brightness; a one-off bird crossing
	// is additionally scheduled by the renderer from seed + day + slot.
	BirdActivity      float32
	ButterflyActivity float32
	FireflyActivity   float32
}

func clamp01Ambient(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ambientSignedMinutes returns the shortest signed difference now-at in game
// minutes, in (-720, 720]. Evening anchors stay positive through midnight and
// the following morning falls negative, so 23:59 and 00:01 agree about night.
// It is used only for the dusk/dawn ramps that sit inside the night half.
func ambientSignedMinutes(now, at float32) float32 {
	d := now - at
	d -= float32(math.Round(float64(d/float32(MinutesPerDay)))) * float32(MinutesPerDay)
	return d
}

// ambientDuskProgress is the window-light "evening" envelope: zero during the
// day after the dawn window, a one-hour linear ramp from sunset-30 to
// sunset+30, and one through the night and the following dawn window. Keeping
// it at one through the dawn window is what lets the shader multiply the
// per-house dusk ramp by (1 - dawn ramp) without a midnight wrap discontinuity
// and without the sun's opposite anchor ever making dusk replay.
func ambientDuskProgress(now, sunrise, sunset float32) float32 {
	if now >= sunset-30 && now < sunset+30 {
		return (now - (sunset - 30)) / 60
	}
	if now >= sunset+30 || now < sunrise+30 {
		return 1
	}
	return 0
}

// ambientDawnProgress is the morning mirror: zero before sunrise-30 and again
// from the evening window onward, a one-hour linear ramp through the sunrise
// window, then one for the rest of the day. The evening zero keeps the
// per-house (1 - dawn) fading term off while dusk ramps in.
func ambientDawnProgress(now, sunrise, sunset float32) float32 {
	if now < sunrise-30 || now >= sunset-30 {
		return 0
	}
	if now < sunrise+30 {
		return (now - (sunrise - 30)) / 60
	}
	return 1
}

// AmbientLifeAt evaluates the ambient-life schedule. seed participates as the
// stable scheduling seed for daylight events and is accepted here so every
// consumer resolves the whole schedule through one entry point; the returned
// weights themselves do not use per-seed randomness except where documented.
// The same seed, world time, season and weather always produce the same value.
func AmbientLifeAt(seed uint64, worldUS int64, season int, w WeatherState) AmbientLife {
	_ = seed
	if worldUS < 0 {
		worldUS = 0
	}
	tod := DayFraction(worldUS)
	solar := SolarAt(tod, season)
	sunrise, sunset := DaylightWindow(season)
	sunriseF, sunsetF := float32(sunrise), float32(sunset)
	now := tod * float32(MinutesPerDay)
	elev := solar.Elevation

	// Window lights: the sunset/sunrise windows are exactly one hour wide and
	// centred on the anchor; a per-house offset in the shader staggers the
	// 15-minute fade inside that hour.
	dusk := ambientDuskProgress(now, sunriseF, sunsetF)
	dawn := ambientDawnProgress(now, sunriseF, sunsetF)

	// Continuous weather gates. Kind is only the target state; these read the
	// already-smoothed Cloud/Fog/PrecipIntensity so a weather change never
	// switches a class off in a single frame.
	cloud := clamp01Ambient(w.Cloud)
	fog := clamp01Ambient(w.Fog)
	precip := clamp01Ambient(w.PrecipIntensity)
	var rain float32
	if w.Precip == PrecipitationRain {
		rain = precip
	}

	// Birds: sunrise+30 .. sunset-20, 15-minute soft edges inside the window.
	birdWindow := smoothstepF(0, 15, now-(sunriseF+30)) * smoothstepF(0, 15, (sunsetF-20)-now)
	birdSeason := float32(1)
	switch season {
	case mapgen.SeasonEarlyWinter:
		birdSeason = 0.55
	case mapgen.SeasonDeepWinter:
		birdSeason = 0.45
	case mapgen.SeasonLate:
		birdSeason = 0.85
	}
	birdWeather := 1 - 0.90*smoothstepF(0.25, 0.70, fog) - 0.95*smoothstepF(0.35, 0.85, precip) - 0.50*smoothstepF(0.72, 0.95, cloud)
	birdActivity := clamp01Ambient(birdWindow * birdSeason * clamp01Ambient(birdWeather))

	// Butterflies: spring/summer only, sunrise+90 .. sunset-90, clear or lightly
	// clouded; thickening cloud, fog or any precipitation folds them away.
	butterflyWindow := smoothstepF(0, 20, now-(sunriseF+90)) * smoothstepF(0, 20, (sunsetF-90)-now)
	butterflySeason := float32(0)
	if season == mapgen.SeasonSpring || season == mapgen.SeasonSummer {
		butterflySeason = 1
	}
	butterflyWeather := (1 - smoothstepF(0.32, 0.78, cloud)) *
		(1 - smoothstepF(0.08, 0.35, fog)) *
		(1 - smoothstepF(0.06, 0.30, precip))
	butterflyActivity := clamp01Ambient(butterflyWindow * butterflySeason * clamp01Ambient(butterflyWeather))

	// Fireflies: summer only. Fade in 15..60 minutes after sunset, fade out
	// 90..30 minutes before sunrise; light rain thins them and heavy rain or
	// thick fog hides them.
	fireflySeason := float32(0)
	if season == mapgen.SeasonSummer {
		fireflySeason = 1
	}
	eveningOn := smoothstepF(15, 60, ambientSignedMinutes(now, sunsetF))
	morningOff := 1 - clamp01Ambient((ambientSignedMinutes(now, sunriseF)+90)/60)
	fireflyWeather := (1 - 0.45*smoothstepF(0.05, 0.45, rain)) *
		(1 - smoothstepF(0.55, 0.85, rain)) *
		(1 - smoothstepF(0.25, 0.65, fog))
	fireflyActivity := clamp01Ambient(fireflySeason * eveningOn * morningOff * clamp01Ambient(fireflyWeather))

	// Stars/moon: visible only once the sun is below the horizon, then reduced
	// by cloud, fog and precipitation. The renderer still defers drawing the
	// sky itself while no legal gameplay camera shows real sky.
	night := 1 - smoothstepF(-0.03, 0.16, elev)
	starlight := clamp01Ambient(night *
		(1 - smoothstepF(0.15, 0.70, cloud)) *
		(1 - smoothstepF(0.10, 0.55, fog)) *
		(1 - smoothstepF(0.02, 0.35, precip)))

	// Rainy-night windows lean amber; the gate fades out as morning arrives so
	// daytime rain never warms the glass.
	rainWarm := clamp01Ambient(rain * (1 - smoothstepF(-0.02, 0.20, elev)))

	return AmbientLife{
		WindowDusk:        dusk,
		WindowDawn:        dawn,
		RainWarm:          rainWarm,
		Starlight:         starlight,
		BirdActivity:      birdActivity,
		ButterflyActivity: butterflyActivity,
		FireflyActivity:   fireflyActivity,
	}
}
