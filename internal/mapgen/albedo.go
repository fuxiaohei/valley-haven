package mapgen

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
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
		if st.Kind != StructureFarm || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := polyBounds(st.Poly)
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
				if !pointInPoly(x, z, fd.poly) {
					continue
				}
				dist := polygonEdgeDistance(x, z, fd.poly)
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

// renderAlbedo paints the sRGB albedo plus alpha detail mask in independent
// world tiles. Tiles whose input signatures match base (same seed, season and
// resolution) are copied without repainting. Completed tiles are passed to
// onTile as soon as they are ready so the caller can stream them to the GPU.
func (m *Map) renderAlbedo(p Params, base *Map, onTile func(AlbedoTileUpdate)) {
	size := m.AlbedoResolution()
	albedo := make([]byte, size*size*4)
	gp := m.newGroundStyle()
	seed := p.Seed
	shadowTint := gp.shadowTint
	cFieldWheat, cFieldWheat2 := fieldWheatColors(p.Season)
	// All shipped albedo sizes are divisible by AlbedoTileGrid. If a future
	// resolution is not, fall back to one whole-image tile so no pixels are
	// skipped; the renderer will simply reject the oversized tile and do a
	// normal full upload instead of streaming.
	grid := AlbedoTileGrid
	if size%grid != 0 {
		grid = 1
	}
	tileCount := grid * grid
	tilePx := size / grid

	// Decide which tiles can be copied from the previous map.
	reuse := make([]bool, tileCount)
	reusePossible := grid == AlbedoTileGrid && base != nil && base != m &&
		base.AlbedoResolution() == size &&
		base.Params.Seed == p.Seed &&
		base.Params.Season == p.Season &&
		len(base.Albedo) == len(albedo)
	reused := 0
	if reusePossible {
		for i := range reuse {
			reuse[i] = base.AlbedoTileSigs[i] == m.AlbedoTileSigs[i]
			if reuse[i] {
				reused++
			}
		}
	}
	m.AlbedoReusedTiles = reused

	fields := farmFields(m, size)

	// Tuft shadow indices bucketed by the tiles they can touch.
	tuftByTile := make([][]int, tileCount)
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		cx := t.Pos.X - 0.07
		cz := t.Pos.Z + 0.10
		radius := float32(0.24) * t.Scale
		bound := radius*1.38*1.25 + 0.5
		tx0, tx1 := tileRange(cx-bound, cx+bound, grid)
		ty0, ty1 := tileRange(cz-bound, cz+bound, grid)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				tuftByTile[ty*grid+tx] = append(tuftByTile[ty*grid+tx], ti)
			}
		}
	}

	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	var nextTile atomic.Int32
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				ti := int(nextTile.Add(1)) - 1
				if ti >= tileCount {
					return
				}
				if m.aborted() {
					return
				}
				tx := ti % grid
				ty := ti / grid
				px0 := tx * tilePx
				px1 := px0 + tilePx
				py0 := ty * tilePx
				py1 := py0 + tilePx

				if reuse[ti] {
					rowBytes := tilePx * 4
					for py := py0; py < py1; py++ {
						src := (py*size + px0) * 4
						copy(albedo[src:src+rowBytes], base.Albedo[src:src+rowBytes])
					}
				} else {
					// Base per-pixel paint pass inside this tile.
					for py := py0; py < py1; py++ {
						if py&15 == 0 && m.aborted() {
							return
						}
						v := (float32(py)+0.5)/float32(size)*2 - 1
						z := v * WorldHalf
						for px := px0; px < px1; px++ {
							u := (float32(px)+0.5)/float32(size)*2 - 1
							x := u * WorldHalf

							col, detailMask := gp.pixel(m, x, z)
							i := (py*size + px) * 4
							albedo[i+0] = colorByte(col.r)
							albedo[i+1] = colorByte(col.g)
							albedo[i+2] = colorByte(col.b)
							albedo[i+3] = colorByte(detailMask)
						}
					}

					paintFarmTile(albedo, size, m, fields, cFieldWheat, cFieldWheat2, seed, px0, py0, px1, py1)
					// Tuft contact shadows clipped to this tile.
					for _, tIndex := range tuftByTile[ti] {
						t := &m.Tufts[tIndex]
						radius := float32(0.24) * t.Scale
						paintSoftShadow(albedo, size, t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, shadowTint, px0, py0, px1, py1)
					}
				}

				if onTile != nil {
					rowBytes := tilePx * 4
					pix := make([]byte, tilePx*tilePx*4)
					for row := 0; row < tilePx; row++ {
						src := ((py0+row)*size + px0) * 4
						copy(pix[row*rowBytes:(row+1)*rowBytes], albedo[src:src+rowBytes])
					}
					onTile(AlbedoTileUpdate{Resolution: size, Index: ti, Size: tilePx, Pixels: pix})
				}
			}
		}()
	}
	wg.Wait()
	if m.aborted() {
		return
	}
	m.Albedo = albedo
}

func tileRange(minV, maxV float32, grid int) (int, int) {
	tileWorld := float32(WorldSize) / float32(grid)
	a := int(math.Floor(float64((minV + WorldHalf) / tileWorld)))
	b := int(math.Floor(float64((maxV + WorldHalf) / tileWorld)))
	if a < 0 {
		a = 0
	}
	if b >= grid {
		b = grid - 1
	}
	if a >= grid {
		a = grid - 1
	}
	if b < 0 {
		b = 0
	}
	return a, b
}
