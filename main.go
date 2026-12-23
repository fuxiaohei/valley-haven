// Command valleyhaven is the Valleyhaven valley map generator: an NSGo app
// whose map generation lives in internal/mapgen, rendering in internal/render,
// procedural assets in internal/assets, reusable UI in internal/ui and app
// wiring in internal/app.
package main

import (
	_ "embed"
	"os"

	"github.com/nsgo-dev/nsgo"
	"valleyhaven/internal/app"
)

// appIconPNG is the packaged application icon, also shown in the new-game
// loading screen so it stays the single source for the app logo.
//
//go:embed assets/Icon.png
var appIconPNG []byte

func main() {
	w, h := Project.WindowSize()
	nsgo.Run(app.Root(app.Config{
		Title:        Project.Title(),
		Name:         Project.Name,
		Version:      Project.AppVersion,
		WindowWidth:  w,
		WindowHeight: h,
		BindInput:    Project.BindInput,
		Args:         os.Args[1:],
		IconPNG:      appIconPNG,
	}),
		nsgo.WindowSize(Project.WindowSize()),
		nsgo.WindowConstraints(Project.WindowConstraints()),
		nsgo.Appearance(Project.Appearance()),
		nsgo.WindowTitleBar(Project.TitleBar(), app.TitleBarHeight),
		nsgo.Fonts(
			"fonts/MiSans-Regular.woff2",
			"fonts/MiSans-Semibold.woff2",
			"fonts/MiSans-Bold.woff2",
		),
	)
}
