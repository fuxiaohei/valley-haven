package app

import (
	"log"
	"os"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/render"
)

// parseWeatherOverrideEnv reads VALLEYHAVEN_WEATHER once at startup. Valid
// names lock the weather for reproducible shots/reviews; an invalid value logs
// a notice and falls back to the automatic timeline. Developer override wins
// over sandbox hand selection and the timeline.
func (a *valleyApp) parseWeatherOverrideEnv() {
	v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_WEATHER"))
	if v == "" || strings.EqualFold(v, "auto") {
		return
	}
	kind, err := environment.ParseWeatherKind(v)
	if err != nil {
		log.Printf("weather override ignored: %v; using automatic weather", err)
		return
	}
	a.weatherEnvKind = kind
	a.weatherEnvSet = true
	log.Printf("weather override: %s", kind)
}

// parseWindOverrideEnv reads the optional 0.2.4 developer overrides once at
// startup. Values are presentation-only and never touch saves or generation:
//
//	VALLEYHAVEN_WIND=auto|calm|east|gust
//	VALLEYHAVEN_FALLING=auto|off
//
// Unknown wind values fall back to automatic wind with a notice; an unknown
// falling value keeps automatic falling (off is the only disabling spelling).
func (a *valleyApp) parseWindOverrideEnv() {
	mode, err := environment.ParseWindMode(os.Getenv("VALLEYHAVEN_WIND"))
	if err != nil {
		log.Printf("wind override ignored: %v; using automatic wind", err)
		mode = environment.WindModeAuto
	}
	a.windEnvMode = mode
	if mode != environment.WindModeAuto {
		log.Printf("wind override: %s", mode)
	}
	falling := strings.ToLower(strings.TrimSpace(os.Getenv("VALLEYHAVEN_FALLING")))
	switch falling {
	case "", "auto":
		a.fallingEnvOff = false
	case "off":
		a.fallingEnvOff = true
		log.Printf("falling override: off")
	default:
		a.fallingEnvOff = false
		log.Printf("falling override ignored: %q; want auto or off, using automatic falling", falling)
	}
}

// parseAmbientLifeOverrideEnv reads the optional 0.2.5 developer overrides
// once at startup:
//
//	VALLEYHAVEN_FAUNA=auto|off|birds|butterflies|fireflies
//	VALLEYHAVEN_NIGHT=auto|off
//
// They are presentation-only: never saved, never part of the UI or map keys.
// Invalid values log a notice and fall back to automatic.
func (a *valleyApp) parseAmbientLifeOverrideEnv() {
	mode, err := environment.ParseFaunaMode(os.Getenv("VALLEYHAVEN_FAUNA"))
	if err != nil {
		log.Printf("fauna override ignored: %v; using automatic fauna", err)
		mode = environment.FaunaModeAuto
	}
	a.faunaEnvMode = mode
	if mode != environment.FaunaModeAuto {
		log.Printf("fauna override: %s", mode)
	}
	night, err := environment.ParseNightMode(os.Getenv("VALLEYHAVEN_NIGHT"))
	if err != nil {
		log.Printf("night override ignored: %v; using automatic night", err)
		night = environment.NightModeAuto
	}
	a.nightEnvMode = night
	if night != environment.NightModeAuto {
		log.Printf("night override: %s", night)
	}
}

func (a *valleyApp) displayedWeatherSeason() int {
	if a.mapData != nil {
		return a.mapData.Params.Season
	}
	return a.params.Season
}

func (a *valleyApp) displayedWeatherSeed() uint64 {
	if a.mapData != nil {
		return a.mapData.Params.Seed
	}
	return a.params.Seed
}

// envWeatherLock resolves the developer weather override for season. Invalid
// seasonal kinds are ignored (with one notice) so the automatic timeline and
// manual selection keep their normal priority below the env source.
func (a *valleyApp) envWeatherLock(season int) (environment.WeatherKind, bool) {
	if !a.weatherEnvSet {
		return 0, false
	}
	if environment.WeatherKindAllowed(a.weatherEnvKind, season) {
		return a.weatherEnvKind, true
	}
	if !a.weatherEnvSeasonWarned {
		a.weatherEnvSeasonWarned = true
		log.Printf("weather override %s unavailable in %s; using automatic weather",
			a.weatherEnvKind, seasonName(season))
	}
	return 0, false
}

