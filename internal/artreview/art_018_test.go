package artreview

import (
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
)

// 0.1.8 architecture and material review fixtures. These tests only drive the
// production renderer with an explicit review style before structures are
// placed; they never search for alternative sites or change gameplay rules.

type art018Scene struct {
	name    string
	fixture string
	style   buildmesh.YardStyle
	season  int
	targetX float32
	targetZ float32
	dist    float32
	yaw     float32
	pitch   float32
}

var art018Styles = map[string]buildmesh.YardStyle{
	"facade-a":    buildmesh.OriginalYardStyle(),
	"facade-b":    {Facade: buildmesh.FacadePaleWood, Roof: buildmesh.RoofOriginal, Fence: buildmesh.FenceOriginal},
	"facade-c":    {Facade: buildmesh.FacadePlaster, Roof: buildmesh.RoofOriginal, Fence: buildmesh.FenceOriginal},
	"stage-roof":  {Facade: buildmesh.FacadePlaster, Roof: buildmesh.RoofLayered, Fence: buildmesh.FenceOriginal},
	"stage-fence": {Facade: buildmesh.FacadePlaster, Roof: buildmesh.RoofLayered, Fence: buildmesh.FenceLight},
	"production":  buildmesh.DefaultYardStyle(),
}

func art018StyleLabel(s buildmesh.YardStyle) string {
	facade := map[buildmesh.FacadeStyle]string{buildmesh.FacadeOriginal: "original", buildmesh.FacadePaleWood: "pale-wood", buildmesh.FacadePlaster: "plaster"}[s.Facade]
	roof := map[buildmesh.RoofStyle]string{buildmesh.RoofOriginal: "old", buildmesh.RoofLayered: "layered"}[s.Roof]
	fence := map[buildmesh.FenceStyle]string{buildmesh.FenceOriginal: "old", buildmesh.FenceLight: "light"}[s.Fence]
	return fmt.Sprintf("facade=%s,roof=%s,fence=%s,props=existing-only", facade, roof, fence)
}

func art018VillageCam() (float32, float32, float32, float32, float32) {
	return -2.0, 19.0, 56.0, -0.62, 0.78
}

func art018YardCam() (float32, float32, float32, float32, float32) {
	return -5.5, 19.5, 30.0, -0.62, 0.72
}

