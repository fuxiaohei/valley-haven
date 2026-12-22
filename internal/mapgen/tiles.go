package mapgen

import "math"

// AlbedoTileGrid splits the albedo image into a grid×grid set of square world
// tiles. Tile size is derived from the texture resolution so preview and full
// textures share the same tile layout and signatures.
const AlbedoTileGrid = 8

// AlbedoTileUpdate is one finished albedo tile sent to a streaming consumer.
// Pixels is tightly packed RGBA8 for that tile only (Size*Size*4 bytes).
// onTile callbacks may be invoked concurrently from tile painter goroutines,
// so consumers must be thread-safe (for example, send to a channel).
type AlbedoTileUpdate struct {
	Resolution int
	Index      int // row-major: ty*AlbedoTileGrid + tx
	Size       int // tile edge in pixels
	Pixels     []byte
}

// computeAlbedoTileSigs hashes everything that can affect a tile's painted
// pixels: terrain grids, conditional snow parameters, overlays and baked tuft
// shadows. Tiles with equal signatures between two maps with the same seed and
// season can be copied instead of repainted.
func (m *Map) computeAlbedoTileSigs(p Params) {
	const grid = AlbedoTileGrid
	tileWorld := float32(WorldSize) / float32(grid)

	waterY := m.WaterY
	snowLine := waterY + p.MountainHeight*0.78
	snowRimMin := float32(0.35)
	slopeCut := float32(0.58)
	if p.Season == SeasonEarlyWinter {
		snowLine = waterY + p.MountainHeight*0.50
		snowRimMin = 0.20
		slopeCut = 0.72
	} else if p.Season == SeasonDeepWinter {
		snowLine = waterY + p.MountainHeight*0.20
		snowRimMin = 0.08
		slopeCut = 0.80
	}

	// Terrain grid signature per tile. Include two cells of margin so every
	// bilinear sample used inside the tile is covered.
	for ty := 0; ty < grid; ty++ {
		for tx := 0; tx < grid; tx++ {
			x0 := -WorldHalf + float32(tx)*tileWorld
			x1 := x0 + tileWorld
			z0 := -WorldHalf + float32(ty)*tileWorld
			z1 := z0 + tileWorld
			ix0 := int(math.Floor(float64((x0-2*cellSize+WorldHalf)/cellSize))) - 1
			ix1 := int(math.Floor(float64((x1+2*cellSize+WorldHalf)/cellSize))) + 1
			iz0 := int(math.Floor(float64((z0-2*cellSize+WorldHalf)/cellSize))) - 1
			iz1 := int(math.Floor(float64((z1+2*cellSize+WorldHalf)/cellSize))) + 1
			if ix0 < 0 {
				ix0 = 0
			}
			if iz0 < 0 {
				iz0 = 0
			}
			if ix1 > GridResolution {
				ix1 = GridResolution
			}
			if iz1 > GridResolution {
				iz1 = GridResolution
			}
			h := uint64(0xcbf29ce484222325)
			maxH := float32(-1e9)
			maxRim := float32(-1e9)
			for iz := iz0; iz <= iz1; iz++ {
				for ix := ix0; ix <= ix1; ix++ {
					i := gridIndex(ix, iz)
					hv := m.Heights[i]
					h = keyFloat(h, hv)
					h = keyFloat(h, m.WaterSurface[i])
					h = keyFloat(h, m.Slope[i])
					h = keyFloat(h, m.Moisture[i])
					h = keyFloat(h, m.Rim[i])
					if len(m.bankDistance) > i {
						h = keyFloat(h, m.bankDistance[i])
					}
					if hv > maxH {
						maxH = hv
					}
					if m.Rim[i] > maxRim {
						maxRim = m.Rim[i]
					}
				}
			}
			// Snow parameters only matter on tiles that could reach the snow
			// rule. If a parameter change turns a previously dry tile snowy,
			// one signature includes the parameter and the other does not, so
			// the hashes differ and the tile is correctly repainted.
			snowPotential := maxH+3.0 > snowLine-2.0 && maxRim+0.16 > snowRimMin
			if snowPotential {
				h = keyFloat(h, snowLine)
				h = keyFloat(h, snowRimMin)
				h = keyFloat(h, slopeCut)
			}
			h = keyMix(h, uint64(p.Season))
			m.AlbedoTileSigs[ty*grid+tx] = h
		}
	}

	hashTileRange := func(minX, maxX, minZ, maxZ float32) (tx0, tx1, ty0, ty1 int) {
		tx0 = int(math.Floor(float64((minX + WorldHalf) / tileWorld)))
		tx1 = int(math.Floor(float64((maxX + WorldHalf) / tileWorld)))
		ty0 = int(math.Floor(float64((minZ + WorldHalf) / tileWorld)))
		ty1 = int(math.Floor(float64((maxZ + WorldHalf) / tileWorld)))
		if tx0 < 0 {
			tx0 = 0
		}
		if ty0 < 0 {
			ty0 = 0
		}
		if tx1 >= grid {
			tx1 = grid - 1
		}
		if ty1 >= grid {
			ty1 = grid - 1
		}
		return
	}

	// Natural crop field overlays.
	for fi := range m.Fields {
		f := &m.Fields[fi]
		cs := float32(math.Cos(float64(f.Rot)))
		sn := float32(math.Sin(float64(f.Rot)))
		ex := abs32(cs)*f.HalfW + abs32(sn)*f.HalfH
		ez := abs32(sn)*f.HalfW + abs32(cs)*f.HalfH
		fh := uint64(0x9e3779b97f4a7c15)
		fh = keyFloat(fh, f.Center.X)
		fh = keyFloat(fh, f.Center.Z)
		fh = keyFloat(fh, f.HalfW)
		fh = keyFloat(fh, f.HalfH)
		fh = keyFloat(fh, f.Rot)
		fh = keyMix(fh, uint64(f.Kind))
		fh = keyMix(fh, f.Seed)
		tx0, tx1, ty0, ty1 := hashTileRange(f.Center.X-ex-1, f.Center.X+ex+1, f.Center.Z-ez-1, f.Center.Z+ez+1)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				m.AlbedoTileSigs[ty*grid+tx] = keyMix(m.AlbedoTileSigs[ty*grid+tx], fh)
			}
		}
	}
	// Player-painted farm overlays.
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != StructureFarm || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := polyBounds(st.Poly)
		fh := uint64(0x7b1a37c2d9e40715)
		fh = keyMix(fh, st.Seed)
		fh = keyMix(fh, 1)
		for _, pt := range st.Poly {
			fh = keyFloat(fh, pt.X)
			fh = keyFloat(fh, pt.Z)
		}
		tx0, tx1, ty0, ty1 := hashTileRange(minX-1, maxX+1, minZ-1, maxZ+1)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				m.AlbedoTileSigs[ty*grid+tx] = keyMix(m.AlbedoTileSigs[ty*grid+tx], fh)
			}
		}
	}

	// Trail overlays.
	for _, path := range m.Paths {
		pad := path.Width + 1.5
		for i := 0; i+1 < len(path.Points); i++ {
			a, b := path.Points[i], path.Points[i+1]
			ph := uint64(0xd6e8feb86659fd93)
			ph = keyFloat(ph, a.X)
			ph = keyFloat(ph, a.Z)
			ph = keyFloat(ph, b.X)
			ph = keyFloat(ph, b.Z)
			ph = keyFloat(ph, path.Width)
			tx0, tx1, ty0, ty1 := hashTileRange(min32(a.X, b.X)-pad, max32(a.X, b.X)+pad, min32(a.Z, b.Z)-pad, max32(a.Z, b.Z)+pad)
			for ty := ty0; ty <= ty1; ty++ {
				for tx := tx0; tx <= tx1; tx++ {
					m.AlbedoTileSigs[ty*grid+tx] = keyMix(m.AlbedoTileSigs[ty*grid+tx], ph)
				}
			}
		}
	}

	// Tuft contact-shadow overlays.
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		cx := t.Pos.X - 0.07
		cz := t.Pos.Z + 0.10
		radius := float32(0.24) * t.Scale
		bound := radius*1.38*1.25 + 0.5
		th := uint64(0xa0761d6478bd642f)
		th = keyFloat(th, t.Pos.X)
		th = keyFloat(th, t.Pos.Z)
		th = keyFloat(th, t.Scale)
		tx0, tx1, ty0, ty1 := hashTileRange(cx-bound, cx+bound, cz-bound, cz+bound)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				m.AlbedoTileSigs[ty*grid+tx] = keyMix(m.AlbedoTileSigs[ty*grid+tx], th)
			}
		}
	}
}
