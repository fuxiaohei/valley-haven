package main

import (
	"embed"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/a11y"
	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/mcp"
	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/gamedebug"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

const (
	actionRegenerate  = "regenerate"
	actionResetCamera = "reset_camera"
	actionSettings    = "settings"
	actionHud         = "hud"
	captionTime       = 2 * time.Second

	// firstFrameBackground matches nsgo.yaml's launch screen so a cold start
	// never flashes a different color.
	firstFrameBackground = 0xcfe3df
)

// The warm paper UI palette taken from the reference screenshots.
const (
	uiPaper       = 0xf6eedf
	uiPaperLight  = 0xfbf4e6
	uiPanelBorder = 0x9a7750
	uiBrownDeep   = 0x5b3d26
	uiBrown       = 0x7a5a3a
	uiBrownMuted  = 0x8c6f50
	uiAccent      = 0x8a6443
	uiGold        = 0xd5a94b
	uiGoldLight   = 0xe9cc80
	uiTrack       = 0xe2d2b4
	uiGreen       = 0x7d9b3d
	uiBlue        = 0x4fa7a0
)

// The default isometric-style camera. Pitch is the elevation above the
// horizon in radians.
const (
	camDefaultYaw   = float32(-0.62)
	camDefaultPitch = float32(0.92)
	camDefaultDist  = float32(126)
	camFOV          = float32(0.56) // ~32 degrees
	camNear         = float32(0.5)
	camFar          = float32(420)
)

var (
	//go:embed strings/en.yaml strings/zh-Hans.yaml
	valleyStrings embed.FS
	valleyCatalog = loadValleyCatalog()
)

// Root is the game's root NSGo component.
func Root(cx *core.Scope) core.Node { return root(cx, nil) }

func root(cx *core.Scope, ready func(*valleyApp)) core.Node {
	if _, err := mcp.Attach(cx, mcp.Config{}); err != nil {
		panic(err)
	}
	desktop.SetTitle(cx, Project.Title())

	a := newValleyApp()
	a.cx = cx
	a.frame = core.NewSignal(cx, uint64(0))
	a.hudVisible = core.NewSignal(cx, true)
	a.locale = core.NewSignal(cx, valleyLocale(cx.Env().Locale()))
	a.gpuStatus = core.NewSignal(cx, "")
	a.paramsTick = core.NewSignal(cx, uint64(0))
	a.mapTick = core.NewSignal(cx, uint64(0))
	a.seedInput = core.NewSignal(cx, strconv.FormatUint(a.params.Seed, 10))
	a.seedFocused = core.NewSignal(cx, false)

	a.actions = input.NewActions()
	Project.BindInput(a.actions)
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
		Rate:      60,
		Update:    a.stepLoop,
		FrameTime: func(dt time.Duration) { qual.Observe(dt) },
		Draw: func(alpha float64) {
			a.alpha = alpha
			a.frame.Update(func(n uint64) uint64 { return n + 1 })
		},
	}
	a.initSettings(cx)

	debug := gamedebug.New(gamedebug.Options{})
	debug.WrapLoop(a.loop)
	a.loop.Run(cx)

	node := a.view(cx)
	if ready != nil {
		ready(a)
	}
	return node
}

