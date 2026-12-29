// Package app wires Valleyhaven's application loop, input, camera, GPU view and
// interface together. Natural map generation lives in internal/mapgen,
// construction rules in internal/build, GPU rendering in internal/render, the
// time-of-day/season environment in internal/environment, procedural meshes in
// internal/assets and internal/buildmesh, and reusable UI pieces in internal/ui.
package app

import (
	"embed"
	"log"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/mcp"
	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/gamedebug"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/app/generation"
	"valleyhaven/internal/app/hud"
	"valleyhaven/internal/app/launch"
	"valleyhaven/internal/app/newgame"
	"valleyhaven/internal/app/placement"
	"valleyhaven/internal/app/settings"
	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/preview"
	"valleyhaven/internal/render"
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/catalog"
	"valleyhaven/internal/theme/kit"
)

const (
	actionRegenerate     = settings.ActionRegenerate
	actionResetCamera    = settings.ActionResetCamera
	actionSettings       = settings.ActionSettings
	actionHud            = settings.ActionHud
	captionTime          = 2 * time.Second
	seasonTransitionTime = 750 * time.Millisecond
	keyZoomRate          = 0.05 // exponential zoom rate per second for +/- keys
	// A mouse wheel can rock back slightly when released, sending a small
	// opposite delta. Ignore such reversals briefly unless they add up to a
	// clear deliberate scroll (half a 40-point notch).
	wheelReverseWindow = 250 * time.Millisecond
	wheelReverseSlop   = float32(20)
)

var (
	//go:embed strings/en.yaml strings/zh-Hans.yaml
	valleyStrings embed.FS
	valleyCatalog = loadValleyCatalog()
)

// Config is the application identity and window binding passed from cmd/main.
// Zero fields fall back to Valleyhaven's defaults, which lets tests and
// embedded uses call Root(Config{}) without repeating project metadata.
type Config struct {
	Title        string
	Name         string
	Version      string
	WindowWidth  core.Points
	WindowHeight core.Points
	// BindInput binds game.yaml's input actions; main passes Project.BindInput.
	// When nil, the built-in defaults matching game.yaml are installed.
	BindInput func(*input.Actions)
	// Args are the command-line launch switches (normally os.Args[1:]) parsed
	// for --sandbox/--game/--seed/--save. Nil starts at the title screen.
	Args []string
	// IconPNG is the encoded application icon (assets/Icon.png), shown as the
	// logo in the new-game loading overlay.
	IconPNG []byte
	// testInitialMap, when set by test fixtures, supplies the initial map
	// instead of calling mapgen.Generate. Production leaves it nil.
	testInitialMap func(params mapgen.Params, paint mapgen.PaintOptions) *mapgen.Map
}

func (c Config) normalized() Config {
	if c.Title == "" {
		c.Title = "Valleyhaven"
	}
	if c.Name == "" {
		c.Name = "Valleyhaven"
	}
	if c.Version == "" {
		c.Version = "0.1.0"
	}
	if c.WindowWidth <= 0 {
		c.WindowWidth = 1440
	}
	if c.WindowHeight <= 0 {
		c.WindowHeight = 900
	}
	return c
}

// Root returns the NSGo root component factory for cfg.
func Root(cfg Config) func(*core.Scope) core.Node {
	cfg = cfg.normalized()
	return func(cx *core.Scope) core.Node { return root(cx, cfg, nil) }
}

