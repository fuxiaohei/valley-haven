package app

import (
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/ui"
)

// This file dresses the shared NSGo settings menu in Valleyhaven's warm paper
// language: paper cards with brass edges, pine-green accents, gold highlights,
// and the same label-left / value-right slider layout the terrain panel uses.
// The shared widget keeps all behaviour (rebinding, gamepad nav, accessibility,
// persistence); we only restyle its chrome and localize its option lists.

// valleySettingsTheme maps the shared settings widgets onto the paper palette.
func valleySettingsTheme() *gameui.Theme {
	th := gameui.DefaultTheme()
	th.PanelBackground = core.RGB(ui.Paper)
	th.PanelBorder = core.RGB(ui.Brass)
	th.Background = core.RGB(ui.PaperLight)
	th.Hover = core.RGB(ui.Track)
	th.Active = core.RGB(ui.Track)
	th.FocusedBorder = core.RGB(ui.Brass)
	th.Disabled = core.RGB(0xe9dfcd)
	th.Border = core.RGB(ui.PanelBorder)
	th.Text = core.RGB(ui.Pine)
	th.DisabledText = core.RGB(ui.BrownMuted)
	th.MutedText = core.RGB(ui.Brown)
	th.Accent = core.RGB(ui.Accent)
	th.AccentHover = core.RGB(0x5b9b80)
	th.AccentActive = core.RGB(ui.PineLight)
	th.Track = core.RGB(ui.Track)
	th.Padding = 12
	th.CornerRadius = 10
	th.BorderWidth = 1.5
	th.FocusWidth = 2
	th.Font = core.Font{Family: ui.FontFamily, Size: 14, Weight: core.FontWeightNormal}
	th.FocusRing = &gameui.FocusRingStyle{
		Color:        core.RGBA(ui.Brass, 0.9),
		Width:        2,
		Outset:       2,
		CornerRadius: 11,
	}
	th.Styles = map[string]gameui.WidgetStyle{
		gameui.StyleTypeButton: {
			Normal:   gameui.StateStyle{Box: paperBox(ui.PaperLight, ui.PanelBorder, 1.5, 9), TextColor: core.RGB(ui.Brown)},
			Hover:    gameui.StateStyle{Box: paperBox(ui.Track, ui.Brass, 1.5, 9)},
			Pressed:  gameui.StateStyle{Box: paperBox(ui.Track, ui.Brass, 1.5, 9), Offset: core.Point{Y: 1}},
			Disabled: gameui.StateStyle{Box: paperBox(0xe9dfcd, ui.Track, 1, 9), TextColor: core.RGB(ui.BrownMuted)},
		},
		"valleyPrimary": {
			Base:     gameui.StyleTypeButton,
			Normal:   gameui.StateStyle{Box: paperBox(ui.Accent, ui.PineLight, 1.5, 9), TextColor: core.RGB(ui.PaperLight)},
			Hover:    gameui.StateStyle{Box: paperBox(0x5b9b80, ui.PineLight, 1.5, 9)},
			Pressed:  gameui.StateStyle{Box: paperBox(ui.PineLight, ui.Pine, 1.5, 9), Offset: core.Point{Y: 1}},
			Disabled: gameui.StateStyle{Box: paperBox(0xe9dfcd, ui.Track, 1, 9), TextColor: core.RGB(ui.BrownMuted)},
		},
		gameui.StyleTypePanel: {
			Normal: gameui.StateStyle{Box: paperBox(ui.PaperLight, ui.Track, 1, 12)},
		},
		gameui.StyleTypeToggle: {
			Hover:   gameui.StateStyle{Box: rowBox()},
			Pressed: gameui.StateStyle{Box: rowBox()},
		},
		gameui.StyleTypeSlider: {
			Hover:   gameui.StateStyle{Box: rowBox()},
			Pressed: gameui.StateStyle{Box: rowBox()},
		},
	}
	return &th
}

// paperBox builds a flat rounded StyleBox in the paper theme.
func paperBox(fill, border uint32, borderW, radius float32) *gameui.StyleBox {
	return &gameui.StyleBox{
		Kind:        gameui.StyleBoxFlat,
		Fill:        core.RGB(fill),
		BorderColor: core.RGB(border),
		BorderWidth: core.All(core.Points(borderW)),
		Radius:      gameui.UniformCorners(radius),
	}
}

// rowBox is a soft tan highlight drawn behind a hovered / pressed settings row.
func rowBox() *gameui.StyleBox {
	return &gameui.StyleBox{
		Kind:   gameui.StyleBoxFlat,
		Fill:   core.RGBA(ui.Track, 0.55),
		Radius: gameui.UniformCorners(8),
	}
}

// styleSettingsChromeOnce applies the one-time chrome that survives tab switches
// and locale changes: a frameless root panel (the outer card already frames the
// modal) and a primary-styled Back button.
func (g *valleyApp) styleSettingsChromeOnce() {
	m := g.settingsMenu
	if m == nil {
		return
	}
	if root := m.Root(); root != nil {
		if panel, ok := root.Child.(*gameui.Panel); ok {
			panel.Background = core.Transparent
			panel.Border = core.Transparent
		}
	}
	apply, saveBtn, reset, back := m.FooterButtons()
	for _, b := range []*gameui.Button{apply, saveBtn, reset, back} {
		if b != nil {
			b.CornerRadius = 9
		}
	}
	if back != nil {
		back.Variation = "valleyPrimary"
	}
}

