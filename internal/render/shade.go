package render

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
)

// shadeRes is the resolution of the low-frequency canopy shade map. One texel
// covers about a square metre; the map only carries big soft coverage, never
// detail, so the terrain shader can sample it with ordinary bilinear filtering.
const shadeRes = 256

// shadeDarken is how far the shade layer may darken the ground at full
// coverage. It is the dense-forest cap of the 0.1.6 L2 layer: a forest floor
// bottoms out one step below the lawn and never turns into a black stain.
const shadeDarken = 0.26

// buildShadeGridForMap builds the current canopy shade coverage grid using the
// renderer's shade-layer and Sdan tuning state, or nil when the shade layer is
// disabled. Full uploads and incremental tree clearing share it so the shader
// texture and tuft darkening stay in sync.
func (r *Renderer) buildShadeGridForMap(m *mapgen.Map) []float32 {
	strength := effectiveSdanTuning(r.sdan, r.sdanSet).ShadeStrength
	if !r.ShadowLayers().Shade || strength <= 0 || m == nil {
		return nil
	}
	shade := buildShadeMap(m)
	if strength < 1 {
		for i := range shade {
			shade[i] *= strength
		}
	}
	return shade
}

// buildShadeMap accumulates the 0.1.6 canopy shade layer over the world grid
// from the LIVE tree instances: one soft disc per crown, overlapping coverage
// clamped at full. Cleared trees leave the map (the caller rebuilds it with
// every prop-instance update), so a chopped yard or a repainted road can never
// keep a stale shade patch; the soft disc edge gives forest margins a natural
// transition instead of a stamped outline.
func buildShadeMap(m *mapgen.Map) []float32 {
	l := m.Params.Layout()
	half := l.Half
	g := make([]float32, shadeRes*shadeRes)
	cell := l.Span() / float32(shadeRes)
	addDisc := func(x, z, rad, weight float32) {
		ix0 := max(0, int((x-rad+half)/cell))
		ix1 := min(shadeRes-1, int((x+rad+half)/cell))
		iz0 := max(0, int((z-rad+half)/cell))
		iz1 := min(shadeRes-1, int((z+rad+half)/cell))
		for iz := iz0; iz <= iz1; iz++ {
			cz := -half + (float32(iz)+0.5)*cell
			for ix := ix0; ix <= ix1; ix++ {
				cx := -half + (float32(ix)+0.5)*cell
				dx, dz := cx-x, cz-z
				d := float32(math.Sqrt(float64(dx*dx + dz*dz)))
				if d >= rad {
					continue
				}
				t := 1 - d/rad
				// Soft shoulder: full only near the trunk line, fading to the
				// crown edge so forest margins blend into the lawn.
				w := weight * smoothstepF32(0, 0.55, t)
				g[iz*shadeRes+ix] += w
			}
		}
	}
	for i := range m.Trees {
		t := &m.Trees[i]
		ts := treeInstanceScale(t)
		ws := float32(math.Sqrt(float64((ts.X*ts.X + ts.Z*ts.Z) * 0.5)))
		rad := float32(2.45) * ws
		if t.Kind == mapgen.TreeConifer {
			rad = float32(1.90) * ws
		}
		addDisc(t.Pos.X, t.Pos.Z, rad*1.06, 1)
	}
	for i := range g {
		if g[i] > 1 {
			g[i] = 1 // dense-forest cap
		}
	}
	return g
}

// smoothstepF32 is the usual Hermite ramp on floats.
func smoothstepF32(edge0, edge1, x float32) float32 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := (x - edge0) / (edge1 - edge0)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return t * t * (3 - 2*t)
}

// shadeAt bilinearly samples the coverage grid at world coordinates (0..1).
func shadeAt(g []float32, x, z float32) float32 {
	return shadeAtLayout(g, x, z, layoutLegacyForRender)
}

var layoutLegacyForRender = mapgen.DefaultParams().Layout()

func shadeAtLayout(g []float32, x, z float32, l mapgen.Layout) float32 {
	if len(g) != shadeRes*shadeRes {
		return 0
	}
	// Match GPU bilinear sampling: texture coordinate 0 is the outer edge of
	// texel 0, so the first texel centre sits at 0.5/res, not 0.
	fx := (x+l.Half)/l.Span()*shadeRes - 0.5
	fz := (z+l.Half)/l.Span()*shadeRes - 0.5
	if fx < 0 {
		fx = 0
	}
	if fz < 0 {
		fz = 0
	}
	if fx > shadeRes-1 {
		fx = shadeRes - 1
	}
	if fz > shadeRes-1 {
		fz = shadeRes - 1
	}
	ix, iz := int(fx), int(fz)
	if ix >= shadeRes-1 {
		ix = shadeRes - 2
	}
	if iz >= shadeRes-1 {
		iz = shadeRes - 2
	}
	tx, tz := fx-float32(ix), fz-float32(iz)
	i00 := iz*shadeRes + ix
	a := g[i00] + (g[i00+1]-g[i00])*tx
	b := g[i00+shadeRes] + (g[i00+shadeRes+1]-g[i00+shadeRes])*tx
	return a + (b-a)*tz
}

// shadeTuftColor darkens a ground-cover instance colour by the canopy shade at
// its position, matching what the terrain shader does to the ground under it
// so clumps never pop against a darkened forest floor. The multiply happens
// in linear light (the unit the terrain shader and the instance attribute
// both use), after converting the sRGB palette colour, so 26% shade is the
// same 26% on grass and on the ground rather than a double-darkened instance.
func shadeTuftColor(c [3]float32, coverage float32) core.Color {
	lin := mesh.SRGBLinear(c)
	k := 1 - shadeDarken*coverage
	r := uint32(clampF3201(lin.X*k)*255 + 0.5)
	g := uint32(clampF3201(lin.Y*k)*255 + 0.5)
	b := uint32(clampF3201(lin.Z*k)*255 + 0.5)
	return core.Color(r<<24 | g<<16 | b<<8 | 0xff)
}

// shadeTexturePixels packs the coverage grid into RGBA8 texels for upload.
func shadeTexturePixels(g []float32) []byte {
	px := make([]byte, shadeRes*shadeRes*4)
	for i, v := range g {
		b := byte(math.Round(float64(clampF3201(v)) * 255))
		px[i*4], px[i*4+1], px[i*4+2], px[i*4+3] = b, b, b, 255
	}
	return px
}

func clampF3201(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