type valleyApp struct {
	cx     *core.Scope
	render renderer

	// Map state.
	params      mapgen.Params
	mapData     *mapgen.Map
	mapRev      uint64
	mapDuration time.Duration
	lastRegen   int64

	// Camera state.
	cam        *scene3d.Camera
	camYaw     float32
	camPitch   float32
	camDist    float32
	camTargetX float32
	camTargetZ float32
	viewW      float32
	viewH      float32

	// Input state.
	dragging      bool
	dragButton    core.MouseButton
	dragModifiers core.Modifiers
	lastMouse     core.Point
	activeSlider  string
	sliderDirty   bool
	sliderWidths  map[string]float32
	prevKeys      map[string]bool
	uiHover       map[string]bool

	// Render / UI signals.
	elapsed      time.Duration
	alpha        float64
	frame        *core.Signal[uint64]
	hudVisible   *core.Signal[bool]
	locale       *core.Signal[string]
	gpuStatus    *core.Signal[string]
	paramsTick   *core.Signal[uint64]
	mapTick      *core.Signal[uint64]
	seedInput    *core.Signal[string]
	seedFocused  *core.Signal[bool]
	seedReplace  bool
	regenPending bool
	regenAt      time.Time

	// Settings / accessibility plumbing kept from the NSGo template.
	actions         *input.Actions
	loop            *gameloop.Loop
	quality         *quality.Selector
	settingsStore   *save.DefaultSettingsStore
	settingsMenu    *gameui.SettingsMenu
	firstLaunch     *gameui.FirstLaunchSettings
	assist          *a11y.Assist
	captions        *a11y.CaptionTrack
	video           *screen.Video
	firstLaunchOpen *core.Signal[bool]
	settingsOpen    *core.Signal[bool]
	settingsTick    *core.Signal[uint64]
}

func newValleyApp() *valleyApp {
	params := mapgen.DefaultParams()
	// Optional environment overrides make reproducible screenshots and
	// command-line runs easy without touching the UI.
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SEED")); v != "" {
		if seed, err := strconv.ParseUint(v, 10, 64); err == nil && seed != 0 {
			params.Seed = seed
		}
	}
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SEASON")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= mapgen.SeasonSummer && n <= mapgen.SeasonLate {
			params.Season = n
		}
	}
	a := &valleyApp{
		params:       params,
		camYaw:       camDefaultYaw,
		camPitch:     camDefaultPitch,
		camDist:      camDefaultDist,
		sliderWidths: map[string]float32{},
		prevKeys:     map[string]bool{},
		uiHover:      map[string]bool{},
	}
	a.mapData = mapgen.Generate(params)
	a.params = a.mapData.Params
	a.mapDuration = a.mapData.Stats.Duration
	a.mapRev = 1
	return a
}

func (a *valleyApp) t(key string, args ...l10n.Arg) string {
	loc := "en"
	if a.locale != nil {
		loc = a.locale.GetUntracked()
	}
	return valleyCatalog.T(loc, key, args...)
}

// regenerate rebuilds the map for the current params. It is synchronous; a
// generation takes a few hundred milliseconds, so sliders call it on release.
func (a *valleyApp) regenerate() {
	start := time.Now()
	m := mapgen.Generate(a.params)
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = time.Since(start)
	a.lastRegen = start.UnixNano()
	a.regenPending = false
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) randomizeSeed() {
	// Mix wall-clock time so repeated presses give different maps; the seed is
	// still a normal deterministic map seed once chosen. Keep it within ten
	// decimal digits so it fits the seed field without wrapping.
	next := uint64(time.Now().UnixNano()) ^ uint64(len(a.mapData.Trees))*0x9e3779b1
	next ^= next >> 33
	next = next%9_999_999_999 + 1
	a.params.Seed = next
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
		// Restore the current valid seed.
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		return
	}
	a.params.Seed = seed
	a.regenerate()
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) setParam(fn func(*mapgen.Params)) {
	fn(&a.params)
	a.params = a.params.Normalize()
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.sliderDirty = true
	a.regenPending = true
	a.regenAt = time.Now().Add(90 * time.Millisecond)
}

func (a *valleyApp) stepLoop(dt time.Duration) {
	a.elapsed += dt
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
			a.hudVisible.Update(func(v bool) bool { return !v })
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
			dy += 1
		}
		if nextHeld["s"] || nextHeld["down"] {
			dy -= 1
		}
		if nextHeld["a"] || nextHeld["left"] {
			dx -= 1
		}
		if nextHeld["d"] || nextHeld["right"] {
			dx += 1
		}
		if dx != 0 || dy != 0 {
			a.panCamera(dx, dy, dtSec*72)
		}
		if nextHeld["q"] {
			a.camYaw -= dtSec * 1.2
		}
		if nextHeld["e"] {
			a.camYaw += dtSec * 1.2
		}
		if nextHeld["="] || nextHeld["+"] {
			a.zoomCamera(-dtSec * 1.4)
		}
		if nextHeld["-"] {
			a.zoomCamera(dtSec * 1.4)
		}
	}

	if a.regenPending && a.activeSlider == "" && time.Now().After(a.regenAt) {
		a.regenerate()
		a.sliderDirty = false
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
	if buf == "" {
		buf = ""
	}
	a.seedInput.Set(buf)
}

