package render

import (
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
)

func testExpandedLayoutHeightTextureAndMeshes(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.GeneratePreview(p)
	l := p.Layout()
	stride := l.Stride()
	if len(m.Heights) != stride*stride {
		t.Fatalf("expanded heights = %d, want %d", len(m.Heights), stride*stride)
	}
	px := heightTexturePixels(m)
	if len(px) != stride*stride*4 {
		t.Fatalf("expanded height texture bytes = %d, want %d", len(px), stride*stride*4)
	}
	decode := func(i int) float32 {
		v := float32(px[i*4])*256 + float32(px[i*4+1])
		return v/65535*64 - 8
	}
	worst := float32(0)
	for i, h := range m.Heights {
		if d := absF32(decode(i) - h); d > worst {
			worst = d
		}
	}
	if worst > 0.01 {
		t.Fatalf("expanded height roundtrip drift %.4f m", worst)
	}
	// Triangulated sampling matches the visible mesh surface across the
	// expanded map, including points beyond the old ±120 m bounds.
	worstSample := float32(0)
	for z := float32(-235); z <= 235; z += 37.5 {
		for x := float32(-235); x <= 235; x += 37.5 {
			want := terrainSurfaceHeight(m, x, z)
			got := samplePackedHeightLayout(px, x, z, l)
			if d := absF32(got - want); d > worstSample {
				worstSample = d
			}
		}
	}
	if worstSample > 0.02 {
		t.Fatalf("expanded triangulated height sampling drift %.4f m", worstSample)
	}

	mesh := buildTerrainMesh(m)
	if len(mesh.Positions) != stride*stride || len(mesh.Indices) != l.Cells*l.Cells*6 {
		t.Fatalf("expanded terrain mesh verts=%d indices=%d", len(mesh.Positions), len(mesh.Indices))
	}
	minX, maxX, minZ, maxZ := float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for _, v := range mesh.Positions {
		minX, maxX = min(minX, v.X), max(maxX, v.X)
		minZ, maxZ = min(minZ, v.Z), max(maxZ, v.Z)
	}
	if minX != -240 || maxX != 240 || minZ != -240 || maxZ != 240 {
		t.Fatalf("expanded terrain mesh bounds x[%v,%v] z[%v,%v]", minX, maxX, minZ, maxZ)
	}
	for _, uv := range mesh.UVs {
		if uv.X < 0 || uv.X > 1 || uv.Y < 0 || uv.Y > 1 {
			t.Fatalf("terrain UV outside [0,1]: %+v", uv)
		}
	}
	water := waterPlaneMesh(m)
	if len(water.Positions) == 0 || len(water.Indices) == 0 {
		t.Fatal("expanded map produced no water mesh")
	}
	for i, v := range water.Positions {
		if absF32(v.X) > 240 || absF32(v.Z) > 240 {
			t.Fatalf("water vertex %d outside expanded map: %+v", i, v)
		}
		if absF32(v.Y-m.WaterAt(v.X, v.Z)) > 0.01 {
			t.Fatalf("water vertex %d Y %.3f does not follow surface %.3f", i, v.Y, m.WaterAt(v.X, v.Z))
		}
	}

	// Canopy shade follows trees placed beyond the old ±120 m bounds.
	shade := buildShadeMap(m)
	foundOuter := false
	for i := range m.Trees {
		tr := &m.Trees[i]
		if absF32(tr.Pos.X) <= 120 && absF32(tr.Pos.Z) <= 120 {
			continue
		}
		foundOuter = true
		if shadeAtLayout(shade, tr.Pos.X, tr.Pos.Z, l) <= 0 {
			t.Fatalf("outer tree at (%.1f,%.1f) has no canopy shade", tr.Pos.X, tr.Pos.Z)
		}
		break
	}
	if !foundOuter {
		t.Fatal("expanded map has no tree outside legacy bounds")
	}
}

func samplePackedHeightLayout(px []byte, x, z float32, l mapgen.Layout) float32 {
	n := l.Cells
	g := l.Stride()
	decode := func(ix, iz int) float32 {
		i := (iz*g + ix) * 4
		v := float32(px[i])*256 + float32(px[i+1])
		return v/65535*64 - 8
	}
	fx := (x + l.Half) / l.Span() * float32(n)
	fz := (z + l.Half) / l.Span() * float32(n)
	fx = max(0, min(float32(n), fx))
	fz = max(0, min(float32(n), fz))
	ix, iz := int(fx), int(fz)
	if ix >= n {
		ix = n - 1
	}
	if iz >= n {
		iz = n - 1
	}
	tx, tz := fx-float32(ix), fz-float32(iz)
	if tx+tz <= 1 {
		h00, h10, h01 := decode(ix, iz), decode(ix+1, iz), decode(ix, iz+1)
		return h00 + (h10-h00)*tx + (h01-h00)*tz
	}
	h11, h01, h10 := decode(ix+1, iz+1), decode(ix, iz+1), decode(ix+1, iz)
	return h11 + (h01-h11)*(1-tx) + (h10-h11)*(1-tz)
}

