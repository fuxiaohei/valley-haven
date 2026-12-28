package animation

import "math"

// ComposeTransform composes a base local transform with an offset transform
// expressed in the base's local space. Position becomes
// base.Pos + R(base.Rot)*(base.scale*extra.Pos), rotation is the matrix
// product R(base.Rot)*R(extra.Rot) decomposed back to XYZ Euler angles, and
// scale multiplies component-wise. Zero scale vectors mean identity scale.
// The returned scale is explicit. The helper is deterministic and pure; it
// is shared by character pose overlays and looping node/state transforms.
func ComposeTransform(base, extra Transform) Transform {
	baseScale := base.EffectiveScale()
	if isIdentityOffset(extra) {
		return Transform{Pos: base.Pos, Rot: base.Rot, Scale: baseScale}
	}
	extraScale := extra.EffectiveScale()
	return Transform{
		Pos:   base.Pos.Add(rotateVec(base.Rot, baseScale.Mul(extra.Pos))),
		Rot:   composeEuler(base.Rot, extra.Rot),
		Scale: baseScale.Mul(extraScale),
	}
}

// OffsetTransform returns base with additive local position/rotation deltas,
// keeping base's effective scale (returned explicitly). It is the additive
// counterpart of ComposeTransform and is used by character clip keyframes.
func OffsetTransform(base Transform, posDelta, rotDelta Vec3) Transform {
	return Transform{
		Pos:   base.Pos.Add(posDelta),
		Rot:   base.Rot.Add(rotDelta),
		Scale: base.EffectiveScale(),
	}
}

func isIdentityOffset(t Transform) bool {
	s := t.EffectiveScale()
	return t.Pos.IsZero() && t.Rot.IsZero() && s == (Vec3{X: 1, Y: 1, Z: 1})
}

// LoopPhase normalizes seconds into a phase in [0,1) for a loop of period
// seconds. Negative seconds wrap; non-positive/non-finite periods and
// non-finite seconds return 0. It uses float64 modulo for stable wrapping.
func LoopPhase(seconds, period float32) float32 {
	if !isFinite32(period) || period <= 0 || !isFinite32(seconds) {
		return 0
	}
	p := math.Mod(float64(seconds), float64(period))
	if p < 0 {
		p += float64(period)
	}
	return float32(p / float64(period))
}

// LoopWave returns a smooth periodic 0..1..0 wave for an idle/state overlay
// at seconds. With phase 0 it starts at 0, peaks at 1 at half the period and
// returns to 0; phase is expressed in turns (fractional part is used). The
// result is deterministic and always finite in [0,1].
func LoopWave(seconds, period, phase float32) float32 {
	p := LoopPhase(seconds, period)
	if !isFinite32(phase) {
		phase = 0
	}
	p += phase
	p -= float32(math.Floor(float64(p)))
	return float32(0.5 - 0.5*math.Cos(2*math.Pi*float64(p)))
}

// LoopOffset builds a smooth periodic local offset for idle overlays:
// position and rotation amplitudes are scaled by LoopWave(seconds, period,
// phase); scale stays identity. Non-finite amplitudes return the identity
// offset. Combine it with a base transform via ComposeTransform.
func LoopOffset(seconds, period, phase float32, posAmp, rotAmp Vec3) Transform {
	if !posAmp.IsFinite() || !rotAmp.IsFinite() {
		return IdentityTransform()
	}
	w := LoopWave(seconds, period, phase)
	return Transform{Pos: posAmp.Scale(w), Rot: rotAmp.Scale(w), Scale: Vec3{X: 1, Y: 1, Z: 1}}
}

// rotMat3 is a row-major 3x3 rotation matrix used only inside this helper.
type rotMat3 [3][3]float32

func eulerRotMatrix(r Vec3) rotMat3 {
	sx, cx := rotSinCos(r.X)
	sy, cy := rotSinCos(r.Y)
	sz, cz := rotSinCos(r.Z)
	return rotMat3{
		{cz * cy, cz*sy*sx - sz*cx, cz*sy*cx + sz*sx},
		{sz * cy, sz*sy*sx + cz*cx, sz*sy*cx - cz*sx},
		{-sy, cy * sx, cy * cx},
	}
}

func rotSinCos(v float32) (float32, float32) {
	return float32(math.Sin(float64(v))), float32(math.Cos(float64(v)))
}

func (a rotMat3) mul(b rotMat3) rotMat3 {
	var out rotMat3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			out[i][j] = a[i][0]*b[0][j] + a[i][1]*b[1][j] + a[i][2]*b[2][j]
		}
	}
	return out
}

func (a rotMat3) mulVec(v Vec3) Vec3 {
	return V(
		a[0][0]*v.X+a[0][1]*v.Y+a[0][2]*v.Z,
		a[1][0]*v.X+a[1][1]*v.Y+a[1][2]*v.Z,
		a[2][0]*v.X+a[2][1]*v.Y+a[2][2]*v.Z,
	)
}

func rotateVec(rot, v Vec3) Vec3 {
	return eulerRotMatrix(rot).mulVec(v)
}

func composeEuler(a, b Vec3) Vec3 {
	return eulerFromRotMatrix(eulerRotMatrix(a).mul(eulerRotMatrix(b)))
}

// eulerFromRotMatrix decomposes R = Rz(z) * Ry(y) * Rx(x). Gimbal cases are
// clamped deterministically, matching the character pose resolver.
func eulerFromRotMatrix(r rotMat3) Vec3 {
	sy := -r[2][0]
	if sy > 1 {
		sy = 1
	}
	if sy < -1 {
		sy = -1
	}
	cy := float32(math.Sqrt(float64(max(0, 1-sy*sy))))
	var y, x, z float32
	if cy > 1e-5 {
		y = float32(math.Asin(float64(sy)))
		x = float32(math.Atan2(float64(r[2][1]), float64(r[2][2])))
		z = float32(math.Atan2(float64(r[1][0]), float64(r[0][0])))
	} else {
		y = float32(math.Copysign(math.Pi/2, float64(sy)))
		x = float32(math.Atan2(float64(-r[1][2]), float64(r[1][1])))
		z = 0
	}
	return V(x, y, z)
}
