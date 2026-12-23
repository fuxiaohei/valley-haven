package mapgen

import (
	"math"

	"valleyhaven/internal/build"
)

const roadSeed = uint64(0x7d1a9e4c3b2f)

// roadCellSet returns the union of all player-built dirt road cells. Roads may
// be drawn in several overlapping strokes; painting uses this set so overlays
// never double-darken crossings or retraced segments.
func roadCellSet(m *Map) map[build.GridCell]struct{} {
	var cells map[build.GridCell]struct{}
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != build.StructureRoad {
			continue
		}
		if cells == nil {
			cells = make(map[build.GridCell]struct{}, 128)
		}
		for _, c := range st.Cells {
			cells[c] = struct{}{}
		}
	}
	return cells
}

// roadCoverage returns the dirt-path coverage (0..1) and signed distance to the
// road body at world point x,z. The road is a wobbly ribbon through the 1×1
// cells with a ragged, bristly edge and noise-driven worn gaps.
func roadCoverage(x, z float32, roads map[build.GridCell]struct{}) (float32, float32) {
	cx := int(math.Floor(float64(x / build.BuildingModule)))
	cz := int(math.Floor(float64(z / build.BuildingModule)))
	const radius = float32(0.66)
	d := float32(9)
	found := false
	dirs := [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}}
	for dz := -1; dz <= 1; dz++ {
		for dx := -1; dx <= 1; dx++ {
			c := build.GridCell{X: cx + dx, Z: cz + dz}
			if _, ok := roads[c]; !ok {
				continue
			}
			px := (float32(c.X) + 0.5) * build.BuildingModule
			pz := (float32(c.Z) + 0.5) * build.BuildingModule
			dd := float32(math.Sqrt(float64((x-px)*(x-px)+(z-pz)*(z-pz)))) - radius
			if dd < d {
				d, found = dd, true
			}
			for _, dir := range dirs {
				n := build.GridCell{X: c.X + dir.X, Z: c.Z + dir.Z}
				if _, ok := roads[n]; !ok {
					continue
				}
				nx := (float32(n.X) + 0.5) * build.BuildingModule
				nz := (float32(n.Z) + 0.5) * build.BuildingModule
				sd := pointSegmentDistance(x, z, px, pz, nx, nz) - radius
				if sd < d {
					d = sd
				}
			}
		}
	}
	if !found {
		return 0, 9
	}

	lobe := valueNoise(x*1.55+4.2, z*1.55+8.7, roadSeed)
	tooth := valueNoise(x*6.2+1.4, z*6.2+5.8, roadSeed^0x11)
	tooth2 := valueNoise(x*11.2+3.3, z*11.2+7.4, roadSeed^0xCC)
	fine := valueNoise(x*15.5+7.7, z*15.5+2.9, roadSeed^0x22)
	edge := d + 0.17*(lobe-0.5) + 0.23*(tooth-0.5) + 0.13*(tooth2-0.5) + 0.05*(fine-0.5)
	core := 1 - smoothstep(-0.05, 0.05, edge)

	// Thin grass fingers and hair-like bites fray the rim inward.
	bite := valueNoise(x*4.3+6.4, z*4.3+2.8, roadSeed^0xAB)
	finger := smoothstep(0.60, 0.80, bite*0.55+tooth2*0.45) * smoothstep(-0.42, -0.05, d)
	hair := smoothstep(0.64, 0.82, tooth2*0.60+fine*0.40) * smoothstep(-0.36, -0.03, d)
	core *= 1 - max32(finger*0.86, hair*0.88)

	// Bristly smears and hair-thin dirt teeth reach a little past the main rim.
	// Keep these restrained so the rim frays without turning into a grey halo.
	bristleNoise := valueNoise(x*8.6+3.1, z*8.6+9.4, roadSeed^0x33)
	bristle := smoothstep(0.55, 0.78, tooth*0.50+bristleNoise*0.50) * (1 - smoothstep(0.04, 0.30, d+0.06))
	fray := smoothstep(0.72, 0.90, fine) * (1 - smoothstep(0.0, 0.22, d+0.05))
	smear := smoothstep(0.72, 0.90, lobe*0.55+tooth2*0.45) * (1 - smoothstep(0.08, 0.38, d+0.10))
	spike := smoothstep(0.62, 0.80, tooth2*0.55+tooth*0.45) * (1 - smoothstep(0.03, 0.28, d+0.08))
	cov := max32(core, max32(max32(bristle*0.72, spike*0.72), max32(fray*0.60, smear*0.52)))

	// Worn, grassy breaks interrupt the dirt so the trail feels used and old.
	// Keep the center largely continuous while letting the edges break up.
	wear := valueNoise(x*0.55+5.6, z*0.55+2.4, roadSeed^0x44)
	wear2 := valueNoise(x*1.70+1.9, z*1.70+8.2, roadSeed^0x55)
	solid := smoothstep(0.24, 0.33, wear*0.66+wear2*0.34)
	cov *= solid

	// Scattered dirt flecks further soften the transition into grass.
	specks := smoothstep(0.82, 0.94, valueNoise(x*10.3+7.1, z*10.3+1.3, roadSeed^0x66)) *
		(1 - smoothstep(0.04, 0.38, d+0.08)) * solid
	cov = max32(cov, specks*0.55)
	return clamp01(cov), d
}