func root(cx *core.Scope, cfg Config, ready func(*valleyApp)) core.Node {
	cfg = cfg.normalized()
	if _, err := mcp.Attach(cx, mcp.Config{}); err != nil {
		panic(err)
	}
	desktop.SetTitle(cx, cfg.Title)

	a := newValleyApp(cfg)
	a.cx = cx
	a.frame = core.NewSignal(cx, uint64(0))
	a.hudVisible = core.NewSignal(cx, true)
	a.panel = core.NewSignal(cx, panelNone)
	a.buildMenu = core.NewSignal(cx, false)
	a.locale = core.NewSignal(cx, valleyLocale(cx.Env().Locale()))
	a.gpuStatus = core.NewSignal(cx, "")
	a.paramsTick = core.NewSignal(cx, uint64(0))
	a.mapTick = core.NewSignal(cx, uint64(0))
	a.seedInput = core.NewSignal(cx, strconv.FormatUint(a.params.Seed, 10))
	a.seedFocused = core.NewSignal(cx, false)
	a.titleOpen = core.NewSignal(cx, false)
	a.titleNotice = core.NewSignal(cx, "")
	a.previewOpen = core.NewSignal(cx, false)
	a.previewSeason = core.NewSignal(cx, mapgen.SeasonSpring)
	a.previewSeasonOpen = core.NewSignal(cx, false)
	a.previewCategory = core.NewSignal(cx, "mixed")
	a.previewClip = core.NewSignal(cx, previewClipAuto)
	a.previewBuildingMode = core.NewSignal(cx, previewAnimBuild)
	a.previewAsset = core.NewSignal(cx, "")
	a.previewResidentAction = core.NewSignal(cx, previewClipAuto)
	a.previewMount = core.NewSignal(cx, "")
	a.previewNodeGroup = core.NewSignal(cx, preview.NodeGroupResources)
	a.previewNodeState = core.NewSignal(cx, "")
	a.previewMotion = core.NewSignal(cx, preview.MotionInPlace)
	a.previewPaused = core.NewSignal(cx, false)
	a.NewGame = newgame.NewController(cx, &newGameHost{a: a})
	a.Place = placement.NewController(cx, &placementHost{a: a})
	a.loadingTick = core.NewSignal(cx, uint64(0))
	a.saveTick = core.NewSignal(cx, uint64(0))
	a.timePlaying = core.NewSignal(cx, a.timePlayingDefault)
	a.timeTick = core.NewSignal(cx, uint64(0))
	a.fpsTick = core.NewSignal(cx, uint64(0))
	a.backdropTick = core.NewSignal(cx, uint64(0))
	a.Gen = generation.NewController(&generationHost{a: a})
	a.Hud = hud.NewController(&hudHost{a: a})
	a.bootstrapLaunch(cx)
	// The startup veil only covers the title launch, where the title UI mounts
	// before the GPU view has submitted its first frame.
	a.startupVeil = a.onTitleScreen()
	a.Gen.StartWorker()
	cx.Cleanup(a.Gen.StopWorker)

	a.actions = input.NewActions()
	if cfg.BindInput != nil {
		cfg.BindInput(a.actions)
	} else {
		bindDefaultInputs(a.actions)
	}
	a.actions.WatchKeys(cx)
	a.actions.WatchGamepads(cx)
	a.actions.WatchLifecycle(cx)

	qcfg := quality.DefaultConfig()
	qcfg.Adapt.ResolutionSteps = &quality.ResolutionSteps{0.85, 0.65}
	qual, err := quality.NewSelector(qcfg, quality.DeviceFromEnv(cx.Env()))
	if err != nil {
		panic(err)
	}
	a.quality = qual

	a.loop = &gameloop.Loop{
		Rate:   60,
		Update: a.stepLoop,
		FrameTime: func(dt time.Duration) {
			qual.Observe(dt)
			a.observeFrameTime(dt)
		},
		Draw: func(alpha float64) {
			a.alpha = alpha
			a.frame.Update(func(n uint64) uint64 { return n + 1 })
		},
	}
	a.Settings = settings.NewController(&settingsHost{a: a})
	a.Settings.Init(cx)

	debug := gamedebug.New(gamedebug.Options{})
	debug.WrapLoop(a.loop)
	a.loop.Run(cx)

	node := a.view(cx, debug)
	log.Printf("startup: %s v%s window=%dx%d locale=%s mode=%s title=%v seed=%d season=%s time=%s playing=%v slot=%q",
		cfg.Name, cfg.Version, int(cfg.WindowWidth), int(cfg.WindowHeight),
		a.locale.GetUntracked(), a.mode, a.titleOpen.GetUntracked(), a.params.Seed, seasonName(a.params.Season),
		a.clock.ClockString(), a.isTimePlaying(), a.saveSlot)
	if ready != nil {
		ready(a)
	}
	return node
}

