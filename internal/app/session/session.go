// Package session owns Valleyhaven's save data schema and pure session rules
// (game mode, slot metadata, world-name fallback). Storage/UI orchestration
// stays in the app package.
package session

import (
	"math"
	"strings"

	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

const (
	StorePrefix = "valleyhaven.saves"
	LastSaveKey = "valleyhaven.last-save"
	DefaultSlot = "autosave"
)

// Mode separates the unrestricted sandbox from a regular new game.
type Mode uint8

const (
	Sandbox Mode = iota
	Game
)

func (m Mode) String() string {
	if m == Game {
		return "game"
	}
	return "sandbox"
}

// ParseMode parses a serialized game mode; unknown values fall back to sandbox.
func ParseMode(s string) Mode {
	if strings.EqualFold(strings.TrimSpace(s), "game") {
		return Game
	}
	return Sandbox
}

// Header is stored beside the save payload so title/continue summaries can
// describe a slot without decoding the full session.
type Header struct {
	Mode       string `json:"mode"`
	NameKey    string `json:"nameKey,omitempty"`
	NameCustom string `json:"nameCustom,omitempty"`
	Seed       uint64 `json:"seed"`
	Season     int    `json:"season"`
	Structures int    `json:"structures"`
	SavedAt    int64  `json:"savedAt"`
}

// HeaderWorldName resolves a saved header name, falling back to a deterministic
// preset name for old saves that predate world names.
func HeaderWorldName(h Header) worldname.Name {
	name := worldname.Name{Key: h.NameKey, Custom: h.NameCustom}.Normalized()
	if name.IsZero() {
		name = worldname.Fallback(h.Seed)
	}
	return name
}

// Camera stores the orbit-camera pose independently of the camera package.
type Camera struct {
	Yaw, Pitch, Dist float32
	TargetX, TargetZ float32
}

// SaveGame is the persistent session state. Terrain and natural props are
// regenerated deterministically from Params; only sites and session state are
// stored.
type SaveGame struct {
	Mode       string        `json:"mode"`
	NameKey    string        `json:"nameKey,omitempty"`
	NameCustom string        `json:"nameCustom,omitempty"`
	Params     mapgen.Params `json:"params"`
	Sites      *build.Sites  `json:"sites,omitempty"`
	// TimeOfDay is the legacy 0..1 fraction; WorldTimeUS is the accumulated
	// world clock in game microseconds. Pointers distinguish missing fields
	// from explicit zero values in older and newer saves.
	TimeOfDay   *float32 `json:"timeOfDay,omitempty"`
	WorldTimeUS *int64   `json:"worldTimeUS,omitempty"`
	TimePlaying bool     `json:"timePlaying"`
	Camera      *Camera  `json:"camera,omitempty"`
}

// ResolveWorldTimeUS returns the accumulated world clock in game microseconds
// to restore from a decoded save. A non-negative WorldTimeUS wins (including
// explicit zero), then a legacy TimeOfDay in [0,1) is placed on day 0 rounded
// to the nearest minute, then fallbackTimeOfDay supplies the fresh-session
// starting time. Invalid negative or out-of-range values are skipped rather
// than wrapped into a valid date.
func ResolveWorldTimeUS(save SaveGame, fallbackTimeOfDay float32) int64 {
	if save.WorldTimeUS != nil && *save.WorldTimeUS >= 0 {
		return *save.WorldTimeUS
	}
	if save.TimeOfDay != nil {
		if minute, ok := clockMinute(*save.TimeOfDay); ok {
			return int64(minute) * environment.MicrosecondsPerMinute
		}
	}
	if minute, ok := clockMinute(fallbackTimeOfDay); ok {
		return int64(minute) * environment.MicrosecondsPerMinute
	}
	minute, _ := clockMinute(environment.DefaultTimeOfDay)
	return int64(minute) * environment.MicrosecondsPerMinute
}

// clockMinute converts a 0..1 time-of-day fraction to the nearest integer
// clock minute, rejecting non-finite and out-of-range values so they cannot
// wrap around the 24-hour clock. Rounding up to midnight clamps to 23:59.
func clockMinute(tod float32) (int, bool) {
	f := float64(tod)
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f >= 1 {
		return 0, false
	}
	minute := int(math.Round(f * float64(environment.MinutesPerDay)))
	if minute < 0 {
		minute = 0
	}
	if minute >= environment.MinutesPerDay {
		minute = environment.MinutesPerDay - 1
	}
	return minute, true
}
