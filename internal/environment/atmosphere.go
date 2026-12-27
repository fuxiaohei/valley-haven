package environment

import "math"

// Atmosphere is the presentation-only air state for one season side of a
// frame: where the moving cloud-shadow field currently sits, how strong its
// local direct-light reduction is, and how dense the low valley fog is.
// Nothing here changes gameplay values, map generation, the shadow-mask cache
// key or the map revision.
type Atmosphere struct {
	// CloudOffsetX/CloudOffsetZ is the world-space advection of the cloud
	// shadow noise field in metres. It follows accumulated world time, so a
	// pause freezes it, a time jump or save restore reproduces it exactly, and
	// both sides of a season crossfade share the same cloud position.
	CloudOffsetX float32
	CloudOffsetZ float32
	// CloudShadow is the peak direct-light reduction (0..0.22) inside a cloud
	// shadow. The shader multiplies it by its own soft, world-space mask.
	CloudShadow float32
	// LowFog is the local low-altitude fog strength (0..1): the stronger of
	// the weather fog and the morning valley fog, after precipitation damps
	// the extra morning fog.
	LowFog float32
}

const (
	// atmosphereUSPerRealSecond is the world-time advance of one real second
	// at the fixed 1x day length (360 s per game day = 4 game minutes/second).
	atmosphereUSPerRealSecond = 4 * MicrosecondsPerMinute
	// atmosphereCloudSpeedMin/Max bound the advection in metres per real
	// second at 1x; the seed picks a stable speed inside the planned 0.6..1.0
	// range (seed 427's art village uses the 0.6 m/s end).
	atmosphereCloudSpeedMin = 0.6
	atmosphereCloudSpeedMax = 1.0
	// atmosphereCloudShadowPeak is the direct-light reduction at the middle of
	// the cloud curve (0.55 <= Cloud <= 0.65). 0.2.3 r02 raises it from 0.22
	// to 0.30 (top of the review's 26..30% range) so a passing cloud is
	// readable over the already-brightened cloudy ambient.
	atmosphereCloudShadowPeak = 0.30
	// atmosphereCloudOriginX/Z is the fixed world origin of the cloud field.
	// The seed still fixes the phase, direction and speed; this origin puts
	// seed 427's spring 10:05 art-village camera on a soft shadow boundary so
	// the review pair shows two cloud positions rather than a flat lit hole.
	// r02 re-centred it for the 45 m cloud-scale bottom of the review's 45..55 m
	// range (the normalised mask still covers ~0.55 of the framed village at
	// 10:05 after that change).
	atmosphereCloudOriginX = 15.0
	atmosphereCloudOriginZ = -90.0
)

