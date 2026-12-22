// Package app wires Valleyhaven's application loop, input, camera, GPU view and
// interface together. Map generation lives in internal/mapgen, GPU rendering
// in internal/render, procedural meshes in internal/assets, and reusable UI
// pieces in internal/ui.
package app

import (
	"embed"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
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
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/ui"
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
	a.locale = core.NewSignal(cx, valleyLocale(cx.Env().Locale()))
	a.gpuStatus = core.NewSignal(cx, "")
	a.paramsTick = core.NewSignal(cx, uint64(0))
	a.mapTick = core.NewSignal(cx, uint64(0))
	a.seedInput = core.NewSignal(cx, strconv.FormatUint(a.params.Seed, 10))
	a.seedFocused = core.NewSignal(cx, false)
	a.timePlaying = core.NewSignal(cx, a.timePlayingDefault)
	a.timeTick = core.NewSignal(cx, uint64(0))
	a.fpsTick = core.NewSignal(cx, uint64(0))
	a.placeTick = core.NewSignal(cx, uint64(0))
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
	log.Printf("startup: %s v%s window=%dx%d locale=%s seed=%d season=%s time=%s playing=%v",
		cfg.Name, cfg.Version, int(cfg.WindowWidth), int(cfg.WindowHeight),
		a.locale.GetUntracked(), a.params.Seed, seasonName(a.params.Season),
		render.FormatClock(a.timeOfDay), a.isTimePlaying())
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
	cx     *core.Scope
	cfg    Config
	render render.Renderer
	cam    *render.Camera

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

	// Map state.
	params      mapgen.Params
	mapData     *mapgen.Map
	mapRev      uint64
	mapDuration time.Duration

	// Season crossfade state. Generation happens synchronously; rendering
	// blends from the previous map to the new one over seasonTransitionTime.
	transitioning     bool
	transitionStart   time.Duration
	transitionWall    time.Time
	transitionGenTime time.Duration
	transitionFrom    int
	transitionTo      int

	// Time of day 0..1 (0 midnight, 0.25 sunrise, 0.5 noon, 0.75 sunset).
	// timePlaying toggles whether the day/night cycle advances on its own.
	timeOfDay          float32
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
	placeKind   mapgen.StructureKind
	placeTick   *core.Signal[uint64]
	placeError  string

	// The cursor is the lower grid corner of a sliding 2×2 brush.
	placeCheck       func(mapgen.GridCell) bool
	placeCheckRev    uint64
	paintPoly        []mapgen.Vec2
	brushPoly        []mapgen.Vec2
	hoverCell        mapgen.GridCell
	hoverCellActive  bool
	hoverCellBlocked bool
	paintActive      bool
	paintCells       map[mapgen.GridCell]struct{}
	paintBlocked     map[mapgen.GridCell]bool
	paintLastCell    mapgen.GridCell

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
	uiHover       map[string]bool

	// Render / UI signals.
	elapsed     time.Duration
	alpha       float64
	frame       *core.Signal[uint64]
	hudVisible  *core.Signal[bool]
	panel       *core.Signal[hudPanel]
	locale      *core.Signal[string]
	gpuStatus   *core.Signal[string]
	paramsTick  *core.Signal[uint64]
	mapTick     *core.Signal[uint64]
	seedInput   *core.Signal[string]
	seedFocused *core.Signal[bool]
	seedReplace bool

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
}

func newValleyApp(cfg Config) *valleyApp {
	params := mapgen.DefaultParams()
	// Optional environment overrides make reproducible screenshots and
	// command-line runs easy without touching the UI.
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SEED")); v != "" {
		if seed, err := strconv.ParseUint(v, 10, 64); err == nil && seed != 0 {
			params.Seed = seed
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
	a := &valleyApp{
		cfg:                cfg,
		cam:                render.NewCamera(),
		prevKeys:           map[string]bool{},
		uiHover:            map[string]bool{},
		timeOfDay:          render.DefaultTimeOfDay,
		timePlayingDefault: true,
		fpsValue:           -1,
	}
	// Optional time-of-day startup overrides for reproducible screenshots:
	// VALLEYHAVEN_TIME accepts 0..1 or HH:MM; VALLEYHAVEN_TIME_PLAY=0 pauses.
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_TIME")); v != "" {
		if tod, err := render.ParseTimeOfDay(v); err == nil {
			a.timeOfDay = tod
		}
	}
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("VALLEYHAVEN_TIME_PLAY"))); v != "" {
		switch v {
		case "0", "false", "off", "no":
			a.timePlayingDefault = false
		}
	}
	a.lastTimeMinute = int(a.timeOfDay * 24 * 60)
	a.mapData = mapgen.Generate(params)
	a.params = a.mapData.Params
	a.mapDuration = a.mapData.Stats.Duration
	a.mapRev = 1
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