func (a *valleyApp) resetCamera() {
	a.camYaw = camDefaultYaw
	a.camPitch = camDefaultPitch
	a.camDist = camDefaultDist
	a.camTargetX = 0
	a.camTargetZ = 0
}

// ---- camera ---------------------------------------------------------------

func (a *valleyApp) camera(aspect float32) *scene3d.Camera {
	cam := a.cam
	if cam == nil {
		cam = scene3d.NewPerspectiveCamera(math3d.Vec3{}, camFOV, aspect, camNear, camFar)
		a.cam = cam
	}
	cam.Projection = scene3d.PerspectiveProjection(camFOV, aspect, camNear, camFar)
	target := math3d.Vec3{X: a.camTargetX, Y: 1.5, Z: a.camTargetZ}
	cp := float32(math.Cos(float64(a.camPitch)))
	sp := float32(math.Sin(float64(a.camPitch)))
	offset := math3d.Vec3{
		X: float32(math.Sin(float64(a.camYaw))) * cp,
		Y: sp,
		Z: float32(math.Cos(float64(a.camYaw))) * cp,
	}.Scale(a.camDist)
	cam.Pos = target.Add(offset)
	cam.LookAt(target, math3d.Vec3Up())
	cam.SetViewport(a.viewW, a.viewH)
	return cam
}

// groundBasis returns the camera's screen-right and forward directions projected
// onto the ground plane (XZ), plus world units per screen point.
func (a *valleyApp) groundBasis() (right, forward math3d.Vec3, worldPerPoint float32) {
	cp := float32(math.Cos(float64(a.camPitch)))
	// Direction from the target toward the eye, flattened, is screen-down.
	screenDown := math3d.Vec3{
		X: float32(math.Sin(float64(a.camYaw))),
		Z: float32(math.Cos(float64(a.camYaw))),
	}.Norm()
	if cp < 0.01 {
		cp = 0.01
	}
	right = math3d.Vec3{X: screenDown.Z, Y: 0, Z: -screenDown.X}
	forward = screenDown.Scale(-1)
	fovH := float32(2 * math.Atan(math.Tan(float64(camFOV)/2)*float64(a.viewW/maxF32(a.viewH, 1))))
	_ = fovH
	const fovV = camFOV
	h := maxF32(a.viewH, 1)
	worldPerPoint = 2 * a.camDist * float32(math.Tan(float64(fovV)/2)) / h
	return right, forward, worldPerPoint
}

func (a *valleyApp) panCamera(dx, dy, points float32) {
	right, forward, wpp := a.groundBasis()
	sx := -dx * wpp
	sy := dy * wpp
	a.camTargetX += right.X*sx + forward.X*sy
	a.camTargetZ += right.Z*sx + forward.Z*sy
	a.clampCamera()
}

func (a *valleyApp) zoomCamera(deltaPoints float32) {
	a.camDist = clampF32(a.camDist*(1+deltaPoints*0.035), 42, 190)
}

func (a *valleyApp) clampCamera() {
	lim := float32(mapgen.WorldHalf * 0.62)
	a.camTargetX = clampF32(a.camTargetX, -lim, lim)
	a.camTargetZ = clampF32(a.camTargetZ, -lim, lim)
	a.camPitch = clampF32(a.camPitch, 0.42, 1.32)
	a.camDist = clampF32(a.camDist, 42, 190)
}

func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---- view -----------------------------------------------------------------

