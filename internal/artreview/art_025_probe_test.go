package artreview

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mesh"
)

// TestAmbientLifeProbe logs the 0.2.5 village/window/schedule facts used to
// pick the review frames. It renders nothing; set VALLEYHAVEN_LIFE_PROBE=1.
func TestAmbientLifeProbe(t *testing.T) {
	if os.Getenv("VALLEYHAVEN_LIFE_PROBE") == "" {
		t.Skip("set VALLEYHAVEN_LIFE_PROBE=1 to log the 0.2.5 review scene facts")
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	artLockEnvAt(t, filepath.Join(t.TempDir(), "life-probe.png"), "19:00")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("probe scene has no generated map")
	}
	placed, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	log.Printf("LIFE_PROBE village shift=(%d,%d) target=(%.2f,%.2f)", shiftX, shiftZ, a.Cam().TargetX, a.Cam().TargetZ)
	for i := range placed {
		st := &placed[i]
		if st.Kind != build.StructureCottage {
			continue
		}
		log.Printf("LIFE_PROBE structure cottage=%d seed=%d pos=(%.2f,%.2f,%.2f)", i, st.Seed, st.Pos.X, st.Pos.Y, st.Pos.Z)
		for j, h := range st.Huts {
			log.Printf("LIFE_PROBE cottage=%d hut=%d seed=%d pos=(%.1f,%.1f) right=(%.2f,%.2f) front=(%.2f,%.2f) step=%d",
				i, j, h.Seed, h.Pos.X, h.Pos.Z, h.Right.X, h.Right.Z, -h.Right.Z, h.Right.X, buildmesh.YardLampStep(st))
		}
	}
	// Window lamp weights at the three review clock times for each yard.
	for _, minute := range []float32{18*60 + 15, 19 * 60, 20*60 + 15} {
		life := environment.AmbientLifeAt(a.Map().Params.Seed, int64(minute)*environment.MicrosecondsPerMinute, a.Map().Params.Season, environment.WeatherLocked(environment.WeatherClear))
		log.Printf("LIFE_PROBE clock=%.0fmin dusk=%.3f dawn=%.3f life=(f%.2f,b%.2f,br%.2f)", minute, life.WindowDusk, life.WindowDawn, life.FireflyActivity, life.ButterflyActivity, life.BirdActivity)
	}
	for salt := uint64(1); salt <= 16; salt++ {
		var steps []int
		for i := range placed {
			st := &placed[i]
			if st.Kind != build.StructureCottage {
				continue
			}
			steps = append(steps, int(mesh.Hash(st.Seed^salt*0x9e3779b97f4a7c15)*buildmesh.LampSteps))
		}
		log.Printf("LIFE_PROBE salt=%d steps=%v", salt, steps)
	}
	for i := range placed {
		st := &placed[i]
		if st.Kind != build.StructureCottage {
			continue
		}
		step := buildmesh.YardLampStep(st)
		weight := func(dusk, dawn float32) float32 {
			start := float32(step) / float32(buildmesh.LampSteps-1) * 0.75
			ss := func(x float32) float32 {
				if x <= start {
					return 0
				}
				if x >= start+0.25 {
					return 1
				}
				u := (x - start) / 0.25
				return u * u * (3 - 2*u)
			}
			return ss(dusk) * (1 - ss(dawn))
		}
		log.Printf("LIFE_PROBE cottage=%d step=%d weight dusk=%.2f sunset=%.2f night=%.2f",
			i, step, weight(0, 1), weight(0.5, 0), weight(1, 0))
	}
}

