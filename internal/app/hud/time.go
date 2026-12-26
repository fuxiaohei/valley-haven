package hud

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

const (
	timeBarHeight      core.Points = 32
	timeBarWideWidth   core.Points = 118
	timeBarNarrowWidth core.Points = 88
)

type timeDragSource uint8

const (
	timeDragNone timeDragSource = iota
	timeDragMouse
	timeDragTouch
)

type timeDragState struct {
	active bool
	source timeDragSource
}

// timeBarMinute maps a local x coordinate in a bar of width to a game clock
// minute: floor(clamp(x/width, 0, 1) * 1440), clamped to 0..1439. Zero width
// is ignored.
func timeBarMinute(x, width float32) (int, bool) {
	if width <= 0 {
		return 0, false
	}
	frac := x / width
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	minute := int(math.Floor(float64(frac) * float64(environment.MinutesPerDay)))
	if minute < 0 {
		minute = 0
	} else if minute >= environment.MinutesPerDay {
		minute = environment.MinutesPerDay - 1
	}
	return minute, true
}

func timeBarPercent(minute int) core.Length {
	return core.Pct(float32(minute) / float32(environment.MinutesPerDay) * 100)
}

func timeBarSpanPercent(start, end int) core.Length {
	return core.Pct(float32(end-start) / float32(environment.MinutesPerDay) * 100)
}

// displayedSeason reads the season of the map currently shown on screen, not
// preview parameters, so the time bar and sky icon never lead a pending swap.
func (h *Controller) displayedSeason() int {
	season := mapgen.SeasonSpring
	if m := h.host.Map(); m != nil {
		season = m.Params.Season
	}
	return season
}

func (h *Controller) timeBarTimes() (sunrise, sunset, minute int) {
	if h.host.TimeTickSignal() != nil {
		_ = h.host.TimeTickSignal().Get()
	}
	if h.host.MapTickSignal() != nil {
		_ = h.host.MapTickSignal().Get()
	}
	sunrise, sunset = environment.DaylightWindow(h.displayedSeason())
	minute = h.host.TimeMinute()
	if minute < 0 {
		minute = 0
	} else if minute >= environment.MinutesPerDay {
		minute = environment.MinutesPerDay - 1
	}
	return
}

func (h *Controller) startTimeDrag(source timeDragSource, x float32) {
	if h.host.IsGameMode() || h.timeBarWidth <= 0 {
		return
	}
	if !h.timeDrag.active {
		h.timeDrag.active = true
		h.timeDrag.source = source
		h.host.BeginTimeScrub()
	} else if source == timeDragMouse {
		// A desktop mouse press may also surface as a press; keep mouse
		// movement as the authoritative drag source.
		h.timeDrag.source = timeDragMouse
	}
	h.updateTimeDrag(x)
}

func (h *Controller) updateTimeDrag(x float32) {
	if !h.timeDrag.active || h.timeBarWidth <= 0 {
		return
	}
	if minute, ok := timeBarMinute(x, h.timeBarWidth); ok {
		h.host.SetTimeMinute(minute)
	}
}

func (h *Controller) finishTimeDrag(commit bool, x float32) {
	if !h.timeDrag.active {
		return
	}
	if commit {
		h.updateTimeDrag(x)
	}
	h.timeDrag.active = false
	h.timeDrag.source = timeDragNone
	h.host.EndTimeScrub()
}

func (h *Controller) cancelTimeDrag() {
	if h.timeDrag.active {
		h.finishTimeDrag(false, 0)
	}
}

func (h *Controller) onTimeBarMouseDown(ev core.MouseButtonEvent) {
	if ev.Button != core.MouseButtonLeft || h.host.IsGameMode() {
		return
	}
	h.startTimeDrag(timeDragMouse, float32(ev.Position.X))
}

func (h *Controller) onTimeBarMouseMove(ev core.MouseEvent) {
	if !h.timeDrag.active || h.timeDrag.source != timeDragMouse {
		return
	}
	if ev.PressedButton != core.MouseButtonLeft {
		h.finishTimeDrag(false, 0)
		return
	}
	h.updateTimeDrag(float32(ev.Position.X))
}

func (h *Controller) onTimeBarMouseUp(ev core.MouseButtonEvent) {
	if !h.timeDrag.active || h.timeDrag.source != timeDragMouse || ev.Button != core.MouseButtonLeft {
		return
	}
	if ev.Clicks == 0 {
		// Window focus loss clears the held button; cancel capture without
		// moving the clock to an out-of-window release coordinate.
		h.finishTimeDrag(false, 0)
		return
	}
	h.finishTimeDrag(true, float32(ev.Position.X))
}

func (h *Controller) onTimeBarMouseLeave(ev core.MouseEvent) {
	if !h.timeDrag.active || h.timeDrag.source != timeDragMouse {
		return
	}
	if ev.PressedButton == core.MouseButtonLeft {
		// A drag outside the track still clamps to the nearest endpoint.
		h.updateTimeDrag(float32(ev.Position.X))
		return
	}
	h.finishTimeDrag(false, 0)
}

