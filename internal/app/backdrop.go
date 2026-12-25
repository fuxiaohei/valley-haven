package app

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/ui"
)

// backdropFadeDuration is the dissolve from the startup veil to the live GPU
// scene once the first frame has been drawn. Kept short so the title never
// feels delayed; it only softens the hand-off from the placeholder gradient.
const backdropFadeDuration = 120 * time.Millisecond

// pumpBackdrop advances the startup veil state from the main loop. The veil is
// held at full opacity until the GPU view reports a completed first frame, then
// fades out over backdropFadeDuration and unmounts.
func (a *valleyApp) pumpBackdrop(dt time.Duration) {
	if !a.startupVeil || a.backdropRevealed {
		return
	}
	if !a.backdropRevealing {
		if !a.backdropReady.Load() {
			return
		}
		a.backdropRevealing = true
		a.backdropRevealAt = a.elapsed - dt
		if a.backdropRevealAt < 0 {
			a.backdropRevealAt = 0
		}
	}
	if a.elapsed-a.backdropRevealAt >= backdropFadeDuration {
		a.backdropRevealed = true
	}
	if a.backdropTick != nil {
		a.backdropTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// backdropOpacity returns the veil's current coverage: 1 before the first
// frame, then a smoothstep fade to 0.
func (a *valleyApp) backdropOpacity() float32 {
	if !a.startupVeil || a.backdropRevealed {
		return 0
	}
	if !a.backdropRevealing {
		return 1
	}
	p := float32(a.elapsed-a.backdropRevealAt) / float32(backdropFadeDuration)
	if p <= 0 {
		return 1
	}
	if p >= 1 {
		return 0
	}
	return 1 - p*p*(3-2*p)
}

// backdropVeil paints the static fallback behind the title UI while the live
// GPU scene is still preparing. It sits directly above the GPU view and below
// the title overlay, so the title's own dark tint applies over it exactly as
// it does over the rendered valley. Disabled in render-free logic tests.
func (a *valleyApp) backdropVeil() core.Node {
	if disableRenderForTest || !a.startupVeil {
		return core.View{}
	}
	return core.Show{
		When: func() bool {
			if a.backdropTick != nil {
				_ = a.backdropTick.Get()
			}
			return a.backdropOpacity() > 0
		},
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:        "backdrop-veil",
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					if a.backdropTick != nil {
						_ = a.backdropTick.Get()
					}
					st := ui.Fill()
					st.Background = core.RGB(0x2a5046)
					st.Gradients = []core.Gradient{core.LinearGradient(96,
						core.RGB(0x4a7468),
						core.RGB(0x2a5046),
						core.RGB(0x132b24),
					)}
					st.Opacity = core.Alpha(a.backdropOpacity())
					return st
				},
			}
		},
	}
}
