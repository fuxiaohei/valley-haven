package artreview

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
)

// TestThemeRoundTripEvidence is the 0.2.6 development evidence: the same
// already-built village, same camera and clock, is shown in valley, switched
// live to proof, then switched back. The three PNGs must show a visible theme
// change that preserves the world, and the return shot must match the first.
func TestThemeRoundTripEvidence(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART026"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_ART026 to a directory to render the theme round-trip")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnvAt(t, filepath.Join(dir, "theme.png"), "10:05")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	settle := func() {
		for i := 0; i < 20; i++ {
			a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
			a.SetAnimationTime(artFixedElapsed)
			app.Advance(10 * time.Millisecond)
		}
	}
	shot := func(name string) []byte {
		img, err := app.GPUReadPixels("id:valley-gpu")
		if err != nil {
			t.Fatalf("%s GPUReadPixels: %v", name, err)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), buf.Bytes()...)
	}
	settle()
	before := shot("valley.png")
	seed := a.Map().Params.Seed
	structures := len(a.Map().Structures)
	finishTheme := func(id string) {
		t.Helper()
		var switchErr error
		app.Post(func() { switchErr = a.StartThemeSwitch(id) })
		app.Advance(16 * time.Millisecond)
		if switchErr != nil {
			t.Fatalf("StartThemeSwitch(%s): %v", id, switchErr)
		}
		deadline := time.Now().Add(10 * time.Second)
		for a.ThemeSwitchPending() && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			app.Advance(16 * time.Millisecond)
		}
		if a.ThemeSwitchPending() {
			t.Fatalf("theme switch %s did not finish", id)
		}
	}
	finishTheme("proof")
	if a.ThemeID() != "proof" {
		t.Fatalf("theme after switch = %q", a.ThemeID())
	}
	if a.Map().Params.Seed != seed || len(a.Map().Structures) != structures {
		t.Fatal("theme switch changed seed or structures")
	}
	settle()
	proof := shot("proof.png")
	if bytes.Equal(before, proof) {
		t.Fatal("proof theme frame is identical to valley")
	}
	finishTheme("valley")
	settle()
	back := shot("valley-back.png")
	if a.ThemeID() != "valley" {
		t.Fatalf("theme after return = %q", a.ThemeID())
	}
	diff, worst := themeImageDiff(t, before, back)
	if diff > 1024 || worst > 8 {
		t.Fatalf("valley -> proof -> valley changed %d pixels (max channel delta %d)", diff, worst)
	}
	t.Logf("valley -> proof -> valley restored the baseline frame: %d pixels differ, max channel delta %d", diff, worst)
}

func themeImageDiff(t *testing.T, a, b []byte) (int, int) {
	t.Helper()
	ia, err := png.Decode(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	ib, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if ia.Bounds() != ib.Bounds() {
		t.Fatalf("image bounds differ: %v vs %v", ia.Bounds(), ib.Bounds())
	}
	toRGBA := func(src image.Image) *image.RGBA {
		if r, ok := src.(*image.RGBA); ok {
			return r
		}
		dst := image.NewRGBA(src.Bounds())
		draw.Draw(dst, src.Bounds(), src, src.Bounds().Min, draw.Src)
		return dst
	}
	ra, rb := toRGBA(ia), toRGBA(ib)
	diff, worst := 0, 0
	for i := 0; i+3 < len(ra.Pix) && i+3 < len(rb.Pix); i += 4 {
		d := 0
		for c := 0; c < 3; c++ {
			v := int(ra.Pix[i+c]) - int(rb.Pix[i+c])
			if v < 0 {
				v = -v
			}
			if v > d {
				d = v
			}
		}
		if d > 0 {
			diff++
		}
		if d > worst {
			worst = d
		}
	}
	return diff, worst
}