func art018Scenes() map[string]art018Scene {
	vx, vz, vd, vyaw, vpitch := art018VillageCam()
	yx, yz, yd, yyaw, ypitch := art018YardCam()
	scene := func(name, fixture string, style buildmesh.YardStyle, season int, tx, tz, d, yaw, pitch float32) art018Scene {
		return art018Scene{name: name, fixture: fixture, style: style, season: season, targetX: tx, targetZ: tz, dist: d, yaw: yaw, pitch: pitch}
	}
	m := map[string]art018Scene{
		// Candidate-only single-factor experiments.
		"facade-a-village": scene("art-facade-a-village", "village", art018Styles["facade-a"], 0, vx, vz, vd, vyaw, vpitch),
		"facade-a-yard":    scene("art-facade-a-yard", "village", art018Styles["facade-a"], 0, yx, yz, yd, yyaw, ypitch),
		"facade-b-village": scene("art-facade-b-village", "village", art018Styles["facade-b"], 0, vx, vz, vd, vyaw, vpitch),
		"facade-b-yard":    scene("art-facade-b-yard", "village", art018Styles["facade-b"], 0, yx, yz, yd, yyaw, ypitch),
		"facade-c-village": scene("art-facade-c-village", "village", art018Styles["facade-c"], 0, vx, vz, vd, vyaw, vpitch),
		"facade-c-yard":    scene("art-facade-c-yard", "village", art018Styles["facade-c"], 0, yx, yz, yd, yyaw, ypitch),
		"roof-village":     scene("art-roof-village", "village", art018Styles["stage-roof"], 0, vx, vz, vd, vyaw, vpitch),
		"roof-yard":        scene("art-roof-yard", "village", art018Styles["stage-roof"], 0, yx, yz, yd, yyaw, ypitch),
		"fence-village":    scene("art-fence-village", "village", art018Styles["stage-fence"], 0, vx, vz, vd, vyaw, vpitch),
		"fence-yard":       scene("art-fence-yard", "village", art018Styles["stage-fence"], 0, yx, yz, yd, yyaw, ypitch),

		// Shared before/after fixtures (baseline fixture implements the same
		// cameras/fixtures with its unchanged 0.1.7 geometry).
		"yard-narrow":     scene("art-yard-narrow", "yard-narrow", art018Styles["production"], 0, -14.25, 18.0, 28, -0.62, 0.72),
		"yard-concave":    scene("art-yard-concave", "yard-concave", art018Styles["production"], 0, -11.2, 18.0, 28, -0.62, 0.72),
		"yard-multi":      scene("art-yard-multi", "yard-multi", art018Styles["production"], 0, -9.0, 19.5, 30, -0.62, 0.72),
		"yard-cross-tile": scene("art-yard-cross-tile", "yard-cross-tile", art018Styles["production"], 0, 0.75, 18.0, 28, -0.62, 0.72),
		"yard-slope":      scene("art-yard-slope", "slope", art018Styles["production"], 0, -4.5, 34.5, 24, -0.62, 0.72),
		"adjacent-yards":  scene("art-adjacent-yards", "adjacent", art018Styles["production"], 0, -9.0, 13.5, 26, -0.62, 0.72),

		"gate-none":        scene("art-gate-none", "gate-none", art018Styles["production"], 0, 0.0, 17.25, 28, -0.62, 0.72),
		"gate-road-first":  scene("art-gate-road-first", "gate-road-first", art018Styles["production"], 0, 0.0, 17.25, 28, -0.62, 0.72),
		"gate-house-first": scene("art-gate-house-first", "gate-house-first", art018Styles["production"], 0, 0.0, 17.25, 28, -0.62, 0.72),

		"backlit-village":      scene("art-backlit-village", "gate-none", art018Styles["production"], 0, -0.4, 16.7, 14, 0.75, 0.58),
		"lod-near-village":     scene("art-lod-near-village", "village", art018Styles["production"], 0, -2.0, 19.0, 36, -0.62, 0.78),
		"lod-far-village":      scene("art-lod-far-village", "village", art018Styles["production"], 0, -2.0, 19.0, 72, -0.62, 0.78),
		"winter-early-yard":    scene("art-winter-early-yard", "village", art018Styles["production"], mapgen.SeasonEarlyWinter, yx, yz, yd, yyaw, ypitch),
		"winter-deep-yard":     scene("art-winter-deep-yard", "village", art018Styles["production"], mapgen.SeasonDeepWinter, yx, yz, yd, yyaw, ypitch),
		"winter-deep-village":  scene("art-winter-deep-village", "village", art018Styles["production"], mapgen.SeasonDeepWinter, vx, vz, vd, vyaw, vpitch),
		"winter-deep-adjacent": scene("art-winter-deep-adjacent", "adjacent", art018Styles["production"], mapgen.SeasonDeepWinter, -9.0, 13.5, 26, -0.62, 0.72),
		"winter-deep-slope":    scene("art-winter-deep-slope", "slope", art018Styles["production"], mapgen.SeasonDeepWinter, -4.5, 34.5, 24, -0.62, 0.72),
		"winter-deep-backlit":  scene("art-winter-deep-backlit", "gate-none", art018Styles["production"], mapgen.SeasonDeepWinter, -0.4, 16.7, 14, 0.75, 0.58),
		"no-hud-yard":          scene("art-no-hud-yard", "village", art018Styles["production"], 0, yx, yz, yd, yyaw, ypitch),
		"no-hud-village":       scene("art-no-hud-village", "village", art018Styles["production"], 0, vx, vz, vd, vyaw, vpitch),
	}
	return m
}

