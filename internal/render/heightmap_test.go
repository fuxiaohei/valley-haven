package render

import (
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
)

// TestHeightTextureRoundTripsTerrain guards the packed height map the 0.1.6
// dir layer bends shadows with: every grid point must decode back within a
// centimetre of HeightAt so a shadow patch cannot sink into the ground it
// covers or float above it.
func TestHeightTextureRoundTripsTerrain(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	px := heightTexturePixels(m)
	n := mapgen.GridResolution + 1
	if len(px) != n*n*4 {
		t.Fatalf("height texture has %d bytes, want %d", len(px), n*n*4)
	}
	decode := func(i int) float32 {
		v := float32(px[i*4]) * 256
		v += float32(px[i*4+1])
		return v/65535*64 - 8
	}
	worst := float32(0)
	for i, h := range m.Heights {
		if d := float32(math.Abs(float64(decode(i) - h))); d > worst {
			worst = d
		}
	}
	if worst > 0.01 {
		t.Fatalf("height roundtrip drifts %.3f m, want <= 0.01 m", worst)
	}
	// Bilinear sampling of the packed grid must track HeightAt on the same
	// surface the terrain mesh renders.
	worstSample := float32(0)
	for z := -115.0; z < 115; z += 7.25 {
		for x := -115.0; x < 115; x += 7.25 {
			want := m.HeightAt(float32(x), float32(z))
			got := samplePackedHeight(px, float32(x), float32(z))
			if d := float32(math.Abs(float64(got - want))); d > worstSample {
				worstSample = d
			}
		}
	}
	if worstSample > 0.02 {
		t.Fatalf("bilinear height sample drifts %.3f m from HeightAt, want <= 0.02 m", worstSample)
	}
}

// samplePackedHeight mirrors the manual bilinear fetch of the shadow vertex
// shader so the test covers the interpolation the GPU performs.
func samplePackedHeight(px []byte, x, z float32) float32 {
	n := mapgen.GridResolution + 1
	decode := func(ix, iz int) float32 {
		i := (iz*n + ix) * 4
		v := float32(px[i])*256 + float32(px[i+1])
		return v/65535*64 - 8
	}
	fx := (x + mapgen.WorldHalf) / mapgen.WorldSize * float32(mapgen.GridResolution)
	fz := (z + mapgen.WorldHalf) / mapgen.WorldSize * float32(mapgen.GridResolution)
	ix, iz := int(fx), int(fz)
	tx, tz := fx-float32(ix), fz-float32(iz)
	ix = max(0, min(mapgen.GridResolution-1, ix))
	iz = max(0, min(mapgen.GridResolution-1, iz))
	a := decode(ix, iz) + (decode(ix+1, iz)-decode(ix, iz))*tx
	b := decode(ix, iz+1) + (decode(ix+1, iz+1)-decode(ix, iz+1))*tx
	return a + (b-a)*tz
}