func fillStyle() core.Style {
	return core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
}

func (a *valleyApp) view(cx *core.Scope) core.Node {
	debug := gamedebug.New(gamedebug.Options{})
	root := core.View{
		TestID: "valley-root",
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Background: core.RGB(firstFrameBackground), Overflow: core.Hidden},
		OnLayout: func(b core.Bounds) {
			a.viewW = float32(b.Size.Width)
			a.viewH = float32(b.Size.Height)
		},
		OnMouseDown: a.onMouseDown,
		OnMouseMove: a.onMouseMove,
		OnMouseUp:   a.onMouseUp,
		OnWheel:     a.onWheel,
		Children: []core.Node{
			a.gpuNode(cx),
			core.Show{When: func() bool { return !a.firstLaunchOpen.Get() && a.hudVisible.Get() }, Then: func(*core.Scope) core.Node { return a.hudView() }},
			a.captionsView(cx),
			a.settingsView(),
			a.firstLaunch.View(cx),
			debug.View(cx),
		},
	}
	return root
}

// disableRenderForTest replaces the GPU view with a plain background in logic
// tests, so headless runs do not spend minutes in the software rasterizer.
var disableRenderForTest bool

func (a *valleyApp) gpuNode(cx *core.Scope) core.Node {
	if disableRenderForTest {
		return core.View{TestID: "valley-gpu-disabled", Style: fillStyle()}
	}
	return gpu.View(cx, gpu.ViewProps{
		TestID:          "valley-gpu",
		DepthFormat:     depthFormat,
		RetainResources: true,
		Style:           fillStyle(),
		OnReady: func(dev *gpu.Device) {
			w, h := dev.SurfaceSize()
			if err := a.render.setup(cx, dev, w, h); err != nil {
				a.gpuStatus.Set(fmt.Sprintf("GPU setup: %v", err))
				return
			}
			a.gpuStatus.Set("")
		},
		OnFrame: func(frame *gpu.Frame) {
			w, h := frame.Size()
			if w <= 0 || h <= 0 {
				return
			}
			cam := a.camera(float32(w) / float32(h))
			if err := a.render.draw(frame, cam, a.mapData, a.mapRev, float32(a.elapsed.Seconds())); err != nil {
				a.gpuStatus.Set(fmt.Sprintf("GPU draw: %v", err))
			}
		},
		OnError: func(err gpu.Error) {
			if err.Code == gpu.ErrUnsupported {
				a.gpuStatus.Set(a.t("gpu.unsupported"))
				return
			}
			a.gpuStatus.Set(fmt.Sprintf("GPU: %v", err))
		},
	})
}

func (a *valleyApp) paperCardStyle() core.Style {
	return core.Style{
		Background:   core.RGBA(uiPaper, 0.96),
		BorderWidth:  2,
		BorderColor:  core.RGB(uiPanelBorder),
		CornerRadius: 16,
		Padding:      core.All(14),
		ShadowColor:  core.RGBA(0x4b3524, 0.24),
		ShadowOffset: core.Point{X: 0, Y: 3},
		ShadowRadius: 9,
	}
}

func (a *valleyApp) hoverCard(cardID string, style core.Style, children ...core.Node) core.View {
	v := core.View{
		Style:        style,
		Children:     children,
		OnMouseEnter: func(core.MouseEvent) { a.uiHover[cardID] = true },
		OnMouseLeave: func(core.MouseEvent) { delete(a.uiHover, cardID) },
	}
	return v
}

func (a *valleyApp) isUIHovered() bool {
	for _, v := range a.uiHover {
		if v {
			return true
		}
	}
	return false
}

func (a *valleyApp) hudView() core.Node {
	return core.View{
		TestID:        "hud-overlay",
		PointerEvents: core.PointerEventsBoxNone,
		Style:         core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)},
		Children: []core.Node{
			a.brandCard(),
			a.statsBar(),
			a.controlPanel(),
			a.hintCard(),
			a.statusCard(),
		},
	}
}

