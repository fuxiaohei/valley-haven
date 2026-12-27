package app

import (
	"log"
	"strconv"
	"strings"
	"time"

	"valleyhaven/internal/mapgen"
)

func (a *valleyApp) randomizeSeed() {
	if a.mode == modeGame {
		// Regular games keep the seed chosen when the valley was generated.
		return
	}
	a.Hud.CloseBuildMenu()
	// Mix wall-clock time so repeated presses give different maps; the seed is
	// still a normal deterministic map seed once chosen. Keep it within ten
	// decimal digits so it fits the seed field without wrapping.
	next := uint64(time.Now().UnixNano()) ^ uint64(len(a.mapData.Trees))*0x9e3779b1
	next ^= next >> 33
	next = next%9_999_999_999 + 1
	a.params.Seed = next
	a.params.Sites = nil
	a.Place.CancelSelection()
	if a.seedInput != nil {
		a.seedInput.Set(strconv.FormatUint(next, 10))
	}
	a.resetWeatherManual()
	a.Gen.Regenerate()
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
	a.Place.CancelSelection()
	a.resetWeatherManual()
	a.Gen.Regenerate()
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
		a.Place.CancelSelection()
	}
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.syncWeatherManualSeason(old.Season)
}

func geometryKeyChanged(old, next mapgen.Params) bool {
	return old.Seed != next.Seed ||
		old.ValleySize != next.ValleySize ||
		old.MountainHeight != next.MountainHeight ||
		old.WaterLevel != next.WaterLevel ||
		old.ValleyRelief != next.ValleyRelief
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
