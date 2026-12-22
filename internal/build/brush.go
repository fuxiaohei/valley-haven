package build

// BrushCells returns the 2×2 cells stamped by a cottage/farm brush anchored at
// c. Stamps slide by a single module so even a fast diagonal stroke overlaps
// its previous stamp.
func BrushCells(c GridCell) [4]GridCell {
	return [4]GridCell{c, {X: c.X + 1, Z: c.Z}, {X: c.X, Z: c.Z + 1}, {X: c.X + 1, Z: c.Z + 1}}
}

// StampCells returns the cells stamped for kind at anchor c: a single 1×1 cell
// for roads, or the 2×2 brush for cottages and farms.
func StampCells(kind StructureKind, c GridCell) []GridCell {
	if kind == StructureRoad {
		return []GridCell{c}
	}
	cells := BrushCells(c)
	return cells[:]
}

// PlacementCell maps a ground position to the brush anchor for kind. Cottages
// and farms center the 2×2 brush on the nearest grid intersection; roads paint
// only the 1×1 cell under the pointer.
func PlacementCell(kind StructureKind, x, z float32) GridCell {
	if kind == StructureRoad {
		return BuildingCellAt(x, z)
	}
	half := BuildingModule / 2
	return BuildingCellAt(x-half, z-half)
}

// RasterLine returns the Bresenham cell line from a to b including endpoints.
func RasterLine(a, b GridCell) []GridCell {
	dx, dz := b.X-a.X, b.Z-a.Z
	sx, sz := 1, 1
	if dx < 0 {
		sx, dx = -1, -dx
	}
	if dz < 0 {
		sz, dz = -1, -dz
	}
	var out []GridCell
	err := dx - dz
	for {
		out = append(out, a)
		if a == b {
			return out
		}
		e2 := err * 2
		if e2 > -dz {
			err -= dz
			a.X += sx
		}
		if e2 < dx {
			err += dx
			a.Z += sz
		}
	}
}

// RasterRoadLine turns a diagonal Bresenham step into a 4-connected stair of
// 1×1 road cells; roads do not have a 2×2 stamp to hide corner gaps.
func RasterRoadLine(a, b GridCell) []GridCell {
	line := RasterLine(a, b)
	if len(line) < 2 {
		return line
	}
	out := make([]GridCell, 0, len(line)*2)
	out = append(out, line[0])
	for _, c := range line[1:] {
		prev := out[len(out)-1]
		if prev.X != c.X && prev.Z != c.Z {
			out = append(out, GridCell{X: c.X, Z: prev.Z})
		}
		out = append(out, c)
	}
	return out
}

// FillEnclosed floods only the outside of the painted cells. Closing a loop
// selects its interior, including any obstacles there; open notches in L/U
// shaped strokes remain unselected.
func FillEnclosed(cells map[GridCell]struct{}, start GridCell) {
	x0, x1, z0, z1 := start.X, start.X, start.Z, start.Z
	for c := range cells {
		x0 = min(x0, c.X-1)
		x1 = max(x1, c.X+1)
		z0 = min(z0, c.Z-1)
		z1 = max(z1, c.Z+1)
	}
	corner := GridCell{X: x0, Z: z0}
	queue := []GridCell{corner}
	outside := map[GridCell]bool{corner: true}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		for _, d := range [...]GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			p := GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if _, in := cells[p]; in || p.X < x0 || p.X > x1 || p.Z < z0 || p.Z > z1 || outside[p] {
				continue
			}
			outside[p] = true
			queue = append(queue, p)
		}
	}
	for z := z0 + 1; z < z1; z++ {
		for x := x0 + 1; x < x1; x++ {
			c := GridCell{X: x, Z: z}
			if !outside[c] {
				cells[c] = struct{}{}
			}
		}
	}
}
