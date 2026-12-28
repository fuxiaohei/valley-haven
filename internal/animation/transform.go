// Package animation provides pure Go animation primitives for Valleyhaven's
// gameplay assets: character/livestock clips, building stage timelines and
// deterministic sampling. It depends only on the standard library so it can
// be shared by character, buildmesh, items, preview and renderer packages
// without importing NSGo or any renderer types.
package animation

import "math"

// Vec3 is an animation-space 3D vector (metres for positions, radians for
// Euler rotations). It mirrors the field names of the renderer's vector type
// but stays independent of external packages.
type Vec3 struct {
	X, Y, Z float32
}

// V builds a Vec3.
func V(x, y, z float32) Vec3 { return Vec3{X: x, Y: y, Z: z} }

// Add returns v+o.
func (v Vec3) Add(o Vec3) Vec3 { return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z} }

// Sub returns v-o.
func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z} }

// Scale returns v*s.
func (v Vec3) Scale(s float32) Vec3 { return Vec3{X: v.X * s, Y: v.Y * s, Z: v.Z * s} }

// Mul returns component-wise v*o.
func (v Vec3) Mul(o Vec3) Vec3 { return Vec3{X: v.X * o.X, Y: v.Y * o.Y, Z: v.Z * o.Z} }

// Lerp linearly interpolates v→o by t (clamped to 0..1).
func (v Vec3) Lerp(o Vec3, t float32) Vec3 {
	t = clamp01(t)
	return v.Add(o.Sub(v).Scale(t))
}

// Length returns the Euclidean length of v.
func (v Vec3) Length() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
}

// Normalize returns v with unit length; a zero/short vector returns zero.
func (v Vec3) Normalize() Vec3 {
	l := v.Length()
	if l < 1e-7 || !isFinite32(l) {
		return Vec3{}
	}
	return v.Scale(1 / l)
}

// IsZero reports whether all components are exactly zero.
func (v Vec3) IsZero() bool { return v.X == 0 && v.Y == 0 && v.Z == 0 }

// IsFinite reports whether all components are finite.
func (v Vec3) IsFinite() bool {
	return isFinite32(v.X) && isFinite32(v.Y) && isFinite32(v.Z)
}

// Transform is a local transform relative to a parent part or the actor root.
// Rot is Euler XYZ in radians. A zero Scale vector is treated as identity
// scale (1,1,1) so the zero value of Transform is a valid identity transform.
type Transform struct {
	Pos   Vec3
	Rot   Vec3
	Scale Vec3
}

// IdentityTransform returns the zero transform with explicit unit scale.
func IdentityTransform() Transform { return Transform{Scale: Vec3{X: 1, Y: 1, Z: 1}} }

// NewTransform builds a transform from position, Euler rotation (radians) and
// scale. A zero scale is kept zero and later treated as identity by animation
// sampling; pass IdentityTransform-like scale for explicit scaling.
func NewTransform(pos, rot, scale Vec3) Transform {
	return Transform{Pos: pos, Rot: rot, Scale: scale}
}

// EffectiveScale returns the scale used by sampling: a zero vector means
// identity scale.
func (t Transform) EffectiveScale() Vec3 {
	if t.Scale.IsZero() {
		return Vec3{X: 1, Y: 1, Z: 1}
	}
	return t.Scale
}

// IsFinite reports whether every component is finite.
func (t Transform) IsFinite() bool {
	return t.Pos.IsFinite() && t.Rot.IsFinite() && t.Scale.IsFinite()
}

// InterpolateTransform linearly interpolates position, Euler rotation and
// effective scale from a to b by t (clamped). The returned scale is explicit.
func InterpolateTransform(a, b Transform, t float32) Transform {
	t = clamp01(t)
	return Transform{
		Pos:   a.Pos.Lerp(b.Pos, t),
		Rot:   a.Rot.Lerp(b.Rot, t),
		Scale: a.EffectiveScale().Lerp(b.EffectiveScale(), t),
	}
}

func isFinite32(v float32) bool {
	return !float32IsNaN(v) && !float32IsInf(v)
}

func float32IsNaN(v float32) bool { return v != v }

func float32IsInf(v float32) bool { return math.IsInf(float64(v), 0) }

func clamp01(v float32) float32 {
	if float32IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