func (a *valleyApp) brandCard() core.Node {
	st := a.paperCardStyle()
	st.Position = core.Absolute
	st.Top = core.Pt(16)
	st.Left = core.Pt(16)
	st.Padding = core.Symmetric(10, 16)
	st.Gap = 0
	return a.hoverCard("brand", st,
		core.Text{Content: "Valleyhaven", Style: core.Style{Color: core.RGB(uiBrownDeep), FontSize: 25, FontWeight: core.FontWeightBold}},
		core.Text{ContentFunc: func() string { return a.t("subtitle") }, Style: core.Style{Color: core.RGB(uiBrownMuted), FontSize: 12, FontWeight: core.FontWeightMedium}},
	)
}

func (a *valleyApp) statsBar() core.Node {
	item := func(color core.Color, labelKey, valueID string, value func() string) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(9), Height: core.Pt(9), CornerRadius: 5, Background: color}},
			core.Text{ContentFunc: func() string { return a.t(labelKey) }, Style: core.Style{Color: core.RGB(uiBrownMuted), FontSize: 12}},
			core.Text{TestID: valueID, ContentFunc: value, Style: core.Style{Color: core.RGB(uiBrownDeep), FontSize: 13, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums}},
		}}
	}
	bar := a.paperCardStyle()
	bar.Direction = core.Row
	bar.AlignItems = core.AlignCenter
	bar.Gap = 18
	bar.Padding = core.Symmetric(8, 18)
	bar.CornerRadius = 14
	return core.View{
		Style:         core.Style{Position: core.Absolute, Top: core.Pt(16), Left: core.Pt(0), Right: core.Pt(0), AlignItems: core.AlignCenter},
		PointerEvents: core.PointerEventsBoxNone,
		Children: []core.Node{
			a.hoverCard("stats", bar,
				item(core.RGB(0x7d9b3d), "stat.trees", "stat-trees", func() string {
					_ = a.mapTick.Get()
					return strconv.Itoa(a.mapData.Stats.Trees)
				}),
				item(core.RGB(0x4fa7a0), "stat.water", "stat-water", func() string {
					_ = a.mapTick.Get()
					return fmt.Sprintf("%.0f%%", a.mapData.Stats.WaterFraction*100)
				}),
				item(core.RGB(0xb5a98f), "stat.peak", "stat-peak", func() string {
					_ = a.mapTick.Get()
					return fmt.Sprintf("%.0f m", a.mapData.Stats.MaxHeight)
				}),
				item(core.RGB(0xd5a94b), "stat.fields", "stat-fields", func() string {
					_ = a.mapTick.Get()
					return strconv.Itoa(a.mapData.Stats.Fields)
				}),
			),
		},
	}
}