func (h *Controller) onTimeBarPressDown(ev core.PressEvent) {
	if h.host.IsGameMode() {
		return
	}
	h.startTimeDrag(timeDragTouch, float32(ev.Position.X))
}

func (h *Controller) onTimeBarPressUp(ev core.PressEvent) {
	if !h.timeDrag.active {
		return
	}
	h.finishTimeDrag(true, float32(ev.Position.X))
}

func (h *Controller) onTimeBarPan(ev core.PanEvent) {
	switch ev.Phase {
	case core.GestureBegan:
		if h.host.IsGameMode() {
			return
		}
		h.startTimeDrag(timeDragTouch, float32(ev.Position.X))
	case core.GestureChanged:
		if h.timeDrag.active {
			h.updateTimeDrag(float32(ev.Position.X))
		}
	case core.GestureEnded:
		if h.timeDrag.active {
			h.finishTimeDrag(true, float32(ev.Position.X))
		}
	case core.GestureCancelled:
		if h.timeDrag.active {
			h.finishTimeDrag(false, 0)
		}
	}
}

// timeBar is the top-bar 24-hour scrubber next to the pause button. The node
// tree stays mounted; only StyleFunc/ContentFunc children react to time ticks,
// so a drag capture is never replaced mid-gesture.
func (h *Controller) timeBar(width core.Points) core.Node {
	if width <= 0 {
		width = timeBarWideWidth
	}
	track := core.View{
		TestID:        "time-bar-track",
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Position:     core.Relative,
			Width:        core.Pct(100),
			Height:       core.Pt(8),
			CornerRadius: 4,
			Background:   core.RGBA(0x0b211c, 0.62),
			BorderWidth:  1,
			BorderColor:  core.RGBA(ui.Gold, 0.20),
		},
		Children: []core.Node{
			core.View{
				TestID:        "time-bar-daylight",
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					sunrise, sunset, _ := h.timeBarTimes()
					return core.Style{
						Position:     core.Absolute,
						Left:         timeBarPercent(sunrise),
						Width:        timeBarSpanPercent(sunrise, sunset),
						Top:          core.Pt(0),
						Height:       core.Pt(8),
						Background:   core.RGBA(ui.Brass, 0.62),
						CornerRadius: 3,
					}
				},
			},
			core.View{
				TestID:        "time-bar-sunrise",
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					sunrise, _, _ := h.timeBarTimes()
					return core.Style{
						Position:     core.Absolute,
						Left:         timeBarPercent(sunrise),
						Top:          core.Pt(-1),
						Width:        core.Pt(2),
						Height:       core.Pt(10),
						Transform:    core.Transform{TranslateX: core.Points(-1)},
						Background:   core.RGBA(ui.Gold, 0.85),
						CornerRadius: 1,
					}
				},
			},
			core.View{
				TestID:        "time-bar-sunset",
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					_, sunset, _ := h.timeBarTimes()
					return core.Style{
						Position:     core.Absolute,
						Left:         timeBarPercent(sunset),
						Top:          core.Pt(-1),
						Width:        core.Pt(2),
						Height:       core.Pt(10),
						Transform:    core.Transform{TranslateX: core.Points(-1)},
						Background:   core.RGBA(ui.Gold, 0.85),
						CornerRadius: 1,
					}
				},
			},
			core.View{
				TestID:        "time-bar-cursor",
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					_, _, minute := h.timeBarTimes()
					return core.Style{
						Position:     core.Absolute,
						Left:         timeBarPercent(minute),
						Top:          core.Pt(-3),
						Width:        core.Pt(4),
						Height:       core.Pt(14),
						Transform:    core.Transform{TranslateX: core.Points(-2)},
						Background:   core.RGB(ui.PaperLight),
						BorderWidth:  1,
						BorderColor:  core.RGB(ui.Gold),
						CornerRadius: 2,
					}
				},
			},
		},
	}
	st := core.Style{
		Direction:    core.Row,
		AlignItems:   core.AlignCenter,
		Width:        core.Pt(width),
		Height:       core.Pt(timeBarHeight),
		CornerRadius: 9,
	}
	st.Hover = &core.Style{Background: core.RGBA(0xf4f8ed, 0.06)}
	return core.View{
		TestID:        "time-bar",
		Desktop:       core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Style:         st,
		OnLayout:      func(b core.Bounds) { h.timeBarWidth = float32(b.Size.Width) },
		OnMouseDown:   h.onTimeBarMouseDown,
		OnMouseMove:   h.onTimeBarMouseMove,
		OnMouseUp:     h.onTimeBarMouseUp,
		OnMouseLeave:  h.onTimeBarMouseLeave,
		OnPressDown:   h.onTimeBarPressDown,
		OnPressUp:     h.onTimeBarPressUp,
		PanActivation: core.PanActivation{ActiveOffsetX: 2, ActiveOffsetY: 2},
		OnPan:         h.onTimeBarPan,
		Children:      []core.Node{track},
	}
}