// genJob / genResult carry parameter snapshots to and from the background
// generator goroutine. The worker never touches UI state directly.
type genJob struct {
	token  uint64
	params mapgen.Params
	detail mapgen.Detail
	base   *mapgen.Map // immutable snapshot to reuse layers from when possible
}

type genResult struct {
	token    uint64
	detail   mapgen.Detail
	m        *mapgen.Map
	duration time.Duration
}

// genTile wraps one streamed albedo tile with the job token that produced it.
type genTile struct {
	token  uint64
	update mapgen.AlbedoTileUpdate
}

// startGenerationWorker launches the single background generator. Requests are
// coalesced to the latest one; stale results are ignored by token in stepLoop.
func (a *valleyApp) startGenerationWorker() {
	if a.genQueue != nil {
		return
	}
	a.genQueue = make(chan genJob, 1)
	a.genDone = make(chan genResult, 1)
	a.genTiles = make(chan genTile, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid)
	a.genStop = make(chan struct{})
	queue, done, tiles, stop := a.genQueue, a.genDone, a.genTiles, a.genStop
	go func() {
		for {
			select {
			case <-stop:
				return
			case job := <-queue:
				start := time.Now()
				onTile := func(u mapgen.AlbedoTileUpdate) {
					select {
					case tiles <- genTile{token: job.token, update: u}:
					case <-stop:
					}
				}
				m, ok := mapgen.GenerateFromBaseStream(job.base, job.params, job.detail, func() bool {
					return a.genSeq.Load() != job.token
				}, onTile)
				if !ok {
					continue
				}
				res := genResult{token: job.token, detail: job.detail, m: m, duration: time.Since(start)}
				// Keep only the newest finished result if the UI has not
				// consumed the previous one yet.
				select {
				case done <- res:
				default:
					select {
					case <-done:
					default:
					}
					select {
					case done <- res:
					default:
					}
				}
			}
		}
	}()
}

func (a *valleyApp) stopGenerationWorker() {
	if a.genStop != nil {
		a.genStopOnce.Do(func() { close(a.genStop) })
	}
}

// cancelAsyncGeneration invalidates any queued or in-flight background result;
// synchronous actions (seed, season, buttons) call this before regenerating.
func (a *valleyApp) cancelAsyncGeneration() {
	a.genSeq.Add(1)
	a.previewScheduled = false
	a.previewDirty = false
	a.previewNextAllowed = 0
	a.render.DiscardAlbedoStream()
	if a.genTiles != nil {
		for {
			select {
			case <-a.genTiles:
				continue
			default:
			}
			break
		}
	}
	if a.genQueue != nil {
		for {
			select {
			case <-a.genQueue:
				continue
			default:
			}
			break
		}
	}
	if a.genDone != nil {
		for {
			select {
			case <-a.genDone:
				continue
			default:
			}
			break
		}
	}
}

// enqueueGeneration bumps the token and posts the latest request, replacing an
// older queued request that has not started yet.
func (a *valleyApp) enqueueGeneration(detail mapgen.Detail) uint64 {
	if a.genQueue == nil {
		return 0
	}
	token := a.genSeq.Add(1)
	a.render.DiscardAlbedoStream()
	job := genJob{token: token, params: a.params, detail: detail, base: a.mapData}
	select {
	case a.genQueue <- job:
	default:
		select {
		case <-a.genQueue:
		default:
		}
		select {
		case a.genQueue <- job:
		default:
		}
	}
	return job.token
}

// schedulePreview marks parameters dirty during a slider drag. Previews are
// debounced briefly and then throttled (~220ms) so continuous dragging still
// receives live updates without firing a job for every pointer event.
func (a *valleyApp) schedulePreview() {
	if a.genQueue == nil {
		return
	}
	a.previewDirty = true
	if !a.previewScheduled && a.elapsed >= a.previewNextAllowed {
		a.previewScheduled = true
		a.previewAt = a.elapsed + 60*time.Millisecond
	}
}