func (a *valleyApp) controlPanel() core.Node {
	st := a.paperCardStyle()
	st.Position = core.Absolute
	st.Top = core.Pt(16)
	st.Right = core.Pt(16)
	st.Width = core.Pt(316)
	st.Padding = core.All(16)
	st.Gap = 12

	label := func(key string) core.Node {
		return core.Text{ContentFunc: func() string { return a.t(key) }, Style: core.Style{Color: core.RGB(uiBrown), FontSize: 12, FontWeight: core.FontWeightSemibold}}
	}

	header := core.View{
		Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.Text{ContentFunc: func() string { return a.t("panel.title") }, Style: core.Style{Color: core.RGB(uiBrownDeep), FontSize: 18, FontWeight: core.FontWeightBold}},
			a.smallButton("open-settings", func() string { return a.t("settings") }, a.openSettings, false),
		},
	}

	seedBox := core.View{
		TestID: "seed-field",
		StyleFunc: func() core.Style {
			_ = a.seedFocused.Get()
			border := core.RGB(uiPanelBorder)
			if a.seedFocused.Get() {
				border = core.RGB(0xb98538)
			}
			return core.Style{Background: core.RGB(uiPaperLight), BorderWidth: 2, BorderColor: border, CornerRadius: 9, Padding: core.Symmetric(6, 10)}
		},
		OnPressDown: func(ev core.PressEvent) {
			a.seedFocused.Set(true)
			a.seedReplace = true
			a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		},
		Children: []core.Node{
			core.Text{
				TestID: "seed-text",
				ContentFunc: func() string {
					v := a.seedInput.Get()
					if a.seedFocused.Get() {
						v += "|"
					}
					return v
				},
				Style: core.Style{Color: core.RGB(uiBrownDeep), FontSize: 15, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums},
			},
		},
	}
	seedRow := core.View{
		Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.View{Style: core.Style{FlexGrow: 1, Gap: 4}, Children: []core.Node{label("label.seed"), seedBox}},
			core.View{Style: core.Style{Direction: core.Row, Gap: 6, AlignItems: core.AlignEnd, Padding: core.Edges{Bottom: 1}}, Children: []core.Node{
				a.smallButton("random-seed", func() string { return a.t("button.random") }, a.randomizeSeed, false),
				a.smallButton("regenerate", func() string { return a.t("button.generate") }, func() { a.applySeedInput() }, true),
			}},
		},
	}

	sliders := core.View{Style: core.Style{Gap: 6}, Children: []core.Node{
		a.slider("valley-size", "label.valleySize", 0.6, 1.3,
			func() float32 { return a.params.ValleySize },
			func(v float32) { a.setParam(func(p *mapgen.Params) { p.ValleySize = v }) },
			func(v float32) string { return fmt.Sprintf("%.2f", v) }),
		a.slider("mountain-height", "label.mountainHeight", 12, 36,
			func() float32 { return a.params.MountainHeight },
			func(v float32) { a.setParam(func(p *mapgen.Params) { p.MountainHeight = v }) },
			func(v float32) string { return fmt.Sprintf("%.0f m", v) }),
		a.slider("water-level", "label.waterLevel", 0, 1,
			func() float32 { return a.params.WaterLevel },
			func(v float32) { a.setParam(func(p *mapgen.Params) { p.WaterLevel = v }) },
			func(v float32) string { return fmt.Sprintf("%.0f%%", v*100) }),
		a.slider("forest-density", "label.forestDensity", 0.2, 1.6,
			func() float32 { return a.params.ForestDensity },
			func(v float32) { a.setParam(func(p *mapgen.Params) { p.ForestDensity = v }) },
			func(v float32) string { return fmt.Sprintf("%.2fx", v) }),
	}}

	season := core.View{Style: core.Style{Gap: 5}, Children: []core.Node{
		label("label.season"),
		core.View{Style: core.Style{Direction: core.Row, Gap: 6}, Children: []core.Node{
			a.seasonButton("season-summer", mapgen.SeasonSummer, "season.summer"),
			a.seasonButton("season-early", mapgen.SeasonEarly, "season.early"),
			a.seasonButton("season-late", mapgen.SeasonLate, "season.late"),
		}},
	}}

	actionsRow := core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
		a.smallButton("reset-camera", func() string { return a.t("button.resetCamera") }, func() { a.resetCamera() }, false),
		a.smallButton("toggle-hud", func() string { return a.t("button.hideHUD") }, func() { a.hudVisible.Set(false) }, false),
	}}

	footer := core.View{Style: core.Style{Gap: 3}, Children: []core.Node{
		core.Text{TestID: "stats-detail", ContentFunc: func() string {
			_ = a.mapTick.Get()
			s := a.mapData.Stats
			return fmt.Sprintf("%s %.2fs  ·  %s %d  ·  %s %d", a.t("stat.genTime"), a.mapDuration.Seconds(), a.t("stat.rocks"), s.Rocks, a.t("stat.bushes"), s.Bushes)
		}, Style: core.Style{Color: core.RGB(uiBrownMuted), FontSize: 11, FontVariant: core.FontTabularNums}},
	}}

	return a.hoverCard("panel", st, header, seedRow, sliders, season, actionsRow, footer)
}

