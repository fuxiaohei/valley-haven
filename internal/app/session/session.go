// Package session owns Valleyhaven's save data schema and pure session rules
// (game mode, slot metadata, world-name fallback). Storage/UI orchestration
// stays in the app package.
package session

import (
	"strings"

	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/build"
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
	Mode        string        `json:"mode"`
	NameKey     string        `json:"nameKey,omitempty"`
	NameCustom  string        `json:"nameCustom,omitempty"`
	Params      mapgen.Params `json:"params"`
	Sites       *build.Sites  `json:"sites,omitempty"`
	TimeOfDay   float32       `json:"timeOfDay"`
	TimePlaying bool          `json:"timePlaying"`
	Camera      *Camera       `json:"camera,omitempty"`
}
