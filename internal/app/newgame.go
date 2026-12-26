package app

import (
	"log"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/app/worldname"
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
	name := worldname.Pick(freshSeed(), a.newGameName.Key)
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
	p := mapgen.NewWorldParams()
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
// when the player chooses New Game. It follows the dark teal and warm paper
// startup reference: a centered gold-bordered panel, a valley crest header,
// an inner greige form sheet with illustrated preset chips, and a pair of
// footer buttons. Sandbox stays a separate title entry.
func (a *valleyApp) newGameScreen(cx *core.Scope, winW, winH float32) core.Node {
	if a.newGameTick != nil {
		_ = a.newGameTick.Get()
	}
	if a.saveTick != nil {
		_ = a.saveTick.Get()
	}
	_, _, hasSave := a.continueSlot()
	cx.Cleanup(func() { delete(a.uiHover, "new-game-card") })

	// The startup reference is authored at 1280x720 and scales cleanly up to
	// 1920x1080 (1.5x) and down to compact windows while preserving the
	// panel's proportions and spacing.
	scale := min(float32(1.5), float32(winH)/720)
	if wScale := float32(winW-24) / 596; wScale < scale {
		scale = wScale
	}
	if scale < 0.34 {
		scale = 0.34
	}
	pt := func(v float32) core.Points { return core.Points(v * scale) }
	sz := pt

	localized := func(key string) string {
		if a.locale != nil {
			_ = a.locale.Get()
		}
		return a.t(key)
	}

	// New-game palette sampled from docs/refs/jm-3-startup.png.
	const (
		ngTitle        = 0xf4c866
		ngSubtitle     = 0xc5dbce
		ngInner        = 0xd9d3c5
		ngCream        = 0xf5eee2
		ngCreamLight   = 0xfbf4e8
		ngChipBorder   = 0xc8b39a
		ngDivider      = 0x304f43
		ngInk          = 0x24493f
		ngInkSoft      = 0x356050
		ngSelectedText = 0xf8e5af
	)

	// World seed row with inline editing cursor and validation state.
	seedFocused := a.newGameSeedFocused.Get()
	seedBorder := uint32(ngChipBorder)
	if seedFocused {
		seedBorder = 0xc59b4d
	}
	seedText := a.newGameSeedInput.Get()
	if seedFocused {
		seedText += "|"
	}
	seedBox := core.View{
		TestID: "new-game-seed-field",
		Style: core.Style{
			FlexGrow:       1,
			Height:         core.Pt(pt(25)),
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(ngCreamLight),
			BorderWidth:    pt(1),
			BorderColor:    core.RGB(seedBorder),
			CornerRadius:   pt(7),
			Padding:        core.Symmetric(0, pt(9)),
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
			Style:   core.Style{Color: core.RGB(ngInk), FontSize: sz(12.5), FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
		}},
	}

	// Random buttons pair a small green grid glyph with the label, matching
	// the reference chips beside both fields.
	randomButton := func(id string, onPress func()) core.Node {
		return base.Button{
			TestID:    id,
			LabelFunc: func() string { return localized("newGame.random") },
			OnPress:   func(core.PressEvent) { onPress() },
			Style: core.Style{
				Width:          core.Pt(pt(90)),
				Height:         core.Pt(pt(25)),
				Padding:        core.Symmetric(0, pt(8)),
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            pt(5),
				Background:     core.RGB(ngCream),
				Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0xfcf5e9, 1), core.RGBA(0xeee4d2, 1))},
				BorderWidth:    pt(1),
				BorderColor:    core.RGB(ngChipBorder),
				CornerRadius:   pt(7),
				Hover:          &core.Style{Background: core.RGB(0xfff8eb), BorderColor: core.RGB(0xd3ad67)},
				Active:         &core.Style{Opacity: core.Alpha(0.80)},
			},
			Children: []core.Node{
				ui.GlyphGrid.Icon(pt(14), ngInkSoft),
				core.Text{
					ContentFunc: func() string { return localized("newGame.random") },
					Style:       core.Style{Color: core.RGB(ngInk), FontSize: sz(12), FontWeight: core.FontWeightMedium},
				},
			},
		}
	}

	fieldLabel := func(key string) core.Node {
		return core.Text{
			ContentFunc: func() string { return localized(key) },
			Style:       core.Style{Color: core.RGB(ngInk), FontSize: sz(12), FontWeight: core.FontWeightMedium, Margin: core.Edges{Bottom: pt(4)}},
		}
	}

	nameInput := core.Input{
		TestID: "new-game-name-input",
		Value: func() string {
			_ = a.newGameNameText.Get()
			if a.newGameName.Key != "" && worldname.IsPresetKey(a.newGameName.Key) {
				return a.displayWorldName(a.newGameName)
			}
			return a.newGameNameText.Get()
		},
		Placeholder: localized("newGame.namePlaceholder"),
		OnChange:    func(text string) { a.setNewGameNameText(text) },
		Style: core.Style{
			FlexGrow:         1,
			Height:           core.Pt(pt(25)),
			Background:       core.RGB(ngCreamLight),
			BorderWidth:      pt(1),
			BorderColor:      core.RGB(ngChipBorder),
			CornerRadius:     pt(7),
			Padding:          core.Symmetric(0, pt(9)),
			Color:            core.RGB(ngInk),
			FontSize:         sz(12.5),
			FontWeight:       core.FontWeightMedium,
			PlaceholderColor: core.RGB(ui.BrownMuted),
			SelectionColor:   core.RGBA(ui.Brass, 0.35),
		},
	}
	nameRow := core.View{
		TestID: "new-game-name-row",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        pt(8),
		},
		Children: []core.Node{
			nameInput,
			randomButton("new-game-random-name", a.randomNewGameName),
		},
	}
	nameGroup := core.View{
		Style: core.Style{Gap: 0, Margin: core.Edges{Bottom: pt(9)}},
		Children: []core.Node{
			fieldLabel("newGame.name"),
			nameRow,
		},
	}

	seedRow := core.View{
		TestID: "new-game-seed-row",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        pt(8),
		},
		Children: []core.Node{
			seedBox,
			randomButton("new-game-random-seed", a.randomNewGameSeed),
		},
	}
	seedGroup := core.View{
		Style: core.Style{Gap: 0},
		Children: []core.Node{
			fieldLabel("newGame.seed"),
			seedRow,
		},
	}

	fieldDivider := func() core.Node {
		return core.View{
			Style: core.Style{
				Height:     core.Pt(pt(1)),
				Background: core.RGBA(ngDivider, 0.26),
				Margin:     core.Edges{Top: pt(10), Bottom: pt(10)},
			},
		}
	}

	// Terrain presets as illustrated chips.
	presetArt := [...]ui.PresetArt{ui.PresetValley, ui.PresetOpen, ui.PresetHigh, ui.PresetForest, ui.PresetLake}
	presetButtons := make([]core.Node, 0, len(terrainPresets))
	for i, preset := range terrainPresets {
		index := i
		selected := a.newGamePreset == index
		st := core.Style{
			FlexGrow:       1,
			MinWidth:       core.Pt(0),
			Height:         core.Pt(pt(33)),
			Padding:        core.Symmetric(0, pt(4)),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            pt(4),
			Background:     core.RGB(ngCream),
			Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0xfcf5e9, 1), core.RGBA(0xeee4d2, 1))},
			BorderWidth:    pt(1),
			BorderColor:    core.RGB(ngChipBorder),
			CornerRadius:   pt(7),
			Hover:          &core.Style{Background: core.RGB(0xfff8eb), BorderColor: core.RGB(0xd3ad67)},
			Active:         &core.Style{Opacity: core.Alpha(0.80)},
		}
		fg := uint32(ngInk)
		if selected {
			st.Background = core.RGB(0xf3d58f)
			st.Gradients = []core.Gradient{core.LinearGradient(180, core.RGBA(0xfae2a5, 1), core.RGBA(0xefc86d, 1))}
			st.BorderColor = core.RGB(0xc99b4c)
			st.BorderWidth = pt(1.2)
			st.Hover = &core.Style{Background: core.RGB(0xf9dc97)}
			st.ShadowColor = core.RGBA(0x8e682e, 0.20)
			st.ShadowOffset = core.Point{Y: pt(1)}
			st.ShadowRadius = pt(2)
			fg = 0x2d4b3c
		}
		key := preset.key
		presetButtons = append(presetButtons, base.Button{
			TestID:    preset.id,
			LabelFunc: func() string { return localized(key) },
			OnPress:   func(core.PressEvent) { a.selectNewGamePreset(index) },
			Style:     st,
			Children: []core.Node{
				presetArt[i].Icon(pt(26)),
				core.Text{
					ContentFunc:          func() string { return localized(key) },
					MaxLines:             1,
					AdjustsFontSizeToFit: true,
					MinimumFontScale:     0.72,
					Style:                core.Style{Color: core.RGB(fg), FontSize: sz(10.5), FontWeight: core.FontWeightMedium},
				},
			},
		})
	}
	presetRow := core.View{
		TestID: "new-game-presets",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignStretch,
			Gap:        pt(5),
			Margin:     core.Edges{Top: pt(6)},
		},
		Children: presetButtons,
	}
	presetPill := core.View{
		Style: core.Style{
			AlignSelf:    core.AlignStart,
			Background:   core.RGB(0xf1ebdf),
			BorderWidth:  pt(1),
			BorderColor:  core.RGBA(0xb9a88f, 0.55),
			CornerRadius: pt(7),
			Padding:      core.Symmetric(pt(3), pt(10)),
		},
		Children: []core.Node{core.Text{
			ContentFunc: func() string { return localized("newGame.preset") },
			Style:       core.Style{Color: core.RGB(ngInk), FontSize: sz(11.5), FontWeight: core.FontWeightMedium},
		}},
	}
	presetGroup := core.View{
		Style:    core.Style{Gap: 0},
		Children: []core.Node{presetPill, presetRow},
	}

	// Five-step terrain rows inside a lighter cream inset card.
	terrainRows := make([]core.Node, 0, terrainOptionCount)
	for optIdx, def := range terrainOptions {
		o := optIdx
		levels := make([]core.Node, 0, terrainLevelCount)
		for lv := 0; lv < terrainLevelCount; lv++ {
			level := lv
			selected := a.newGameLevels[o] == level
			st := core.Style{
				FlexGrow:       1,
				MinWidth:       core.Pt(0),
				Height:         core.Pt(pt(23)),
				Padding:        core.Symmetric(0, pt(2)),
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Background:     core.RGB(0xf8f1e5),
				BorderWidth:    pt(1),
				BorderColor:    core.RGB(ngChipBorder),
				CornerRadius:   pt(6),
				Hover:          &core.Style{Background: core.RGB(0xfff9ec), BorderColor: core.RGB(0xd3ad67)},
				Active:         &core.Style{Opacity: core.Alpha(0.80)},
			}
			fg := uint32(0x294b40)
			if selected {
				st.Background = core.RGB(0x2d5a4d)
				st.Gradients = []core.Gradient{core.LinearGradient(180, core.RGBA(0x396c5c, 1), core.RGBA(0x274f45, 1))}
				st.BorderColor = core.RGB(0xd2a858)
				st.BorderWidth = pt(1.2)
				st.Hover = &core.Style{Background: core.RGB(0x336254)}
				st.ShadowColor = core.RGBA(0x10291f, 0.22)
				st.ShadowOffset = core.Point{Y: pt(1)}
				st.ShadowRadius = pt(2)
				fg = ngSelectedText
			}
			key := terrainLevelKeys[level]
			levels = append(levels, base.Button{
				TestID:    "new-game-level-" + def.id + "-" + strconv.Itoa(level),
				LabelFunc: func() string { return localized(key) },
				OnPress:   func(core.PressEvent) { a.setNewGameLevel(o, level) },
				Style:     st,
				Children: []core.Node{core.Text{
					ContentFunc:          func() string { return localized(key) },
					MaxLines:             1,
					AdjustsFontSizeToFit: true,
					MinimumFontScale:     0.72,
					Style:                core.Style{Color: core.RGB(fg), FontSize: sz(10.5), FontWeight: core.FontWeightMedium},
				}},
			})
		}
		rowKey := def.key
		label := core.View{
			Style: core.Style{
				Width:          core.Pt(pt(86)),
				Height:         core.Pt(pt(23)),
				FlexShrink:     core.NoShrink,
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Background:     core.RGB(0xf8f1e5),
				BorderWidth:    pt(1),
				BorderColor:    core.RGB(ngChipBorder),
				CornerRadius:   pt(6),
				Padding:        core.Symmetric(0, pt(4)),
			},
			Children: []core.Node{core.Text{
				ContentFunc:          func() string { return localized(rowKey) },
				MaxLines:             1,
				AdjustsFontSizeToFit: true,
				MinimumFontScale:     0.74,
				Style:                core.Style{Color: core.RGB(ngInk), FontSize: sz(10.5), FontWeight: core.FontWeightMedium},
			}},
		}
		terrainRows = append(terrainRows, core.View{
			TestID: "new-game-row-" + def.id,
			Style: core.Style{
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				Gap:        pt(5),
			},
			Children: []core.Node{
				label,
				core.View{
					Style:    core.Style{FlexGrow: 1, MinWidth: core.Pt(0), Direction: core.Row, Gap: pt(4)},
					Children: levels,
				},
			},
		})
	}
	terrainBox := core.View{
		TestID: "new-game-terrain-options",
		Style: core.Style{
			Direction:    core.Column,
			AlignItems:   core.AlignStretch,
			Gap:          pt(4.5),
			Padding:      core.Symmetric(pt(9), pt(11)),
			Background:   core.RGB(0xf4ede0),
			BorderWidth:  pt(1),
			BorderColor:  core.RGBA(0xb9a88f, 0.32),
			CornerRadius: pt(9),
			ShadowColor:  core.RGBA(0x4b3b2a, 0.12),
			ShadowOffset: core.Point{Y: pt(1)},
			ShadowRadius: pt(2),
		},
		Children: append([]core.Node{core.Text{
			ContentFunc: func() string { return localized("newGame.terrain") },
			Style:       core.Style{Color: core.RGB(ngInk), FontSize: sz(11.5), FontWeight: core.FontWeightMedium},
		}}, terrainRows...),
	}

	innerChildren := []core.Node{
		nameGroup,
		seedGroup,
		fieldDivider(),
		presetGroup,
		fieldDivider(),
		terrainBox,
	}
	if hasSave {
		innerChildren = append(innerChildren, core.View{
			TestID: "new-game-overwrite",
			Style: core.Style{
				Margin:       core.Edges{Top: pt(8)},
				Background:   core.RGBA(0xf4c665, 0.32),
				BorderWidth:  pt(1),
				BorderColor:  core.RGBA(0xc39b54, 0.85),
				CornerRadius: pt(7),
				Padding:      core.Symmetric(pt(5), pt(9)),
			},
			Children: []core.Node{core.Text{
				TestID: "new-game-overwrite-text",
				ContentFunc: func() string {
					if a.locale != nil {
						_ = a.locale.Get()
					}
					return a.t("newGame.overwrite", l10n.Param("name", a.currentNewGameNameDisplay()))
				},
				Style: core.Style{Color: core.RGB(0x5b4125), FontSize: sz(10.5)},
			}},
		})
	}
	innerChildren = append(innerChildren, core.Show{
		When: func() bool {
			if a.newGameErrorSig != nil {
				return a.newGameErrorSig.Get() != ""
			}
			return a.newGameError != ""
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{
					Margin:       core.Edges{Top: pt(8)},
					Background:   core.RGBA(0xb54d37, 0.12),
					BorderWidth:  pt(1),
					BorderColor:  core.RGBA(0xa23b2b, 0.55),
					CornerRadius: pt(7),
					Padding:      core.Symmetric(pt(5), pt(9)),
				},
				Children: []core.Node{core.Text{
					TestID: "new-game-error",
					ContentFunc: func() string {
						if a.newGameErrorSig != nil {
							return a.newGameErrorSig.Get()
						}
						return a.newGameError
					},
					Style: core.Style{Color: core.RGB(0x8f3022), FontSize: sz(10.5), FontWeight: core.FontWeightMedium},
				}},
			}
		},
	})

	innerPanel := core.View{
		TestID: "new-game-form-panel",
		Style: core.Style{
			Width:        core.Pct(100),
			Direction:    core.Column,
			AlignItems:   core.AlignStretch,
			Padding:      core.Edges{Top: pt(13), Right: pt(16), Bottom: pt(13.3), Left: pt(16)},
			Background:   core.RGB(ngInner),
			BorderWidth:  pt(1),
			BorderColor:  core.RGBA(0xbfb6a5, 0.72),
			CornerRadius: pt(10),
			ShadowColor:  core.RGBA(0x10261f, 0.24),
			ShadowOffset: core.Point{Y: pt(2)},
			ShadowRadius: pt(4),
		},
		Children: innerChildren,
	}

	// Centered crest header, echoing the settings panel's badge/title block.
	header := core.View{
		TestID: "new-game-header",
		Style:  core.Style{AlignItems: core.AlignCenter, Gap: 0},
		Children: []core.Node{
			ui.ValleyCrest(pt(66)),
			core.Text{
				TestID:      "new-game-title",
				ContentFunc: func() string { return localized("newGame.title") },
				Style: core.Style{
					Color:            core.RGB(ngTitle),
					FontSize:         sz(32),
					LineHeight:       pt(36),
					FontWeight:       core.FontWeightBold,
					LetterSpacing:    sz(1.4),
					Margin:           core.Edges{Top: pt(0)},
					TextShadowColor:  core.RGBA(0x102820, 0.60),
					TextShadowOffset: core.Point{Y: pt(2)},
					TextShadowRadius: pt(4),
				},
			},
			core.Text{
				TestID:      "new-game-subtitle",
				ContentFunc: func() string { return localized("newGame.subtitle") },
				Style: core.Style{
					Color:            core.RGB(ngSubtitle),
					FontSize:         sz(12),
					LineHeight:       pt(16),
					Margin:           core.Edges{Top: pt(0)},
					TextShadowColor:  core.RGBA(0x0c231d, 0.35),
					TextShadowOffset: core.Point{Y: pt(1)},
					TextShadowRadius: pt(2),
				},
			},
		},
	}

	backButton := base.Button{
		TestID:    "new-game-back",
		LabelFunc: func() string { return localized("newGame.back") },
		OnPress:   func(core.PressEvent) { a.closeNewGame() },
		Style: core.Style{
			Width:          core.Pt(pt(112)),
			Height:         core.Pt(pt(36.5)),
			Padding:        core.Symmetric(0, pt(10)),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            pt(7),
			Background:     core.RGB(0xf7eddc),
			Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0xfcf6e9, 1), core.RGBA(0xeee2ce, 1))},
			BorderWidth:    pt(1.2),
			BorderColor:    core.RGB(0xd4b57d),
			CornerRadius:   pt(8),
			Hover:          &core.Style{Background: core.RGB(0xfff9ee), BorderColor: core.RGB(0xe5c181)},
			Active:         &core.Style{Opacity: core.Alpha(0.80)},
			ShadowColor:    core.RGBA(0x10251d, 0.34),
			ShadowOffset:   core.Point{Y: pt(2)},
			ShadowRadius:   pt(4),
		},
		Children: []core.Node{
			ui.GlyphReturn.Icon(pt(16), 0x294e42),
			core.Text{
				ContentFunc: func() string { return localized("newGame.back") },
				Style:       core.Style{Color: core.RGB(0x294c40), FontSize: sz(12.5), FontWeight: core.FontWeightMedium},
			},
		},
	}
	startButton := base.Button{
		TestID:    "new-game-start",
		LabelFunc: func() string { return localized("newGame.start") },
		OnPress:   func(core.PressEvent) { a.startFromNewGame() },
		Style: core.Style{
			Width:          core.Pt(pt(168)),
			Height:         core.Pt(pt(36.5)),
			Padding:        core.Symmetric(0, pt(10)),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            pt(8),
			Background:     core.RGB(0xedc15f),
			Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0xf9d784, 1), core.RGBA(0xe6b54f, 1))},
			BorderWidth:    pt(1.4),
			BorderColor:    core.RGB(0xd2a34d),
			CornerRadius:   pt(8),
			Hover:          &core.Style{Background: core.RGB(0xf9d98a), BorderColor: core.RGB(0xe1b25a)},
			Active:         &core.Style{Opacity: core.Alpha(0.82)},
			ShadowColor:    core.RGBA(0x0c211a, 0.40),
			ShadowOffset:   core.Point{Y: pt(2)},
			ShadowRadius:   pt(4),
		},
		Children: []core.Node{
			ui.GlyphArrowRight.Icon(pt(17), 0x2f4a2b),
			core.Text{
				ContentFunc:          func() string { return localized("newGame.start") },
				MaxLines:             1,
				AdjustsFontSizeToFit: true,
				MinimumFontScale:     0.80,
				Style:                core.Style{Color: core.RGB(0x2d482c), FontSize: sz(13.5), FontWeight: core.FontWeightBold},
			},
		},
	}
	footer := core.View{
		TestID: "new-game-footer",
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            pt(12),
			Margin:         core.Edges{Top: pt(11.5)},
		},
		Children: []core.Node{backButton, startButton},
	}

	cardChildren := []core.Node{
		header,
		core.View{Style: core.Style{Height: core.Pt(pt(10.5))}},
		innerPanel,
		footer,
		// Small brass ridge flourish at the panel's bottom-right corner.
		core.View{
			PointerEvents: core.PointerEventsNone,
			Style: core.Style{
				Position: core.Absolute,
				Right:    core.Pt(pt(22)),
				Bottom:   core.Pt(pt(13)),
			},
			Children: []core.Node{ui.RidgeMotif(pt(56), pt(27))},
		},
	}

	cardStyle := core.Style{
		Width:        core.Pt(pt(596)),
		Direction:    core.Column,
		AlignItems:   core.AlignCenter,
		Padding:      core.Edges{Top: pt(12.5), Right: pt(20), Bottom: pt(20), Left: pt(20)},
		Background:   core.RGB(0x244b49),
		Gradients:    []core.Gradient{core.LinearGradient(163, core.RGBA(0x2c5452, 1), core.RGBA(0x264848, 1))},
		BorderWidth:  pt(1.6),
		BorderColor:  core.RGB(0xc8a15a),
		CornerRadius: pt(18),
		ShadowColor:  core.RGBA(0x040e0b, 0.62),
		ShadowOffset: core.Point{Y: pt(10)},
		ShadowRadius: pt(30),
	}
	card := ui.HoverCard("new-game-card", a.onHover, cardStyle, cardChildren...)

	wrap := ui.Fill()
	wrap.Direction = core.Row
	wrap.AlignItems = core.AlignCenter
	wrap.JustifyContent = core.JustifyCenter
	wrap.Background = core.RGBA(0x061814, 0.72)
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
