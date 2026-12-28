package app

import (
	"time"
	"valleyhaven/internal/app/settings"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/app/newgame"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/theme"
)

// TestApp is a narrow internal test bridge over the unexported valleyApp
// state. It exists so optional art-review, screenshot and performance packages
// can live outside internal/app without exporting production internals to the
// rest of the module (the app package itself is already under internal/).
type TestApp struct {
	app *valleyApp
}

// RootForTest mirrors Root while exposing the live TestApp bridge to callers.
func RootForTest(cfg Config, ready func(*TestApp)) func(*core.Scope) core.Node {
	cfg = cfg.normalized()
	return func(cx *core.Scope) core.Node {
		return root(cx, cfg, func(v *valleyApp) {
			if ready != nil {
				ready(&TestApp{app: v})
			}
		})
	}
}

func (t *TestApp) Cam() *camera.Camera      { return t.app.cam }
func (t *TestApp) Map() *mapgen.Map         { return t.app.mapData }
func (t *TestApp) MapRev() uint64           { return t.app.mapRev }
func (t *TestApp) Render() *render.Renderer { return t.app.render }
func (t *TestApp) ViewW() float32           { return t.app.viewW }
func (t *TestApp) ViewH() float32           { return t.app.viewH }
func (t *TestApp) ViewAspect() float32      { return t.app.viewAspect() }
func (t *TestApp) TimeOfDay() float32       { return t.app.clock.Fraction() }
func (t *TestApp) SetTimeOfDay(v float32) {
	t.app.clock.SetMinute(minuteOfTimeOfDay(v))
	t.app.lastTimeMinute = t.app.clock.MinuteOfDay()
}
func (t *TestApp) ClockMinute() int         { return t.app.clock.MinuteOfDay() }
func (t *TestApp) ClockMicroseconds() int64 { return t.app.clock.Microseconds() }
func (t *TestApp) SetClockMicroseconds(us int64) {
	t.app.clock.SetMicroseconds(us)
	t.app.lastTimeMinute = t.app.clock.MinuteOfDay()
}
func (t *TestApp) AnimationTime() time.Duration     { return t.app.animationTime }
func (t *TestApp) SetAnimationTime(d time.Duration) { t.app.animationTime = d }
func (t *TestApp) TimePlayingDefault() bool         { return t.app.timePlayingDefault }
func (t *TestApp) Elapsed() time.Duration           { return t.app.elapsed }
func (t *TestApp) SetElapsed(d time.Duration)       { t.app.elapsed = d }
func (t *TestApp) Transitioning() bool              { return t.app.Gen.Transitioning }
func (t *TestApp) TransitionStart() time.Duration   { return t.app.Gen.TransitionStart }
func (t *TestApp) Params() mapgen.Params            { return t.app.params }
func (t *TestApp) SetParams(p mapgen.Params)        { t.app.params = p }
func (t *TestApp) SetMap(m *mapgen.Map)             { t.app.mapData = m }
func (t *TestApp) SetMapDuration(d time.Duration)   { t.app.mapDuration = d }
func (t *TestApp) BumpMapRev()                      { t.app.mapRev++ }
func (t *TestApp) IsGameMode() bool                 { return t.app.mode == modeGame }
func (t *TestApp) ModeString() string               { return t.app.mode.String() }
func (t *TestApp) SetSaveSlot(slot string)          { t.app.saveSlot = slot }
func (t *TestApp) PlaceActive() bool                { return t.app.Place.Active }
func (t *TestApp) PlaceKind() build.StructureKind   { return t.app.Place.Kind }
func (t *TestApp) PaintActive() bool                { return t.app.Place.PaintActive }
func (t *TestApp) PaintCellCount() int              { return len(t.app.Place.PaintCells) }

func (t *TestApp) BumpMapTick() {
	if t.app.mapTick != nil {
		t.app.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (t *TestApp) BumpTimeTick() {
	if t.app.timeTick != nil {
		t.app.timeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (t *TestApp) PlaceStructureSite(site build.StructureSite) bool {
	return t.app.placeStructureSite(site)
}

func (t *TestApp) SwitchSeason(season int)          { t.app.Gen.SwitchSeason(season) }
func (t *TestApp) SwitchTheme(id string) error      { return t.app.switchTheme(theme.ID(id)) }
func (t *TestApp) StartThemeSwitch(id string) error { return t.app.startThemeSwitch(theme.ID(id)) }
func (t *TestApp) ThemeSwitchPending() bool         { return t.app.themeSwitching != nil }
func (t *TestApp) ThemeID() string                  { return string(t.app.themeID) }
func (t *TestApp) SaveSession() error               { return t.app.saveSession() }
func (t *TestApp) LoadSave(slot string) error       { return t.app.loadSave(slot) }
func (t *TestApp) ReturnToTitle()                   { t.app.returnToTitle() }
func (t *TestApp) IsTimePlaying() bool              { return t.app.isTimePlaying() }
func (t *TestApp) ToggleTimePlay()                  { t.app.toggleTimePlay() }
func (t *TestApp) SeasonFade() float32              { return t.app.Gen.SeasonFade() }
func (t *TestApp) WeatherState() environment.WeatherState {
	return t.app.currentWeatherState()
}
func (t *TestApp) WeatherSelection() (environment.WeatherKind, bool) {
	return t.app.weatherSelection()
}
func (t *TestApp) SurfaceState() environment.SurfaceState {
	return t.app.currentSurfaceState()
}
func (t *TestApp) ManualSurface() environment.ManualSurface {
	return t.app.manualSurfaceSnapshot()
}
func (t *TestApp) SetWeather(kind environment.WeatherKind, auto bool) bool {
	return t.app.setWeather(kind, auto)
}

// TestPresetIDs returns the ordered new-game terrain preset element IDs
// (for example "new-game-preset-default").
func TestPresetIDs() []string { return newgame.PresetIDs() }

// TestNewGameParamsForPreset builds the normalized params for a preset index.
func TestNewGameParamsForPreset(seed uint64, index int) mapgen.Params {
	return newgame.ParamsForPreset(seed, index)
}

// TestSetDisableRender toggles the headless no-GPU view switch for tests.
func TestSetDisableRender(v bool) { disableRenderForTest = v }

// TestSettingsTabCount reports the number of settings tabs for env parsing.
func TestSettingsTabCount() int { return settings.TabCount }

// TestFrameReport is the exported snapshot returned by TestStopFrameReport.
type TestFrameReport struct {
	Times     []time.Duration
	DrawCalls []int
	Triangles []int
	Instances []int
}

func TestStartFrameTimes() { startFrameTimes() }

func TestStopFrameTimes() []time.Duration { return stopFrameTimes() }

func TestStopFrameReport() TestFrameReport {
	r := stopFrameReport()
	return TestFrameReport{Times: r.Times, DrawCalls: r.DrawCalls, Triangles: r.Triangles, Instances: r.Instances}
}