// atmosphereLattice mixes seed and salt into a stable 64-bit pattern. The
// cloud field must not depend on the day, season or weather draw, so it uses
// its own hash instead of the weather timeline.
func atmosphereLattice(seed, salt uint64) uint64 {
	x := seed + salt*0x9e3779b97f4a7c15
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func atmosphereUnit(h uint64) float64 {
	return float64(h>>11) / float64(uint64(1)<<53)
}

// cloudDriftAngle is the seed's fixed cloud-shadow drift direction. The wind
// main axis (see WindAt) is its opposite: the shaders sample
// world_pos.xz + cloud offset, so the shadow pattern itself moves along the
// opposite of the offset delta. Keeping this extraction here preserves the
// 0.2.3 starting phase, speed and map reproduction.
func cloudDriftAngle(seed uint64) float64 {
	return atmosphereUnit(atmosphereLattice(seed, 0x11)) * 2 * math.Pi
}

func cloudDriftSpeed(seed uint64) float64 {
	return atmosphereCloudSpeedMin +
		(atmosphereCloudSpeedMax-atmosphereCloudSpeedMin)*atmosphereUnit(atmosphereLattice(seed, 0x23))
}

func cloudStart(seed uint64) (float64, float64) {
	phaseX := atmosphereCloudOriginX + (atmosphereUnit(atmosphereLattice(seed, 0x37))-0.5)*420
	phaseZ := atmosphereCloudOriginZ + (atmosphereUnit(atmosphereLattice(seed, 0x4b))-0.5)*420
	return phaseX, phaseZ
}

// CloudOffsetAt returns the world-space cloud-shadow advection at worldUS.
// The offset uses float64 for the accumulated travel so crossing midnight
// never resets it; only the final value is narrowed for the GPU uniform.
// The seed fixes the direction, initial phase and a speed inside 0.6..1.0 m
// per real second (1x day length).
func CloudOffsetAt(seed uint64, worldUS int64) (float32, float32) {
	return CloudOffsetAtMode(seed, worldUS, WindModeAuto)
}

// CloudOffsetAtMode is CloudOffsetAt with the optional developer wind
// direction override. East and gust force the main wind to +X; because the
// shader samples world_pos.xz + offset, the offset delta must point to -X so
// the cloud shadows themselves travel toward +X. The seed still fixes the
// starting phase, speed and (unless overridden) direction.
func CloudOffsetAtMode(seed uint64, worldUS int64, mode WindMode) (float32, float32) {
	if worldUS < 0 {
		worldUS = 0
	}
	angle := cloudDriftAngle(seed)
	if mode == WindModeEast || mode == WindModeGust {
		angle = math.Pi
	}
	speed := cloudDriftSpeed(seed)
	phaseX, phaseZ := cloudStart(seed)
	seconds := float64(worldUS) / float64(atmosphereUSPerRealSecond)
	travel := seconds * speed
	return float32(phaseX + math.Cos(angle)*travel), float32(phaseZ + math.Sin(angle)*travel)
}

// atmosphereMorningFog is the sunrise-anchored valley fog curve: zero until
// one game hour before sunrise, a smooth rise to its peak about 15 minutes
// after sunrise, then a smooth decay to zero two hours after sunrise.
func atmosphereMorningFog(worldUS int64, season int) float32 {
	sunrise, _ := DaylightWindow(season)
	minute := float32(DayFraction(worldUS)) * MinutesPerDay
	start := float32(sunrise) - 60
	peak := float32(sunrise) + 15
	end := float32(sunrise) + 120
	if minute <= start || minute >= end {
		return 0
	}
	if minute < peak {
		return smoothstepF(start, peak, minute)
	}
	return 1 - smoothstepF(peak, end, minute)
}

// atmosphereCloudCurve maps the continuous cloud amount to the moving-shadow
// strength weight: it rises from Cloud 0.10 to 0.55, peaks around cloudy
// (0.55..0.65), then fades out over 0.65..0.90 so WeatherOvercast and heavier
// skies produce no roaming sun patches. The peak reduction is 0.20 (inside
// the 0.15..0.22 first-round range).
func atmosphereCloudCurve(cloud float32) float32 {
	cloud = clamp01(cloud)
	up := smoothstepF(0.10, 0.55, cloud)
	down := 1 - smoothstepF(0.65, 0.90, cloud)
	return clamp01(up * down)
}

// AtmosphereAt derives the air state from already-sampled weather and the
// clear-sky LightingAt baseline. It never samples the weather timeline again
// and uses only continuous Cloud/Fog/PrecipIntensity plus the daylight weight,
// so transitions are continuous and weather icons/labels do not affect it.
// Cloud shadow scales with the clear-sky DayShadow (zero at night) and is
// damped by active precipitation; weather fog and sunrise fog take the
// stronger value, with rain/snow suppressing the extra morning fog.
func AtmosphereAt(seed uint64, worldUS int64, season int, weather WeatherState, daylight DayLighting) Atmosphere {
	return AtmosphereAtMode(seed, worldUS, season, weather, daylight, WindModeAuto)
}

// AtmosphereAtMode is AtmosphereAt with the developer wind-direction
// override applied to the cloud field. Climate, fog and cloud-shadow strength
// are unchanged; only the cloud drift sign follows east/gust.
func AtmosphereAtMode(seed uint64, worldUS int64, season int, weather WeatherState, daylight DayLighting, mode WindMode) Atmosphere {
	ox, oz := CloudOffsetAtMode(seed, worldUS, mode)
	precip := clamp01(weather.PrecipIntensity)
	cloud := atmosphereCloudCurve(weather.Cloud)
	if cloud > 0 && precip > 0 {
		cloud *= 1 - 0.85*precip
	}
	day := clamp01(daylight.DayShadow)
	morning := atmosphereMorningFog(worldUS, season)
	if precip > 0 {
		morning *= 1 - 0.85*precip
	}
	low := clamp01(weather.Fog)
	if morning > low {
		low = morning
	}
	return Atmosphere{
		CloudOffsetX: ox,
		CloudOffsetZ: oz,
		CloudShadow:  atmosphereCloudShadowPeak * cloud * day,
		LowFog:       low,
	}
}
