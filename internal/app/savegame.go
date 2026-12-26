package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/app/launch"
	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func l10nSlot(slot string) l10n.Arg { return l10n.Param("slot", slot) }

const (
	saveStorePrefix = "valleyhaven.saves"
	lastSaveKey     = "valleyhaven.last-save"
	defaultSaveSlot = "autosave"
	autoSaveDelay   = 600 * time.Millisecond
)

// gameMode separates the unrestricted sandbox from a regular new game. Both
// share the same valley core; future gameplay rules, goals and unlocks hang off
// this mode instead of forking the generator.
type gameMode uint8

const (
	modeSandbox gameMode = iota
	modeGame
)

func (m gameMode) String() string {
	if m == modeGame {
		return "game"
	}
	return "sandbox"
}

func parseGameMode(s string) gameMode {
	if strings.EqualFold(strings.TrimSpace(s), "game") {
		return modeGame
	}
	return modeSandbox
}

// saveHeader is stored beside the save payload so the title screen and
// --save listings can describe a slot without decoding the whole session.
type saveHeader struct {
	Mode       string `json:"mode"`
	NameKey    string `json:"nameKey,omitempty"`
	NameCustom string `json:"nameCustom,omitempty"`
	Seed       uint64 `json:"seed"`
	Season     int    `json:"season"`
	Structures int    `json:"structures"`
	SavedAt    int64  `json:"savedAt"`
}

type saveCamera struct {
	Yaw, Pitch, Dist float32
	TargetX, TargetZ float32
}

// saveGame is the persistent session state. Terrain and default props are
// regenerated deterministically from Params; only player structures and session
// state need to be stored.
type saveGame struct {
	Mode        string        `json:"mode"`
	NameKey     string        `json:"nameKey,omitempty"`
	NameCustom  string        `json:"nameCustom,omitempty"`
	Params      mapgen.Params `json:"params"`
	Sites       *build.Sites  `json:"sites,omitempty"`
	TimeOfDay   float32       `json:"timeOfDay"`
	TimePlaying bool          `json:"timePlaying"`
	Camera      *saveCamera   `json:"camera,omitempty"`
}

// initSaves creates the save store and keeps the last-slot pointer beside it.
func (a *valleyApp) initSaves(cx *core.Scope) {
	a.storage = cx.Storage()
	a.saveStore = save.NewStorageStore(a.storage, saveStorePrefix)
	cx.OnQuit(func(context.Context) { a.flushSave() })
}

// bootstrapLaunch applies --save/--sandbox/--game after the scope signals and
// save store exist. With no arguments it shows the title screen over the live
// generated valley backdrop.
func (a *valleyApp) bootstrapLaunch(cx *core.Scope) {
	opts := a.launch
	a.initSaves(cx)
	if a.titleOpen != nil {
		a.titleOpen.Set(true)
	}
	if a.titleNotice != nil {
		a.titleNotice.Set("")
	}
	switch {
	case opts.Save != "" && a.saveStore.Exists(opts.Save):
		if err := a.loadSave(opts.Save); err != nil {
			log.Printf("save load failed: slot=%q %v", opts.Save, err)
			a.ensureBackdropMap()
			a.setTitle(true, a.t("title.saveBroken", l10n.Param("slot", opts.Save)))
			return
		}
		return
	case opts.Save != "":
		// --save alone loads an existing slot; with --game/--sandbox it creates
		// that named slot when missing.
		if opts.Mode == launch.Title {
			a.ensureBackdropMap()
			a.setTitle(true, a.t("title.saveMissing", l10n.Param("slot", opts.Save)))
			return
		}
		a.startNewSession(a.launchGameMode(), a.sessionSeed(true), opts.Save, true)
		a.setTitle(false, "")
		return
	case opts.Mode == launch.Title:
		a.ensureBackdropMap()
		a.setTitle(true, "")
		return
	default:
		// newValleyApp already generated the direct-launch map with the CLI/env
		// seed. Just persist the initial game slot when needed and hide the
		// title, keeping the original first map revision for direct sandbox.
		a.saveDirty = false
		if a.saveSlot != "" {
			_ = a.saveSession()
		}
		a.logSession("session started")
		a.setTitle(false, "")
	}
}

func (a *valleyApp) launchGameMode() gameMode {
	if a.launch.Mode == launch.Game {
		return modeGame
	}
	return modeSandbox
}

func (a *valleyApp) defaultSlot() string {
	if a.launch.Mode == launch.Game {
		return defaultSaveSlot
	}
	return ""
}

