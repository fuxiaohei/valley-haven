package artreview

import (
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
)

// TestWindReviewProbe logs actual LastFallingCount values for the fixed review
// cameras so the chosen animation seconds are evidence-based. It is a
// developer probe only: set VALLEYHAVEN_WIND_PROBE=1 to run.
func TestWindReviewProbe(t *testing.T) {
	if os.Getenv("VALLEYHAVEN_WIND_PROBE") == "" {
		t.Skip("set VALLEYHAVEN_WIND_PROBE=1 to probe falling counts at review animation seconds")
	}
	run := func(name string, season int, setup func(app *nsgotest.App, a *valleyApp)) {
		t.Run(name, func(t *testing.T) {
			t.Setenv("VALLEYHAVEN_ART_SEASON", fmt.Sprint(season))
			artLockEnvAt(t, t.TempDir()+"/probe.png", "10:05")
			windReviewApplyOverrides(t)
			app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
			artCheckTerrain(t, a)
			setup(app, a)
			// Settle LOD/visibility around the review camera first.
			for i := 0; i < 8; i++ {
				a.SetElapsed(2 * time.Second)
				a.SetAnimationTime(2 * time.Second)
				app.Advance(10 * time.Millisecond)
			}
			var line string
			for ti := 0; ti <= 340; ti += 5 {
				anim := float32(ti) / 10
				a.SetElapsed(time.Duration(anim)*time.Second - 10*time.Millisecond)
				a.SetAnimationTime(time.Duration(anim) * time.Second)
				app.Advance(10 * time.Millisecond)
				line += fmt.Sprintf("%.1f:%d ", anim, a.Render().LastFallingCount())
			}
			log.Printf("WIND_PROBE %s %s", name, line)
		})
	}
	run("top", 2, func(app *nsgotest.App, a *valleyApp) {
		_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
		scene := artScenes["village"]
		a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
		a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
		a.Cam().Clamp()
	})
	run("spring", 4, func(app *nsgotest.App, a *valleyApp) {
		artPlaceVillageShifted(t, app, a)
		a.Cam().TargetX, a.Cam().TargetZ = 2.5, 34.0
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 30, -0.62, 0.72
		a.Cam().Clamp()
	})
	run("late", 3, func(app *nsgotest.App, a *valleyApp) {
		a.Cam().TargetX, a.Cam().TargetZ = -46.5, 18.5
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 34, -0.62, 0.84
		a.Cam().Clamp()
	})
}
