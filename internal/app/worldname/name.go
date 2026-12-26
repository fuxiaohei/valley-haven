// Package worldname owns Valleyhaven's preset/custom valley-name values,
// validation and preset selection. It is pure Go with no NSGo or app state.
package worldname

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxRunes is the maximum length of a custom world name in Unicode runes.
const MaxRunes = 20

// Name is a valley's player-facing name: either a localized preset key from
// the built-in pool or literal custom text entered by the player.
type Name struct {
	Key    string `json:"key,omitempty"`
	Custom string `json:"custom,omitempty"`
}

// ValidateText trims raw custom text and checks emptiness, rune length and
// control characters. The second result is a localization error key, empty
// when valid.
func ValidateText(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "newGame.nameEmpty"
	}
	if utf8.RuneCountInString(trimmed) > MaxRunes {
		return "", "newGame.nameTooLong"
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", "newGame.nameInvalid"
		}
	}
	return trimmed, ""
}

// Normalized keeps only a valid preset key or valid custom text; an empty
// result means the world has no name yet.
func (n Name) Normalized() Name {
	if IsPresetKey(n.Key) {
		return Name{Key: n.Key}
	}
	if custom, errKey := ValidateText(n.Custom); errKey == "" {
		return Name{Custom: custom}
	}
	return Name{}
}

// IsZero reports whether the name has no valid preset key or custom text.
func (n Name) IsZero() bool {
	normalized := n.Normalized()
	return normalized.Key == "" && normalized.Custom == ""
}
