package build

import "testing"

func TestStructureGridAndFarmPolygon(t *testing.T) {
	cells := []GridCell{{X: 1, Z: 0}, {X: 0, Z: 0}, {X: 1, Z: 1}, {X: 1, Z: 0}}
	site, ok := NewStructureSite(StructureCottage, cells)
	if !ok || site.Kind != StructureCottage || len(site.Cells) != 3 || site.Seed == 0 {
		t.Fatalf("cottage site = %+v ok=%v, want 3 sorted cells", site, ok)
	}
	want := []GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 1, Z: 1}}
	for i := range want {
		if site.Cells[i] != want[i] {
			t.Fatalf("normalized cells = %+v, want %+v", site.Cells, want)
		}
	}
	if _, ok := NewStructureSite(StructureCottage, []GridCell{{X: 0, Z: 0}}); ok {
		t.Fatal("single cell should be below the minimum cottage footprint")
	}
	var tooMany []GridCell
	for i := 0; i <= CottageMaxCells; i++ {
		tooMany = append(tooMany, GridCell{X: i, Z: 0})
	}
	if _, ok := NewStructureSite(StructureCottage, tooMany); ok {
		t.Fatal("footprint above the maximum cottage cell count should be rejected")
	}
	if BuildingCellAt(0.2, 0.2) != BuildingCellAt(1.4, 1.4) {
		t.Fatal("points inside one module on the same side should share a cell")
	}
	if c := BuildingCellAt(4.2, -0.1); c.X != 2 || c.Z != -1 {
		t.Fatalf("BuildingCellAt(4.2,-0.1) = %+v, want (2,-1)", c)
	}

	fCells := []GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 0, Z: 1}, {X: 1, Z: 1}, {X: 1, Z: 1}}
	f, ok := NewStructureSite(StructureFarm, fCells)
	if !ok || f.Kind != StructureFarm || len(f.Cells) != 5 || f.Seed == 0 {
		t.Fatalf("farm site = %+v ok=%v, want 5 unique cells", f, ok)
	}
	if f.Seed == site.Seed {
		t.Fatal("cottage and farm seeds should incorporate kind")
	}
	if _, ok := NewStructureSite(StructureFarm, []GridCell{{X: 0, Z: 0}}); ok {
		t.Fatal("single cell farm should be rejected")
	}
	poly := FarmPolygonForCells(f.Cells)
	if len(poly) < 4 {
		t.Fatalf("farm polygon has %d vertices, want >= 4", len(poly))
	}
	minX, minZ, maxX, maxZ := PolyBounds(poly)
	if minX < -0.2 || minZ < -0.2 || maxX > 4.7 || maxZ > 3.2 {
		t.Fatalf("smoothed farm polygon escaped raw bounds: [%v,%v]-[%v,%v]", minX, minZ, maxX, maxZ)
	}
	if maxX-minX < 4.0 || maxZ-minZ < 2.5 {
		t.Fatalf("smoothed farm polygon collapsed: bbox %vx%v", maxX-minX, maxZ-minZ)
	}
	// Smoothing must create diagonal / curved transitions, not only 90-degree
	// axis-aligned cell edges.
	nonAxis := false
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		if abs32(b.X-a.X) > 0.01 && abs32(b.Z-a.Z) > 0.01 {
			nonAxis = true
		}
	}
	if !nonAxis || len(poly) <= 4 {
		t.Fatalf("farm boundary is still a rigid rectangle: verts=%d nonAxis=%v", len(poly), nonAxis)
	}
	// Boundary smoothing is an option: Smooth=false keeps strict 90° grid edges.
	gridPoly := StructurePolygonForCells(f.Cells, BoundaryOptions{Smooth: false})
	for i := range gridPoly {
		a, b := gridPoly[i], gridPoly[(i+1)%len(gridPoly)]
		if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
			t.Fatalf("Smooth=false polygon has diagonal edge %+v -> %+v", a, b)
		}
	}
	gridSite, ok := NewStructureSiteWithBoundary(StructureCottage, []GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 0, Z: 1}}, BoundaryOptions{Smooth: false})
	if !ok || gridSite.Boundary.Smooth {
		t.Fatalf("explicit Smooth=false option not preserved: %+v", gridSite)
	}
	smoothSite, _ := NewStructureSite(StructureCottage, []GridCell{{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 0, Z: 1}})
	if !smoothSite.Boundary.Smooth || smoothSite.Boundary == gridSite.Boundary {
		t.Fatalf("default smooth boundary not enabled: %+v", smoothSite)
	}
	cotGridPoly := StructurePolygonForCells(gridSite.Cells, gridSite.Boundary)
	for i := range cotGridPoly {
		a, b := cotGridPoly[i], cotGridPoly[(i+1)%len(cotGridPoly)]
		if abs32(b.X-a.X) > 0.001 && abs32(b.Z-a.Z) > 0.001 {
			t.Fatalf("cottage Smooth=false polygon has diagonal edge %+v -> %+v", a, b)
		}
	}
	cx, cz := BuildingCellCenter(GridCell{X: 0, Z: 0})
	if !PointInPoly(cx+BuildingModule, cz+BuildingModule*0.5, poly) {
		t.Fatal("farm polygon center cell is outside its boundary")
	}
	if PointInPoly(float32(3)*BuildingModule-0.05, float32(2)*BuildingModule-0.05, poly) {
		t.Fatal("unpainted corner cell should not be inside the farm polygon")
	}
	poly2 := FarmPolygonForCells(f.Cells)
	for i := range poly {
		if poly2[i] != poly[i] {
			t.Fatal("farm polygon is not deterministic")
		}
	}
}
