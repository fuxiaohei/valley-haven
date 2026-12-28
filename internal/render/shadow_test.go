package render

import (
	"fmt"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/render/camera"
)

// TestShadowPatchBuffersMatchTerrainTriangulation checks the mask-pass
// receiver patch is the minimal single quad (the vertex shader is affine in
// the corner coordinate, so a subdivided grid interpolates identical values
// while multiplying the submitted triangles) and keeps the terrain's diagonal
// winding (the actual slope matching comes from the terrain-mesh receiver
// sampling the world-space mask).
func testShadowPatchBuffersMatchTerrainTriangulation(t *testing.T) {
	verts, idx, count := buildShadowPatchBuffers()
	const gx = shadowPatchX + 1
	if len(verts) != gx*(shadowPatchZ+1)*8 {
		t.Fatalf("shadow patch vertex bytes = %d, want %d", len(verts), gx*(shadowPatchZ+1)*8)
	}
	if len(verts) != 4*8 || count != 6 || int(count)*4 != len(idx) {
		t.Fatalf("shadow patch must be one quad: verts=%d indices=%d (bytes %d)", len(verts), count, len(idx))
	}
	read := func(i int) uint32 {
		return uint32(idx[i*4]) | uint32(idx[i*4+1])<<8 | uint32(idx[i*4+2])<<16 | uint32(idx[i*4+3])<<24
	}
	for i, want := range []uint32{0, gx, 1, 1, gx, gx + 1} {
		if got := read(i); got != want {
			t.Fatalf("first cell index[%d] = %d, want %d", i, got, want)
		}
	}
}

// TestShadowMaskBoundsCoversVisibleTerrain checks the world-space orthographic
// mask rectangle contains the frustum's intersection with the terrain height
// slab for the fixed review cameras, so the terrain receiver never samples an
// uncovered edge.
func testShadowMaskBoundsCoversVisibleTerrain(t *testing.T) {
	cases := []camera.Camera{
		{TargetX: -2, TargetZ: 19, Dist: 56, Yaw: -0.62, Pitch: 0.78},
		{TargetX: -5.5, TargetZ: 19.5, Dist: 30, Yaw: -0.62, Pitch: 0.72},
		{TargetX: -48, TargetZ: 22, Dist: 44, Yaw: -0.62, Pitch: 0.86},
		{TargetX: -4, TargetZ: -14, Dist: 78, Yaw: -0.62, Pitch: 1.12},
		{TargetX: -2, TargetZ: 19, Dist: 240, Yaw: -0.62 + 0.55, Pitch: 0.78},
	}
	const w, h = float32(2880), float32(1800)
	for i := range cases {
		c := cases[i]
		cam := c.Frame(w/h, w, h)
		b := shadowMaskBoundsFor(cam, w, h)
		if b.Half < shadowMaskMinHalf {
			t.Fatalf("case %d: half extent %.2f below minimum", i, b.Half)
		}
		for _, py := range []float32{-10, 0, 30, 60} {
			for _, corner := range [][2]float32{{0, 0}, {w, 0}, {0, h}, {w, h}} {
				ray := cam.ScreenRay(corner[0], corner[1], w, h)
				if math.Abs(float64(ray.Dir.Y)) < 1e-4 {
					continue
				}
				tt := (py - ray.Origin.Y) / ray.Dir.Y
				if tt <= 0 {
					continue
				}
				p := ray.At(tt)
				if absF32(p.X) > mapgen.WorldHalf || absF32(p.Z) > mapgen.WorldHalf {
					continue // outside the playable world box
				}
				if absF32(p.X-b.CenterX) > b.Half+1e-3 || absF32(p.Z-b.CenterZ) > b.Half+1e-3 {
					t.Fatalf("case %d plane %.0f corner %v hit (%.2f,%.2f) outside mask center=(%.2f,%.2f) half=%.2f",
						i, py, corner, p.X, p.Z, b.CenterX, b.CenterZ, b.Half)
				}
			}
		}
	}
}