// bindDefaultInputs mirrors the bindings in game.yaml for tests and embedders
// that do not pass Project.BindInput.
func bindDefaultInputs(a *input.Actions) {
	a.Bind(actionRegenerate, input.Key("r"), input.Key("space"), input.GamepadButton(gamepad.ButtonSouth))
	a.Bind(actionResetCamera, input.Key("f"), input.GamepadButton(gamepad.ButtonNorth))
	a.Bind(actionHud, input.Key("h"), input.GamepadButton(gamepad.ButtonRightStick))
	a.Bind(actionSettings, input.Key("o"), input.GamepadButton(gamepad.ButtonBack))
}

type valleyApp struct {
	cx         *core.Scope
	cfg        Config
	render     *render.Renderer
	cam        *camera.Camera
	previewCam *camera.Camera

	// Map state and session identity.
	params         mapgen.Params
	baseParams     mapgen.Params // default + env overrides, used for fresh sessions
	themeID        theme.ID
	themeBundle    kit.Bundle
	themeEnvLocked bool
	gpuDevice      *gpu.Device
	// themeSwitching is non-nil while a background theme repaint is pending.
	// themeSwitchSeq invalidates late worker results after cancel/replace.
	themeSwitching *themeSwitchState
	// themeSwitchFailed is set when a candidate commit fails; the world stays
	// on the committed theme until the user dismisses the failure notice.
	themeSwitchFailed bool
	themeSwitchSeq    atomic.Uint64
	mapData           *mapgen.Map
	mapRev            uint64
	mapDuration       time.Duration
	mode              gameMode
	worldName         worldname.Name
	launch            launch.Options
	saveSlot          string
	saveStore         *save.Store
	storage           core.Storage
	saveDirty         bool
	saveDirtyAt       time.Duration

	// World time accumulates in the environment.Clock; baseTimeOfDay is only
	// the fresh-session starting time of day. animationTime accumulates real
	// playback time for water/wind (paused freezes it, camera stays free).
	clock              environment.Clock
	baseTimeOfDay      float32
	animationTime      time.Duration
	timeScrubbing      bool
	timeScrubDirty     bool
	timePlayingDefault bool
	timePlaying        *core.Signal[bool]
	timeTick           *core.Signal[uint64]
	lastTimeMinute     int

	// Weather override sources. The dev env lock wins over a sandbox hand
	// selection, which wins over the deterministic weather timeline. Only the
	// current sandbox session holds a manual selection and it is never saved.
	weatherEnvSet          bool
	weatherEnvKind         environment.WeatherKind
	weatherEnvSeasonWarned bool
	weatherManualSet       bool
	weatherManualKind      environment.WeatherKind
	weatherManualStartUS   int64
	weatherManualStart     environment.SurfaceState
	// 0.2.4 developer wind / falling overrides (VALLEYHAVEN_WIND,
	// VALLEYHAVEN_FALLING). Presentation only; never stored or applied to
	// regular gameplay state.
	windEnvMode   environment.WindMode
	fallingEnvOff bool
	// 0.2.5 developer fauna / night overrides (VALLEYHAVEN_FAUNA,
	// VALLEYHAVEN_NIGHT). Presentation only; never stored.
	faunaEnvMode environment.FaunaMode
	nightEnvMode environment.NightMode

	// Frame-rate counter refreshed once per second from the game loop's real
	// frame durations (frame time excludes time spent in the background).
	fpsTick    *core.Signal[uint64]
	fpsFrames  int
	fpsElapsed time.Duration
	fpsValue   int

	// View and input state.
	viewW         float32
	viewH         float32
	dragging      bool
	dragButton    core.MouseButton
	dragModifiers core.Modifiers
	lastMouse     core.Point
	pinchScale    float32
	wheelDir      int
	wheelPending  float32
	wheelLast     time.Duration
	prevKeys      map[string]bool
	heldKeys      map[string]bool
	pressedKeys   []string
	uiHover       map[string]bool

	// Render / UI signals.
	elapsed               time.Duration
	alpha                 float64
	frame                 *core.Signal[uint64]
	hudVisible            *core.Signal[bool]
	panel                 *core.Signal[hudPanel]
	buildMenu             *core.Signal[bool]
	locale                *core.Signal[string]
	gpuStatus             *core.Signal[string]
	paramsTick            *core.Signal[uint64]
	mapTick               *core.Signal[uint64]
	seedInput             *core.Signal[string]
	seedFocused           *core.Signal[bool]
	seedReplace           bool
	titleOpen             *core.Signal[bool]
	titleNotice           *core.Signal[string]
	previewOpen           *core.Signal[bool]
	previewSeason         *core.Signal[int]
	previewSeasonOpen     *core.Signal[bool]
	previewCategory       *core.Signal[string]
	previewClip           *core.Signal[string]
	previewBuildingMode   *core.Signal[string]
	previewAsset          *core.Signal[string]
	previewResidentAction *core.Signal[string]
	previewMount          *core.Signal[string]
	previewNodeGroup      *core.Signal[string]
	previewNodeState      *core.Signal[string]
	previewMotion         *core.Signal[string]
	previewPaused         *core.Signal[bool]
	previewClockStart     time.Duration
	previewPauseStarted   time.Duration
	previewSeed           uint64
	saveTick              *core.Signal[uint64]

	// New-game setup shown on the title screen. It only creates a regular
	// game world (fixed spring opening, autosave) and never hosts sandbox mode.
	NewGame  *newgame.Controller
	Place    *placement.Controller
	Settings *settings.Controller
	Gen      *generation.Controller
	Hud      *hud.Controller

	// New-game loading overlay: background full-map generation, progress
	// events, minimum display time and short fade into the world.
	loadingActive         bool
	loadingFading         bool
	loadingFadeStart      time.Duration
	loadingStart          time.Duration
	loadingToken          uint64
	loadingSeq            atomic.Uint64
	loadingStage          int
	loadingProgress       float32
	loadingSeed           uint64
	loadingName           worldname.Name
	loadingPreset         int
	loadingParams         mapgen.Params
	loadingPreview        time.Duration
	loadingResult         *mapgen.Map
	loadingResultDuration time.Duration
	loadingResultReady    bool
	loadingEvents         chan loadingEvent
	loadingDone           chan loadingResult
	loadingTick           *core.Signal[uint64]

	// Startup backdrop veil: the title UI mounts before the GPU view has
	// drawn its first frame. A static gradient covers that gap and fades out
	// once the first frame has been submitted (only on a title launch).
	startupVeil       bool
	gpuSetupReady     atomic.Bool
	backdropReady     atomic.Bool
	backdropRevealAt  time.Duration
	backdropRevealing bool
	backdropRevealed  bool
	backdropTick      *core.Signal[uint64]

	// Settings / accessibility plumbing kept from the NSGo template.
	actions *input.Actions
	loop    *gameloop.Loop
	quality *quality.Selector
}

