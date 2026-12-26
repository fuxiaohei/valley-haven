package app

import (
	"strings"

	"valleyhaven/internal/app/worldname"
)

// displayWorldName resolves a worldname.Name for the current interface
// language.
func (a *valleyApp) displayWorldName(name worldname.Name) string {
	if a.locale != nil {
		_ = a.locale.Get()
	}
	name = name.Normalized()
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
	if name.Key != "" && worldname.IsPresetKey(name.Key) {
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
	name := worldname.Pick(freshSeed(), exclude)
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
	a.newGameName = worldname.Name{Custom: text}
	a.setNewGameError("")
}

// resolvedNewGameName validates the setup's current name for starting a world.
func (a *valleyApp) resolvedNewGameName() (worldname.Name, string) {
	if a.newGameName.Key != "" && worldname.IsPresetKey(a.newGameName.Key) {
		return worldname.Name{Key: a.newGameName.Key}, ""
	}
	current := ""
	if a.newGameNameText != nil {
		current = a.newGameNameText.GetUntracked()
	}
	if current == "" {
		current = a.newGameName.Custom
	}
	custom, errKey := worldname.ValidateText(current)
	if errKey != "" {
		return worldname.Name{}, errKey
	}
	return worldname.Name{Custom: custom}, ""
}