// TestAmbientLifeSkyProbe captures the 0.2.5 star/moon visibility check: the
// default camera, the lowest legal pitch and the widest legal zoom at that
// pitch, all at a clear summer midnight. It proves the only background a legal
// camera ever sees is the map-outside clear-colour blank (not real sky), which
// is why visible stars/moon are deferred to review. Set VALLEYHAVEN_LIFE_SKY_DIR.
func TestAmbientLifeSkyProbe(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_SKY_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_SKY_DIR to render the 0.2.5 sky-visibility check")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	artLockEnvAt(t, filepath.Join(dir, "sky-default.png"), "22:00")
	t.Setenv("VALLEYHAVEN_NIGHT", "")
	t.Setenv("VALLEYHAVEN_FAUNA", "")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("sky probe scene has no generated map")
	}
	artCheckTerrain(t, a)
	artPlaceVillageShifted(t, app, a)
	rejects := 0
	var recents [][]byte

	a.Cam().Reset()
	lifeSetClock(t, app, a, "22:00", 6.0)
	lifeSettleAndCapture(t, app, a, "sky-default", filepath.Join(dir, "sky-default.png"), 6.0, &rejects, &recents)
	log.Printf("LIFE_SKY label=sky-default target=(%.1f,%.1f) dist=%.0f yaw=%.2f pitch=%.2f", a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)

	// Lowest legal pitch at the regular operating distance.
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 56, -0.62, 0.42
	a.Cam().Clamp()
	lifeSetClock(t, app, a, "22:00", 6.0)
	lifeSettleAndCapture(t, app, a, "sky-minpitch-village", filepath.Join(dir, "sky-minpitch-village.png"), 6.0, &rejects, &recents)
	log.Printf("LIFE_SKY label=sky-minpitch-village target=(%.1f,%.1f) dist=%.0f yaw=%.2f pitch=%.2f", a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)

	// Lowest legal pitch at the maximum legal zoom. The top rows can now look
	// past the far map edge; that blank is the clear colour, not sky.
	a.Cam().TargetX, a.Cam().TargetZ = 0, 0
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 360, 0, 0.42
	a.Cam().Clamp()
	lifeSetClock(t, app, a, "22:00", 6.0)
	lifeSettleAndCapture(t, app, a, "sky-minpitch-wide", filepath.Join(dir, "sky-minpitch-wide.png"), 6.0, &rejects, &recents)
	log.Printf("LIFE_SKY label=sky-minpitch-wide target=(%.1f,%.1f) dist=%.0f yaw=%.2f pitch=%.2f", a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)
	log.Printf("LIFE_SKY_DONE rejects=%d note=top-ray-at-min-pitch-below-horizon-by-design; stars/moon deferred", rejects)
}

// TestAmbientLifeFireflyCameraProbe captures candidate close-up cameras for
// the 0.2.5 firefly motion segment so the final camera can be chosen from real
// renders. Set VALLEYHAVEN_LIFE_FIREFLY_PROBE_DIR.
func TestAmbientLifeFireflyCameraProbe(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_FIREFLY_PROBE_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_FIREFLY_PROBE_DIR to try firefly close-up cameras")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	artLockEnvAt(t, filepath.Join(dir, "probe.png"), "22:00")
	t.Setenv("VALLEYHAVEN_NIGHT", "")
	t.Setenv("VALLEYHAVEN_FAUNA", "")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("firefly probe scene has no generated map")
	}
	artPlaceVillageShifted(t, app, a)
	rejects := 0
	var recents [][]byte
	cams := []struct {
		name         string
		tx, tz, dist float32
		yaw, pitch   float32
	}{
		{"a", 1, 25, 40, 0.9, 0.72},
		{"b", 1, 25, 30, 0.9, 0.72},
		{"c", -8, 40, 26, -0.62, 0.72},
		{"d", 8, 32, 26, 0.9, 0.72},
		{"e", -5, 35, 24, -0.62, 0.72},
		{"f", 12, 10, 26, 0.9, 0.72},
	}
	for _, c := range cams {
		a.Cam().TargetX, a.Cam().TargetZ = c.tx, c.tz
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = c.dist, c.yaw, c.pitch
		a.Cam().Clamp()
		lifeSetClock(t, app, a, "22:00", 6.0)
		path := filepath.Join(dir, "firefly-"+c.name+".png")
		lifeSettleAndCapture(t, app, a, "firefly-"+c.name, path, 6.0, &rejects, &recents)
		f, b, br := a.Render().LastLifeCounts()
		log.Printf("LIFE_FIREFLY_PROBE cam=%s target=(%.1f,%.1f) dist=%.0f yaw=%.2f pitch=%.2f counts=(%d,%d,%d)", c.name, c.tx, c.tz, c.dist, c.yaw, c.pitch, f, b, br)
	}
}

// TestAmbientLifeWingProbe captures the same day flock at several animation
// seconds so r02's wing-tip deformation can be checked frame to frame (the
// world time is fixed; only the wing beat / bob advance). Set
// VALLEYHAVEN_LIFE_WING_DIR.
func TestAmbientLifeWingProbe(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_WING_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_WING_DIR to render the r02 bird wing phases")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	lifeReviewEnv(t)
	artLockEnvAt(t, filepath.Join(dir, "wing.png"), "09:48")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("wing probe scene has no generated map")
	}
	artCheckTerrain(t, a)
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	lifeVillageCamera(a, shiftX, shiftZ, lifeDayDist, lifeDayYaw, lifeDayPitch)
	rejects := 0
	var recents [][]byte
	for _, anim := range []float32{6.00, 6.10, 6.20, 6.30, 6.40, 6.50} {
		lifeSetClock(t, app, a, "09:48", anim)
		label := fmt.Sprintf("wing-t%03d", int(anim*100+0.5))
		lifeSettleAndCapture(t, app, a, label, filepath.Join(dir, label+".png"), anim, &rejects, &recents)
		f, b, br := a.Render().LastLifeCounts()
		log.Printf("LIFE_WING anim=%.2f counts=(%d,%d,%d)", anim, f, b, br)
	}
	log.Printf("LIFE_WING_DONE rejects=%d frames=6", rejects)
}