// TestFencePostShadowAndContactFollowBuildingLOD guards r01 R2's LOD side
// finding: a distant cottage switches its yard fence to the coarse LOD1 post
// spacing, so both the directional post shadows and the contact feet must
// switch with it instead of keeping a dense row of LOD0 post shadows.
func TestFencePostShadowAndContactFollowBuildingLOD(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	m.Trees = nil
	m.Bushes = nil
	m.Rocks = nil
	const cx, cz = float32(4), float32(6)
	poly := [][2]float32{{cx - 5, cz - 4}, {cx + 5, cz - 4}, {cx + 5, cz + 4}, {cx - 5, cz + 4}}
	m.Structures = []build.Structure{{
		Kind: build.StructureCottage,
		Poly: []geom.Vec2{{X: poly[0][0], Z: poly[0][1]}, {X: poly[1][0], Z: poly[1][1]}, {X: poly[2][0], Z: poly[2][1]}, {X: poly[3][0], Z: poly[3][1]}},
		Huts: []build.Cottage{{Pos: geom.Vec3{X: cx, Y: 0, Z: cz}, Right: geom.Vec2{X: 1}, Width: 4, Depth: 2.4}},
	}}
	gate := build.YardGate(&m.Structures[0])
	near := []bool{true}
	far := []bool{false}
	// Roof shadows stay one instance per hut; post shadows live in their own
	// batch and must follow the same LOD spacing as the fence mesh.
	roofs := buildBuildingShadowBatch(m, near)
	if len(roofs.transforms) != 1 {
		t.Fatalf("building roof shadow instances = %d, want 1", len(roofs.transforms))
	}
	b0, post0 := buildPostShadowBatch(m, near)
	b1, post1 := buildPostShadowBatch(m, far)
	fenceStyle := buildmesh.DefaultYardStyle().Fence
	want0 := len(buildmesh.FencePostPositionsStyled(poly, m.HeightAt, true, fenceStyle, gate))
	want1 := len(buildmesh.FencePostPositionsStyled(poly, m.HeightAt, false, fenceStyle, gate))
	if post0 != want0 || post1 != want1 || len(b0.transforms) != want0 || len(b1.transforms) != want1 {
		t.Fatalf("shadow posts LOD0/LOD1 = %d/%d, want %d/%d", post0, post1, want0, want1)
	}
	if post0 <= post1 {
		t.Fatalf("LOD0 shadow posts %d should exceed LOD1 %d", post0, post1)
	}
	// Post shadow instances must sit at the fence mesh's visible post centres.
	for i, p := range buildmesh.FencePostPositionsStyled(poly, m.HeightAt, true, fenceStyle, gate) {
		if got := b0.transforms[i][12]; absF32(got-p.X) > 1e-3 {
			t.Fatalf("LOD0 post %d X = %.3f, want %.3f", i, got, p.X)
		}
	}
	c0 := buildContactMesh(m, near)
	c1 := buildContactMesh(m, far)
	vertsPerPatch := (contactPatchCells + 1) * (contactPatchCells + 1)
	if got, want := len(c0.Positions)/vertsPerPatch, 1+want0; got != want {
		t.Fatalf("LOD0 contact patches = %d, want %d", got, want)
	}
	if got, want := len(c1.Positions)/vertsPerPatch, 1+want1; got != want {
		t.Fatalf("LOD1 contact patches = %d, want %d", got, want)
	}
}

// checkTerrainMaskCoverage independently checks every terrain height-grid
// vertex inside the camera frustum against the generated shadow mask bounds
// using WorldToScreen (not the corner-ray construction). It also verifies the
// mask UV stays inside [0,1] so the receiver never clamps or stretches an
// edge texel across visible terrain.
func checkTerrainMaskCoverage(t *testing.T, m *mapgen.Map, c camera.Camera, w, h float32) (b shadowMaskMapping, inside, missed, uvOut int) {
	t.Helper()
	cam := c.Frame(w/h, w, h)
	b = shadowMaskBoundsFor(cam, w, h)
	const n = mapgen.GridResolution
	const g = n + 1
	cell := float32(mapgen.WorldSize) / float32(n)
	for iz := 0; iz < g; iz++ {
		z := -mapgen.WorldHalf + float32(iz)*cell
		for ix := 0; ix < g; ix++ {
			x := -mapgen.WorldHalf + float32(ix)*cell
			y := m.Heights[iz*g+ix]
			_, _, ok := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, w, h)
			if !ok {
				continue
			}
			inside++
			if absF32(x-b.CenterX) > b.Half || absF32(z-b.CenterZ) > b.Half {
				missed++
			}
			u := (x-b.CenterX)/(2*b.Half) + 0.5
			v := 0.5 - (z-b.CenterZ)/(2*b.Half)
			if u < 0 || u > 1 || v < 0 || v > 1 {
				uvOut++
			}
		}
	}
	return b, inside, missed, uvOut
}