func (a *valleyApp) smallButton(id string, label func() string, onPress func(), accent bool) core.Node {
	bg := core.RGB(uiAccent)
	fg := core.RGB(uiPaperLight)
	if accent {
		bg = core.RGB(uiGold)
		fg = core.RGB(0x4a2f1a)
	}
	return base.Button{
		TestID:    id,
		OnPress:   func(core.PressEvent) { onPress() },
		LabelFunc: label,
		Style: core.Style{
			Background:     bg,
			CornerRadius:   9,
			Padding:        core.Symmetric(6, 11),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Active:         &core.Style{Opacity: core.Alpha(0.82)},
			Hover:          &core.Style{Opacity: core.Alpha(0.92)},
		},
		Children: []core.Node{core.Text{ContentFunc: label, Style: core.Style{Color: fg, FontSize: 12, FontWeight: core.FontWeightBold}}},
	}
}

func (a *valleyApp) seasonButton(id string, season int, key string) core.Node {
	label := func() string { return a.t(key) }
	return base.Button{
		TestID: id,
		OnPress: func(core.PressEvent) {
			if a.params.Season == season {
				return
			}
			a.params.Season = season
			a.regenerate()
			if a.paramsTick != nil {
				a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
			}
		},
		LabelFunc: label,
		Selected:  func() bool { return a.params.Season == season },
		StyleFunc: func() core.Style {
			_ = a.paramsTick.Get()
			bg := core.RGB(uiPaperLight)
			border := core.RGB(uiPanelBorder)
			if a.params.Season == season {
				bg = core.RGB(uiGold)
				border = core.RGB(0xa87a2e)
			}
			return core.Style{
				FlexGrow:       1,
				Background:     bg,
				BorderWidth:    1.5,
				BorderColor:    border,
				CornerRadius:   8,
				Padding:        core.Symmetric(6, 8),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			}
		},
		Children: []core.Node{core.Text{ContentFunc: label, StyleFunc: func() core.Style {
			_ = a.paramsTick.Get()
			fg := core.RGB(uiBrown)
			if a.params.Season == season {
				fg = core.RGB(0x4a2f1a)
			}
			return core.Style{Color: fg, FontSize: 12, FontWeight: core.FontWeightSemibold}
		}}},
	}
}

func (a *valleyApp) slider(id, labelKey string, minV, maxV float32, get func() float32, set func(float32), format func(float32) string) core.Node {
	a.sliderWidths[id] = 0
	frac := func() float32 {
		v := get()
		return clampF32((v-minV)/(maxV-minV), 0, 1)
	}
	value := func() float32 { return minV + (maxV-minV)*frac() }
	update := func(x core.Points) {
		w := a.sliderWidths[id]
		if w <= 0 {
			return
		}
		t := clampF32(float32(x)/w, 0, 1)
		set(minV + (maxV-minV)*t)
	}
	release := func() {
		if a.activeSlider == id {
			a.activeSlider = ""
			a.regenPending = true
			a.regenAt = time.Now()
		}
	}
	wrapper := core.View{
		TestID: "slider-" + id,
		Style:  core.Style{Gap: 3},
		OnLayout: func(b core.Bounds) {
			a.sliderWidths[id] = float32(b.Size.Width)
		},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter}, Children: []core.Node{
				core.Text{ContentFunc: func() string { return a.t(labelKey) }, Style: core.Style{Color: core.RGB(uiBrown), FontSize: 12, FontWeight: core.FontWeightSemibold}},
				core.Text{TestID: "slider-value-" + id, ContentFunc: func() string {
					_ = a.paramsTick.Get()
					return format(value())
				}, Style: core.Style{Color: core.RGB(uiBrownDeep), FontSize: 12, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums}},
			}},
			core.View{
				TestID:        "slider-track-" + id,
				Style:         core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pt(24)},
				PanActivation: core.PanActivation{ActiveOffsetX: 2, ActiveOffsetY: 2},
				OnPressDown: func(ev core.PressEvent) {
					a.activeSlider = id
					update(ev.Position.X)
				},
				OnMouseMove: func(ev core.MouseEvent) {
					if a.activeSlider == id && ev.PressedButton == core.MouseButtonLeft {
						update(ev.Position.X)
					}
				},
				OnPan: func(ev core.PanEvent) {
					switch ev.Phase {
					case core.GestureBegan, core.GestureChanged:
						a.activeSlider = id
						update(ev.Position.X)
					case core.GestureEnded, core.GestureCancelled:
						release()
					}
				},
				OnPressUp: func(core.PressEvent) { release() },
				Children: []core.Node{
					core.View{
						PointerEvents: core.PointerEventsBoxNone,
						Style:         core.Style{Direction: core.Row, AlignItems: core.AlignCenter, FlexGrow: 1, Height: core.Pt(10), Background: core.RGB(uiTrack), CornerRadius: 5},
						Children: []core.Node{
							core.View{
								PointerEvents: core.PointerEventsBoxNone,
								StyleFunc: func() core.Style {
									_ = a.paramsTick.Get()
									return core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, AlignItems: core.AlignCenter, Width: core.Pct(frac() * 100), Height: core.Pt(10), Background: core.RGB(uiAccent), CornerRadius: 5}
								},
								Children: []core.Node{
									core.View{Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), CornerRadius: 8, Background: core.RGB(uiPaperLight), BorderWidth: 2, BorderColor: core.RGB(uiAccent)}},
								},
							},
						},
					},
				},
			},
		},
	}
	return wrapper
}

