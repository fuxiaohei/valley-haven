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
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/a11y"
	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/mcp"
	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/gamedebug"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/gamepad"
	"valleyhaven/internal/app/launch"
	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/render/camera"
)

const (
	actionRegenerate     = "regenerate"
	actionResetCamera    = "reset_camera"
	actionSettings       = "settings"
	actionHud            = "hud"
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
	a.previewCategory = core.NewSignal(cx, "mixed")
	a.newGameOpen = core.NewSignal(cx, false)
	a.newGameTick = core.NewSignal(cx, uint64(0))
	a.newGameSeedInput = core.NewSignal(cx, "")
	a.newGameSeedFocused = core.NewSignal(cx, false)
	a.newGameNameText = core.NewSignal(cx, "")
	a.newGameErrorSig = core.NewSignal(cx, "")
	a.loadingTick = core.NewSignal(cx, uint64(0))
	a.saveTick = core.NewSignal(cx, uint64(0))
	a.timePlaying = core.NewSignal(cx, a.timePlayingDefault)
	a.timeTick = core.NewSignal(cx, uint64(0))
	a.fpsTick = core.NewSignal(cx, uint64(0))
	a.placeTick = core.NewSignal(cx, uint64(0))
	a.backdropTick = core.NewSignal(cx, uint64(0))
	a.bootstrapLaunch(cx)
	// The startup veil only covers the title launch, where the title UI mounts
	// before the GPU view has submitted its first frame.
	a.startupVeil = a.onTitleScreen()
	a.startGenerationWorker()
	cx.Cleanup(a.stopGenerationWorker)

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
	a.initSettings(cx)

	debug := gamedebug.New(gamedebug.Options{})
	debug.WrapLoop(a.loop)
	a.loop.Run(cx)

	node := a.view(cx, debug)
	log.Printf("startup: %s v%s window=%dx%d locale=%s mode=%s title=%v seed=%d season=%s time=%s playing=%v slot=%q",
		cfg.Name, cfg.Version, int(cfg.WindowWidth), int(cfg.WindowHeight),
		a.locale.GetUntracked(), a.mode, a.titleOpen.GetUntracked(), a.params.Seed, seasonName(a.params.Season),
		environment.FormatClock(a.timeOfDay), a.isTimePlaying(), a.saveSlot)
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
	render     render.Renderer
	cam        *camera.Camera
	previewCam *camera.Camera

	// Interactive generation: slider drags schedule preview-quality maps in a
	// background worker and release upgrades to full quality, latest-wins.
	genQueue           chan genJob
	genDone            chan genResult
	genTiles           chan genTile
	genStop            chan struct{}
	genStopOnce        sync.Once
	genSeq             atomic.Uint64
	previewScheduled   bool
	previewDirty       bool
	previewAt          time.Duration
	previewNextAllowed time.Duration

	// Map state and session identity.
	params      mapgen.Params
	baseParams  mapgen.Params // default + env overrides, used for fresh sessions
	mapData     *mapgen.Map
	mapRev      uint64
	mapDuration time.Duration
	mode        gameMode
	worldName   worldname.Name
	launch      launch.Options
	saveSlot    string
	saveStore   *save.Store
	storage     core.Storage
	saveDirty   bool
	saveDirtyAt time.Duration

	// Season crossfade state. The new-season map is generated on the
	// background worker (seasonPending) so the main thread never blocks; once
	// it arrives rendering blends from the previous map over seasonTransitionTime.
	transitioning     bool
	seasonPending     bool
	transitionStart   time.Duration
	transitionWall    time.Time
	transitionGenTime time.Duration
	transitionFrom    int
	transitionTo      int

	// Time of day 0..1 (0 midnight, 0.25 sunrise, 0.5 noon, 0.75 sunset).
	// timePlaying toggles whether the day/night cycle advances on its own.
	timeOfDay          float32
	baseTimeOfDay      float32
	timePlayingDefault bool
	timePlaying        *core.Signal[bool]
	timeTick           *core.Signal[uint64]
	lastTimeMinute     int

	// Frame-rate counter refreshed once per second from the game loop's real
	// frame durations (frame time excludes time spent in the background).
	fpsTick    *core.Signal[uint64]
	fpsFrames  int
	fpsElapsed time.Duration
	fpsValue   int

	// Player placement mode: one shared tile-painting tool whose active kind
	// selects the cottage or farm asset/validation. Sites snapshots stay immutable.
	placeActive bool
	placeKind   build.StructureKind
	placeTick   *core.Signal[uint64]
	placeError  string

	// The cursor is the lower grid corner of a sliding 2×2 brush.
	placeCheck       func(build.GridCell) bool
	placeCheckRev    uint64
	paintPoly        []geom.Vec2
	brushPoly        []geom.Vec2
	hoverCell        build.GridCell
	hoverCellActive  bool
	hoverCellBlocked bool
	paintActive      bool
	paintCells       map[build.GridCell]struct{}
	paintBlocked     map[build.GridCell]bool
	paintLastCell    build.GridCell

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
	elapsed         time.Duration
	alpha           float64
	frame           *core.Signal[uint64]
	hudVisible      *core.Signal[bool]
	panel           *core.Signal[hudPanel]
	buildMenu       *core.Signal[bool]
	locale          *core.Signal[string]
	gpuStatus       *core.Signal[string]
	paramsTick      *core.Signal[uint64]
	mapTick         *core.Signal[uint64]
	seedInput       *core.Signal[string]
	seedFocused     *core.Signal[bool]
	seedReplace     bool
	titleOpen       *core.Signal[bool]
	titleNotice     *core.Signal[string]
	previewOpen     *core.Signal[bool]
	previewCategory *core.Signal[string]
	previewSeed     uint64
	saveTick        *core.Signal[uint64]

	// New-game setup shown on the title screen. It only creates a regular
	// game world (fixed spring opening, autosave) and never hosts sandbox mode.
	newGameOpen        *core.Signal[bool]
	newGameTick        *core.Signal[uint64]
	newGameSeedInput   *core.Signal[string]
	newGameSeedFocused *core.Signal[bool]
	newGameSeedReplace bool
	newGameSeed        uint64
	newGameName        worldname.Name
	newGameNameText    *core.Signal[string]
	newGamePreset      int
	newGameLevels      [terrainLevelCount]int
	newGameError       string
	newGameErrorSig    *core.Signal[string]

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
	actions             *input.Actions
	loop                *gameloop.Loop
	quality             *quality.Selector
	settingsStore       *save.DefaultSettingsStore
	settingsMenu        *gameui.SettingsMenu
	firstLaunch         *gameui.FirstLaunchSettings
	assist              *a11y.Assist
	captions            *a11y.CaptionTrack
	video               *screen.Video
	firstLaunchOpen     *core.Signal[bool]
	settingsOpen        *core.Signal[bool]
	settingsTick        *core.Signal[uint64]
	settingsBuiltLocale string
	settingsTab         settingsTab
	settingsStatus      string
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
	opts := launch.Parse(cfg.Args)
	a := &valleyApp{
		cfg:                cfg,
		launch:             opts,
		cam:                camera.NewCamera(),
		previewCam:         camera.NewCamera(),
		prevKeys:           map[string]bool{},
		uiHover:            map[string]bool{},
		timeOfDay:          environment.DefaultTimeOfDay,
		timePlayingDefault: true,
		fpsValue:           -1,
		previewSeed:        1,
	}
	// Optional time-of-day startup overrides for reproducible screenshots:
	// VALLEYHAVEN_TIME accepts 0..1 or HH:MM; VALLEYHAVEN_TIME_PLAY=0 pauses.
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_TIME")); v != "" {
		if tod, err := environment.ParseTimeOfDay(v); err == nil {
			a.timeOfDay = tod
		}
	}
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("VALLEYHAVEN_TIME_PLAY"))); v != "" {
		switch v {
		case "0", "false", "off", "no":
			a.timePlayingDefault = false
		}
	}
	a.baseTimeOfDay = a.timeOfDay
	a.lastTimeMinute = int(a.timeOfDay * 24 * 60)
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
	a.mapData = mapgen.Generate(params)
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
