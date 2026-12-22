package mapgen

import (
	"math"
	"sort"
)

// yardField is a resolved cottage yard with pixel bounds in the current albedo
// resolution, used to locate the region an incremental yard cleanup repaints.
type yardField struct {
	poly               []Vec2
	px0, px1, pz0, pz1 int
}

func yardFieldFor(st *Structure, size int) yardField {
	yf := yardField{poly: st.Poly}
	minX, minZ, maxX, maxZ := polyBounds(st.Poly)
	yf.px0 = max(0, int((minX+WorldHalf)/WorldSize*float32(size))-1)
	yf.px1 = min(size-1, int((maxX+WorldHalf)/WorldSize*float32(size))+1)
	yf.pz0 = max(0, int((minZ+WorldHalf)/WorldSize*float32(size))-1)
	yf.pz1 = min(size-1, int((maxZ+WorldHalf)/WorldSize*float32(size))+1)
	return yf
}

// paintYardAlbedo repaints the original natural ground colour around one newly
// placed cottage yard, together with surrounding overlays in a small safety
// margin, and returns the touched tiles. It changes no palette or detail mask:
// it only rewrites the ground without the baked contact shadows of tufts that
// were cleared, while reapplying surviving tuft shadows and farm wheat. The
// result stays byte-identical to a fresh generation.
func (m *Map) paintYardAlbedo(st *Structure) []int {
	size := m.AlbedoResolution()
	if size <= 0 || len(m.Albedo) != size*size*4 || st == nil || st.Kind != StructureCottage || len(st.Poly) < 3 {
		return nil
	}
	yf := yardFieldFor(st, size)
	margin := int(math.Ceil(4.0/WorldSize*float64(size))) + 2
	px0, px1 := max(0, yf.px0-margin), min(size-1, yf.px1+margin)
	pz0, pz1 := max(0, yf.pz0-margin), min(size-1, yf.pz1+margin)
	gp := m.newGroundStyle()
	seed := m.Params.Seed
	for py := pz0; py <= pz1; py++ {
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * WorldHalf
		for px := px0; px <= px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			col, detail := gp.pixel(m, u*WorldHalf, z)
			i := (py*size + px) * 4
			m.Albedo[i+0] = colorByte(col.r)
			m.Albedo[i+1] = colorByte(col.g)
			m.Albedo[i+2] = colorByte(col.b)
			m.Albedo[i+3] = colorByte(detail)
		}
	}
	cWheat, cWheat2 := fieldWheatColors(m.Params.Season)
	paintFarmTile(m.Albedo, size, m, farmFields(m, size), cWheat, cWheat2, seed, px0, pz0, px1+1, pz1+1)
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		radius := float32(0.24) * t.Scale
		paintSoftShadow(m.Albedo, size, t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, gp.shadowTint, px0, pz0, px1+1, pz1+1)
	}
	grid := 1
	tilePx := size
	if size%AlbedoTileGrid == 0 {
		grid = AlbedoTileGrid
		tilePx = size / grid
	}
	dirty := make(map[int]struct{})
	for ty := pz0 / tilePx; ty <= min(grid-1, pz1/tilePx); ty++ {
		for tx := px0 / tilePx; tx <= min(grid-1, px1/tilePx); tx++ {
			dirty[ty*grid+tx] = struct{}{}
		}
	}
	tiles := make([]int, 0, len(dirty))
	for ti := range dirty {
		tiles = append(tiles, ti)
	}
	sort.Ints(tiles)
	return tiles
}

func pointInAnyYard(x, z float32, yards []*Structure) bool {
	for _, st := range yards {
		if len(st.Poly) >= 3 && pointInPoly(x, z, st.Poly) {
			return true
		}
	}
	return false
}

func filterOutsideYards[T any](items []T, pos func(T) Vec3, yards []*Structure) ([]T, bool) {
	if len(items) == 0 || len(yards) == 0 {
		return items, false
	}
	out := items[:0]
	changed := false
	for _, item := range items {
		p := pos(item)
		if pointInAnyYard(p.X, p.Z, yards) {
			changed = true
			continue
		}
		out = append(out, item)
	}
	if !changed {
		return items, false
	}
	if len(out) == 0 {
		return nil, true
	}
	return out, true
}

// keepYardTuft decides which non-flower weeds survive inside a yard. It keeps
// roughly half of the grass clumps and tall stalks using a stable position hash
// (about the same in every season), while removing flowers entirely.
func keepYardTuft(t Tuft) bool {
	if t.Kind == 1 {
		return false
	}
	h := uint64(math.Float32bits(t.Pos.X))*0x9e3779b97f4a7c15 ^
		uint64(math.Float32bits(t.Pos.Z))*0xc2b2ae3d27d4eb4f ^
		uint64(t.Kind)*0x94d049bb133111eb
	h ^= h >> 29
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	return h&1 == 0
}

func filterYardTufts(items []Tuft, yards []*Structure) ([]Tuft, bool) {
	if len(items) == 0 || len(yards) == 0 {
		return items, false
	}
	out := items[:0]
	changed := false
	for _, t := range items {
		if pointInAnyYard(t.Pos.X, t.Pos.Z, yards) && !keepYardTuft(t) {
			changed = true
			continue
		}
		out = append(out, t)
	}
	if !changed {
		return items, false
	}
	if len(out) == 0 {
		return nil, true
	}
	return out, true
}

// removeYardProps clears trees, bushes, rocks and flowers inside the fenced
// cottage yards, and thins the remaining non-flower weeds to about half. Every
// surviving prop keeps its original order, coordinates and colours; the weeds
// that stay are still baked as normal ground-level tufts and shadows.
func (m *Map) removeYardProps(yards []*Structure) bool {
	if len(yards) == 0 {
		return false
	}
	changed := false
	var c bool
	if m.Trees, c = filterOutsideYards(m.Trees, func(t Tree) Vec3 { return t.Pos }, yards); c {
		changed = true
	}
	if m.Bushes, c = filterOutsideYards(m.Bushes, func(b Bush) Vec3 { return b.Pos }, yards); c {
		changed = true
	}
	if m.Rocks, c = filterOutsideYards(m.Rocks, func(r Rock) Vec3 { return r.Pos }, yards); c {
		changed = true
	}
	if m.Tufts, c = filterYardTufts(m.Tufts, yards); c {
		changed = true
	}
	return changed
}

func (m *Map) clearYardProps(st *Structure) bool {
	if st == nil || st.Kind != StructureCottage || len(st.Poly) < 3 {
		return false
	}
	return m.removeYardProps([]*Structure{st})
}

// clearYardPropsAll is called after natural placement during generation so
// every resolved cottage yard starts clean and no tuft shadows are baked there.
func (m *Map) clearYardPropsAll() bool {
	var yards []*Structure
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind == StructureCottage && len(st.Poly) >= 3 {
			yards = append(yards, st)
		}
	}
	return m.removeYardProps(yards)
}

// refreshPropStats recomputes natural prop counters after incremental yard
// cleanup; terrain/water scans in computeStats are unaffected.
func (m *Map) refreshPropStats() {
	m.Stats.Trees = len(m.Trees)
	m.Stats.Conifer, m.Stats.Broadleaf = 0, 0
	for _, t := range m.Trees {
		if t.Kind == TreeConifer {
			m.Stats.Conifer++
		} else {
			m.Stats.Broadleaf++
		}
	}
	m.Stats.Rocks = len(m.Rocks)
	m.Stats.Bushes = len(m.Bushes)
	m.Stats.Tufts = len(m.Tufts)
}