func testExpandedShadowBoundsCoverVisibleMap(t *testing.T) {
	c := camera.NewCamera()
	c.SetWorld(240)
	c.SetViewSize(1440, 900)
	c.Reset()
	c.TargetX, c.TargetZ, c.Dist = 180, -170, 360
	cam := c.Frame(1440.0/900.0, 1440, 900)
	b := shadowMaskBoundsForHalf(cam, 1440, 900, 240)
	if b.CenterX <= 40 || b.CenterZ >= -70 || b.Half < 80 {
		t.Fatalf("expanded outer shadow bounds = centre(%.1f,%.1f) half %.1f, not following expanded world", b.CenterX, b.CenterZ, b.Half)
	}
	// A close-up camera over the outer corner still produces bounds around
	// that outer corner, not clipped back to the legacy ±120 map.
	cc := *c
	cc.TargetX, cc.TargetZ, cc.Dist = 175, -160, 70
	near := cc.Frame(1440.0/900.0, 1440, 900)
	nb := shadowMaskBoundsForHalf(near, 1440, 900, 240)
	if nb.CenterX < 100 {
		t.Fatalf("outer-corner shadow bounds centre X = %.1f, not following expanded world", nb.CenterX)
	}
}

func testMaxZoomCullsGroundCoverTriangles(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 427
	p.Season = mapgen.SeasonEarly
	m := mapgen.GeneratePreview(p)
	c := camera.NewCamera()
	c.SetWorld(p.Layout().Half)
	c.SetViewSize(1440, 900)
	c.Reset()
	c.Dist = 360
	c.TargetX, c.TargetZ = 0, 0
	c.Clamp()
	cam := c.Frame(1440.0/900.0, 1440, 900)
	lod, _ := selectNaturalLOD(m, cam, 900, naturalLODState{})
	hiddenTufts := 0
	for _, h := range lod.hideTufts {
		if h {
			hiddenTufts++
		}
	}
	if len(m.Tufts) == 0 || hiddenTufts*1000 < len(m.Tufts)*995 {
		t.Fatalf("max zoom hides %d/%d ground-cover tufts, want nearly all", hiddenTufts, len(m.Tufts))
	}
	hiddenBushes := 0
	for _, h := range lod.hideBushes {
		if h {
			hiddenBushes++
		}
	}
	if len(m.Bushes) == 0 || hiddenBushes*100 < len(m.Bushes)*75 {
		t.Fatalf("max zoom hides only %d/%d bushes, want at least 75%%", hiddenBushes, len(m.Bushes))
	}
	// Trees remain drawn at overview distance (they are the readable forest
	// silhouette); the far-cull only applies below the tree pixel threshold.
	hiddenTrees := 0
	for _, h := range lod.hideTrees {
		if h {
			hiddenTrees++
		}
	}
	if len(m.Trees) == 0 || hiddenTrees > len(m.Trees)/10 {
		t.Fatalf("max zoom hides %d/%d trees unexpectedly", hiddenTrees, len(m.Trees))
	}
	// Overview trees use the compact LOD2 crown instead of thousands of
	// full-detail LOD1 trees.
	coarseTrees := 0
	for _, coarse := range lod.treeCoarse {
		if coarse {
			coarseTrees++
		}
	}
	if len(m.Trees) == 0 || coarseTrees*100 < len(m.Trees)*80 {
		t.Fatalf("max zoom selects only %d/%d coarse trees, want at least 80%%", coarseTrees, len(m.Trees))
	}
	// Opening close-up keeps ground cover visible near the frame.
	c.Reset()
	cam = c.Frame(1440.0/900.0, 1440, 900)
	lodNear, _ := selectNaturalLOD(m, cam, 900, naturalLODState{})
	shown := 0
	for _, h := range lodNear.hideTufts {
		if !h {
			shown++
		}
	}
	if shown == 0 {
		t.Fatal("opening close-up hid every ground-cover tuft")
	}
}

func testFarCullHasHysteresis(t *testing.T) {
	const hide = float32(4.0)
	if cullFar(4.2, hide, false) {
		t.Fatal("freshly visible prop should not hide above threshold")
	}
	if !cullFar(4.2, hide, true) {
		t.Fatal("hidden prop should stay hidden inside re-entry hysteresis band")
	}
	if cullFar(5.5, hide, true) {
		t.Fatal("hidden prop should reappear above 1.35x threshold")
	}
}

func TestExpandedLayoutRenderBasics(t *testing.T) {
	t.Run("ExpandedLayoutHeightTextureAndMeshes", testExpandedLayoutHeightTextureAndMeshes)
	t.Run("ExpandedShadowBoundsCoverVisibleMap", testExpandedShadowBoundsCoverVisibleMap)
}

func TestFarCullingAndZoom(t *testing.T) {
	t.Run("MaxZoomCullsGroundCoverTriangles", testMaxZoomCullsGroundCoverTriangles)
	t.Run("FarCullHasHysteresis", testFarCullHasHysteresis)
}