func roadDirtColor(x, z, d float32) rgb {
	light := rgb{0.878, 0.776, 0.545}
	mid := rgb{0.742, 0.602, 0.372}
	dark := rgb{0.494, 0.376, 0.228}
	deep := rgb{0.392, 0.300, 0.184}
	nA := valueNoise(x*2.4+4.6, z*2.4+9.1, roadSeed^0x77)
	nB := valueNoise(x*8.5+2.2, z*8.5+5.3, roadSeed^0x88)
	nC := valueNoise(x*23.0+1.7, z*23.0+6.8, roadSeed^0x99)
	nD := valueNoise(x*41.0+3.1, z*41.0+9.4, roadSeed^0xBA)
	// Worn, swept centre: lighter where feet and carts pass; darker, moister
	// and slightly greener-looking soil toward the edges.
	center := 1 - smoothstep(-0.78, -0.30, d)
	dirt := mixRGB(mid, light, clamp01(0.30+0.45*nA+0.30*center))
	edge := smoothstep(-0.30, -0.02, d)
	dirt = mixRGB(dirt, dark, edge*0.58)
	grit := smoothstep(0.58, 0.82, nC)*0.24 + smoothstep(0.66, 0.88, nD)*0.16
	dirt = mixRGB(dirt, light, grit*(1-edge*0.55))
	if nC < 0.22 {
		dirt = mixRGB(dirt, deep, (0.22-nC)*1.3)
	}
	if nB > 0.86 {
		dirt = mixRGB(dirt, light, 0.30)
	}
	return dirt
}

// paintRoadTile overlays all dirt roads onto albedo in [px0,px1) × [py0,py1).
// Only pixels near road cells are evaluated; the union map prevents overlaps
// from double-painting.
func paintRoadTile(albedo []byte, size int, cells map[build.GridCell]struct{}, px0, py0, px1, py1 int) {
	if len(cells) == 0 || px0 >= px1 || py0 >= py1 {
		return
	}
	const reach = float32(1.6)
	minX := ((float32(px0)+0.5)/float32(size)*2-1)*WorldHalf - reach
	maxX := ((float32(px1-1)+0.5)/float32(size)*2-1)*WorldHalf + reach
	minZ := ((float32(py0)+0.5)/float32(size)*2-1)*WorldHalf - reach
	maxZ := ((float32(py1-1)+0.5)/float32(size)*2-1)*WorldHalf + reach
	local := make([]build.GridCell, 0, 16)
	for c := range cells {
		cx := (float32(c.X) + 0.5) * build.BuildingModule
		cz := (float32(c.Z) + 0.5) * build.BuildingModule
		if cx < minX || cx > maxX || cz < minZ || cz > maxZ {
			continue
		}
		local = append(local, c)
	}
	if len(local) == 0 {
		return
	}
	w, h := px1-px0, py1-py0
	near := make([]bool, w*h)
	for _, c := range local {
		cx := (float32(c.X) + 0.5) * build.BuildingModule
		cz := (float32(c.Z) + 0.5) * build.BuildingModule
		bx0 := max(px0, int(math.Floor(float64((cx-reach+WorldHalf)/WorldSize*float32(size)))))
		bx1 := min(px1-1, int(math.Ceil(float64((cx+reach+WorldHalf)/WorldSize*float32(size)))))
		bz0 := max(py0, int(math.Floor(float64((cz-reach+WorldHalf)/WorldSize*float32(size)))))
		bz1 := min(py1-1, int(math.Ceil(float64((cz+reach+WorldHalf)/WorldSize*float32(size)))))
		for py := bz0; py <= bz1; py++ {
			row := (py - py0) * w
			for px := bx0; px <= bx1; px++ {
				near[row+px-px0] = true
			}
		}
	}
	for py := py0; py < py1; py++ {
		z := ((float32(py)+0.5)/float32(size)*2 - 1) * WorldHalf
		row := (py - py0) * w
		for px := px0; px < px1; px++ {
			if !near[row+px-px0] {
				continue
			}
			x := ((float32(px)+0.5)/float32(size)*2 - 1) * WorldHalf
			cov, d := roadCoverage(x, z, cells)
			if cov <= 0.008 {
				continue
			}
			dirt := roadDirtColor(x, z, d)
			i := (py*size + px) * 4
			old := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
			out := mixRGB(old, dirt, cov*0.98)
			albedo[i+0] = colorByte(out.r)
			albedo[i+1] = colorByte(out.g)
			albedo[i+2] = colorByte(out.b)
			albedo[i+3] = clampByte(lerp(float32(albedo[i+3]), 0, cov*0.90))
		}
	}
}