func newValleyApp(cfg Config) *valleyApp {
	params := mapgen.NewWorldParams()
	envSeed := false
	// Optional environment overrides make reproducible screenshots and
	// command-line runs easy without touching the UI.
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SEED")); v != "" {
		if seed, err := strconv.ParseUint(v, 10, 64); err == nil && seed != 0 {
			params.Seed = seed
			envSeed = true
		}
	}
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SEASON")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= mapgen.SeasonSummer && n <= mapgen.SeasonDeepWinter {
			params.Season = n
		}
	}
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_RELIEF")); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil && f > 0 {
			params.ValleyRelief = float32(f)
		}
	}
	// Optional time-of-day startup overrides for reproducible screenshots:
	// VALLEYHAVEN_TIME accepts 0..1 or HH:MM; VALLEYHAVEN_TIME_PLAY=0 pauses.
	var baseTime float32 = environment.DefaultTimeOfDay
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_TIME")); v != "" {
		if tod, err := environment.ParseTimeOfDay(v); err == nil {
			baseTime = tod
		}
	}
	opts := launch.Parse(cfg.Args)
	a := &valleyApp{
		cfg:                cfg,
		launch:             opts,
		render:             &render.Renderer{},
		cam:                camera.NewCamera(),
		previewCam:         camera.NewCamera(),
		prevKeys:           map[string]bool{},
		uiHover:            map[string]bool{},
		baseTimeOfDay:      baseTime,
		clock:              environment.NewClock(environment.DefaultDayLength),
		timePlayingDefault: true,
		fpsValue:           -1,
		previewSeed:        1,
	}
	a.initTheme()
	a.clock.SetMinute(minuteOfTimeOfDay(baseTime))
	a.lastTimeMinute = a.clock.MinuteOfDay()
	a.parseWeatherOverrideEnv()
	a.parseWindOverrideEnv()
	a.parseAmbientLifeOverrideEnv()
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("VALLEYHAVEN_TIME_PLAY"))); v != "" {
		switch v {
		case "0", "false", "off", "no":
			a.timePlayingDefault = false
		}
	}
	// CLI seed overrides the base params; a direct --game without a seed gets
	// a fresh valley seed, while the title/sandbox keep the default seed.
	if opts.SeedSet {
		params.Seed = opts.Seed
	} else if opts.Mode == launch.Game && !envSeed && opts.Save == "" {
		params.Seed = freshSeed()
	}
	if opts.Mode == launch.Game {
		// A regular game always opens in spring with the clock running.
		params.Season = mapgen.SeasonSpring
		a.timePlayingDefault = true
	}
	a.baseParams = params
	a.mode = modeSandbox
	if opts.Mode == launch.Game {
		a.mode = modeGame
		a.saveSlot = defaultSaveSlot
		a.worldName = worldname.Fallback(params.Seed)
	}
	if opts.Save != "" {
		// A save slot supplies its own params; bootstrap loads it after the
		// storage-backed save store exists.
		return a
	}
	a.params = params
	paint := a.paintOptions()
	if cfg.testInitialMap != nil {
		a.mapData = cfg.testInitialMap(params, paint)
	}
	if a.mapData == nil {
		a.mapData = mapgen.Generate(params, paint)
	}
	a.params = a.mapData.Params
	a.mapDuration = a.mapData.Stats.Duration
	a.mapRev = 1
	a.cam.SetWorld(a.mapData.Params.Layout().Half)
	if a.mode == modeGame {
		a.cam.ResetGame(a.mapData)
	} else {
		a.cam.Reset()
	}
	a.logMap("map generated", "initial")
	return a
}