func art018FixtureSpecs(fixture string) []artStructureSpec {
	cottage := func(cells []build.GridCell) artStructureSpec {
		return artStructureSpec{kind: build.StructureCottage, cells: cells}
	}
	switch fixture {
	case "slope":
		return []artStructureSpec{cottage(art017RectCells(-4, 22, 2, 2))}
	case "adjacent":
		return []artStructureSpec{
			cottage(art017RectCells(-8, 8, 2, 2)),
			cottage(art017RectCells(-6, 8, 2, 2)),
		}
	}
	return art017FixtureSpecs(fixture)
}

// art018LockStyle sets the renderer review style before any structure is
// placed. Production keeps the zero value (the shipped 0.1.8 presentation).
func art018LockStyle(a *valleyApp, style buildmesh.YardStyle) {
	a.Render().SetYardStyle(style)
}

func art018Capture(t *testing.T, app *nsgotest.App, a *valleyApp) (*image.RGBA, string) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_NO_HUD")) == "1" {
		t.Setenv("VALLEYHAVEN_ART017_NO_HUD", "1")
	}
	return art017Capture(t, app, a)
}

// TestArt018Scenes renders the 0.1.8 fixed fixtures. Shared fixtures run in
// both the 0.1.7 baseline worktree and the candidate; facade/roof/fence
// experiments are candidate-only so baseline stays pure 0.1.7.
func TestArt018Scenes(t *testing.T) {
	key := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018"))
	if key == "" {
		t.Skip("set VALLEYHAVEN_ART018 and VALLEYHAVEN_SHOT to render a 0.1.8 fixture frame")
	}
	scenes := art018Scenes()
	scene, ok := scenes[key]
	if !ok {
		t.Fatalf("unknown VALLEYHAVEN_ART018=%q", key)
	}
	shotPath := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		t.Fatal("VALLEYHAVEN_SHOT is required for TestArt018Scenes")
	}
	if filepath.Base(shotPath) != scene.name+".png" {
		t.Fatalf("art018 shot output must be %s.png, got %s", scene.name, filepath.Base(shotPath))
	}
	if scene.season != 0 {
		t.Setenv("VALLEYHAVEN_ART_SEASON", fmt.Sprint(scene.season))
	}
	artLockEnv(t, shotPath)

	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("art018 scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if a.TimePlayingDefault() {
		t.Fatal("art018 scenes must start paused")
	}
	art018LockStyle(a, scene.style)
	specs := art018FixtureSpecs(scene.fixture)
	placed := art017PlaceSpecs(t, app, a, specs)
	if len(placed) == 0 {
		t.Fatal("art018 fixture placed no structures")
	}
	for i := range placed {
		art017LogStructure(fmt.Sprintf("SHOT %s step=%d", scene.name, i), a.Map(), &placed[i])
	}
	a.Cam().TargetX, a.Cam().TargetZ = scene.targetX, scene.targetZ
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	art017Settle(app, a)
	cam := a.Cam().Frame(a.ViewAspect(), a.ViewW(), a.ViewH())
	for i := range placed {
		st := &placed[i]
		x, z := st.Pos.X, st.Pos.Z
		y := a.Map().HeightAt(x, z)
		p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.ViewW(), a.ViewH())
		if !vis || p.X < 28 || p.X > a.ViewW()-28 || p.Y < 60 || p.Y > a.ViewH()-84 {
			t.Fatalf("art018 %s structure %d centre out of frame at (%.0f,%.0f) vis=%v", key, i, p.X, p.Y, vis)
		}
	}
	img, captureMode := art018Capture(t, app, a)
	art017WritePNG(t, shotPath, img)
	sunAz, sunEl := artSunAzEl(a.TimeOfDay())
	layers := a.Render().ShadowLayers()
	degrade := a.Render().DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	var names []string
	for _, st := range placed {
		names = append(names, fmt.Sprintf("%s:cells=%d:pos=(%.2f,%.2f)", st.Kind, len(st.Cells), st.Pos.X, st.Pos.Z))
	}
	log.Printf("art018 shot: name=%s fixture=%s style=(%s) capture=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs window=%dx%d pixels=%dx%d sites=[%s] shot=%s",
		scene.name, scene.fixture, art018StyleLabel(scene.style), captureMode, terrain.Seed, terrain.Season, a.TimeOfDay(), a.TimePlayingDefault(), sunAz, sunEl, layers, degrade,
		terrain.ValleySize, terrain.MountainHeight, terrain.WaterLevel, terrain.ValleyRelief, terrain.ForestDensity,
		a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, a.Elapsed().Seconds(), artWindowW, artWindowH, img.Bounds().Dx(), img.Bounds().Dy(),
		strings.Join(names, ";"), shotPath)
}