func (a *valleyApp) hintCard() core.Node {
	st := a.paperCardStyle()
	st.Position = core.Absolute
	st.Left = core.Pt(16)
	st.Bottom = core.Pt(16)
	st.Padding = core.Symmetric(8, 14)
	st.Gap = 2
	st.CornerRadius = 12
	return a.hoverCard("hint", st,
		core.Text{TestID: "hint-text", ContentFunc: func() string { return a.t("hint.controls") }, Style: core.Style{Color: core.RGB(uiBrown), FontSize: 11.5}},
	)
}

func (a *valleyApp) statusCard() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		msg := a.gpuStatus.Get()
		if msg == "" {
			return core.View{}
		}
		st := core.Style{Position: core.Absolute, Bottom: core.Pt(16), Right: core.Pt(16), Background: core.RGBA(0x4b2a22, 0.9), CornerRadius: 10, Padding: core.Symmetric(8, 12)}
		return core.View{Style: st, Children: []core.Node{core.Text{TestID: "gpu-status", Content: msg, Style: core.Style{Color: core.RGB(0xffe8d6), FontSize: 12}}}}
	})
}

// ---- pointer and wheel input ---------------------------------------------

func (a *valleyApp) onMouseDown(ev core.MouseButtonEvent) {
	if a.activeSlider != "" {
		return
	}
	if a.isUIHovered() {
		return
	}
	if a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		return
	}
	a.dragging = true
	a.dragButton = ev.Button
	a.dragModifiers = ev.Modifiers
	a.lastMouse = ev.Position
}

func (a *valleyApp) onMouseMove(ev core.MouseEvent) {
	if a.activeSlider != "" {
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
		a.camYaw += dx * 0.006
		a.camPitch -= dy * 0.004
		a.clampCamera()
	} else {
		a.panCamera(dx, dy, 1)
	}
}

func (a *valleyApp) onMouseUp(ev core.MouseButtonEvent) {
	if ev.Button == a.dragButton {
		a.dragging = false
	}
	if a.activeSlider != "" {
		a.activeSlider = ""
		if a.sliderDirty {
			a.regenPending = true
			a.regenAt = time.Now()
		}
	}
}

func (a *valleyApp) onWheel(ev core.WheelEvent) {
	if a.isUIHovered() {
		return
	}
	if ev.Touchpad {
		a.panCamera(float32(ev.Delta.X), float32(ev.Delta.Y), 1)
		return
	}
	a.zoomCamera(float32(ev.Delta.Y))
}