// logMap reports a completed generation with its headline stats and cost.
func (a *valleyApp) logMap(verb, tag string) {
	s := a.mapData.Stats
	if tag != "" {
		tag = " (" + tag + ")"
	}
	log.Printf("%s: seed=%d season=%s trees=%d rocks=%d fields=%d water=%.0f%% peak=%.0fm generate=%s%s",
		verb, a.params.Seed, seasonName(a.params.Season), s.Trees, s.Rocks, s.Fields,
		s.WaterFraction*100, s.PeakHeight, a.mapDuration.Round(time.Millisecond), tag)
}

func (a *valleyApp) t(key string, args ...l10n.Arg) string {
	loc := "en"
	if a.locale != nil {
		loc = a.locale.Get()
	}
	return valleyCatalog.T(loc, key, args...)
}

// newGameHost adapts the live application to the newgame package Host.
type newGameHost struct{ a *valleyApp }

func (h *newGameHost) T(key string, args ...l10n.Arg) string    { return h.a.t(key, args...) }
func (h *newGameHost) LocaleSignal() *core.Signal[string]       { return h.a.locale }
func (h *newGameHost) DisplayWorldName(n worldname.Name) string { return h.a.displayWorldName(n) }
func (h *newGameHost) HasContinueSlot() bool {
	_, _, ok := h.a.continueSlot()
	return ok
}
func (h *newGameHost) LoadingActive() bool { return h.a.loadingActive }
func (h *newGameHost) StartNewGameLoading(p mapgen.Params, n worldname.Name) {
	h.a.startNewGameLoading(p, n)
}
func (h *newGameHost) ClearUIHover()                        { h.a.Hud.ClearUIHover() }
func (h *newGameHost) ClearHover(id string)                 { delete(h.a.uiHover, id) }
func (h *newGameHost) OnHover(id string, over bool)         { h.a.Hud.OnHover(id, over) }
func (h *newGameHost) SaveTickSignal() *core.Signal[uint64] { return h.a.saveTick }
func (h *newGameHost) ClearTitleNotice() {
	if h.a.titleNotice != nil {
		h.a.titleNotice.Set("")
	}
}

