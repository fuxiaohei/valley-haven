package mapgen

import (
	"math"

	"valleyhaven/internal/build"
)

type tileField struct {
	center   Vec2
	poly     []Vec2
	px0, px1 int
	pz0, pz1 int
}

// fieldWheatColors returns the two alternating wheat-stripe colors for the
// given season. Shared by full map generation and incremental farm painting.
func fieldWheatColors(season int) (rgb, rgb) {
	c1 := rgb{0.878, 0.776, 0.310}
	c2 := rgb{0.780, 0.675, 0.267}
	switch season {
	case SeasonEarlyWinter:
		c1 = rgb{0.800, 0.756, 0.618}
		c2 = rgb{0.690, 0.650, 0.532}
	case SeasonDeepWinter:
		c1 = rgb{0.900, 0.912, 0.922}
		c2 = rgb{0.790, 0.832, 0.872}
	}
	return c1, c2
}

// farmFields collects player-built farm polygons with pixel bounding boxes.
func farmFields(m *Map, size int) []tileField {
	fields := make([]tileField, 0, len(m.Structures))
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != build.StructureFarm || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
		tf := tileField{
			center: Vec2{X: st.Pos.X, Z: st.Pos.Z},
			poly:   st.Poly,
		}
		tf.px0 = int((minX+WorldHalf)/WorldSize*float32(size)) - 1
		tf.px1 = int((maxX+WorldHalf)/WorldSize*float32(size)) + 1
		tf.pz0 = int((minZ+WorldHalf)/WorldSize*float32(size)) - 1
		tf.pz1 = int((maxZ+WorldHalf)/WorldSize*float32(size)) + 1
		if tf.px0 < 0 {
			tf.px0 = 0
		}
		if tf.pz0 < 0 {
			tf.pz0 = 0
		}
		if tf.px1 >= size {
			tf.px1 = size - 1
		}
		if tf.pz1 >= size {
			tf.pz1 = size - 1
		}
		fields = append(fields, tf)
	}
	return fields
}

// paintFarmTile overlays wheat stripes inside the inclusive-exclusive pixel
// rectangle [px0,px1) × [py0,py1). Used by full generation and incremental
// yard repainting so nearby farms survive unchanged.
func paintFarmTile(albedo []byte, size int, m *Map, fields []tileField, cFieldWheat, cFieldWheat2 rgb, seed uint64, px0, py0, px1, py1 int) {
	for fi := range fields {
		fd := &fields[fi]
		if fd.px0 >= px1 || fd.px1 < px0 || fd.pz0 >= py1 || fd.pz1 < py0 {
			continue
		}
		fpz0 := max(fd.pz0, py0)
		fpz1 := min(fd.pz1, py1-1)
		fpx0 := max(fd.px0, px0)
		fpx1 := min(fd.px1, px1-1)
		for py := fpz0; py <= fpz1; py++ {
			v := (float32(py)+0.5)/float32(size)*2 - 1
			z := v * WorldHalf
			for px := fpx0; px <= fpx1; px++ {
				u := (float32(px)+0.5)/float32(size)*2 - 1
				x := u * WorldHalf
				if !build.PointInPoly(x, z, fd.poly) {
					continue
				}
				dist := build.PolygonEdgeDistance(x, z, fd.poly)
				fade := 0.52 + 0.48*smoothstep(0, 0.32, dist)
				lx := x - fd.center.X
				lz := z - fd.center.Z
				nFine := valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303)
				s := 0.5 + 0.5*float32(math.Sin(float64((lx*1.1+lz*0.35)*3.4)))
				fc := mixRGB(cFieldWheat, cFieldWheat2, s*0.8+0.1*(nFine-0.5))
				furrow := float32(math.Abs(math.Sin(float64((lx*1.1 + lz*0.35) * 5.2))))
				if furrow < 0.22 {
					fc = rgb{fc.r * 0.88, fc.g * 0.86, fc.b * 0.80}
				}
				i := (py*size + px) * 4
				baseCol := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
				out := mixRGB(baseCol, fc, fade*0.93)
				albedo[i] = colorByte(out.r)
				albedo[i+1] = colorByte(out.g)
				albedo[i+2] = colorByte(out.b)
				albedo[i+3] = 0
			}
		}
	}
}

// FarmWheat returns deterministic golden wheat-stalk instances inside a farm
// structure. The renderer draws them as a separate instanced batch.
func (m *Map) FarmWheat(st *build.Structure) []Tuft {
	if st == nil || st.Kind != build.StructureFarm || len(st.Poly) < 3 {
		return nil
	}
	colors := []uint32{0xe8b94f, 0xf2cb68, 0xd9a94b, 0xedc25b, 0xdca843}
	switch m.Params.Season {
	case SeasonEarlyWinter:
		colors = []uint32{0xc9b27a, 0xb8a36e, 0xd6c08a, 0xc2ad76}
	case SeasonDeepWinter:
		colors = []uint32{0xe8e4d5, 0xdcd7c6, 0xf0ece0, 0xe2ddcc}
	}
	var out []Tuft
	const step = float32(0.68)
	r := newRNG(st.Seed ^ 0x57841c)
	minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
	for gz := minZ + 0.28; gz <= maxZ-0.24; gz += step {
		for gx := minX + 0.28; gx <= maxX-0.24; gx += step {
			x := gx + r.rangeFloat(-step*0.34, step*0.34)
			z := gz + r.rangeFloat(-step*0.34, step*0.34)
			if !build.PointInPoly(x, z, st.Poly) || build.PolygonEdgeDistance(x, z, st.Poly) < 0.34 {
				continue
			}
			y := m.HeightAt(x, z)
			if y < m.WaterAt(x, z)+0.05 {
				continue
			}
			out = append(out, Tuft{
				Pos:   Vec3{X: x, Y: y, Z: z},
				Scale: r.rangeFloat(0.72, 1.08),
				RotY:  r.rangeFloat(0, 2*math.Pi),
				Kind:  2,
				Color: pickColor(&r, colors...),
			})
		}
	}
	return out
}
