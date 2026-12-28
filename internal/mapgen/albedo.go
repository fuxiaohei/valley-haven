package mapgen

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

// renderAlbedo paints the sRGB albedo plus alpha detail mask in independent
// world tiles. Tiles whose input signatures match base (same seed, season and
// resolution) are copied without repainting. Completed tiles are passed to
// onTile as soon as they are ready so the caller can stream them to the GPU.
func (m *Map) renderAlbedo(p Params, base *Map, onTile func(AlbedoTileUpdate)) {
	size := m.AlbedoResolution()
	l := m.layout()
	albedo := make([]byte, size*size*4)
	gp := m.newGroundStyle()
	seed := p.Seed
	shadowTint := gp.shadowTint
	look := farmLookForSeasonWithPalette(p.Season, m.PaintPalette())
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
	yards := yardFields(m, size)
	roads := roadCellSet(m)
	seams := activeGateSeams(m, roads)

	// Tuft shadow indices bucketed by the tiles they can touch.
	tuftByTile := bucketTuftsByTile(m, grid, l)
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))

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
					if !paintBaseTile(albedo, size, m, gp, px0, py0, px1, py1, m.aborted) {
						return
					}
					paintYardTile(albedo, size, m, yards, px0, py0, px1, py1)
					paintFarmTile(albedo, size, m, fields, look, seed, px0, py0, px1, py1)
					// Tuft contact shadows clipped to this tile.
					for _, tIndex := range tuftByTile[ti] {
						t := &m.Tufts[tIndex]
						radius := float32(0.24) * t.Scale
						paintSoftShadow(albedo, size, l, t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, shadowTint, px0, py0, px1, py1)
					}
					paintRoadTile(albedo, size, l, roads, seams, px0, py0, px1, py1, m.PaintPalette().Road)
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

// bucketTuftsByTile groups tuft indices by every albedo tile their baked soft
// shadow can touch. Order inside each bucket follows map order, so painting a
// bucket clipped to a tile/sub-rect reproduces the full-map paint order.
func bucketTuftsByTile(m *Map, grid int, l Layout) [][]int {
	tileCount := grid * grid
	buckets := make([][]int, tileCount)
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		cx := t.Pos.X - 0.07
		cz := t.Pos.Z + 0.10
		radius := float32(0.24) * t.Scale
		bound := radius*1.38*1.25 + 0.5
		tx0, tx1 := tileRange(cx-bound, cx+bound, grid, l)
		ty0, ty1 := tileRange(cz-bound, cz+bound, grid, l)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				buckets[ty*grid+tx] = append(buckets[ty*grid+tx], ti)
			}
		}
	}
	return buckets
}

func tileRange(minV, maxV float32, grid int, l Layout) (int, int) {
	tileWorld := l.Span() / float32(grid)
	a := int(math.Floor(float64((minV + l.Half) / tileWorld)))
	b := int(math.Floor(float64((maxV + l.Half) / tileWorld)))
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
