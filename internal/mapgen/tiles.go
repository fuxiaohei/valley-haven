package mapgen

import (
	"math"

	"valleyhaven/internal/build"
)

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
	l := m.layout()
	step := l.Step()
	stride := l.Stride()
	tileWorld := l.Span() / float32(grid)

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
			x0 := -l.Half + float32(tx)*tileWorld
			x1 := x0 + tileWorld
			z0 := -l.Half + float32(ty)*tileWorld
			z1 := z0 + tileWorld
			ix0 := int(math.Floor(float64((x0-2*step+l.Half)/step))) - 1
			ix1 := int(math.Floor(float64((x1+2*step+l.Half)/step))) + 1
			iz0 := int(math.Floor(float64((z0-2*step+l.Half)/step))) - 1
			iz1 := int(math.Floor(float64((z1+2*step+l.Half)/step))) + 1
			if ix0 < 0 {
				ix0 = 0
			}
			if iz0 < 0 {
				iz0 = 0
			}
			if ix1 > l.Cells {
				ix1 = l.Cells
			}
			if iz1 > l.Cells {
				iz1 = l.Cells
			}
			h := uint64(0xcbf29ce484222325)
			maxH := float32(-1e9)
			maxRim := float32(-1e9)
			for iz := iz0; iz <= iz1; iz++ {
				for ix := ix0; ix <= ix1; ix++ {
					i := iz*stride + ix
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
			// Painted pixels depend on the theme palette even when terrain,
			// season and structures are identical.
			h = keyMix(h, m.paletteHash())
			m.AlbedoTileSigs[ty*grid+tx] = h
		}
	}

	hashTileRange := func(minX, maxX, minZ, maxZ float32) (tx0, tx1, ty0, ty1 int) {
		tx0 = int(math.Floor(float64((minX + l.Half) / tileWorld)))
		tx1 = int(math.Floor(float64((maxX + l.Half) / tileWorld)))
		ty0 = int(math.Floor(float64((minZ + l.Half) / tileWorld)))
		ty1 = int(math.Floor(float64((maxZ + l.Half) / tileWorld)))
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

	// Player-painted farm overlays.
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != build.StructureFarm || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
		fh := uint64(0x7b1a37c2d9e40715)
		fh = keyMix(fh, st.Seed)
		fh = build.HashBoundaryOptions(fh, st.Boundary)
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

	// Yard overlays (ground tone, wall collars, door trample, short path and
	// the shared gate position). The same margin as structureAlbedoTiles also
	// covers the gate seam spilling into an adjacent road cell.
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != build.StructureCottage || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
		yh := uint64(0x6a4e31f9c2b8d071)
		yh = keyMix(yh, st.Seed)
		yh = keyFloat(yh, st.Pos.X)
		yh = keyFloat(yh, st.Pos.Y)
		yh = keyFloat(yh, st.Pos.Z)
		yh = build.HashBoundaryOptions(yh, st.Boundary)
		yh = keyMix(yh, uint64(len(st.Poly)))
		for _, pt := range st.Poly {
			yh = keyFloat(yh, pt.X)
			yh = keyFloat(yh, pt.Z)
		}
		yh = keyMix(yh, uint64(len(st.Huts)))
		for _, hut := range st.Huts {
			yh = keyFloat(yh, hut.Pos.X)
			yh = keyFloat(yh, hut.Pos.Y)
			yh = keyFloat(yh, hut.Pos.Z)
			yh = keyFloat(yh, hut.Right.X)
			yh = keyFloat(yh, hut.Right.Z)
			yh = keyFloat(yh, hut.Width)
			yh = keyFloat(yh, hut.Depth)
			yh = keyMix(yh, hut.Seed)
		}
		if gate := build.YardGate(st); gate.Valid {
			yh = keyFloat(yh, gate.Center.X)
			yh = keyFloat(yh, gate.Center.Z)
			yh = keyFloat(yh, gate.EndA.X)
			yh = keyFloat(yh, gate.EndA.Z)
			yh = keyFloat(yh, gate.EndB.X)
			yh = keyFloat(yh, gate.EndB.Z)
			yh = keyFloat(yh, gate.Inward.X)
			yh = keyFloat(yh, gate.Inward.Z)
			yh = keyFloat(yh, gate.Width)
		} else {
			yh = keyMix(yh, 0x9e3779b9)
		}
		const margin = float32(3.0)
		tx0, tx1, ty0, ty1 := hashTileRange(minX-margin, maxX+margin, minZ-margin, maxZ+margin)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				m.AlbedoTileSigs[ty*grid+tx] = keyMix(m.AlbedoTileSigs[ty*grid+tx], yh)
			}
		}
	}

	// Player-painted dirt roads. Each road stroke hashes into the tiles its
	// cells (plus bristle/shadow margin) can touch.
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != build.StructureRoad || len(st.Cells) == 0 {
			continue
		}
		rh := uint64(0x2f8e6a17c4b90d53)
		rh = keyMix(rh, st.Seed)
		rh = build.HashBoundaryOptions(rh, st.Boundary)
		const margin = float32(3.0)
		half := build.BuildingModule / 2
		for _, c := range st.Cells {
			cx := (float32(c.X) + 0.5) * build.BuildingModule
			cz := (float32(c.Z) + 0.5) * build.BuildingModule
			tx0, tx1, ty0, ty1 := hashTileRange(cx-half-margin, cx+half+margin, cz-half-margin, cz+half+margin)
			for ty := ty0; ty <= ty1; ty++ {
				for tx := tx0; tx <= tx1; tx++ {
					m.AlbedoTileSigs[ty*grid+tx] = keyMix(m.AlbedoTileSigs[ty*grid+tx], rh)
				}
			}
		}
	}

	// Tuft contact-shadow overlays. Cleanup removes tufts before these
	// signatures are built, so tiles affected by cleared tuft shadows repaint.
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