// polishSettingsChrome runs every frame just before the menu draws. It keeps the
// tab bar and slider readouts in the paper language even after the shared widget
// re-syncs its labels on a setting or tab change.
func (g *valleyApp) polishSettingsChrome() {
	m := g.settingsMenu
	if m == nil {
		return
	}
	cur := m.Tab()
	for tab := gameui.SettingsTabAudio; tab <= gameui.SettingsTabAccessibility; tab++ {
		if btn := m.TabButton(tab); btn != nil {
			active := tab == cur
			btn.CornerRadius = 9
			btn.FrameDrawer = valleyTabFrame(active)
			if active {
				btn.TextColor = core.RGB(ui.PaperLight)
			} else {
				btn.TextColor = core.RGB(ui.Brown)
			}
		}
		for _, w := range m.TabControls(tab) {
			if s, ok := w.(*gameui.Slider); ok {
				splitSliderReadout(s)
			}
		}
	}
}

// valleyTabFrame draws a tab button as a paper chip; the active tab is a pine
// chip with a brass edge, mirroring the season toggle chips in the terrain panel.
func valleyTabFrame(active bool) gameui.FrameDrawer {
	return func(d *core.Drawing, b core.Bounds, st gameui.WidgetState) {
		var box *gameui.StyleBox
		switch {
		case active && st.Pressed:
			box = paperBox(ui.Pine, ui.Brass, 1.5, 9)
		case active && st.Hovered:
			box = paperBox(ui.Pine, ui.Brass, 1.5, 9)
		case active:
			box = paperBox(ui.PineLight, ui.Brass, 1.5, 9)
		case st.Pressed, st.Hovered:
			box = paperBox(ui.Track, ui.Brass, 1.5, 9)
		default:
			box = paperBox(ui.PaperLight, ui.PanelBorder, 1, 9)
		}
		box.Draw(d, b)
	}
}

// splitSliderReadout turns the shared "Label: value" slider caption into the
// terrain panel's layout: the name on the left and a right-aligned readout.
func splitSliderReadout(s *gameui.Slider) {
	i := strings.Index(s.Label, ": ")
	if i < 0 {
		return
	}
	name, readout := s.Label[:i], s.Label[i+2:]
	s.Label = name
	s.ValueText = func(float32) string { return readout }
}

// localizedSettingsOptions fills the menu's option lists for the active locale so
// no English defaults leak into the Chinese interface. English keeps the shared
// defaults (nil slices).
func localizedSettingsOptions(loc string) (buses []gameui.SettingsAudioBus, scale, qual, blind, capSize, capBg, capText []gameui.SettingsOptionItem, res []gameui.SettingsResolution) {
	if loc != "zh-Hans" {
		return nil, nil, nil, nil, nil, nil, nil, nil
	}
	buses = []gameui.SettingsAudioBus{
		{Name: "music", Label: "音乐"},
		{Name: "sfx", Label: "音效"},
		{Name: "ui", Label: "界面"},
	}
	scale = []gameui.SettingsOptionItem{
		{Value: "fit", Label: "适应"},
		{Value: "fill", Label: "填充"},
		{Value: "stretch", Label: "拉伸"},
		{Value: "expand", Label: "扩展"},
	}
	qual = []gameui.SettingsOptionItem{{Value: quality.SettingAuto, Label: "自动"}}
	for _, lv := range quality.Levels() {
		label := map[string]string{"low": "低", "medium": "中", "high": "高"}[lv.String()]
		if label == "" {
			label = lv.String()
		}
		qual = append(qual, gameui.SettingsOptionItem{Value: lv.String(), Label: label})
	}
	blind = []gameui.SettingsOptionItem{
		{Value: "none", Label: "关闭"},
		{Value: "protanopia", Label: "红色盲"},
		{Value: "deuteranopia", Label: "绿色盲"},
		{Value: "tritanopia", Label: "蓝色盲"},
	}
	capSize = []gameui.SettingsOptionItem{
		{Value: save.CaptionSizeSmall, Label: "小"},
		{Value: save.CaptionSizeMedium, Label: "中"},
		{Value: save.CaptionSizeLarge, Label: "大"},
		{Value: save.CaptionSizeXLarge, Label: "特大"},
	}
	capBg = []gameui.SettingsOptionItem{
		{Value: save.CaptionBackgroundBlack, Label: "黑色"},
		{Value: save.CaptionBackgroundGray, Label: "灰色"},
		{Value: save.CaptionBackgroundBlue, Label: "藏青"},
		{Value: save.CaptionBackgroundWhite, Label: "白色"},
	}
	capText = []gameui.SettingsOptionItem{
		{Value: save.CaptionTextWhite, Label: "白色"},
		{Value: save.CaptionTextYellow, Label: "黄色"},
		{Value: save.CaptionTextCyan, Label: "青色"},
		{Value: save.CaptionTextGreen, Label: "绿色"},
		{Value: save.CaptionTextBlack, Label: "黑色"},
	}
	res = []gameui.SettingsResolution{
		{ID: "native", Label: "原生"},
		{ID: "960x540", Label: "960x540", Width: 960, Height: 540},
		{ID: "1280x720", Label: "1280x720", Width: 1280, Height: 720},
		{ID: "1920x1080", Label: "1920x1080", Width: 1920, Height: 1080},
	}
	return
}