// Keep the immutable snapshot and live overlay in sync without regenerating
// the map, moving natural props or uploading unaffected ground tiles.
func (a *valleyApp) placeStructureSite(site build.StructureSite) bool {
	if a.mapData == nil {
		return false
	}
	st, dirty, ok := a.mapData.PlaceStructure(site)
	if !ok {
		return false
	}
	a.params.Sites = a.params.Sites.WithStructure(site)
	a.mapData.Params.Sites = a.params.Sites
	if len(dirty) > 0 {
		a.render.UpdateAlbedoTiles(a.mapData, dirty)
	}
	a.mapRev++
	log.Printf("site placed: %v cells=%d bbox=%.1fx%.1f incremental (no regenerate, tiles=%d)", site.Kind, len(site.Cells), st.Width, st.Depth, len(dirty))
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.touchSave()
	if a.Gen != nil && a.Gen.SeasonPending {
		// A season switch is waiting on a background map built from the
		// pre-placement sites. Cancel that stale job and regenerate the target
		// season with the updated immutable Sites snapshot.
		a.Gen.ResubmitPendingSeason()
	}
	return true
}

func (a *valleyApp) viewAspect() float32 {
	if a.viewH <= 0 {
		return 1
	}
	return a.viewW / a.viewH
}

// placementHost adapts the live application to the placement package Host.
type placementHost struct{ a *valleyApp }

func (h *placementHost) T(key string) string                 { return h.a.t(key) }
func (h *placementHost) CloseBuildMenu()                     { h.a.Hud.CloseBuildMenu() }
func (h *placementHost) BuildMenuSignal() *core.Signal[bool] { return h.a.buildMenu }
func (h *placementHost) FrameSignal() *core.Signal[uint64]   { return h.a.frame }
func (h *placementHost) Map() *mapgen.Map                    { return h.a.mapData }
func (h *placementHost) MapRev() uint64                      { return h.a.mapRev }
func (h *placementHost) Cam() *camera.Camera                 { return h.a.cam }
func (h *placementHost) ViewW() float32                      { return h.a.viewW }
func (h *placementHost) ViewH() float32                      { return h.a.viewH }
func (h *placementHost) ViewAspect() float32                 { return h.a.viewAspect() }
func (h *placementHost) PlaceStructureSite(s build.StructureSite) bool {
	return h.a.placeStructureSite(s)
}
func (h *placementHost) PrepareToolSelection() {
	if h.a.seedFocused != nil && h.a.seedFocused.GetUntracked() {
		h.a.seedFocused.Set(false)
	}
	if h.a.panel != nil && h.a.panel.GetUntracked() != panelNone {
		h.a.panel.Set(panelNone)
	}
}

// settingsHost adapts the live application to the settings package Host.
type settingsHost struct{ a *valleyApp }