// commitSliderGeneration runs when a slider is released: drop any pending
// preview and request the full-quality map in the background.
func (a *valleyApp) commitSliderGeneration() {
	a.previewScheduled = false
	a.previewDirty = false
	a.previewNextAllowed = 0
	if a.genQueue == nil {
		a.regenerate()
		return
	}
	a.enqueueGeneration(mapgen.DetailFull)
}

// pumpGeneration applies finished background maps on the main loop and runs
// the debounced/throttled preview scheduler while a slider is being dragged.
func (a *valleyApp) pumpGeneration() {
	if a.genTiles != nil {
	tiles:
		for {
			select {
			case tile := <-a.genTiles:
				if tile.token == a.genSeq.Load() {
					a.render.SubmitAlbedoTile(tile.token, tile.update)
				}
			default:
				break tiles
			}
		}
	}
	if a.genDone != nil {
	drain:
		for {
			select {
			case res := <-a.genDone:
				if res.m == nil || res.token != a.genSeq.Load() {
					continue
				}
				// A full result for stale params (the slider moved while it
				// was generating) is dropped; previews are fine to show as a
				// transient update while dragging.
				if res.detail == mapgen.DetailFull && res.m.Params != a.params {
					continue
				}
				a.applyGeneratedMap(res)
			default:
				break drain
			}
		}
	}
	if a.previewScheduled && a.elapsed >= a.previewAt {
		a.previewScheduled = false
		a.previewDirty = false
		a.enqueueGeneration(mapgen.DetailPreview)
		a.previewNextAllowed = a.elapsed + 220*time.Millisecond
	} else if a.previewDirty && !a.previewScheduled && a.elapsed >= a.previewNextAllowed {
		a.previewScheduled = true
		a.previewAt = a.elapsed + 40*time.Millisecond
	}
}

func (a *valleyApp) applyGeneratedMap(res genResult) {
	m := res.m
	a.mapData = m
	a.mapDuration = res.duration
	// Keep a.params as the source of truth for the slider/controls; a
	// transient preview may have been generated for slightly older params.
	a.render.CommitAlbedoStream(res.token)
	a.mapRev++
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if res.detail == mapgen.DetailFull && a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	verb, tag := "map regenerated", "async"
	if res.detail == mapgen.DetailPreview {
		verb, tag = "map preview", "preview"
	}
	s := m.Stats
	p := m.Params
	log.Printf("%s: seed=%d season=%s trees=%d rocks=%d fields=%d water=%.0f%% peak=%.0fm generate=%s albedo=%d reused=%d/%d (%s)",
		verb, p.Seed, seasonName(p.Season), s.Trees, s.Rocks, s.Fields,
		s.WaterFraction*100, s.PeakHeight, res.duration.Round(time.Millisecond),
		m.AlbedoResolution(), m.AlbedoReusedTiles, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid, tag)
}

// regenerate rebuilds the map for the current params synchronously. Buttons,
// seed edits and season switches use this path; sliders use the background
// preview/full worker in commitSliderGeneration instead.
func (a *valleyApp) regenerate() {
	a.cancelAsyncGeneration()
	a.transitioning = false
	a.render.CancelTransition()
	start := time.Now()
	m := mapgen.Generate(a.params)
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = time.Since(start)
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.logMap("map regenerated", "")
}

// switchSeason regenerates with a new season and crossfades from the old map
// instead of cutting to the new palette. The log line reports both the
// synchronous generation cost and the full visual transition duration.
func (a *valleyApp) switchSeason(value int) {
	if a.params.Season == value {
		return
	}
	a.cancelAsyncGeneration()
	from := a.params.Season
	a.setParam(func(p *mapgen.Params) { p.Season = value })
	if a.transitioning {
		a.finishSeasonTransition("interrupted")
	}
	a.render.BeginTransition()
	wallStart := time.Now()
	start := time.Now()
	m := mapgen.Generate(a.params)
	genTime := time.Since(start)
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = genTime
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.transitioning = true
	a.transitionStart = a.elapsed
	a.transitionWall = wallStart
	a.transitionGenTime = genTime
	a.transitionFrom = from
	a.transitionTo = a.params.Season
}