// manualWeatherLock returns the sandbox hand selection when it is valid for
// season. The developer env override takes precedence when present, even if
// that override is unavailable this season (it then falls through to auto).
func (a *valleyApp) manualWeatherLock(season int) (environment.WeatherKind, bool) {
	if a.weatherEnvSet {
		return 0, false
	}
	if a.weatherManualSet && environment.WeatherKindAllowed(a.weatherManualKind, season) {
		return a.weatherManualKind, true
	}
	return 0, false
}

// weatherLock resolves the explicit weather override in priority order:
// developer env, sandbox hand selection, otherwise automatic timeline. Snow
// kinds are ignored outside the winter seasons even if a stale lock survived.
func (a *valleyApp) weatherLock(season int) (environment.WeatherKind, bool) {
	if kind, ok := a.envWeatherLock(season); ok {
		return kind, true
	}
	return a.manualWeatherLock(season)
}

// currentWeatherState is the single snapshot shared by HUD and renderers.
func (a *valleyApp) currentWeatherState() environment.WeatherState {
	season := a.displayedWeatherSeason()
	if kind, ok := a.weatherLock(season); ok {
		return environment.WeatherLocked(kind)
	}
	return environment.WeatherAt(a.displayedWeatherSeed(), a.clock.Microseconds(), season)
}

// manualSurfaceSnapshot packages the current sandbox selection for the render
// snapshot; callers check weatherManualSet first.
func (a *valleyApp) manualSurfaceSnapshot() environment.ManualSurface {
	return environment.ManualSurface{
		Kind:      a.weatherManualKind,
		StartUS:   a.weatherManualStartUS,
		Wetness:   a.weatherManualStart.Wetness,
		FreshSnow: a.weatherManualStart.FreshSnow,
	}
}

// syncWeatherManualTimeline resets the manual surface origin when the world
// clock is scrubbed before the selection time: the new origin samples the
// automatic historical surface at that earlier time so the terrain response
// never extrapolates from a future snapshot. Forward jumps simply evaluate
// the elapsed gradient (clamped to its target).
func (a *valleyApp) syncWeatherManualTimeline() {
	if !a.weatherManualSet {
		return
	}
	now := a.clock.Microseconds()
	if now >= a.weatherManualStartUS {
		return
	}
	season := a.displayedWeatherSeason()
	a.weatherManualStartUS = now
	a.weatherManualStart = environment.SurfaceAt(a.displayedWeatherSeed(), now, season)
	log.Printf("weather manual surface origin reset: time=%s origin=%d wet=%.3f snow=%.3f",
		a.clock.ClockString(), now, a.weatherManualStart.Wetness, a.weatherManualStart.FreshSnow)
}

// currentSurfaceState mirrors currentWeatherState for the ground response:
// env locks use their fixed steady surface, a sandbox hand selection follows
// its recorded gradient, and automatic weather rebuilds recent history.
func (a *valleyApp) currentSurfaceState() environment.SurfaceState {
	season := a.displayedWeatherSeason()
	if kind, ok := a.envWeatherLock(season); ok {
		return environment.SurfaceSteady(kind)
	}
	if kind, ok := a.manualWeatherLock(season); ok {
		a.syncWeatherManualTimeline()
		snap := a.manualSurfaceSnapshot()
		snap.Kind = kind
		return environment.ManualSurfaceAt(snap, a.clock.Microseconds(), season)
	}
	return environment.SurfaceAt(a.displayedWeatherSeed(), a.clock.Microseconds(), season)
}

func (a *valleyApp) weatherSelection() (environment.WeatherKind, bool) {
	return a.weatherManualKind, a.weatherManualSet
}