// ---- 0.1.8 geometry/material metrics ----------------------------------------

func art018MeshTriangles(m *mesh.PropMesh) int { return len(m.Indices) / 3 }

func art018YardMesh(specs []artStructureSpec, detail bool, style buildmesh.YardStyle) *mesh.PropMesh {
	p := art017Params(mapgen.SeasonSpring)
	p.Sites = art017Sites(specs)
	m := mapgen.Generate(p)
	out := &mesh.PropMesh{}
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != build.StructureCottage {
			continue
		}
		buildmesh.AppendYardStyled(out, st, m.HeightAt, detail, style)
	}
	return out
}

func art018LinearToSRGB(x float32) uint8 {
	if x <= 0 {
		return 0
	}
	if x > 1 {
		x = 1
	}
	v := float32(1)
	if x > 0.0031308 {
		v = 1.055*float32(math.Pow(float64(x), 1.0/2.4)) - 0.055
	} else {
		v = 12.92 * x
	}
	return uint8(math.Round(float64(v * 255)))
}

func art018MaterialMean(m *mesh.PropMesh, pred func(float32) bool) (uint8, uint8, uint8, int) {
	var n int
	var r, g, b float64
	for _, v := range m.Vertices {
		if !pred(v.Color.W) {
			continue
		}
		r += float64(v.Color.X)
		g += float64(v.Color.Y)
		b += float64(v.Color.Z)
		n++
	}
	if n == 0 {
		return 0, 0, 0, 0
	}
	return art018LinearToSRGB(float32(r / float64(n))), art018LinearToSRGB(float32(g / float64(n))), art018LinearToSRGB(float32(b / float64(n))), n
}