// sessionSeed picks the seed for a directly launched or title-started session.
// Explicit CLI seeds win; sandbox keeps the base/default seed while a new game
// gets a fresh random seed unless one was provided.
func (a *valleyApp) sessionSeed(allowRandom bool) uint64 {
	if a.launch.SeedSet {
		return a.launch.Seed
	}
	if allowRandom && a.launch.Mode == launch.Game {
		return freshSeed()
	}
	return a.baseParams.Seed
}

func freshSeed() uint64 {
	next := uint64(time.Now().UnixNano())
	next ^= next >> 33
	next *= 0xff51afd7ed558ccd
	next ^= next >> 33
	return next%9_999_999_999 + 1
}

func (a *valleyApp) ensureBackdropMap() {
	if a.mapData != nil {
		return
	}
	a.params = a.params.Normalize()
	a.mapData = mapgen.Generate(a.params)
	a.params = a.mapData.Params
	a.mapDuration = a.mapData.Stats.Duration
	a.mapRev++
	a.logMap("map generated", "backdrop")
}

func (a *valleyApp) setTitle(open bool, notice string) {
	if open && a.loadingActive {
		a.cancelLoading()
	}
	if !open && a.previewOpen != nil && a.previewOpen.GetUntracked() {
		a.closeAssetsPreview()
	}
	a.clearUIHover()
	if a.titleOpen != nil {
		a.titleOpen.Update(func(bool) bool { return open })
	}
	if open {
		if a.newGameOpen != nil {
			a.newGameOpen.Set(false)
		}
		if a.newGameSeedFocused != nil {
			a.newGameSeedFocused.Set(false)
		}
		a.setNewGameError("")
		a.bumpNewGame()
	}
	if a.titleNotice != nil {
		a.titleNotice.Update(func(string) string { return notice })
	}
	if open {
		a.cancelPlaceTool()
		a.showPanel(panelNone)
		if a.seedFocused != nil {
			a.seedFocused.Set(false)
		}
	}
	a.bumpSaveTick()
}

// startNewSession creates a fresh map for the requested mode and slot, resets
// camera and time settings, then saves the initial state when the session is
// persistent.
func (a *valleyApp) startNewSession(mode gameMode, seed uint64, slot string, saveNow bool) {
	p := a.baseParams
	p.Seed = seed
	p.Sites = nil
	var name worldname.Name
	if mode == modeGame {
		name = worldname.Fallback(seed)
	}
	a.startSessionWithParams(mode, p, slot, saveNow, name)
}

// startSessionWithParams starts a fresh session from an explicit parameter
// snapshot. New Game uses this to apply the world setup choices; CLI launches
// use startNewSession's defaults. A regular game always opens in spring with
// the clock running, while sandbox keeps the debug/season overrides.
func (a *valleyApp) startSessionWithParams(mode gameMode, p mapgen.Params, slot string, saveNow bool, name worldname.Name) {
	a.cancelAsyncGeneration()
	a.cancelPlaceTool()
	a.showPanel(panelNone)
	a.transitioning = false
	a.render.CancelTransition()
	if mode == modeGame {
		p.Season = mapgen.SeasonSpring
	}
	p.Sites = nil
	p = p.Normalize()
	start := time.Now()
	m := mapgen.Generate(p)
	genTime := time.Since(start)
	a.installSessionMap(mode, m, genTime, slot, saveNow, name)
}

