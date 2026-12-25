package render

// SdanTuning holds test/art-fixture switches for the 0.1.9-2 style pass.
// Production code never changes it: the zero value is the recommended
// presentation. 0.1.9-2 keeps the 0.1.6 2D ground shadow layers (canopy shade,
// contact and world-space directional mask) instead of a 3D shadow map: they
// are stable under camera motion and free of the self-shadow striping a depth
// map produced on leaves and fence parts.
//
// It is intentionally limited to render-time coefficients. Mapgen colors and
// generated meshes are baked into textures/meshes and must not be hot-switched
// here (that would invalidate GeometryKey/PropKey and save determinism).
type SdanTuning struct {
	AmbientScale  float32 // multiplies the lighting ambient vector; 1 = production
	SunScale      float32 // multiplies direct sun intensity; 1 = production
	ShadeStrength float32 // 0.1.6 canopy shade layer strength; 1 = production, 0 = off
}

// DefaultSdanTuning is the production presentation for 0.1.9-2.
func DefaultSdanTuning() SdanTuning {
	return SdanTuning{
		AmbientScale:  1,
		SunScale:      1,
		ShadeStrength: 1,
	}
}

// SetSdanTuning overrides the render-time style coefficients. Test/art
// fixtures call this before taking comparison frames; production never does.
// Start from DefaultSdanTuning() and change only the fields under test so zero
// values (for example ShadeStrength=0) remain meaningful.
func (r *Renderer) SetSdanTuning(t SdanTuning) {
	r.sdan = t
	r.sdanSet = true
}

// SdanTuning returns the active style coefficients.
func (r *Renderer) SdanTuning() SdanTuning {
	if !r.sdanSet {
		return DefaultSdanTuning()
	}
	return r.sdan
}

// effectiveSdanTuning resolves the zero value to production defaults.
func effectiveSdanTuning(t SdanTuning, set bool) SdanTuning {
	if !set {
		return DefaultSdanTuning()
	}
	return t
}
