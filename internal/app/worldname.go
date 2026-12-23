package app

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxWorldNameRunes = 20

// worldNamePool lists the 40 preset valley names. Each key maps to a
// localized name pair under worldNames.<key> in strings/*.yaml.
var worldNamePool = []string{
	"morningmist", "pinewatch", "brooksong", "sunwarm",
	"moonwell", "windbell", "deersong", "cloudrest",
	"maplerise", "mistveil", "stonewell", "blossomrun",
	"starfall", "pinewind", "creekbend", "goldenreed",
	"snowcedar", "firefly", "lakemere", "birchlight",
	"mossgrove", "duskglow", "dawnbreak", "rainwhisper",
	"berrywild", "wheatwave", "birdrest", "autumnleaf",
	"springmeadow", "summerbough", "wintergreen", "clearpond",
	"timberbridge", "millwind", "stonebridge", "lanternbrook",
	"honeywood", "sheepfold", "belltone", "farview",
}

// worldName is a valley's player-facing name: either a localized preset key
// from worldNamePool or literal custom text entered by the player.
type worldName struct {
	Key    string `json:"key,omitempty"`
	Custom string `json:"custom,omitempty"`
}

func presetWorldNameKey(key string) bool {
	for _, candidate := range worldNamePool {
		if candidate == key {
			return true
		}
	}
	return false
}

func validateWorldNameText(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "newGame.nameEmpty"
	}
	if utf8.RuneCountInString(trimmed) > maxWorldNameRunes {
		return "", "newGame.nameTooLong"
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", "newGame.nameInvalid"
		}
	}
	return trimmed, ""
}

// normalized keeps only a valid preset key or valid custom text; an empty
// result means the world has no name yet.
func (n worldName) normalized() worldName {
	if presetWorldNameKey(n.Key) {
		return worldName{Key: n.Key}
	}
	if custom, errKey := validateWorldNameText(n.Custom); errKey == "" {
		return worldName{Custom: custom}
	}
	return worldName{}
}

func (n worldName) isZero() bool { return n.normalized().Key == "" && n.normalized().Custom == "" }

// fallbackWorldName assigns a deterministic preset name from the seed, used
// for CLI-created worlds and older saves that predate world names.
func fallbackWorldName(seed uint64) worldName {
	if len(worldNamePool) == 0 {
		return worldName{}
	}
	return worldName{Key: worldNamePool[seed%uint64(len(worldNamePool))]}
}

// randomWorldName picks a preset name different from excludeKey whenever
// possible, so opening the setup or pressing Random visibly changes the name.
func randomWorldName(excludeKey string) worldName {
	n := len(worldNamePool)
	if n == 0 {
		return worldName{}
	}
	start := int(freshSeed() % uint64(n))
	for i := 0; i < n; i++ {
		key := worldNamePool[(start+i)%n]
		if key != excludeKey {
			return worldName{Key: key}
		}
	}
	return worldName{Key: worldNamePool[0]}
}

// displayWorldName resolves a worldName for the current interface language.
func (a *valleyApp) displayWorldName(name worldName) string {
	if a.locale != nil {
		_ = a.locale.Get()
	}
	name = name.normalized()
	if name.Custom != "" {
		return name.Custom
	}
	if name.Key != "" {
		return a.t("worldNames." + name.Key)
	}
	return ""
}

func (a *valleyApp) currentNewGameNameDisplay() string {
	name := a.newGameName
	if name.Key != "" && presetWorldNameKey(name.Key) {
		return a.displayWorldName(name)
	}
	if a.newGameNameText != nil {
		if text := strings.TrimSpace(a.newGameNameText.Get()); text != "" {
			return text
		}
	}
	if text := strings.TrimSpace(name.Custom); text != "" {
		return text
	}
	if a.locale != nil {
		_ = a.locale.Get()
	}
	return a.t("newGame.unnamed")
}

// randomNewGameName replaces the setup name with another preset valley name.
func (a *valleyApp) randomNewGameName() {
	exclude := ""
	if a.newGameName.Key != "" {
		exclude = a.newGameName.Key
	}
	name := randomWorldName(exclude)
	a.newGameName = name
	if a.newGameNameText != nil {
		a.newGameNameText.Set(a.displayWorldName(name))
	}
	a.setNewGameError("")
	a.bumpNewGame()
}

// setNewGameNameText is the controlled name field's OnChange handler. It only
// updates the field signal and setup state, so typing never rebuilds/remounts
// the native input and keeps focus and IME composition intact.
func (a *valleyApp) setNewGameNameText(text string) {
	if a.newGameNameText != nil {
		a.newGameNameText.Set(text)
	}
	a.newGameName = worldName{Custom: text}
	a.setNewGameError("")
}

// resolvedNewGameName validates the setup's current name for starting a world.
func (a *valleyApp) resolvedNewGameName() (worldName, string) {
	if a.newGameName.Key != "" && presetWorldNameKey(a.newGameName.Key) {
		return worldName{Key: a.newGameName.Key}, ""
	}
	current := ""
	if a.newGameNameText != nil {
		current = a.newGameNameText.GetUntracked()
	}
	if current == "" {
		current = a.newGameName.Custom
	}
	custom, errKey := validateWorldNameText(current)
	if errKey != "" {
		return worldName{}, errKey
	}
	return worldName{Custom: custom}, ""
}