func (a *valleyApp) isTimePlaying() bool {
	if a.timePlaying != nil {
		return a.timePlaying.GetUntracked()
	}
	return a.timePlayingDefault
}

// isTimePlayingReactive is isTimePlaying for StyleFunc/LabelFunc/Dynamic
// builders, subscribing them to play/pause changes.
func (a *valleyApp) isTimePlayingReactive() bool {
	if a.timePlaying != nil {
		return a.timePlaying.Get()
	}
	return a.timePlayingDefault
}

// advanceTime moves the day/night clock when playback is enabled and bumps
// the HUD tick only when the displayed clock minute changes.
func (a *valleyApp) advanceTime(dt time.Duration) {
	if !a.isTimePlaying() || dt <= 0 {
		return
	}
	a.timeOfDay = float32(math.Mod(float64(a.timeOfDay+float32(dt.Seconds())/render.DayLengthSeconds), 1))
	minute := int(a.timeOfDay * 24 * 60)
	if minute != a.lastTimeMinute {
		a.lastTimeMinute = minute
		if a.timeTick != nil {
			a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
		}
	}
}

// observeFrameTime accumulates real frame durations and refreshes the displayed
// FPS once per elapsed second.
func (a *valleyApp) observeFrameTime(dt time.Duration) {
	if dt <= 0 {
		return
	}
	if dt > time.Second {
		dt = time.Second
	}
	a.fpsFrames++
	a.fpsElapsed += dt
	if a.fpsElapsed < time.Second {
		return
	}
	fps := int(math.Round(float64(a.fpsFrames) / a.fpsElapsed.Seconds()))
	if fps < 0 {
		fps = 0
	}
	if fps > 9999 {
		fps = 9999
	}
	a.fpsValue = fps
	a.fpsFrames = 0
	a.fpsElapsed = 0
	if a.fpsTick != nil {
		a.fpsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) toggleTimePlay() {
	if a.timePlaying != nil {
		a.timePlaying.Update(func(v bool) bool { return !v })
	} else {
		a.timePlayingDefault = !a.timePlayingDefault
	}
	if a.timeTick != nil {
		a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.isTimePlaying() {
		log.Printf("time control clicked: play playing=true time=%s", render.FormatClock(a.timeOfDay))
	} else {
		log.Printf("time control clicked: pause playing=false time=%s", render.FormatClock(a.timeOfDay))
	}
}

func seasonName(season int) string {
	switch season {
	case mapgen.SeasonSpring:
		return "spring"
	case mapgen.SeasonSummer:
		return "summer"
	case mapgen.SeasonEarly:
		return "early-autumn"
	case mapgen.SeasonLate:
		return "late-autumn"
	case mapgen.SeasonEarlyWinter:
		return "early-winter"
	case mapgen.SeasonDeepWinter:
		return "deep-winter"
	default:
		return strconv.Itoa(season)
	}
}

func (a *valleyApp) advanceSeasonTransition() {
	if !a.transitioning {
		return
	}
	if a.elapsed-a.transitionStart >= seasonTransitionTime {
		a.finishSeasonTransition("")
	}
}

func (a *valleyApp) finishSeasonTransition(suffix string) {
	if !a.transitioning {
		return
	}
	transition := a.elapsed - a.transitionStart
	total := time.Since(a.transitionWall)
	a.transitioning = false
	tag := ""
	if suffix != "" {
		tag = " (" + suffix + ")"
	}
	log.Printf("season switch %s -> %s: generate=%s transition=%s total=%s%s",
		seasonName(a.transitionFrom), seasonName(a.transitionTo),
		a.transitionGenTime.Round(time.Millisecond), transition.Round(time.Millisecond), total.Round(time.Millisecond), tag)
}

func (a *valleyApp) seasonFade() float32 {
	if !a.transitioning {
		return 1
	}
	t := float32((a.elapsed - a.transitionStart).Seconds() / seasonTransitionTime.Seconds())
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func (a *valleyApp) randomizeSeed() {
	// Mix wall-clock time so repeated presses give different maps; the seed is
	// still a normal deterministic map seed once chosen. Keep it within ten
	// decimal digits so it fits the seed field without wrapping.
	next := uint64(time.Now().UnixNano()) ^ uint64(len(a.mapData.Trees))*0x9e3779b1
	next ^= next >> 33
	next = next%9_999_999_999 + 1
	a.params.Seed = next
	a.params.Sites = nil
	a.cancelPlacementSelection()
	if a.seedInput != nil {
		a.seedInput.Set(strconv.FormatUint(next, 10))
	}
	a.regenerate()
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) applySeedInput() {
	text := strings.TrimSpace(a.seedInput.GetUntracked())
	seed, err := strconv.ParseUint(text, 10, 64)
	if err != nil || seed == 0 {
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		return
	}
	a.params.Seed = seed
	a.params.Sites = nil
	a.cancelPlacementSelection()
	a.regenerate()
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) setParam(fn func(*mapgen.Params)) {
	old := a.params
	fn(&a.params)
	a.params = a.params.Normalize()
	// Terrain-defining sliders invalidate hand-placed sites; season and forest
	// density changes keep them in place.
	if geometryKeyChanged(old, a.params) {
		if a.params.Sites != nil {
			log.Printf("sites cleared: terrain parameters changed")
		}
		a.params.Sites = nil
		a.cancelPlacementSelection()
	}
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func geometryKeyChanged(old, next mapgen.Params) bool {
	return old.Seed != next.Seed ||
		old.ValleySize != next.ValleySize ||
		old.MountainHeight != next.MountainHeight ||
		old.WaterLevel != next.WaterLevel ||
		old.ValleyRelief != next.ValleyRelief
}

func (a *valleyApp) stepLoop(dt time.Duration) {
	a.elapsed += dt
	a.advanceSeasonTransition()
	a.advanceTime(dt)
	a.pumpGeneration()
	if a.actions != nil {
		a.actions.Step()
	}
	if a.settingsOpen.GetUntracked() {
		if a.settingsMenu.StepGamepad(a.actions.Gamepads()) {
			a.bumpSettings()
		}
		return
	}
	if a.firstLaunchOpen.GetUntracked() {
		switch {
		case a.actions.JustPressed(actionSettings):
			if a.completeFirstLaunch() {
				a.openSettingsTab(gameui.SettingsTabAccessibility)
			}
		case a.actions.JustPressed(actionRegenerate):
			a.completeFirstLaunch()
		}
		return
	}

	// Raw key presses for seed editing and shortcuts that do not pass through
	// the action map while a text field is focused.
	keys := core.KeysDown(a.cx)
	pressed := make([]string, 0, 4)
	for _, k := range keys {
		if !a.prevKeys[k] {
			pressed = append(pressed, k)
		}
	}
	nextHeld := make(map[string]bool, len(keys))
	for _, k := range keys {
		nextHeld[k] = true
	}
	a.prevKeys = nextHeld

	if a.seedFocused.GetUntracked() {
		a.handleSeedKeys(pressed)
	} else {
		if a.actions.JustPressed(actionSettings) {
			a.openSettings()
			return
		}
		if a.actions.JustPressed(actionHud) {
			a.toggleHUD()
		}
		if slices.Contains(pressed, "escape") {
			if a.placeActive || a.paintActive {
				a.cancelPlaceTool()
			} else if a.panel.GetUntracked() != panelNone {
				a.showPanel(panelNone)
			}
		}
		if a.actions.JustPressed(actionRegenerate) {
			a.randomizeSeed()
		}
		if a.actions.JustPressed(actionResetCamera) {
			a.resetCamera()
		}
	}

	// Continuous camera keyboard panning / rotation when not typing.
	if !a.seedFocused.GetUntracked() {
		dtSec := float32(dt.Seconds())
		var dx, dy float32
		if nextHeld["w"] || nextHeld["up"] {
			dy++
		}
		if nextHeld["s"] || nextHeld["down"] {
			dy--
		}
		if nextHeld["a"] || nextHeld["left"] {
			dx--
		}
		if nextHeld["d"] || nextHeld["right"] {
			dx++
		}
		if dx != 0 || dy != 0 {
			const panSpeed = float32(560) // screen points per second
			a.cam.Pan(dx*panSpeed*dtSec, dy*panSpeed*dtSec)
		}
		if nextHeld["q"] {
			a.cam.Yaw -= dtSec * 1.2
			a.cam.Clamp()
		}
		if nextHeld["e"] {
			a.cam.Yaw += dtSec * 1.2
			a.cam.Clamp()
		}
		if nextHeld["="] || nextHeld["+"] {
			a.cam.ZoomScale(float32(math.Exp(float64(dtSec * keyZoomRate))))
		}
		if nextHeld["-"] {
			a.cam.ZoomScale(float32(math.Exp(float64(-dtSec * keyZoomRate))))
		}
	}

	if a.captions != nil {
		a.captions.Update(dt)
	}
}

func (a *valleyApp) handleSeedKeys(pressed []string) {
	const maxLen = 10
	buf := a.seedInput.GetUntracked()
	for _, k := range pressed {
		switch {
		case k == "escape":
			a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
			a.seedFocused.Set(false)
			return
		case k == "enter":
			a.seedFocused.Set(false)
			a.applySeedInput()
			return
		case k == "backspace":
			if a.seedReplace {
				buf = ""
				a.seedReplace = false
			} else if len(buf) > 0 {
				buf = buf[:len(buf)-1]
			}
		case len(k) == 1 && k[0] >= '0' && k[0] <= '9':
			if a.seedReplace {
				buf = ""
				a.seedReplace = false
			}
			if len(buf) < maxLen {
				buf += k
			}
		}
	}
	a.seedInput.Set(buf)
}

func (a *valleyApp) resetCamera() {
	a.cam.Reset()
}

// ---- view -----------------------------------------------------------------

// disableRenderForTest replaces the GPU view with a plain background in logic
// tests, so headless runs do not spend minutes in the software rasterizer.
var disableRenderForTest bool

func (a *valleyApp) view(cx *core.Scope, debug *gamedebug.Overlay) core.Node {
	root := core.View{
		TestID: "valley-root",
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Background: core.RGB(render.BackgroundColor), Overflow: core.Hidden},
		OnLayout: func(b core.Bounds) {
			a.viewW = float32(b.Size.Width)
			a.viewH = float32(b.Size.Height)
			a.cam.SetViewSize(a.viewW, a.viewH)
		},
		OnMouseDown: a.onMouseDown,
		OnMouseMove: a.onMouseMove,
		OnMouseUp:   a.onMouseUp,
		OnWheel:     a.onWheel,
		OnPinch:     a.onPinch,
		Children: []core.Node{
			a.gpuNode(cx),
			a.placementOverlay(),
			a.titleBar(),
			core.Show{When: func() bool { return !a.firstLaunchOpen.Get() && a.hudVisible.Get() }, Then: a.hudView},
			a.captionsView(cx),
			a.settingsView(),
			a.firstLaunch.View(cx),
			debug.View(cx),
		},
	}
	return root
}

func (a *valleyApp) gpuNode(cx *core.Scope) core.Node {
	if disableRenderForTest {
		return core.View{TestID: "valley-gpu-disabled", Style: ui.Fill()}
	}
	return gpu.View(cx, gpu.ViewProps{
		TestID:          "valley-gpu",
		DepthFormat:     render.DepthFormat,
		RetainResources: true,
		Style:           ui.Fill(),
		OnReady: func(dev *gpu.Device) {
			w, h := dev.SurfaceSize()
			start := time.Now()
			if err := a.render.Setup(cx, dev, w, h); err != nil {
				log.Printf("gpu setup failed: %v", err)
				a.gpuStatus.Set(fmt.Sprintf("GPU setup: %v", err))
				return
			}
			log.Printf("gpu ready: surface=%dx%d setup=%s", w, h, time.Since(start).Round(time.Millisecond))
			a.gpuStatus.Set("")
		},
		OnFrame: func(frame *gpu.Frame) {
			w, h := frame.Size()
			if w <= 0 || h <= 0 {
				return
			}
			cam := a.cam.Frame(float32(w)/float32(h), a.viewW, a.viewH)
			if err := a.render.Draw(frame, cam, a.mapData, a.mapRev, float32(a.elapsed.Seconds()), a.seasonFade(), a.timeOfDay); err != nil {
				a.gpuStatus.Set(fmt.Sprintf("GPU draw: %v", err))
			}
		},
		OnError: func(err gpu.Error) {
			log.Printf("gpu error: code=%v %v", err.Code, err)
			if err.Code == gpu.ErrUnsupported {
				a.gpuStatus.Set(a.t("gpu.unsupported"))
				return
			}
			a.gpuStatus.Set(fmt.Sprintf("GPU: %v", err))
		},
	})
}

// ---- pointer and wheel input ---------------------------------------------

func (a *valleyApp) onMouseDown(ev core.MouseButtonEvent) {
	if a.isUIHovered() {
		return
	}
	if a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		return
	}
	if a.placeActive && ev.Button == core.MouseButtonLeft && !ev.Modifiers.Shift {
		a.updatePlaceHover(ev.Position)
		if a.hoverCellActive {
			a.startPaint(a.hoverCell)
			return
		}
	}
	a.dragging = true
	a.dragButton = ev.Button
	a.dragModifiers = ev.Modifiers
	a.lastMouse = ev.Position
}

func (a *valleyApp) onMouseMove(ev core.MouseEvent) {
	if a.placeActive && !a.dragging {
		a.updatePlaceHover(ev.Position)
		if a.paintActive && ev.PressedButton == core.MouseButtonLeft && a.hoverCellActive {
			a.paintToCell(a.hoverCell)
		}
		return
	}
	if !a.dragging {
		return
	}
	if ev.PressedButton == core.MouseButtonNone {
		a.dragging = false
		return
	}
	dx := float32(ev.Position.X - a.lastMouse.X)
	dy := float32(ev.Position.Y - a.lastMouse.Y)
	a.lastMouse = ev.Position
	if dx == 0 && dy == 0 {
		return
	}
	orbit := a.dragButton == core.MouseButtonRight || a.dragButton == core.MouseButtonMiddle || (a.dragButton == core.MouseButtonLeft && ev.Modifiers.Shift)
	if orbit {
		a.cam.Orbit(dx, dy)
	} else {
		a.cam.Pan(dx, dy)
	}
}

func (a *valleyApp) onMouseUp(ev core.MouseButtonEvent) {
	if a.paintActive {
		if ev.Button == core.MouseButtonLeft {
			a.updatePlaceHover(ev.Position)
			if a.hoverCellActive {
				a.paintToCell(a.hoverCell)
			}
			a.finishPaint()
		}
		return
	}
	if ev.Button == a.dragButton {
		a.dragging = false
	}
}

func (a *valleyApp) onWheel(ev core.WheelEvent) {
	if a.isUIHovered() {
		return
	}
	// Some platforms (notably the web and precision touchpads) report a pinch
	// as a wheel turn with Control held.
	if ev.Modifiers.Control {
		if ev.Touchpad {
			a.cam.Zoom(float32(ev.Delta.Y))
		} else {
			a.applyWheelZoom(float32(ev.Delta.Y))
		}
		return
	}
	if ev.Touchpad {
		a.cam.Pan(float32(ev.Delta.X), float32(ev.Delta.Y))
		return
	}
	a.applyWheelZoom(float32(ev.Delta.Y))
}

// applyWheelZoom turns mouse-wheel deltas into zoom while filtering the small
// opposite turn a physical wheel often reports as it settles after release.
func (a *valleyApp) applyWheelZoom(delta float32) {
	if delta == 0 {
		return
	}
	if a.wheelDir == 0 || a.elapsed-a.wheelLast > wheelReverseWindow {
		a.wheelDir = 0
		a.wheelPending = 0
	}
	dir := 1
	if delta < 0 {
		dir = -1
	}
	if a.wheelDir != 0 && dir != a.wheelDir {
		a.wheelPending += delta
		if a.wheelPending*float32(dir) < wheelReverseSlop {
			return
		}
		delta = a.wheelPending
		a.wheelPending = 0
	} else {
		a.wheelPending = 0
	}
	a.wheelDir = dir
	a.wheelLast = a.elapsed
	a.cam.Zoom(delta)
}

// onPinch follows a trackpad or touch pinch. GestureEvent.Value is the
// cumulative scale since the gesture began, so zoom by each step's ratio.
func (a *valleyApp) onPinch(ev core.GestureEvent) {
	switch ev.Phase {
	case core.GestureBegan:
		if a.isUIHovered() {
			a.pinchScale = 0
			return
		}
		a.pinchScale = ev.Value
	case core.GestureChanged:
		if a.pinchScale <= 0 || ev.Value <= 0 {
			return
		}
		scale := ev.Value / a.pinchScale
		a.pinchScale = ev.Value
		a.cam.ZoomScale(scale)
	case core.GestureEnded, core.GestureCancelled:
		a.pinchScale = 0
	}
}
