package mapgen

import "math"

// buildBankDistance seeds both sides of each waterline crossing at its
// fractional position on the edge. Two chamfer sweeps extend the narrow band
// over land and water. Low, flat meadows far from water must not become sand.
func (m *Map) buildBankDistance() {
	l := m.layout()
	gridCount := l.Stride()
	cellSize := l.Step()
	d := make([]float32, len(m.Heights))
	for i := range d {
		d[i] = 6
	}
	cross := func(a, b int) {
		ha, hb := m.Heights[a]-m.WaterSurface[a], m.Heights[b]-m.WaterSurface[b]
		if (ha < 0) == (hb < 0) {
			return
		}
		t := ha / (ha - hb)
		d[a] = min(d[a], t*cellSize)
		d[b] = min(d[b], (1-t)*cellSize)
	}
	for i := range d {
		if i%gridCount > 0 {
			cross(i, i-1)
		}
		if i >= gridCount {
			cross(i, i-gridCount)
		}
	}
	// Reflect the linear index for the reverse pass, including row boundaries.
	for _, step := range []int{1, -1} {
		for k := range d {
			i := k
			if step < 0 {
				i = len(d) - 1 - k
			}
			if k%gridCount > 0 {
				d[i] = min(d[i], d[i-step]+cellSize)
			}
			if k < gridCount {
				continue
			}
			prev := i - step*gridCount
			d[i] = min(d[i], d[prev]+cellSize)
			if k%gridCount > 0 {
				d[i] = min(d[i], d[prev-step]+cellSize*math.Sqrt2)
			}
			if k%gridCount < gridCount-1 {
				d[i] = min(d[i], d[prev+step]+cellSize*math.Sqrt2)
			}
		}
	}
	m.bankDistance = d
}
