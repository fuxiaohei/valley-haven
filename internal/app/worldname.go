package app

import (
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
