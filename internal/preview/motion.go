package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
)

// PreviewRootMotionLaps is the number of closed circular laps an actor makes
// per clip loop in move mode. A circle radius is chosen so its circumference
// equals RootSpeed × Duration × laps: the actor then moves at the clip's
// registered root speed and never jumps at the clip loop boundary.
const PreviewRootMotionLaps = float32(2)

// PreviewRootMotion returns the closed-path offset and tangent yaw for an
// actor's movement clip at animTime. It is active only for MotionMove and a
// looping clip with a positive RootSpeed; non-looping, stationary (RootSpeed
// 0) and unknown clips stay at the origin with zero yaw. The circle is
// parameterized by the global elapsed time (not the clip-local wrapped time),
// so crossing a clip loop boundary remains continuous. Non-finite times are
// treated as 0 and never produce NaN.
func PreviewRootMotion(clip animation.Clip, animTime float32, motion string) (pos math3d.Vec3, yaw float32, active bool) {
	if motion != MotionMove || !clip.Loop || clip.Duration <= 0 || clip.RootSpeed <= 0 {
		return math3d.Vec3{}, 0, false
	}
	if animTime != animTime { // NaN
		animTime = 0
	}
	period := clip.Duration * PreviewRootMotionLaps
	if period <= 0 || math.IsInf(float64(period), 0) {
		return math3d.Vec3{}, 0, false
	}
	radius := clip.RootSpeed * clip.Duration * PreviewRootMotionLaps / (2 * math.Pi)
	if radius != radius || math.IsInf(float64(radius), 0) {
		return math3d.Vec3{}, 0, false
	}
	phase := animation.LoopPhase(animTime, period)
	theta := 2 * math.Pi * float64(phase)
	c, s := float32(math.Cos(theta)), float32(math.Sin(theta))
	pos = math3d.Vec3{X: radius * c, Z: radius * s}
	// Tangent of (cos θ, sin θ) in XZ is (-sin θ, cos θ); actors face +Z.
	yaw = float32(math.Atan2(float64(-s), float64(c)))
	return pos, yaw, true
}
