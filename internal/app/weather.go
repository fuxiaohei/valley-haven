package app

import (
	"log"
	"os"
	"strings"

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

// weatherLock resolves the explicit weather override in priority order:
// developer env, sandbox hand selection, otherwise automatic timeline. Snow
// kinds are ignored outside the winter seasons even if a stale lock survived.
func (a *valleyApp) weatherLock(season int) (environment.WeatherKind, bool) {
	if a.weatherEnvSet {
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
	if a.weatherManualSet && environment.WeatherKindAllowed(a.weatherManualKind, season) {
		return a.weatherManualKind, true
	}
	return 0, false
}

// currentWeatherState is the single snapshot shared by HUD and renderers.
func (a *valleyApp) currentWeatherState() environment.WeatherState {
	season := a.displayedWeatherSeason()
	if kind, ok := a.weatherLock(season); ok {
		return environment.WeatherLocked(kind)
	}
	return environment.WeatherAt(a.displayedWeatherSeed(), a.clock.Microseconds(), season)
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
		a.weatherManualSet = false
		a.weatherManualKind = 0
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
	a.weatherManualSet = true
	a.weatherManualKind = kind
	log.Printf("weather selection: %s", kind)
	a.refreshTimeTick()
	return true
}

// syncWeatherManualSeason clears a sandbox snow hand-lock when the season
// leaves winter so stale snow can never survive into spring/summer/autumn.
func (a *valleyApp) syncWeatherManualSeason() {
	if !a.weatherManualSet {
		return
	}
	if !environment.WeatherKindAllowed(a.weatherManualKind, a.params.Season) {
		log.Printf("weather selection cleared: %s not allowed in %s", a.weatherManualKind, seasonName(a.params.Season))
		a.weatherManualSet = false
		a.weatherManualKind = 0
		a.refreshTimeTick()
	}
}

func (a *valleyApp) resetWeatherManual() {
	a.weatherManualSet = false
	a.weatherManualKind = 0
}

// renderFrameTime builds the read-only time/seed/weather snapshot consumed by
// render.Draw. Seed and season come from the displayed map so a pending
// preview/season map does not change the weather before it is shown.
func (a *valleyApp) renderFrameTime() render.FrameTime {
	ft := render.FrameTime{
		WorldUS: a.clock.Microseconds(),
		Seed:    a.displayedWeatherSeed(),
	}
	if kind, ok := a.weatherLock(a.displayedWeatherSeason()); ok {
		ft.WeatherOverride = kind
		ft.HasWeatherOverride = true
	}
	return ft
}
