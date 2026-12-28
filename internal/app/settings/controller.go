// Package settings owns the settings model, persistence target wiring, custom
// settings panel widgets/styles and the settings/first-launch state machine.
package settings

import (
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/a11y"
	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/app/worldname"
)

// Host provides the app services the settings package needs.
type ThemeOption struct {
	Value  string
	Label  string
	Accent uint32
}

type Host interface {
	T(key string, args ...l10n.Arg) string
	LocaleSignal() *core.Signal[string]
	DisplayWorldName(worldname.Name) string
	WorldName() worldname.Name
	IsGameMode() bool
	ClearUIHover()
	CloseBuildMenu()
	FlushSave()
	ReturnToTitle()
	Actions() *input.Actions
	Quality() *quality.Selector
	Loop() *gameloop.Loop
	WindowWidth() core.Points
	WindowHeight() core.Points
	Version() string
	ThemeOptions() []ThemeOption
	ThemeID() string
	SwitchTheme(id string) bool
}

// Controller owns all settings, first-launch and captions state.
type Controller struct {
	Menu            *gameui.SettingsMenu
	OpenSignal      *core.Signal[bool]
	Tick            *core.Signal[uint64]
	BuiltLocale     string
	Tab             Tab
	Status          string
	Store           *save.DefaultSettingsStore
	FirstLaunch     *gameui.FirstLaunchSettings
	FirstLaunchOpen *core.Signal[bool]
	Assist          *a11y.Assist
	Captions        *a11y.CaptionTrack
	Video           *screen.Video

	cx   *core.Scope
	host Host
}

// NewController creates the settings controller bound to its app host.
func NewController(host Host) *Controller { return &Controller{host: host} }

// Rebindable action names shared with the app's input bindings.
const (
	ActionRegenerate  = "regenerate"
	ActionResetCamera = "reset_camera"
	ActionHud         = "hud"
	ActionSettings    = "settings"
)

func valleyLocale(device string) string {
	want, _, _ := strings.Cut(l10n.NormalizeLocale(device), "-")
	for _, locale := range []string{"en", "zh-Hans"} {
		primary, _, _ := strings.Cut(locale, "-")
		if primary == want {
			return locale
		}
	}
	return "en"
}

func row(gap core.Points) core.Style {
	return core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap}
}
