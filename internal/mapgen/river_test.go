package mapgen

import "testing"

// Interpolate on the same diagonal as the two render meshes. Bilinear sampling
// can conceal a gap on a bend if the wet corners touch only at a diagonal.
func surfaceSample(g []float32, p Vec2) float32 {
	x, z := (p.X+WorldHalf)/cellSize, (p.Z+WorldHalf)/cellSize
	i := gridIndex(int(x), int(z))
	u, v := x-float32(int(x)), z-float32(int(z))
	if u+v < 1 {
		return g[i]*(1-u-v) + g[i+1]*u + g[i+gridCount]*v
	}
	return g[i+1]*(1-v) + g[i+gridCount]*(1-u) + g[i+gridCount+1]*(u+v-1)
}

func TestMountainStreamsAndPasses(t *testing.T) {
	cases := []Params{DefaultParams(), {Seed: 427}}
	for seed := uint64(1); seed <= 96; seed++ {
		cases = append(cases, Params{Seed: seed, ValleySize: 0.6 + float32(seed%2)*0.7, MountainHeight: 14 + 30*float32(seed/2%2), WaterLevel: 0.1 + 0.9*float32(seed/4%2)})
	}
	for _, p := range cases {
		p = p.Normalize()
		m := &Map{Params: p, WaterY: p.WaterWorldY()}
		m.buildLandform()
		r := m.River
		if r.Rise < 3 || r.Foot >= r.Length {
			t.Fatalf("seed %d: missing spring %+v", p.Seed, r)
		}
		last := m.WaterY
		for s := float32(0); s <= r.Length; s += 0.125 {
			pt := r.Point(s)
			level := surfaceSample(m.WaterSurface, pt)
			if level < last-0.025 || level <= surfaceSample(m.Heights, pt) {
				t.Errorf("seed %d: broken or reversed channel %.2f m from lake, level %.3f after %.3f, bed %.3f", p.Seed, s, level, last, surfaceSample(m.Heights, pt))
				break
			}
			last = level
		}
		// The default lowland reach was previously about 4 m across. Measure
		// actual wet cross sections, not the nominal carving radius.
		if p.Seed == DefaultSeed {
			var width float32
			for s := float32(20); s < 60; s++ {
				c := r.Point(s)
				for k := -30; k <= 30; k++ {
					off := float32(k) * 0.1
					pt := Vec2{c.X + off*r.Direction.Z, c.Z - off*r.Direction.X}
					if surfaceSample(m.Heights, pt) < surfaceSample(m.WaterSurface, pt) {
						width += 0.1
					}
				}
			}
			width /= 40
			t.Logf("mean lowland width %.2f m", width)
			if width < 1.8 || width > 2.8 {
				t.Errorf("unexpected width %.2f m", width)
			}
		}
		if len(m.Passes) < 2 {
			t.Fatalf("seed %d: too few passes", p.Seed)
		}
		for _, pass := range m.Passes {
			height := m.HeightAt(pass.Exit.X, pass.Exit.Z) - m.WaterY
			if height < 6 || height > 9 {
				t.Errorf("seed %d: expected a low saddle, got %.2f m", p.Seed, height)
			}
			for d := float32(0); d <= 45; d += 0.5 {
				pt := pass.point(d)
				if m.PathDistance(pt.X, pt.Z) > 0.4 || m.HeightAt(pt.X, pt.Z) < m.WaterAt(pt.X, pt.Z)+0.15 || m.SampleGrid(m.Slope, pt.X, pt.Z) > 0.7 {
					t.Errorf("seed %d: impassable trail at %+v (slope %.2f)", p.Seed, pt, m.SampleGrid(m.Slope, pt.X, pt.Z))
					break
				}
			}
		}
	}
}