// TestShadowMaskBoundsCoversVisibleTerrainVertices is the independent R4
// regression: over continuous zoom ranges, all pitches/pan/aspect checks, every
// terrain vertex inside the frustum must fall inside the generated mask. The
// r02 corner-ray implementation collapsed to a 16 m square once the corner
// rays missed the map, even with the whole valley still visible.
func testShadowMaskBoundsCoversVisibleTerrainVertices(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	const w, h = float32(2880), float32(1800)
	type cameraCase struct {
		name string
		c    camera.Camera
		w, h float32
	}
	var cases []cameraCase
	add := func(name string, c camera.Camera, cw, ch float32) {
		cases = append(cases, cameraCase{name: name, c: c, w: cw, h: ch})
	}
	base := camera.Camera{TargetX: -2, TargetZ: 19, Yaw: -0.62, Pitch: 0.78}
	// Main review zoom ranges: both sides of the r02 discontinuities, plus
	// the maximum dist and the existing art cameras.
	for _, d := range []float32{56, 84, 126, 210, 240, 330} {
		c := base
		c.Dist = d
		add(fmt.Sprintf("base-dist-%.0f", d), c, w, h)
	}
	for d := 260; d <= 270; d++ {
		c := base
		c.Dist = float32(d)
		add(fmt.Sprintf("zoom-a-%.0f", float32(d)), c, w, h)
	}
	for d := 300; d <= 310; d++ {
		c := base
		c.Dist = float32(d)
		add(fmt.Sprintf("zoom-b-%.0f", float32(d)), c, w, h)
	}
	// Pitch variants at near / transition / far zooms.
	for _, pitch := range []float32{0.42, 0.56, 0.92, 1.12} {
		for _, d := range []float32{126, 265, 305, 330} {
			c := base
			c.Pitch = pitch
			c.Dist = d
			add(fmt.Sprintf("pitch-%.2f-dist-%.0f", pitch, d), c, w, h)
		}
	}
	// Off-centre pan targets and yaw variants.
	for _, off := range [][2]float32{{-40, -35}, {35, 28}, {-70, 60}, {75, -55}} {
		for _, d := range []float32{126, 265, 305, 330} {
			c := base
			c.TargetX += off[0]
			c.TargetZ += off[1]
			c.Dist = d
			add(fmt.Sprintf("pan-%.0f_%.0f-dist-%.0f", off[0], off[1], d), c, w, h)
		}
	}
	for _, yaw := range []float32{-2.2, 0.2, 1.35, 2.6} {
		for _, d := range []float32{265, 305} {
			c := base
			c.Yaw = yaw
			c.Dist = d
			add(fmt.Sprintf("yaw-%.2f-dist-%.0f", yaw, d), c, w, h)
		}
	}
	// Aspect ratios: 16:10 reference, 4:3, 21:9 and portrait-ish square.
	for _, dims := range [][2]float32{{2400, 1800}, {3360, 1440}, {1600, 1600}} {
		for _, d := range []float32{265, 305, 330} {
			c := base
			c.Dist = d
			add(fmt.Sprintf("aspect-%.0fx%.0f-dist-%.0f", dims[0], dims[1], d), c, dims[0], dims[1])
		}
	}
	// Report the key R4 table when run with -v for evidence logs.
	reportD := map[float32]bool{}
	for d := 260; d <= 270; d++ {
		reportD[float32(d)] = true
	}
	for d := 300; d <= 310; d++ {
		reportD[float32(d)] = true
	}
	reportD[330] = true
	for _, tc := range cases {
		b, inside, missed, uvOut := checkTerrainMaskCoverage(t, m, tc.c, tc.w, tc.h)
		if inside == 0 {
			// A camera looking at the map from every tested variant should see
			// some terrain; an empty frustum would hide coverage bugs.
			t.Fatalf("%s: no terrain vertices inside frustum", tc.name)
		}
		if missed != 0 || uvOut != 0 {
			t.Fatalf("%s: visible terrain outside mask bounds: missed=%d/%d (%.2f%%), uv_out=%d center=(%.1f,%.1f) half=%.1f",
				tc.name, missed, inside, 100*float64(missed)/float64(inside), uvOut, b.CenterX, b.CenterZ, b.Half)
		}
		if tc.name == fmt.Sprintf("zoom-a-%.0f", tc.c.Dist) || tc.name == fmt.Sprintf("zoom-b-%.0f", tc.c.Dist) || tc.name == "base-dist-330" {
			if reportD[tc.c.Dist] {
				t.Logf("R4 bounds dist=%.0f center=(%.1f,%.1f) half=%.1f visible_vertices=%d missed=0 uv_out=0",
					tc.c.Dist, b.CenterX, b.CenterZ, b.Half, inside)
			}
		}
	}
	t.Logf("R4 coverage matrix: %d cameras (continuous 260-270 / 300-310 both directions, dist 56-330, pitches 0.42-1.12, pans, yaws, aspects 4:3/16:10/21:9/square) all visible terrain vertices covered", len(cases))
	// Fallback: a frustum that misses the world entirely must conservatively
	// cover the whole map rather than collapsing to a small origin patch.
	away := scene3d.NewPerspectiveCamera(math3d.Vec3{X: 500, Y: 500, Z: 500}, 0.56, 16.0/9.0, 0.5, 900)
	away.LookAt(math3d.Vec3{X: 1500, Y: 1500, Z: 1500}, math3d.Vec3Up())
	fb := shadowMaskBoundsFor(away, w, h)
	if fb.Half < float32(mapgen.WorldHalf) {
		t.Fatalf("missed-map fallback half=%.2f, want full-map coverage >= %.2f", fb.Half, mapgen.WorldHalf)
	}
}