// setWeather applies a sandbox hand selection (or auto) for the current
// sandbox session only. Regular games, loading and the title screen reject
// modification; the snapshot stays read-only there.
func (a *valleyApp) setWeather(kind environment.WeatherKind, auto bool) bool {
	if a.mode != modeSandbox || a.loadingActive || a.onTitleScreen() || a.mapData == nil {
		return false
	}
	if auto {
		if !a.weatherManualSet {
			return true
		}
		a.resetWeatherManual()
		log.Printf("weather selection: auto")
		a.refreshTimeTick()
		return true
	}
	if !environment.WeatherKindAllowed(kind, a.displayedWeatherSeason()) {
		log.Printf("weather selection rejected: %s not allowed in season %s", kind, seasonName(a.displayedWeatherSeason()))
		return false
	}
	if a.weatherManualSet && a.weatherManualKind == kind {
		a.refreshTimeTick()
		return true
	}
	// Record the visible surface at the switch instant so hand-selected
	// weather starts from the current wetness/snow rather than resetting.
	startSurface := a.currentSurfaceState()
	startUS := a.clock.Microseconds()
	a.weatherManualSet = true
	a.weatherManualKind = kind
	a.weatherManualStartUS = startUS
	a.weatherManualStart = startSurface
	log.Printf("weather selection: %s start=%d wet=%.3f snow=%.3f", kind, startUS, startSurface.Wetness, startSurface.FreshSnow)
	a.refreshTimeTick()
	return true
}

// syncWeatherManualSeason clears a sandbox hand-lock when the season leaves
// the kinds it allows so stale snow can never survive into spring/summer/autumn.
// When the hand-lock remains valid across a season change, its surface origin
// is recalculated from the new season's automatic history: the first surface
// implementation intentionally does not carry a historical season window.
func (a *valleyApp) syncWeatherManualSeason(prevSeason int) {
	if !a.weatherManualSet {
		return
	}
	if !environment.WeatherKindAllowed(a.weatherManualKind, a.params.Season) {
		log.Printf("weather selection cleared: %s not allowed in %s", a.weatherManualKind, seasonName(a.params.Season))
		a.resetWeatherManual()
		a.refreshTimeTick()
		return
	}
	if prevSeason != a.params.Season {
		now := a.clock.Microseconds()
		a.weatherManualStartUS = now
		a.weatherManualStart = environment.SurfaceAt(a.displayedWeatherSeed(), now, a.params.Season)
		log.Printf("weather manual surface season reset: %s->%s origin=%d wet=%.3f snow=%.3f",
			seasonName(prevSeason), seasonName(a.params.Season), now,
			a.weatherManualStart.Wetness, a.weatherManualStart.FreshSnow)
	}
}

func (a *valleyApp) resetWeatherManual() {
	a.weatherManualSet = false
	a.weatherManualKind = 0
	a.weatherManualStartUS = 0
	a.weatherManualStart = environment.SurfaceState{}
}

// renderFrameTime builds the read-only time/seed/weather snapshot consumed by
// render.Draw. Seed and season come from the displayed map so a pending
// preview/season map does not change the weather before it is shown.
func (a *valleyApp) renderFrameTime() render.FrameTime {
	season := a.displayedWeatherSeason()
	ft := render.FrameTime{
		WorldUS:    a.clock.Microseconds(),
		Seed:       a.displayedWeatherSeed(),
		HidePrecip: a.loadingActive || a.onTitleScreen(),
		WindMode:   a.windEnvMode,
		FallingOff: a.fallingEnvOff,
		FaunaMode:  a.faunaEnvMode,
		NightMode:  a.nightEnvMode,
		// An active build tool fades the near-ground fauna while window light
		// keeps working; title/loading reuse HidePrecip for the same purpose.
		HideLife: a.Place != nil && a.Place.Active,
		// Low-quality profiles keep the wind response but reduce the falling
		// budget (12) and fade range in render.
		LowSpec: a.quality != nil && a.quality.Level() == quality.Low,
	}
	if kind, ok := a.envWeatherLock(season); ok {
		ft.WeatherOverride = kind
		ft.HasWeatherOverride = true
		return ft
	}
	if kind, ok := a.manualWeatherLock(season); ok {
		a.syncWeatherManualTimeline()
		snap := a.manualSurfaceSnapshot()
		snap.Kind = kind
		ft.WeatherOverride = kind
		ft.HasWeatherOverride = true
		ft.HasManualSurface = true
		ft.ManualSurface = snap
	}
	return ft
}