// installSessionMap adopts an already generated map as the active session,
// resets camera/time state and persists the initial autosave when requested.
// New-game loading calls it after background generation and the 1s minimum.
func (a *valleyApp) installSessionMap(mode gameMode, m *mapgen.Map, genTime time.Duration, slot string, saveNow bool, name worldname.Name) {
	a.mode = mode
	name = name.Normalized()
	if mode == modeGame && name.IsZero() {
		name = worldname.Fallback(m.Params.Seed)
	}
	if mode != modeGame {
		name = worldname.Name{}
	}
	a.worldName = name
	a.saveSlot = slot
	if mode == modeGame && a.saveSlot == "" {
		a.saveSlot = defaultSaveSlot
	}
	if slot != "" && a.saveStore != nil {
		if err := save.ValidateSlot(slot); err != nil {
			log.Printf("invalid save slot %q: %v", slot, err)
			a.saveSlot = ""
		}
	}
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = genTime
	a.timeOfDay = a.baseTimeOfDay
	a.lastTimeMinute = int(a.timeOfDay * 24 * 60)
	playing := a.timePlayingDefault
	if mode == modeGame {
		playing = true
	}
	if a.timePlaying != nil {
		a.timePlaying.Set(playing)
	}
	if a.timeTick != nil {
		a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.seedInput != nil {
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
	}
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.hudVisible != nil {
		a.hudVisible.Set(true)
	}
	a.cam.SetWorld(m.Params.Layout().Half)
	if mode == modeGame {
		a.cam.ResetGame(m)
	} else {
		a.cam.Reset()
	}
	a.saveDirty = false
	a.logMap("map generated", "new-"+mode.String())
	a.logSession("session started")
	if saveNow && a.saveSlot != "" {
		_ = a.saveSession()
	}
}

func (a *valleyApp) logSession(prefix string) {
	slot := a.saveSlot
	if slot == "" {
		slot = "-"
	}
	log.Printf("%s: mode=%s slot=%s seed=%d", prefix, a.mode, slot, a.params.Seed)
}

// loadSave restores a stored session, regenerating the deterministic terrain
// from Params and reapplying the saved player structures/time/camera.
func (a *valleyApp) loadSave(slot string) error {
	if err := save.ValidateSlot(slot); err != nil {
		return err
	}
	if a.saveStore == nil {
		return save.ErrNotFound
	}
	var data saveGame
	if err := a.saveStore.Load(slot, &data); err != nil {
		return err
	}
	if v := data.Params.LayoutVersion; v != mapgen.LayoutLegacy && v != mapgen.Layout480 {
		return fmt.Errorf("unsupported world layout version %d", v)
	}
	a.cancelAsyncGeneration()
	a.cancelPlaceTool()
	a.showPanel(panelNone)
	a.transitioning = false
	a.render.CancelTransition()
	a.mode = parseGameMode(data.Mode)
	a.saveSlot = slot
	params := data.Params.Normalize()
	params.Sites = data.Sites
	if params.Sites == nil {
		params.Sites = nil
	}
	name := worldname.Name{Key: data.NameKey, Custom: data.NameCustom}.Normalized()
	migratedName := false
	if a.mode == modeGame && name.IsZero() {
		name = worldname.Fallback(params.Seed)
		migratedName = true
	}
	a.worldName = name
	if migratedName {
		log.Printf("world name missing in save, assigned: slot=%q name=%q", slot, name.Key)
	}
	a.params = params
	start := time.Now()
	m := mapgen.Generate(a.params)
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = time.Since(start)
	if data.TimeOfDay > 0 && data.TimeOfDay < 1 {
		a.timeOfDay = data.TimeOfDay
	} else {
		a.timeOfDay = a.baseTimeOfDay
	}
	a.lastTimeMinute = int(a.timeOfDay * 24 * 60)
	playing := data.TimePlaying
	if a.timePlaying != nil {
		a.timePlaying.Set(playing)
	}
	if a.timeTick != nil {
		a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.seedInput != nil {
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
	}
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.hudVisible != nil {
		a.hudVisible.Set(true)
	}
	a.cam.SetWorld(m.Params.Layout().Half)
	if data.Camera != nil && data.Camera.Dist > 0 {
		a.cam.Yaw = data.Camera.Yaw
		a.cam.Pitch = data.Camera.Pitch
		a.cam.Dist = data.Camera.Dist
		a.cam.TargetX = data.Camera.TargetX
		a.cam.TargetZ = data.Camera.TargetZ
		a.cam.Clamp()
	} else {
		a.cam.Reset()
	}
	a.saveDirty = false
	a.recordLastSlot(slot)
	a.logMap("map restored", "save:"+slot)
	a.logSession("save loaded")
	a.setTitle(false, "")
	if migratedName {
		_ = a.saveSession()
	}
	return nil
}

// returnToTitle flushes pending changes and brings the main menu back over the
// current valley.
func (a *valleyApp) returnToTitle() {
	if a.settingsOpen != nil && a.settingsOpen.GetUntracked() {
		a.closeSettings()
	}
	if a.saveDirty {
		_ = a.saveSession()
	}
	a.cancelPlaceTool()
	a.showPanel(panelNone)
	if a.seedFocused != nil {
		a.seedFocused.Set(false)
	}
	a.cam.Reset()
	a.setTitle(true, "")
}

func (a *valleyApp) savedWorldName() worldname.Name {
	name := a.worldName.Normalized()
	if a.mode == modeGame && name.IsZero() {
		name = worldname.Fallback(a.params.Seed)
	}
	return name
}

func (a *valleyApp) saveData() saveGame {
	cam := &saveCamera{
		Yaw: a.cam.Yaw, Pitch: a.cam.Pitch, Dist: a.cam.Dist,
		TargetX: a.cam.TargetX, TargetZ: a.cam.TargetZ,
	}
	name := a.savedWorldName()
	return saveGame{
		Mode:        a.mode.String(),
		NameKey:     name.Key,
		NameCustom:  name.Custom,
		Params:      a.params,
		Sites:       a.params.Sites,
		TimeOfDay:   a.timeOfDay,
		TimePlaying: a.isTimePlaying(),
		Camera:      cam,
	}
}

func (a *valleyApp) saveHeader() saveHeader {
	sites := 0
	if a.params.Sites != nil {
		sites = len(a.params.Sites.Structures)
	}
	name := a.savedWorldName()
	return saveHeader{
		Mode:       a.mode.String(),
		NameKey:    name.Key,
		NameCustom: name.Custom,
		Seed:       a.params.Seed,
		Season:     a.params.Season,
		Structures: sites,
		SavedAt:    time.Now().Unix(),
	}
}

// saveSession writes the active session to its slot. Slots are small: params,
// player sites, time and camera only; terrain regenerates from the seed.
func (a *valleyApp) saveSession() error {
	if a.saveSlot == "" || a.saveStore == nil || a.mapData == nil {
		return nil
	}
	if err := a.saveStore.SaveWithHeader(a.saveSlot, a.saveHeader(), a.saveData()); err != nil {
		log.Printf("save failed: slot=%q %v", a.saveSlot, err)
		return err
	}
	a.saveDirty = false
	a.recordLastSlot(a.saveSlot)
	a.bumpSaveTick()
	log.Printf("session saved: mode=%s slot=%s seed=%d structures=%d time=%s",
		a.mode, a.saveSlot, a.params.Seed, a.saveHeader().Structures, environment.FormatClock(a.timeOfDay))
	return nil
}

func (a *valleyApp) recordLastSlot(slot string) {
	if slot == "" || a.storage == (core.Storage{}) {
		return
	}
	if err := a.storage.SetItem(lastSaveKey, slot); err != nil {
		log.Printf("record last save slot failed: %v", err)
	}
}

// touchSave marks session state for a debounced autosave. Sandbox sessions
// without an explicit slot stay ephemeral.
func (a *valleyApp) touchSave() {
	if a.saveSlot == "" {
		return
	}
	a.saveDirty = true
	a.saveDirtyAt = a.elapsed
}

func (a *valleyApp) flushSave() {
	if a.saveSlot != "" && a.saveStore != nil && a.mapData != nil {
		_ = a.saveSession()
	}
}

func (a *valleyApp) tickAutoSave() {
	if !a.saveDirty || a.saveSlot == "" || a.saveStore == nil {
		return
	}
	if a.titleOpen != nil && a.titleOpen.GetUntracked() {
		return
	}
	if a.transitioning || a.previewScheduled || a.previewDirty {
		return
	}
	if a.elapsed-a.saveDirtyAt < autoSaveDelay {
		return
	}
	_ = a.saveSession()
}

func (a *valleyApp) bumpSaveTick() {
	if a.saveTick != nil {
		a.saveTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// continueSlot returns the slot the title's Continue action should load.
func (a *valleyApp) continueSlot() (string, saveHeader, bool) {
	if a.saveStore == nil {
		return "", saveHeader{}, false
	}
	headers, _ := a.saveStore.Headers()
	pick := func(slot string) (string, saveHeader, bool) {
		slot = strings.TrimSpace(slot)
		if slot == "" || !a.saveStore.Exists(slot) {
			return "", saveHeader{}, false
		}
		var h saveHeader
		if raw, ok := headers[slot]; ok {
			_ = json.Unmarshal(raw, &h)
		}
		return slot, h, true
	}
	if a.storage != (core.Storage{}) {
		if slot, ok := a.storage.GetItem(lastSaveKey); ok {
			if s, h, found := pick(slot); found {
				return s, h, true
			}
		}
	}
	if s, h, found := pick(defaultSaveSlot); found {
		return s, h, true
	}
	slots, err := a.saveStore.Slots()
	if err == nil {
		for _, slot := range slots {
			if s, h, found := pick(slot); found {
				return s, h, true
			}
		}
	}
	return "", saveHeader{}, false
}

func headerWorldName(h saveHeader) worldname.Name {
	name := worldname.Name{Key: h.NameKey, Custom: h.NameCustom}.Normalized()
	if name.IsZero() && parseGameMode(h.Mode) == modeGame {
		name = worldname.Fallback(h.Seed)
	}
	return name
}

func (a *valleyApp) continueSummary() string {
	slot, h, ok := a.continueSlot()
	if !ok {
		return a.t("title.noSave")
	}
	modeKey := "subtitle"
	if parseGameMode(h.Mode) == modeGame {
		modeKey = "subtitle.game"
	}
	seasonKey := "season.summer"
	for _, s := range seasons {
		if s.value == h.Season {
			seasonKey = s.key
			break
		}
	}
	name := a.displayWorldName(headerWorldName(h))
	if name == "" {
		name = slot
	}
	return a.t("title.saveSummary",
		l10n.Param("name", name),
		l10n.Param("mode", a.t(modeKey)),
		l10n.Param("season", a.t(seasonKey)),
		l10n.Param("structures", strconv.Itoa(h.Structures)))
}