func TestFencePostShadowsAndContactsFollowYardStyle(t *testing.T) {
	p := mapgen.DefaultParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := mapgen.Generate(p)
	m.Trees = nil
	m.Bushes = nil
	m.Rocks = nil
	const cx, cz = float32(4), float32(6)
	m.Structures = []build.Structure{{
		Kind: build.StructureCottage,
		Poly: []geom.Vec2{{X: cx - 5, Z: cz - 4}, {X: cx + 5, Z: cz - 4}, {X: cx + 5, Z: cz + 4}, {X: cx - 5, Z: cz + 4}},
		Huts: []build.Cottage{{Pos: geom.Vec3{X: cx, Y: 0, Z: cz}, Right: geom.Vec2{X: 1}, Width: 4, Depth: 2.4}},
	}}
	poly := [][2]float32{{cx - 5, cz - 4}, {cx + 5, cz - 4}, {cx + 5, cz + 4}, {cx - 5, cz + 4}}
	gate := build.YardGate(&m.Structures[0])
	for _, style := range []buildmesh.FenceStyle{buildmesh.FenceOriginal, buildmesh.FenceLight} {
		for _, detail := range []bool{false, true} {
			near := []bool{detail}
			want := buildmesh.FencePostPositionsStyled(poly, m.HeightAt, detail, style, gate)
			batch, posts := buildPostShadowBatchStyled(m, near, style)
			if posts != len(want) || len(batch.transforms) != len(want) {
				t.Fatalf("style=%v detail=%v post shadows=%d/%d want %d", style, detail, posts, len(batch.transforms), len(want))
			}
			contact := buildContactMeshStyled(m, near, style)
			vertsPerPatch := (contactPatchCells + 1) * (contactPatchCells + 1)
			if got, wantPatches := len(contact.Positions)/vertsPerPatch, 1+len(want); got != wantPatches {
				t.Fatalf("style=%v detail=%v contact patches=%d want %d", style, detail, got, wantPatches)
			}
		}
	}
	oldCount := len(buildmesh.FencePostPositionsStyled(poly, m.HeightAt, true, buildmesh.FenceOriginal, gate))
	newCount := len(buildmesh.FencePostPositionsStyled(poly, m.HeightAt, true, buildmesh.FenceLight, gate))
	if newCount >= oldCount {
		t.Fatalf("light fence post count %d should be below original %d", newCount, oldCount)
	}
}