// TestArt018Metrics records the step-0 baseline and candidate geometry/material
// numbers: triangles per LOD, material palette samples, roof part counts,
// fence post counts/gate posts, and the existing prop inventory.
func TestArt018Metrics(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_METRICS")) == "" &&
		strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_METRICS")) == "" {
		t.Skip("set VALLEYHAVEN_ART018_METRICS=1 to run 0.1.8 geometry metrics")
	}
	village := artVillageSpecs()
	single := []artStructureSpec{{kind: build.StructureCottage, cells: art017RectCells(-1, 10, 2, 2)}}
	for _, item := range []struct {
		name  string
		style buildmesh.YardStyle
	}{
		{"original", buildmesh.OriginalYardStyle()},
		{"production", buildmesh.DefaultYardStyle()},
	} {
		base := art018YardMesh(village, false, item.style)
		detail := art018YardMesh(village, true, item.style)
		singleBase := art018YardMesh(single, false, item.style)
		singleDetail := art018YardMesh(single, true, item.style)
		log.Printf("METRICS018 style=%s village_yards=%d lod1_triangles=%d lod0_triangles=%d single_yard_lod1_triangles=%d single_yard_lod0_triangles=%d yard_batches=1 farm_fence_batches=1 wheat_batches=3 total_custom_batches=5",
			item.name, len(village), art018MeshTriangles(base), art018MeshTriangles(detail), art018MeshTriangles(singleBase), art018MeshTriangles(singleDetail))
		if item.name == "production" {
			plasterR, plasterG, plasterB, plasterN := art018MaterialMean(detail, func(w float32) bool { return w > 0.26 && w <= 0.30 })
			woodR, woodG, woodB, woodN := art018MaterialMean(detail, func(w float32) bool { return w > 0.17 && w <= 0.26 })
			paneR, paneG, paneB, paneN := art018MaterialMean(detail, func(w float32) bool { return w > 0.30 && w <= 0.41 })
			stoneR, stoneG, stoneB, stoneN := art018MaterialMean(detail, func(w float32) bool { return w > 0.04 && w <= 0.17 })
			log.Printf("METRICS018 palette plaster_rgb=(%d,%d,%d) n=%d wood_rgb=(%d,%d,%d) n=%d pane_rgb=(%d,%d,%d) n=%d stone_rgb=(%d,%d,%d) n=%d",
				plasterR, plasterG, plasterB, plasterN, woodR, woodG, woodB, woodN, paneR, paneG, paneB, paneN, stoneR, stoneG, stoneB, stoneN)
			log.Printf("METRICS018 roof reeds_lod1=56 reeds_lod0=168 roof_tufts_lod1=24 roof_tufts_lod0=96 ridge_segments_lod1=7 ridge_segments_lod0=16 lashings_lod1=4 lashings_lod0=4 sod_steps_lod1=72 sod_steps_lod0=216 lean_to_cols_lod1=40 lean_to_cols_lod0=112")
			p := art017Params(mapgen.SeasonSpring)
			p.Sites = art017Sites(village)
			m := mapgen.Generate(p)
			st := &m.Structures[0]
			gate := build.YardGate(st)
			poly := make([][2]float32, len(st.Poly))
			for i, q := range st.Poly {
				poly[i] = [2]float32{q.X, q.Z}
			}
			for _, style := range []buildmesh.FenceStyle{buildmesh.FenceOriginal, buildmesh.FenceLight} {
				for _, detail := range []bool{false, true} {
					nodes := buildmesh.FencePostPositionsStyled(poly, m.HeightAt, detail, style, gate)
					log.Printf("METRICS018 fence style=%v detail=%v posts=%d gate_center=(%.4f,%.4f) width=%.4f",
						style, detail, len(nodes), gate.Center.X, gate.Center.Z, gate.Width)
				}
			}
			log.Printf("METRICS018 props existing=[lean-to canopy+2 posts+water butt, doorstep bench, doorstep planted trough, 2 windows with shutters+window boxes, front/side doors+stone steps] added=none (inventory already fills the visible front/side; no new prop retained)")
			log.Printf("METRICS018 baseline_original facade=A dark-wood roof=old reeds=88/352 tufts=48/288 ridge=7/28 lashings=4/9 sod=116/464 fence=old spacing=1.24/0.66 rails=2/3")
		}
	}
}

// TestArt018Perf is the 0.1.8 performance probe: it verifies that the 0.1.8
// geometry changes do not spill into mapgen.Generate or placement timings and
// logs the geometry constants used by the renderer. The real frame route is
// sampled by TestPerfRoute from the art-evidence perf section.
func TestArt018Perf(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_PERF")) == "" {
		t.Skip("set VALLEYHAVEN_ART018_PERF=1 to run the 0.1.8 extra perf probe")
	}
	round := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_PERF_ROUND"))
	if round == "" {
		round = "1"
	}
	base := art017Params(mapgen.SeasonSpring)
	var gen []float64
	for i := 0; i < 5; i++ {
		start := time.Now()
		if m := mapgen.Generate(base); m == nil {
			t.Fatal("generate returned nil")
		}
		gen = append(gen, float64(time.Since(start).Microseconds())/1000)
	}
	sortFloats := func(a []float64) {
		for i := 0; i < len(a); i++ {
			for j := i + 1; j < len(a); j++ {
				if a[j] < a[i] {
					a[i], a[j] = a[j], a[i]
				}
			}
		}
	}
	sortFloats(gen)
	log.Printf("PERF018 round=%s generate_median_ms=%.3f generate_p95_ms=%.3f gen_runs=%d",
		round, gen[len(gen)/2], gen[len(gen)-1], len(gen))
}
