package app

import (
	"fmt"
	"log"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/tooling/gamedebug"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/ui"
)

// ---- view -----------------------------------------------------------------

// disableRenderForTest replaces the GPU view with a plain background in logic
// tests, so headless runs do not spend minutes in the software rasterizer.
var disableRenderForTest bool

func (a *valleyApp) view(cx *core.Scope, debug *gamedebug.Overlay) core.Node {
	root := core.View{
		TestID: "valley-root",
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Background: core.RGB(render.BackgroundColor), Overflow: core.Hidden, FontFamily: ui.FontFamily},
		OnLayout: func(b core.Bounds) {
			a.viewW = float32(b.Size.Width)
			a.viewH = float32(b.Size.Height)
			a.cam.SetViewSize(a.viewW, a.viewH)
			if a.previewCam != nil {
				a.previewCam.SetViewSize(a.viewW, a.viewH)
			}
		},
		OnMouseDown: a.onMouseDown,
		OnMouseMove: a.onMouseMove,
		OnMouseUp:   a.onMouseUp,
		OnWheel:     a.onWheel,
		OnPinch:     a.onPinch,
		Children: []core.Node{
			a.gpuNode(cx),
			a.backdropVeil(),
			a.Place.Overlay(),
			a.Hud.TitleBar(),
			core.Show{When: func() bool { return !a.titleOpen.Get() && !a.Settings.FirstLaunchOpen.Get() && a.hudVisible.Get() }, Then: a.Hud.View},
			a.titleView(),
			a.assetsPreviewView(),
			a.Settings.CaptionsView(cx),
			a.Settings.View(),
			a.Settings.FirstLaunch.View(cx),
			a.loadingView(),
			a.themeSwitchView(),
			a.themeSwitchFailureView(),
			debug.View(cx),
		},
	}
	return root
}

func (a *valleyApp) gpuNode(cx *core.Scope) core.Node {
	if disableRenderForTest {
		return core.View{TestID: "valley-gpu-disabled", Style: ui.Fill()}
	}
	return gpu.View(cx, gpu.ViewProps{
		TestID:          "valley-gpu",
		DepthFormat:     render.DepthFormat,
		SampleCount:     4,
		RetainResources: true,
		Style:           ui.Fill(),
		OnReady: func(dev *gpu.Device) {
			w, h := dev.SurfaceSize()
			start := time.Now()
			a.gpuSetupReady.Store(false)
			if err := a.render.Setup(cx, dev, w, h); err != nil {
				log.Printf("gpu setup failed: %v", err)
				a.gpuStatus.Set(fmt.Sprintf("GPU setup: %v", err))
				a.backdropReady.Store(true)
				return
			}
			log.Printf("gpu ready: surface=%dx%d setup=%s", w, h, time.Since(start).Round(time.Millisecond))
			a.gpuDevice = dev
			a.gpuStatus.Set("")
			a.gpuSetupReady.Store(true)
		},
		OnFrame: func(frame *gpu.Frame) {
			noteFrame()
			w, h := frame.Size()
			if w <= 0 || h <= 0 {
				return
			}
			var err error
			if a.previewActive() {
				cam := a.previewCam.Frame(float32(w)/float32(h), a.viewW, a.viewH)
				season := mapgen.SeasonSpring
				if a.previewSeason != nil {
					season = a.previewSeason.GetUntracked()
				}
				err = a.render.DrawAssetPreviewState(frame, cam, float32(a.elapsed.Seconds()), a.previewSeed, season, a.previewCategoryValue(), a.previewAnimState())
			} else {
				cam := a.cam.Frame(float32(w)/float32(h), a.viewW, a.viewH)
				err = a.render.Draw(frame, cam, a.mapData, a.mapRev, float32(a.animationTime.Seconds()), a.Gen.SeasonFade(), a.renderFrameTime())
			}
			if err != nil {
				a.gpuStatus.Set(fmt.Sprintf("GPU draw: %v", err))
				a.backdropReady.Store(true)
				return
			}
			if perfFrames.enabled.Load() {
				dc, tri, inst := a.render.FrameWork()
				noteFrameWork(int(dc), int(tri), int(inst))
			}
			if a.gpuSetupReady.Load() {
				a.backdropReady.Store(true)
			}
		},
		OnError: func(err gpu.Error) {
			log.Printf("gpu error: code=%v %v", err.Code, err)
			a.backdropReady.Store(true)
			if err.Code == gpu.ErrUnsupported {
				a.gpuStatus.Set(a.t("gpu.unsupported"))
				return
			}
			a.gpuStatus.Set(fmt.Sprintf("GPU: %v", err))
		},
	})
}