func TestCottageShadowFootprintCoversStyledRoofEnvelope(t *testing.T) {
	height := func(x, z float32) float32 { return 0.03*x - 0.02*z }
	for _, tc := range []struct {
		name  string
		style buildmesh.YardStyle
	}{
		{"original", buildmesh.OriginalYardStyle()},
		{"production", buildmesh.DefaultYardStyle()},
	} {
		for seed := uint64(0); seed < 8; seed++ {
			h := build.Cottage{Pos: geom.Vec3{X: 2, Y: 0.5, Z: -3}, Right: geom.Vec2{X: 1}, Width: 4.6, Depth: 4.6 * 0.59, Seed: seed}
			st := build.Structure{Kind: build.StructureCottage, Huts: []build.Cottage{h}}
			mesh := &mesh.PropMesh{}
			buildmesh.AppendYardStyled(mesh, &st, height, false, tc.style)
			maxX, maxZ := float32(0), float32(0)
			for _, v := range mesh.Vertices {
				dx := v.Pos.X - h.Pos.X
				dz := v.Pos.Z - h.Pos.Z
				// Right=(1,0): local X=dx, local Z=dz.
				if absF32(dx) > maxX {
					maxX = absF32(dx)
				}
				if absF32(dz) > maxZ {
					maxZ = absF32(dz)
				}
			}
			footU := h.Width * 0.61
			footV := h.Depth * 0.56
			if maxX > footU+1e-4 || maxZ > footV+1e-4 {
				t.Fatalf("%s seed %d roof mesh extent (%.3f,%.3f) exceeds shadow proxy footprint (%.3f,%.3f)", tc.name, seed, maxX, maxZ, footU, footV)
			}
		}
	}
}

// TestShadowMaskCacheKeyTracksInputs verifies the Phase 4 mask cache key
// changes whenever any shader-visible shadow input changes (world mapping,
// sun/shadow lighting, map revision, caster batch generation), while an
// unchanged frame keeps the same key so retained mask targets can be reused.
func TestShadowMaskCacheKeyTracksInputs(t *testing.T) {
	r := &Renderer{}
	r.shadowMapWritten = shadowMaskMapping{CenterX: 1, CenterZ: 2, Half: 30}
	r.shadowMapWrittenValid = true
	res := &mapResources{rev: 7, season: mapgen.SeasonSpring}
	light := func(tod float32) environment.DayLighting {
		return environment.LightingAt(tod, res.season)
	}
	base := r.shadowMaskKeyFor(res, light(0.4))
	if got := r.shadowMaskKeyFor(res, light(0.4)); got != base {
		t.Fatalf("unchanged frame key changed: %+v vs %+v", got, base)
	}
	if key := r.shadowMaskKeyFor(res, light(0.6)); key == base {
		t.Fatal("key ignored time-of-day sun/shadow lighting change")
	}
	r.shadowMapWritten = shadowMaskMapping{CenterX: 1.5, CenterZ: 2, Half: 30}
	if key := r.shadowMaskKeyFor(res, light(0.4)); key == base {
		t.Fatal("key ignored shadow mask mapping change")
	}
	r.shadowMapWritten = shadowMaskMapping{CenterX: 1, CenterZ: 2, Half: 30}
	r.shadowCasterVersion++
	if key := r.shadowMaskKeyFor(res, light(0.4)); key == base {
		t.Fatal("key ignored directional caster batch change")
	}
	r.shadowCasterVersion = 0
	res.rev = 8
	if key := r.shadowMaskKeyFor(res, light(0.4)); key == base {
		t.Fatal("key ignored map revision change")
	}
}

func TestShadowMaskBoundsAndTriangulation(t *testing.T) {
	t.Run("ShadowPatchBuffersMatchTerrainTriangulation", testShadowPatchBuffersMatchTerrainTriangulation)
	t.Run("ShadowMaskBoundsCoversVisibleTerrain", testShadowMaskBoundsCoversVisibleTerrain)
	t.Run("ShadowMaskBoundsCoversVisibleTerrainVertices", testShadowMaskBoundsCoversVisibleTerrainVertices)
}