func (h *settingsHost) T(key string, args ...l10n.Arg) string    { return h.a.t(key, args...) }
func (h *settingsHost) LocaleSignal() *core.Signal[string]       { return h.a.locale }
func (h *settingsHost) DisplayWorldName(n worldname.Name) string { return h.a.displayWorldName(n) }
func (h *settingsHost) WorldName() worldname.Name                { return h.a.worldName }
func (h *settingsHost) IsGameMode() bool                         { return h.a.mode == modeGame }
func (h *settingsHost) ClearUIHover()                            { h.a.Hud.ClearUIHover() }
func (h *settingsHost) CloseBuildMenu()                          { h.a.Hud.CloseBuildMenu() }
func (h *settingsHost) FlushSave()                               { h.a.flushSave() }
func (h *settingsHost) ReturnToTitle()                           { h.a.returnToTitle() }
func (h *settingsHost) Actions() *input.Actions                  { return h.a.actions }
func (h *settingsHost) Quality() *quality.Selector               { return h.a.quality }
func (h *settingsHost) Loop() *gameloop.Loop                     { return h.a.loop }
func (h *settingsHost) WindowWidth() core.Points                 { return h.a.cfg.WindowWidth }
func (h *settingsHost) WindowHeight() core.Points                { return h.a.cfg.WindowHeight }
func (h *settingsHost) Version() string                          { return h.a.cfg.Version }

func (a *valleyApp) themeDevEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("VALLEYHAVEN_THEME_DEV"))) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

func (h *settingsHost) ThemeOptions() []settings.ThemeOption {
	if h.a.themeEnvLocked {
		return nil
	}
	descs := catalog.Selectable(h.a.themeDevEnabled())
	out := make([]settings.ThemeOption, 0, len(descs))
	for _, d := range descs {
		bundle, err := catalog.Resolve(d.ID)
		if err != nil {
			continue
		}
		out = append(out, settings.ThemeOption{Value: string(d.ID), Label: h.a.t(d.NameKey), Accent: bundle.UI.Accent})
	}
	return out
}

func (h *settingsHost) ThemeID() string { return string(h.a.themeID) }

func (h *settingsHost) SwitchTheme(id string) bool {
	return h.a.startThemeSwitch(theme.ID(id)) == nil
}

// generationHost adapts the live application to the generation package Host.
type generationHost struct{ a *valleyApp }

