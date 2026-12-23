package app

import (
	"log"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

// New-game terrain options are coarse five-step choices rather than raw
// sliders. The middle step is the existing DefaultParams value and the other
// steps are fixed anchors inside the mapgen ranges.
const (
	terrainOptionCount = 5
	terrainLevelCount  = 5
	terrainDefaultStep = 2
)

type terrainOptionDef struct {
	id     string
	key    string
	values [terrainLevelCount]float32
	get    func(*mapgen.Params) *float32
}

var terrainOptions = [terrainOptionCount]terrainOptionDef{
	{
		id: "valley-size", key: "label.valleySize",
		values: [terrainLevelCount]float32{0.65, 0.82, 1.00, 1.15, 1.30},
		get:    func(p *mapgen.Params) *float32 { return &p.ValleySize },
	},
	{
		id: "mountain-height", key: "label.mountainHeight",
		values: [terrainLevelCount]float32{16, 22, 28, 36, 44},
		get:    func(p *mapgen.Params) *float32 { return &p.MountainHeight },
	},
	{
		id: "water-level", key: "label.waterLevel",
		values: [terrainLevelCount]float32{0.20, 0.35, 0.50, 0.68, 0.85},
		get:    func(p *mapgen.Params) *float32 { return &p.WaterLevel },
	},
	{
		id: "valley-relief", key: "label.valleyRelief",
		values: [terrainLevelCount]float32{0.40, 0.70, 1.00, 1.30, 1.60},
		get:    func(p *mapgen.Params) *float32 { return &p.ValleyRelief },
	},
	{
		id: "forest-density", key: "label.forestDensity",
		values: [terrainLevelCount]float32{0.20, 0.35, 0.50, 0.85, 1.30},
		get:    func(p *mapgen.Params) *float32 { return &p.ForestDensity },
	},
}

var terrainLevelKeys = [terrainLevelCount]string{
	"newGame.level0", "newGame.level1", "newGame.level2", "newGame.level3", "newGame.level4",
}

type terrainPresetDef struct {
	id     string
	key    string
	levels [terrainLevelCount]int
}

var terrainPresets = [terrainOptionCount]terrainPresetDef{
	{"new-game-preset-default", "newGame.presetDefault", [terrainLevelCount]int{2, 2, 2, 2, 2}},
	{"new-game-preset-open", "newGame.presetOpen", [terrainLevelCount]int{4, 1, 2, 1, 2}},
	{"new-game-preset-high", "newGame.presetHigh", [terrainLevelCount]int{2, 4, 2, 3, 2}},
	{"new-game-preset-forest", "newGame.presetForest", [terrainLevelCount]int{2, 2, 1, 2, 4}},
	{"new-game-preset-lake", "newGame.presetLake", [terrainLevelCount]int{3, 1, 4, 1, 2}},
}

func defaultNewGameLevels() [terrainLevelCount]int {
	return [terrainLevelCount]int{terrainDefaultStep, terrainDefaultStep, terrainDefaultStep, terrainDefaultStep, terrainDefaultStep}
}

func (a *valleyApp) bumpNewGame() {
	if a.newGameTick != nil {
		a.newGameTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) setNewGameError(msg string) {
	a.newGameError = msg
	if a.newGameErrorSig != nil {
		a.newGameErrorSig.Set(msg)
	}
}

func (a *valleyApp) openNewGame() {
	if a.newGameOpen == nil {
		return
	}
	a.clearUIHover()
	seed := freshSeed()
	a.newGameSeed = seed
	a.newGameSeedInput.Set(strconv.FormatUint(seed, 10))
	a.newGameSeedFocused.Set(false)
	a.newGameSeedReplace = false
	a.newGamePreset = 0
	a.newGameLevels = defaultNewGameLevels()
	a.setNewGameError("")
	name := randomWorldName(a.newGameName.Key)
	a.newGameName = name
	if a.newGameNameText != nil {
		a.newGameNameText.Set(a.displayWorldName(name))
	}
	if a.titleNotice != nil {
		a.titleNotice.Set("")
	}
	a.newGameOpen.Set(true)
	a.bumpNewGame()
	log.Printf("new game setup opened: seed=%d name=%q", seed, a.displayWorldName(name))
}

func (a *valleyApp) closeNewGame() {
	if a.newGameOpen == nil {
		return
	}
	a.clearUIHover()
	a.newGameOpen.Set(false)
	a.newGameSeedFocused.Set(false)
	a.newGameSeedReplace = false
	a.setNewGameError("")
	a.bumpNewGame()
	log.Printf("new game setup closed")
}

func (a *valleyApp) randomNewGameSeed() {
	seed := freshSeed()
	a.newGameSeed = seed
	a.newGameSeedInput.Set(strconv.FormatUint(seed, 10))
	a.newGameSeedFocused.Set(false)
	a.newGameSeedReplace = false
	a.setNewGameError("")
	a.bumpNewGame()
}

func (a *valleyApp) selectNewGamePreset(index int) {
	if index < 0 || index >= len(terrainPresets) {
		return
	}
	a.newGamePreset = index
	a.newGameLevels = terrainPresets[index].levels
	a.bumpNewGame()
}

func (a *valleyApp) setNewGameLevel(option, level int) {
	if option < 0 || option >= terrainOptionCount || level < 0 || level >= terrainLevelCount {
		return
	}
	a.newGameLevels[option] = level
	a.newGamePreset = -1
	a.bumpNewGame()
}

func (a *valleyApp) parseNewGameSeed() (uint64, bool) {
	text := strings.TrimSpace(a.newGameSeedInput.GetUntracked())
	seed, err := strconv.ParseUint(text, 10, 64)
	if err != nil || seed == 0 {
		return 0, false
	}
	return seed, true
}

func (a *valleyApp) handleNewGameSeedKeys(pressed []string) {
	const maxLen = 10
	buf := a.newGameSeedInput.GetUntracked()
	changed := false
	for _, k := range pressed {
		switch {
		case k == "escape":
			a.newGameSeedInput.Set(strconv.FormatUint(a.newGameSeed, 10))
			a.newGameSeedFocused.Set(false)
			a.newGameSeedReplace = false
			a.setNewGameError("")
			a.bumpNewGame()
			return
		case k == "enter":
			if seed, ok := a.parseNewGameSeed(); ok {
				a.newGameSeed = seed
				a.newGameSeedInput.Set(strconv.FormatUint(seed, 10))
				a.newGameSeedFocused.Set(false)
				a.newGameSeedReplace = false
				a.setNewGameError("")
			} else {
				a.setNewGameError(a.t("newGame.seedError"))
			}
			a.bumpNewGame()
			return
		case k == "backspace":
			if a.newGameSeedReplace {
				buf = ""
				a.newGameSeedReplace = false
				changed = true
			} else if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				changed = true
			}
		case len(k) == 1 && k[0] >= '0' && k[0] <= '9':
			if a.newGameSeedReplace {
				buf = ""
				a.newGameSeedReplace = false
			}
			if len(buf) < maxLen {
				buf += k
				changed = true
			}
			a.setNewGameError("")
		}
	}
	if a.newGameSeedInput.GetUntracked() != buf {
		a.newGameSeedInput.Set(buf)
		changed = true
	}
	// Only rebuild the setup card when the visible seed actually changed. While
	// the custom seed field holds keyboard focus this runs every loop tick; an
	// unconditional bump remounted the card every frame and swallowed button
	// presses (the press-up landed on a freshly rebuilt button).
	if changed {
		a.bumpNewGame()
	}
}

func (a *valleyApp) newGameParams(seed uint64, levels [terrainLevelCount]int) mapgen.Params {
	p := mapgen.DefaultParams()
	p.Seed = seed
	p.Season = mapgen.SeasonSpring
	for i, def := range terrainOptions {
		level := levels[i]
		if level < 0 {
			level = 0
		}
		if level >= terrainLevelCount {
			level = terrainLevelCount - 1
		}
		*def.get(&p) = def.values[level]
	}
	return p.Normalize()
}

func (a *valleyApp) startFromNewGame() {
	if a.loadingActive {
		return
	}
	seed, ok := a.parseNewGameSeed()
	if !ok {
		a.setNewGameError(a.t("newGame.seedError"))
		a.newGameSeedFocused.Set(true)
		a.newGameSeedReplace = true
		a.bumpNewGame()
		return
	}
	name, nameErr := a.resolvedNewGameName()
	if nameErr != "" {
		a.setNewGameError(a.t(nameErr))
		a.bumpNewGame()
		return
	}
	a.newGameSeed = seed
	a.newGameSeedInput.Set(strconv.FormatUint(seed, 10))
	a.newGameName = name
	if a.newGameNameText != nil {
		a.newGameNameText.Set(a.displayWorldName(name))
	}
	params := a.newGameParams(seed, a.newGameLevels)
	a.newGameSeedFocused.Set(false)
	a.newGameSeedReplace = false
	a.setNewGameError("")
	log.Printf("new game requested: seed=%d preset=%d levels=%v name=%q", seed, a.newGamePreset, a.newGameLevels, a.displayWorldName(name))
	// Keep the setup state (seed/preset/name/levels) intact under the loading
	// overlay so cancel or failure returns to the same choices.
	a.startNewGameLoading(params, name)
}

// newGameScreen is the one-page world setup shown instead of the title card
// when the player chooses New Game. Sandbox stays a separate title entry.
func (a *valleyApp) newGameScreen(cx *core.Scope, winW, winH float32) core.Node {
	_ = winH
	if a.newGameTick != nil {
		_ = a.newGameTick.Get()
	}
	if a.saveTick != nil {
		_ = a.saveTick.Get()
	}
	_, _, hasSave := a.continueSlot()
	cx.Cleanup(func() { delete(a.uiHover, "new-game-card") })

	cardW := float32(640)
	if winW < 700 {
		cardW = winW - 32
	}
	if cardW < 300 {
		cardW = 300
	}
	localized := func(key string) string {
		if a.locale != nil {
			_ = a.locale.Get()
		}
		return a.t(key)
	}

	segment := func(id, key string, selected bool, grow bool, onPress func()) core.Node {
		st := core.Style{
			Height:         core.Pt(27),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(ui.PaperLight),
			BorderWidth:    1,
			BorderColor:    core.RGB(ui.PanelBorder),
			CornerRadius:   7,
			Padding:        core.Symmetric(0, 4),
			Hover:          &core.Style{Background: core.RGB(ui.Track)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		}
		if grow {
			st.FlexGrow = 1
		}
		fg := uint32(ui.BrownDeep)
		if selected {
			st.Background = core.RGB(ui.PineLight)
			st.BorderColor = core.RGB(ui.Brass)
			st.Hover = &core.Style{Background: core.RGB(ui.Pine)}
			fg = ui.PaperLight
		}
		return base.Button{
			TestID:    id,
			LabelFunc: func() string { return localized(key) },
			OnPress: func(core.PressEvent) {
				if onPress != nil {
					onPress()
				}
			},
			Style: st,
			Children: []core.Node{core.Text{
				ContentFunc: func() string { return localized(key) },
				Style:       core.Style{Color: core.RGB(fg), FontSize: 11, FontWeight: core.FontWeightNormal},
			}},
		}
	}

	// Header with the valley badge, title and subtitle.
	header := core.View{
		TestID: "new-game-header",
		Style:  row(10),
		Children: []core.Node{
			ui.Valley.Icon(42),
			core.View{Style: core.Style{Gap: 1}, Children: []core.Node{
				a.labelMedium("newGame.title", ui.Pine, 20),
				a.label("newGame.subtitle", ui.Brown, 11),
			}},
		},
	}

	// World seed row.
	seedFocused := a.newGameSeedFocused.Get()
	seedBorder := uint32(ui.Track)
	if seedFocused {
		seedBorder = ui.Accent
	}
	seedText := a.newGameSeedInput.Get()
	if seedFocused {
		seedText += "|"
	}
	seedBox := core.View{
		TestID: "new-game-seed-field",
		Style: core.Style{
			FlexGrow:       1,
			Height:         core.Pt(30),
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(ui.PaperLight),
			BorderWidth:    2,
			BorderColor:    core.RGB(seedBorder),
			CornerRadius:   8,
			Padding:        core.Symmetric(0, 9),
		},
		OnPressDown: func(core.PressEvent) {
			a.newGameSeedInput.Set(strconv.FormatUint(a.newGameSeed, 10))
			a.newGameSeedFocused.Set(true)
			a.newGameSeedReplace = true
			a.setNewGameError("")
			a.bumpNewGame()
		},
		Children: []core.Node{core.Text{
			TestID:  "new-game-seed-text",
			Content: seedText,
			Style:   core.Style{Color: core.RGB(ui.Pine), FontSize: 14, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
		}},
	}
	seedRow := core.View{
		TestID: "new-game-seed-row",
		Style:  row(8),
		Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(82)}, Children: []core.Node{a.labelMedium("newGame.seed", ui.BrownDeep, 12)}},
			seedBox,
			ui.SmallButton("new-game-random-seed", func() string { return localized("newGame.random") }, a.randomNewGameSeed, false),
		},
	}

	// World name row: controlled native text input so typing, IME composition
	// and paste work; only the field itself updates while typing.
	nameInput := core.Input{
		TestID: "new-game-name-input",
		Value: func() string {
			_ = a.newGameNameText.Get()
			if a.newGameName.Key != "" && presetWorldNameKey(a.newGameName.Key) {
				return a.displayWorldName(a.newGameName)
			}
			return a.newGameNameText.Get()
		},
		Placeholder: localized("newGame.namePlaceholder"),
		OnChange:    func(text string) { a.setNewGameNameText(text) },
		Style: core.Style{
			FlexGrow:         1,
			Height:           core.Pt(30),
			Background:       core.RGB(ui.PaperLight),
			BorderWidth:      1,
			BorderColor:      core.RGB(ui.PanelBorder),
			CornerRadius:     8,
			Padding:          core.Symmetric(0, 9),
			Color:            core.RGB(ui.Pine),
			FontSize:         14,
			FontWeight:       core.FontWeightMedium,
			PlaceholderColor: core.RGB(ui.BrownMuted),
			SelectionColor:   core.RGBA(ui.Brass, 0.35),
		},
	}
	nameRow := core.View{
		TestID: "new-game-name-row",
		Style:  row(8),
		Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(82)}, Children: []core.Node{a.labelMedium("newGame.name", ui.BrownDeep, 12)}},
			nameInput,
			ui.SmallButton("new-game-random-name", func() string { return localized("newGame.random") }, a.randomNewGameName, false),
		},
	}

	// Terrain preset chips.
	presetButtons := make([]core.Node, 0, len(terrainPresets))
	for i, p := range terrainPresets {
		index := i
		st := core.Style{
			MinWidth:       core.Pt(76),
			Height:         core.Pt(28),
			FlexGrow:       1,
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(ui.PaperLight),
			BorderWidth:    1,
			BorderColor:    core.RGB(ui.PanelBorder),
			CornerRadius:   8,
			Padding:        core.Symmetric(0, 6),
			Hover:          &core.Style{Background: core.RGB(ui.Track)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		}
		fg := uint32(ui.BrownDeep)
		if a.newGamePreset == index {
			st.Background = core.RGB(ui.Gold)
			st.BorderColor = core.RGB(ui.Brass)
			st.Hover = &core.Style{Background: core.RGB(0xffd987)}
			fg = ui.DarkText
		}
		presetButtons = append(presetButtons, base.Button{
			TestID:    p.id,
			LabelFunc: func() string { return localized(p.key) },
			OnPress:   func(core.PressEvent) { a.selectNewGamePreset(index) },
			Style:     st,
			Children: []core.Node{core.Text{
				ContentFunc: func() string { return localized(p.key) },
				Style:       core.Style{Color: core.RGB(fg), FontSize: 11, FontWeight: core.FontWeightNormal},
			}},
		})
	}
	presetRow := core.View{TestID: "new-game-presets", Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 5}, Children: presetButtons}

	// Five-step terrain rows. No sliders or numeric values are shown here.
	terrainRows := make([]core.Node, 0, terrainOptionCount)
	for optIdx, def := range terrainOptions {
		o := optIdx
		levels := make([]core.Node, 0, terrainLevelCount)
		for lv := 0; lv < terrainLevelCount; lv++ {
			level := lv
			id := "new-game-level-" + def.id + "-" + strconv.Itoa(level)
			levels = append(levels, segment(id, terrainLevelKeys[level], a.newGameLevels[o] == level, true, func() {
				a.setNewGameLevel(o, level)
			}))
		}
		terrainRows = append(terrainRows, core.View{
			TestID: "new-game-row-" + def.id,
			Style:  row(6),
			Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(82)}, Children: []core.Node{a.label(def.key, ui.BrownDeep, 12)}},
				core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, Gap: 4}, Children: levels},
			},
		})
	}

	children := []core.Node{
		header,
		nameRow,
		seedRow,
		core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
			a.labelMedium("newGame.preset", ui.BrownDeep, 12),
			presetRow,
		}},
		core.View{Style: core.Style{Gap: 4}, Children: append([]core.Node{a.labelMedium("newGame.terrain", ui.BrownDeep, 12)}, terrainRows...)},
	}
	if hasSave {
		children = append(children, core.View{
			TestID: "new-game-overwrite",
			Style: core.Style{
				Background:   core.RGBA(ui.Gold, 0.22),
				BorderWidth:  1,
				BorderColor:  core.RGBA(ui.Brass, 0.85),
				CornerRadius: 8,
				Padding:      core.Symmetric(6, 9),
			},
			Children: []core.Node{core.Text{
				TestID: "new-game-overwrite-text",
				ContentFunc: func() string {
					if a.locale != nil {
						_ = a.locale.Get()
					}
					return a.t("newGame.overwrite", l10n.Param("name", a.currentNewGameNameDisplay()))
				},
				Style: core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 11},
			}},
		})
	}
	children = append(children, core.Show{
		When: func() bool {
			if a.newGameErrorSig != nil {
				return a.newGameErrorSig.Get() != ""
			}
			return a.newGameError != ""
		},
		Then: func(cx *core.Scope) core.Node {
			return core.Text{
				TestID: "new-game-error",
				ContentFunc: func() string {
					if a.newGameErrorSig != nil {
						return a.newGameErrorSig.Get()
					}
					return a.newGameError
				},
				Style: core.Style{Color: core.RGB(0xa23b2b), FontSize: 11, FontWeight: core.FontWeightMedium},
			}
		},
	})

	backButton := base.Button{
		TestID:    "new-game-back",
		LabelFunc: func() string { return localized("newGame.back") },
		OnPress:   func(core.PressEvent) { a.closeNewGame() },
		Style: core.Style{
			Height:         core.Pt(34),
			Padding:        core.Symmetric(0, 15),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(ui.PaperLight),
			BorderWidth:    1.5,
			BorderColor:    core.RGB(ui.PanelBorder),
			CornerRadius:   9,
			Hover:          &core.Style{Background: core.RGB(ui.Track)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		},
		Children: []core.Node{core.Text{
			ContentFunc: func() string { return localized("newGame.back") },
			Style:       core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 13, FontWeight: core.FontWeightNormal},
		}},
	}
	startButton := base.Button{
		TestID:    "new-game-start",
		LabelFunc: func() string { return localized("newGame.start") },
		OnPress:   func(core.PressEvent) { a.startFromNewGame() },
		Style: core.Style{
			Height:         core.Pt(34),
			Padding:        core.Symmetric(0, 18),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(ui.Gold),
			BorderWidth:    1.5,
			BorderColor:    core.RGB(ui.Brass),
			CornerRadius:   9,
			Hover:          &core.Style{Background: core.RGB(0xffd987)},
			Active:         &core.Style{Opacity: core.Alpha(0.8)},
			ShadowColor:    core.RGBA(0x3a2a1b, 0.20),
			ShadowOffset:   core.Point{Y: 2},
			ShadowRadius:   3,
		},
		Children: []core.Node{core.Text{
			ContentFunc: func() string { return localized("newGame.start") },
			Style:       core.Style{Color: core.RGB(ui.DarkText), FontSize: 13, FontWeight: core.FontWeightMedium},
		}},
	}
	footer := core.View{
		TestID: "new-game-footer",
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            8,
		},
		Children: []core.Node{
			a.label("newGame.note", ui.Brown, 11),
			core.View{Style: row(8), Children: []core.Node{backButton, startButton}},
		},
	}
	children = append(children, footer)

	cardStyle := ui.PaperCard()
	cardStyle.Width = core.Pt(core.Points(cardW))
	cardStyle.Padding = core.Symmetric(16, 18)
	cardStyle.Gap = 8
	cardStyle.CornerRadius = 18
	cardStyle.ShadowColor = core.RGBA(0x08140f, 0.36)
	cardStyle.ShadowRadius = 18
	cardStyle.ShadowOffset = core.Point{Y: 6}
	card := ui.HoverCard("new-game-card", a.onHover, cardStyle, children...)

	wrap := titleOverlayStyle(winW)
	return core.View{
		TestID:   "title-screen",
		Style:    wrap,
		Children: []core.Node{card},
	}
}

// titleOverlayStyle is the dimmed backdrop shared by the title card and the
// new-game setup card: it keeps the live valley visible and anchors the paper
// card to the left on wide windows or centers it on narrow ones.
func titleOverlayStyle(winW float32) core.Style {
	wrap := ui.Fill()
	wrap.Direction = core.Row
	wrap.AlignItems = core.AlignCenter
	wrap.JustifyContent = core.JustifyCenter
	wrap.Background = core.RGBA(0x10231d, 0.16)
	wrap.Gradients = []core.Gradient{
		core.LinearGradient(96,
			core.RGBA(0x0b1f19, 0.90),
			core.RGBA(0x0b1f19, 0.52),
			core.RGBA(0x0b1f19, 0.04),
		),
	}
	if winW >= 900 {
		wrap.JustifyContent = core.JustifyStart
		wrap.Padding = core.Edges{Left: core.Points(max(72, winW*0.075)), Right: 24}
	} else {
		wrap.Padding = core.Symmetric(18, 12)
	}
	return wrap
}
