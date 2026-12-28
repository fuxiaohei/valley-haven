package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
)

func testTitleAssetPreviewOpensAndReturns(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	if !a.onTitleScreen() || a.previewActive() {
		t.Fatalf("initial title/preview = %v/%v", a.onTitleScreen(), a.previewActive())
	}
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	if !a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("preview state = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	app.Find("id:preview-screen")
	app.Find("id:preview-title")
	app.Find("id:choose-season")
	app.Find("id:open-settings")
	for _, id := range []string{"fps-stat", "stats", "toggle-time-play", "help"} {
		if app.Exists("id:" + id) {
			t.Fatalf("preview top bar should not show game control %q", id)
		}
	}
	app.Find("id:preview-back")
	app.Find("id:preview-tabs")
	app.Find("id:preview-cat-mixed")
	app.Find("id:preview-cat-cottage")
	for _, cat := range []string{"broadleaf", "conifer", "shrub", "grass", "compare"} {
		if app.Exists("id:preview-cat-" + cat) {
			t.Fatalf("removed category tab %q is still shown", cat)
		}
	}
	app.Find("id:preview-random")
	if app.Exists("id:title-screen") {
		t.Fatal("title menu should be hidden while the asset preview is open")
	}

	if a.previewCam.Yaw != 0 {
		t.Fatalf("preview yaw = %v, want frontal view", a.previewCam.Yaw)
	}
	app.Find("id:preview-hint")
	// Shuffle advances the seed used for every randomized individual.
	seedBefore := a.previewSeed
	app.Press("id:preview-random")
	app.Advance(32 * time.Millisecond)
	if a.previewSeed != seedBefore+1 {
		t.Fatalf("preview seed = %d, want %d", a.previewSeed, seedBefore+1)
	}
	if !a.previewActive() {
		t.Fatal("shuffle closed the asset preview")
	}

	// Second tab shows the in-game cottage yard; its camera uses the cottage
	// framing and Shuffle still advances the seed.
	app.Press("id:preview-cat-cottage")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategoryCottage {
		t.Fatalf("preview category = %q, want cottage", got)
	}
	if c := a.previewCam; c.Dist < 9 || c.Dist > 75 {
		t.Fatalf("cottage preview camera dist = %v, want within [9,75]", c.Dist)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "Cottages") {
		t.Fatalf("cottage subtitle = %q", txt)
	}
	seedBefore = a.previewSeed
	app.Press("id:preview-random")
	app.Advance(32 * time.Millisecond)
	if a.previewSeed != seedBefore+1 {
		t.Fatalf("cottage shuffle seed = %d, want %d", a.previewSeed, seedBefore+1)
	}
	app.Press("id:preview-cat-mixed")
	app.Advance(32 * time.Millisecond)

	// Season picker uses the game HUD's season list and switches the preview
	// palette without leaving the preview screen.
	app.Press("id:choose-season")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-season-panel")
	app.Press("id:season-deep-winter")
	app.Advance(32 * time.Millisecond)
	if got := a.previewSeasonValue(); got != mapgen.SeasonDeepWinter {
		t.Fatalf("preview season = %d, want deep winter", got)
	}
	if txt := app.Find("id:preview-season-label").Text; !strings.Contains(txt, "Deep Winter") {
		t.Fatalf("top-bar season label = %q, want updated Deep Winter label", txt)
	}
	if app.Exists("id:preview-season-panel") {
		t.Fatal("season panel should close after choosing a season")
	}
	// Esc closes the season popover before leaving the preview.
	app.Press("id:choose-season")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-season-panel")
	keyStep(app, "escape")
	app.Advance(32 * time.Millisecond)
	if !a.previewActive() || a.previewSeasonOpen.GetUntracked() {
		t.Fatalf("escape on season panel closed the preview or left panel open")
	}

	// Settings button opens the normal settings overlay above the preview.
	app.Press("id:open-settings")
	app.Advance(32 * time.Millisecond)
	app.Find("id:settings-menu")
	app.Press("id:close-settings")
	app.Advance(32 * time.Millisecond)
	if !a.previewActive() {
		t.Fatal("closing settings left the asset preview")
	}

	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("after back = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	app.Find("id:title-screen")

	// Escape closes the preview like the other title overlays.
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("after escape = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	app.Find("id:title-screen")
}

func testPreviewCameraResetIsClamped(t *testing.T) {
	disableRender(t)
	_, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	a.openAssetsPreview()
	c := a.previewCam
	if c == nil || c.Dist < 16 || c.Dist > 110 {
		t.Fatalf("mixed preview camera = %+v", c)
	}
	// Drawing input must not let the user pan away from the diorama or zoom
	// through it; the same clamp runs after every orbit/pan/zoom.
	c.TargetX, c.TargetZ, c.Dist, c.Pitch = 999, -999, 2, 3
	a.clampPreviewCamera()
	if c.TargetX < -12 || c.TargetX > 12 || c.TargetZ < -8 || c.TargetZ > 8 ||
		c.Dist < 16 || c.Dist > 110 || c.Pitch < 0.42 || c.Pitch > 1.32 {
		t.Fatalf("clamped mixed preview camera = %+v", c)
	}
	// Zoom must respect the preview distance range, not the game's 28 m
	// minimum (ZoomScale used by wheel/pinch routes through the same limit).
	c.ZoomScale(100)
	if c.Dist < 16 || c.Dist > 110 {
		t.Fatalf("zoomed-in preview camera dist = %v, want within [16,110]", c.Dist)
	}
	c.ZoomScale(0.001)
	if c.Dist > 110 {
		t.Fatalf("zoomed-out preview camera dist = %v, want <=110", c.Dist)
	}
	// The cottage tab has its own closer framing and pan bounds.
	a.setPreviewCategory(previewCategoryCottage)
	if c.Dist < 9 || c.Dist > 75 {
		t.Fatalf("cottage preview camera dist = %v, want within [9,75]", c.Dist)
	}
	c.TargetX, c.TargetZ, c.Dist = 999, -999, 2
	a.clampPreviewCamera()
	if c.TargetX < -9 || c.TargetX > 9 || c.TargetZ < -7 || c.TargetZ > 7 || c.Dist < 9 || c.Dist > 75 {
		t.Fatalf("clamped cottage preview camera = %+v", c)
	}
}

func testPreviewSampleControlsSwitchStateAndReset(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-cat-sample")
	// Sample controls are hidden for the default mixed category and take no
	// part in the UI tree there.
	for _, id := range []string{
		"preview-sample-controls", "preview-state-auto", "preview-state-idle", "preview-state-walk",
		"preview-state-carry", "preview-state-chop", "preview-state-build", "preview-state-done",
	} {
		if app.Exists("id:" + id) {
			t.Fatalf("sample control %q shown outside sample category", id)
		}
	}

	app.Press("id:preview-cat-sample")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategorySample {
		t.Fatalf("preview category = %q, want sample", got)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "0.3.0") && !strings.Contains(txt, "样板") {
		t.Fatalf("sample subtitle = %q", txt)
	}
	// Sample camera framing uses the sample preset and clamps within its range.
	if c := a.previewCam; c.Dist < 15 || c.Dist > 95 || c.TargetZ < -9 || c.TargetZ > -0.5 {
		t.Fatalf("sample preview camera = %+v", c)
	}
	app.Find("id:preview-sample-controls")
	app.Find("id:preview-action-row")
	app.Find("id:preview-building-row")
	for _, id := range []string{
		"preview-state-auto", "preview-state-idle", "preview-state-walk", "preview-state-carry",
		"preview-state-chop", "preview-state-build", "preview-state-done",
	} {
		app.Find("id:" + id)
	}
	// Defaults: auto action and build demo, mirrored into the render state.
	if a.previewClipValue() != previewClipAuto || a.previewBuildingModeValue() != previewAnimBuild {
		t.Fatalf("default sample state = clip:%q building:%q", a.previewClipValue(), a.previewBuildingModeValue())
	}
	if got, want := a.previewAnimState(), (render.PreviewAnimState{Clip: previewClipAuto, BuildingMode: previewAnimBuild, UseSampleTime: true, SampleTime: a.previewSeconds()}); got != want {
		t.Fatalf("initial render state = %+v, want %+v", got, want)
	}
	expectAutoAction := func() string {
		t.Helper()
		clipNow, _ := character.DefaultAutoClipAt(a.previewSeconds())
		if clipNow == "" {
			t.Fatalf("auto clip resolution returned empty")
		}
		want := valleyCatalog.T("en", previewClipLabelKey(string(clipNow)))
		got := app.Find("id:preview-current-action").Text
		if got != want {
			t.Fatalf("auto current action text = %q, want %q (clip %q)", got, want, clipNow)
		}
		if got == valleyCatalog.T("en", "preview.action.auto") {
			t.Fatalf("auto mode still displays the mode name %q instead of the sampled action", got)
		}
		return string(clipNow)
	}
	// Auto reserves the button highlight for mode "auto" but the label shows the
	// action actually sampled at t=0: idle.
	if got := expectAutoAction(); got != string(character.ClipIdle) {
		t.Fatalf("initial auto action = %q, want idle", got)
	}
	if txt := app.Find("id:preview-current-building").Text; txt != valleyCatalog.T("en", "preview.building.build") {
		t.Fatalf("initial current building text = %q", txt)
	}

	// Cycle through all four actions and auto; each updates the signal, the
	// current-label text and the render-facing state while logging.
	actions := []struct {
		button string
		clip   string
	}{
		{"preview-state-idle", previewClipIdle},
		{"preview-state-walk", previewClipWalk},
		{"preview-state-carry", previewClipCarry},
		{"preview-state-chop", previewClipChop},
		{"preview-state-auto", previewClipAuto},
	}
	for _, tc := range actions {
		app.Press("id:" + tc.button)
		app.Advance(32 * time.Millisecond)
		if a.previewClipValue() != tc.clip {
			t.Fatalf("after %s clip = %q, want %q", tc.button, a.previewClipValue(), tc.clip)
		}
		if state := a.previewAnimState(); state.Clip != tc.clip || state.BuildingMode != previewAnimBuild {
			t.Fatalf("after %s render state = %+v", tc.button, state)
		}
		if tc.clip == previewClipAuto {
			expectAutoAction()
		} else {
			want := valleyCatalog.T("en", previewClipLabelKey(tc.clip))
			if got := app.Find("id:preview-current-action").Text; got != want {
				t.Fatalf("after %s current action text = %q, want %q", tc.button, got, want)
			}
		}
		if !a.previewActive() || a.previewCategoryValue() != previewCategorySample {
			t.Fatalf("clicking %s closed/changed preview", tc.button)
		}
	}
	// Auto label follows the actual cycle as preview time advances: at 2.6 s the
	// resident is in walk (idle 0..2.4, walk 2.4..3.3).
	a.previewClockStart = a.elapsed - 2600*time.Millisecond
	app.Advance(16 * time.Millisecond)
	if got := expectAutoAction(); got != string(character.ClipWalk) {
		t.Fatalf("advanced auto action = %q, want walk", got)
	}
	if state := a.previewAnimState(); !state.UseSampleTime || state.SampleTime < 2.6 {
		t.Fatalf("render time = %+v", state)
	}
	app.Press("id:preview-focus-resident")
	app.Advance(32 * time.Millisecond)
	if a.previewCam.Dist > 5 {
		t.Fatal("resident close-up missing")
	}
	app.Press("id:preview-focus-yard")
	app.Advance(32 * time.Millisecond)
	if a.previewCam.Dist != previewCameras[previewCategorySample].dist {
		t.Fatal("yard framing not restored")
	}
	// Explicit current-label assertions for known labels.
	app.Press("id:preview-state-chop")
	app.Advance(32 * time.Millisecond)
	if txt := app.Find("id:preview-current-action").Text; txt != valleyCatalog.T("en", "preview.action.chop") {
		t.Fatalf("chop current action text = %q", txt)
	}
	app.Press("id:preview-state-carry")
	app.Advance(32 * time.Millisecond)
	if txt := app.Find("id:preview-current-action").Text; txt != valleyCatalog.T("en", "preview.action.carry") {
		t.Fatalf("carry current action text = %q", txt)
	}

	// Building animation toggles between build demo and finished display.
	for _, tc := range []struct {
		button string
		mode   string
		want   string
	}{
		{"preview-state-done", previewAnimDone, "Finished"},
		{"preview-state-build", previewAnimBuild, "Build Demo"},
		{"preview-state-done", previewAnimDone, "Finished"},
	} {
		app.Press("id:" + tc.button)
		app.Advance(32 * time.Millisecond)
		if a.previewBuildingModeValue() != tc.mode {
			t.Fatalf("after %s building mode = %q, want %q", tc.button, a.previewBuildingModeValue(), tc.mode)
		}
		if state := a.previewAnimState(); state.BuildingMode != tc.mode || state.Clip != previewClipCarry {
			t.Fatalf("after %s render state = %+v", tc.button, state)
		}
		if txt := app.Find("id:preview-current-building").Text; !strings.Contains(txt, tc.want) && !strings.Contains(txt, "建造演示") && !strings.Contains(txt, "完工展示") {
			t.Fatalf("after %s current building text = %q, want %q", tc.button, txt, tc.want)
		}
	}

	// Shuffle/season controls keep working in the sample category.
	seedBefore := a.previewSeed
	app.Press("id:preview-random")
	app.Advance(32 * time.Millisecond)
	if a.previewSeed != seedBefore+1 || a.previewCategoryValue() != previewCategorySample {
		t.Fatalf("sample shuffle = seed %d category %q", a.previewSeed, a.previewCategoryValue())
	}
	app.Press("id:choose-season")
	app.Advance(32 * time.Millisecond)
	app.Press("id:season-deep-winter")
	app.Advance(32 * time.Millisecond)
	if a.previewSeasonValue() != mapgen.SeasonDeepWinter || a.previewCategoryValue() != previewCategorySample {
		t.Fatalf("sample season = %d category %q", a.previewSeasonValue(), a.previewCategoryValue())
	}
	if !app.Exists("id:preview-sample-controls") {
		t.Fatalf("sample controls disappeared after season switch")
	}
	// Season switch resets manual clip/building choices to the defaults.
	if a.previewClipValue() != previewClipAuto || a.previewBuildingModeValue() != previewAnimBuild {
		t.Fatalf("season switch did not reset animation state: clip=%q building=%q", a.previewClipValue(), a.previewBuildingModeValue())
	}
	if got, want := a.previewAnimState(), (render.PreviewAnimState{Clip: previewClipAuto, BuildingMode: previewAnimBuild, UseSampleTime: true, SampleTime: a.previewSeconds()}); got != want {
		t.Fatalf("season switch render state = %+v, want %+v", got, want)
	}
	if txt := app.Find("id:preview-current-building").Text; txt != valleyCatalog.T("en", "preview.building.build") {
		t.Fatalf("season switch building label = %q", txt)
	}
	if got := expectAutoAction(); got != string(character.ClipIdle) {
		t.Fatalf("season switch auto action = %q, want idle", got)
	}

	// Switching category resets the animation state and unmounts the controls.
	a.setPreviewClip(previewClipChop)
	a.setPreviewBuildingMode(previewAnimDone)
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-cat-mixed")
	app.Advance(32 * time.Millisecond)
	if a.previewCategoryValue() != previewCategoryMixed {
		t.Fatalf("category after switch = %q", a.previewCategoryValue())
	}
	if a.previewClipValue() != previewClipAuto || a.previewBuildingModeValue() != previewAnimBuild {
		t.Fatalf("category switch did not reset state: clip=%q building=%q", a.previewClipValue(), a.previewBuildingModeValue())
	}
	if app.Exists("id:preview-sample-controls") || app.Exists("id:preview-state-auto") {
		t.Fatalf("sample controls still mounted after leaving sample category")
	}
	if got, want := a.previewAnimState(), (render.PreviewAnimState{Clip: previewClipAuto, BuildingMode: previewAnimBuild, UseSampleTime: true, SampleTime: a.previewSeconds()}); got != want {
		t.Fatalf("mixed render state = %+v, want %+v", got, want)
	}

	// Re-entering sample starts fresh; leaving via Back resets state and the
	// preview no longer affects the title/game session.
	app.Press("id:preview-cat-sample")
	app.Advance(32 * time.Millisecond)
	if a.previewClipValue() != previewClipAuto || a.previewBuildingModeValue() != previewAnimBuild {
		t.Fatalf("re-entering sample did not start at defaults")
	}
	app.Press("id:preview-state-walk")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-state-done")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || !a.onTitleScreen() {
		t.Fatalf("back from sample = active:%v title:%v", a.previewActive(), a.onTitleScreen())
	}
	if a.previewClipValue() != previewClipAuto || a.previewBuildingModeValue() != previewAnimBuild {
		t.Fatalf("leaving sample preview did not reset state: clip=%q building=%q", a.previewClipValue(), a.previewBuildingModeValue())
	}
	app.Find("id:title-screen")

	// Escape path also resets the animation state.
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-cat-sample")
	app.Advance(32 * time.Millisecond)
	app.Press("id:preview-state-carry")
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || a.previewClipValue() != previewClipAuto || a.previewBuildingModeValue() != previewAnimBuild {
		t.Fatalf("escape from sample = active:%v clip:%q building:%q", a.previewActive(), a.previewClipValue(), a.previewBuildingModeValue())
	}
}

func TestPreviewFlows(t *testing.T) {
	t.Run("TitleAssetPreviewOpensAndReturns", testTitleAssetPreviewOpensAndReturns)
	t.Run("PreviewCameraResetIsClamped", testPreviewCameraResetIsClamped)
	t.Run("PreviewSampleControlsSwitchStateAndReset", testPreviewSampleControlsSwitchStateAndReset)
}