func (h *generationHost) Params() mapgen.Params            { return h.a.params }
func (h *generationHost) Paint() mapgen.PaintOptions       { return h.a.paintOptions() }
func (h *generationHost) SetParams(p mapgen.Params)        { h.a.params = p }
func (h *generationHost) SetParam(fn func(*mapgen.Params)) { h.a.setParam(fn) }
func (h *generationHost) Map() *mapgen.Map                 { return h.a.mapData }
func (h *generationHost) SetMap(m *mapgen.Map)             { h.a.mapData = m }
func (h *generationHost) SetMapDuration(d time.Duration)   { h.a.mapDuration = d }
func (h *generationHost) BumpMapRev()                      { h.a.mapRev++ }
func (h *generationHost) BumpMapTick() {
	if h.a.mapTick != nil {
		h.a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}
func (h *generationHost) BumpParamsTick() {
	if h.a.paramsTick != nil {
		h.a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}
func (h *generationHost) BumpTimeTick()                       { h.a.refreshTimeTick() }
func (h *generationHost) Elapsed() time.Duration              { return h.a.elapsed }
func (h *generationHost) Render() *render.Renderer            { return h.a.render }
func (h *generationHost) Cam() *camera.Camera                 { return h.a.cam }
func (h *generationHost) TouchSave()                          { h.a.touchSave() }
func (h *generationHost) LogMap(verb, tag string)             { h.a.logMap(verb, tag) }
func (h *generationHost) IsGameMode() bool                    { return h.a.mode == modeGame }
func (h *generationHost) SeasonTransitionTime() time.Duration { return seasonTransitionTime }

const TitleBarHeight = hud.TitleBarHeight

type hudPanel = hud.Panel

const (
	panelNone    = hud.PanelNone
	panelTerrain = hud.PanelTerrain
	panelSeason  = hud.PanelSeason
	panelHelp    = hud.PanelHelp
)

// hudHost adapts the live application to the hud package Host.
type hudHost struct{ a *valleyApp }

func (h *hudHost) T(key string) string                      { return h.a.t(key) }
func (h *hudHost) LocaleSignal() *core.Signal[string]       { return h.a.locale }
func (h *hudHost) DisplayWorldName(n worldname.Name) string { return h.a.displayWorldName(n) }
func (h *hudHost) WorldName() worldname.Name                { return h.a.worldName }
func (h *hudHost) IsGameMode() bool                         { return h.a.mode == modeGame }
func (h *hudHost) OnTitleScreen() bool                      { return h.a.onTitleScreen() }
func (h *hudHost) Settings() *settings.Controller           { return h.a.Settings }
func (h *hudHost) Place() *placement.Controller             { return h.a.Place }
func (h *hudHost) NewGameOpen() bool {
	return h.a.NewGame.Open != nil && h.a.NewGame.Open.GetUntracked()
}
func (h *hudHost) Actions() *input.Actions                { return h.a.actions }
func (h *hudHost) Scope() *core.Scope                     { return h.a.cx }
func (h *hudHost) UIHover() map[string]bool               { return h.a.uiHover }
func (h *hudHost) PanelSignal() *core.Signal[hud.Panel]   { return h.a.panel }
func (h *hudHost) BuildMenuSignal() *core.Signal[bool]    { return h.a.buildMenu }
func (h *hudHost) HUDVisibleSignal() *core.Signal[bool]   { return h.a.hudVisible }
func (h *hudHost) SeedFocusedSignal() *core.Signal[bool]  { return h.a.seedFocused }
func (h *hudHost) SeedInputSignal() *core.Signal[string]  { return h.a.seedInput }
func (h *hudHost) SeedReplace() *bool                     { return &h.a.seedReplace }
func (h *hudHost) Params() mapgen.Params                  { return h.a.params }
func (h *hudHost) SetParam(fn func(*mapgen.Params))       { h.a.setParam(fn) }
func (h *hudHost) Map() *mapgen.Map                       { return h.a.mapData }
func (h *hudHost) MapDuration() time.Duration             { return h.a.mapDuration }
func (h *hudHost) MapTickSignal() *core.Signal[uint64]    { return h.a.mapTick }
func (h *hudHost) ParamsTickSignal() *core.Signal[uint64] { return h.a.paramsTick }
func (h *hudHost) FPSTickSignal() *core.Signal[uint64]    { return h.a.fpsTick }
func (h *hudHost) FPSValue() int                          { return h.a.fpsValue }
func (h *hudHost) TimeTickSignal() *core.Signal[uint64]   { return h.a.timeTick }
func (h *hudHost) TimeMinute() int                        { return h.a.clock.MinuteOfDay() }
func (h *hudHost) SetTimeMinute(minute int)               { h.a.setTimeMinute(minute) }
func (h *hudHost) BeginTimeScrub()                        { h.a.beginTimeScrub() }
func (h *hudHost) EndTimeScrub()                          { h.a.endTimeScrub() }
func (h *hudHost) GPUStatusSignal() *core.Signal[string]  { return h.a.gpuStatus }
func (h *hudHost) TitleOpenSignal() *core.Signal[bool]    { return h.a.titleOpen }
func (h *hudHost) ApplySeedInput()                        { h.a.applySeedInput() }
func (h *hudHost) RandomizeSeed()                         { h.a.randomizeSeed() }
func (h *hudHost) ResetCamera()                           { h.a.resetCamera() }
func (h *hudHost) SchedulePreview()                       { h.a.Gen.SchedulePreview() }
func (h *hudHost) CommitSlider()                          { h.a.Gen.CommitSlider() }
func (h *hudHost) IsTimePlaying() bool                    { return h.a.isTimePlaying() }
func (h *hudHost) IsTimePlayingReactive() bool            { return h.a.isTimePlayingReactive() }
func (h *hudHost) ToggleTimePlay()                        { h.a.toggleTimePlay() }
func (h *hudHost) SwitchSeason(v int)                     { h.a.Gen.SwitchSeason(v) }
func (h *hudHost) WeatherState() environment.WeatherState { return h.a.currentWeatherState() }
func (h *hudHost) WeatherSelection() (environment.WeatherKind, bool) {
	return h.a.weatherSelection()
}
func (h *hudHost) SetWeather(kind environment.WeatherKind, auto bool) bool {
	return h.a.setWeather(kind, auto)
}
