package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// 0.1.7 Step 0/1 test-only fixtures. No production drawing rule is changed
// here: before shots exercise the existing 0.1.6 path, while the proposal
// variants only modify the in-memory map inside this test process (pixels and
// a filtered copy of surviving yard tufts) so the reviewer can choose A/B/C.

const (
	art017SeasonSpring      = mapgen.SeasonSpring
	art017SeasonSummer      = mapgen.SeasonSummer
	art017SeasonEarlyAutumn = mapgen.SeasonEarly
	art017SeasonLateAutumn  = mapgen.SeasonLate
	art017SeasonEarlyWinter = mapgen.SeasonEarlyWinter
	art017SeasonDeepWinter  = mapgen.SeasonDeepWinter
)

type art017Scene struct {
	name    string
	season  int // 0 uses the spring art baseline
	fixture string
	targetX float32
	targetZ float32
	dist    float32
	yaw     float32
	pitch   float32
}

var art017Scenes = map[string]art017Scene{
	"farm-spring":       {name: "art-farm-spring", season: art017SeasonSpring, fixture: "village", targetX: 3.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.74},
	"farm-summer":       {name: "art-farm-summer", season: art017SeasonSummer, fixture: "village", targetX: 3.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.74},
	"farm-early-autumn": {name: "art-farm-early-autumn", season: art017SeasonEarlyAutumn, fixture: "village", targetX: 3.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.74},
	"farm-late-autumn":  {name: "art-farm-late-autumn", season: art017SeasonLateAutumn, fixture: "village", targetX: 3.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.74},
	"farm-early-winter": {name: "art-farm-early-winter", season: art017SeasonEarlyWinter, fixture: "village", targetX: 3.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.74},
	"farm-deep-winter":  {name: "art-farm-deep-winter", season: art017SeasonDeepWinter, fixture: "village", targetX: 3.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.74},

	"gate-none":        {name: "art-gate-none", fixture: "gate-none", targetX: 0.0, targetZ: 17.25, dist: 28, yaw: -0.62, pitch: 0.72},
	"gate-road-first":  {name: "art-gate-road-first", fixture: "gate-road-first", targetX: 0.0, targetZ: 17.25, dist: 28, yaw: -0.62, pitch: 0.72},
	"gate-house-first": {name: "art-gate-house-first", fixture: "gate-house-first", targetX: 0.0, targetZ: 17.25, dist: 28, yaw: -0.62, pitch: 0.72},

	"yard-narrow":     {name: "art-yard-narrow", fixture: "yard-narrow", targetX: -14.25, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.72},
	"yard-concave":    {name: "art-yard-concave", fixture: "yard-concave", targetX: -11.2, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.72},
	"yard-multi":      {name: "art-yard-multi", fixture: "yard-multi", targetX: -9.0, targetZ: 19.5, dist: 30, yaw: -0.62, pitch: 0.72},
	"yard-cross-tile": {name: "art-yard-cross-tile", fixture: "yard-cross-tile", targetX: 0.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.72},

	"order-incremental": {name: "art-order-incremental", fixture: "order-incremental", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},
	"order-full":        {name: "art-order-full", fixture: "order-full", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},
	"order-load":        {name: "art-order-load", fixture: "order-load", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},
}

func art017RectCells(x0, z0, w, h int) []build.GridCell {
	out := make([]build.GridCell, 0, w*h)
	for z := 0; z < h; z++ {
		for x := 0; x < w; x++ {
			out = append(out, build.GridCell{X: x0 + x, Z: z0 + z})
		}
	}
	return out
}

func art017ShiftCells(rel []build.GridCell, ax, az int) []build.GridCell {
	out := make([]build.GridCell, len(rel))
	for i, c := range rel {
		out[i] = build.GridCell{X: ax + c.X, Z: az + c.Z}
	}
	return out
}

var (
	art017GateCells = art017RectCells(-1, 10, 2, 2)
	art017GateRoad  = []build.GridCell{{X: -1, Z: 12}, {X: 0, Z: 12}}
	art017ConcaveU  = []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0}, {X: 4, Z: 0},
		{X: 0, Z: 1}, {X: 4, Z: 1},
		{X: 0, Z: 2}, {X: 4, Z: 2},
		{X: 0, Z: 3}, {X: 1, Z: 3}, {X: 2, Z: 3}, {X: 3, Z: 3}, {X: 4, Z: 3},
	}
)

func art017FixtureSpecs(fixture string) []artStructureSpec {
	cottage := func(cells []build.GridCell) artStructureSpec {
		return artStructureSpec{kind: build.StructureCottage, cells: cells}
	}
	road := func(cells []build.GridCell) artStructureSpec {
		return artStructureSpec{kind: build.StructureRoad, cells: cells}
	}
	switch fixture {
	case "village", "order-incremental", "order-full", "order-load":
		return artVillageSpecs()
	case "gate-none":
		return []artStructureSpec{cottage(art017GateCells)}
	case "gate-road-first":
		return []artStructureSpec{road(art017GateRoad), cottage(art017GateCells)}
	case "gate-house-first":
		return []artStructureSpec{cottage(art017GateCells), road(art017GateRoad)}
	case "yard-narrow":
		return []artStructureSpec{cottage(art017RectCells(-10, 10, 1, 4))}
	case "yard-concave":
		return []artStructureSpec{cottage(art017ShiftCells(art017ConcaveU, -10, 10))}
	case "yard-multi":
		return []artStructureSpec{cottage(art017RectCells(-10, 10, 8, 6))}
	case "yard-cross-tile":
		return []artStructureSpec{cottage(art017RectCells(-2, 10, 4, 4))}
	}
	return nil
}

func art017Params(season int) mapgen.Params {
	if season <= 0 {
		season = art017SeasonSpring
	}
	return mapgen.Params{
		Seed: artSeed, ValleySize: 1.0, MountainHeight: 28.0, WaterLevel: 0.5,
		ValleyRelief: 1.0, ForestDensity: 0.5, Season: season,
	}.Normalize()
}

func art017Sites(specs []artStructureSpec) *build.Sites {
	var sites *build.Sites
	for _, spec := range specs {
		site, ok := build.NewStructureSite(spec.kind, spec.cells)
		if !ok {
			continue
		}
		sites = sites.WithStructure(site)
	}
	return sites
}

func art017SurfaceDevice(a *valleyApp) *gpu.Device {
	v := reflect.ValueOf(&a.render).Elem().FieldByName("dev")
	if !v.IsValid() || v.IsNil() {
		return nil
	}
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem().Interface().(*gpu.Device)
}

func art017ChannelClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// art017ReadSurface bypasses WindowServer compositing and reads the GPU
// swapchain color buffer directly. It is only used as a fallback when the
// macOS GUI session is locked and target window capture returns a blank
// world (with HUD over clear colour); normal unlocked runs keep the full
// window capture including HUD.
func art017ReadSurface(t *testing.T, app *nsgotest.App, a *valleyApp) (*image.RGBA, error) {
	dev := art017SurfaceDevice(a)
	if dev == nil {
		return nil, errors.New("art017: no GPU device for surface readback")
	}
	w, h := dev.SurfaceSize()
	done := make(chan struct{})
	var pixels []byte
	var readErr error
	app.Post(func() {
		dev.ReadSurface(func(data []byte, err error) {
			pixels = append([]byte(nil), data...)
			readErr = err
			close(done)
		})
	})
	deadline := time.Now().Add(4 * time.Second)
	for !art017ChannelClosed(done) {
		if time.Now().After(deadline) {
			return nil, errors.New("art017: GPU surface readback timed out")
		}
		// Keep the animation phase pinned while pumping engine events.
		a.elapsed = artFixedElapsed - 16*time.Millisecond
		app.Advance(16 * time.Millisecond)
	}
	if readErr != nil {
		return nil, readErr
	}
	if len(pixels) != w*h*4 {
		return nil, fmt.Errorf("art017: surface readback %d bytes, want %d (%dx%d)", len(pixels), w*h*4, w, h)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(img.Pix, pixels)
	return img, nil
}

// art017Capture returns the normal composited window capture when its world
// layer is real, otherwise falls back to the direct GPU surface (world-only,
// no HUD) for locked-session evidence collection.
func art017Capture(t *testing.T, app *nsgotest.App, a *valleyApp) (*image.RGBA, string) {
	t.Helper()
	if img, err := app.GPUReadPixels("id:valley-gpu"); err == nil {
		if artCheckWorldPixels(img) == nil && artCheckFrameEdges(img) == nil {
			return img, "window-hud"
		}
	}
	img, err := art017ReadSurface(t, app, a)
	if err != nil {
		t.Fatalf("art017 capture: window capture unusable and surface fallback failed: %v", err)
	}
	if err := artCheckWorldPixels(img); err != nil {
		t.Fatalf("art017 capture: surface fallback blank: %v", err)
	}
	if err := artCheckFrameEdges(img); err != nil {
		t.Fatalf("art017 capture: surface fallback edges: %v", err)
	}
	return img, "gpu-surface-no-hud"
}

func art017WritePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func art017Settle(app *nsgotest.App, a *valleyApp) {
	for i := 0; i < 20; i++ {
		a.elapsed = artFixedElapsed - 10*time.Millisecond
		app.Advance(10 * time.Millisecond)
	}
}

func art017PlaceSpecs(t *testing.T, app *nsgotest.App, a *valleyApp, specs []artStructureSpec) []build.Structure {
	t.Helper()
	var placed []build.Structure
	var placeErr error
	app.Post(func() {
		for i, spec := range specs {
			site, ok := build.NewStructureSite(spec.kind, spec.cells)
			if !ok {
				placeErr = fmt.Errorf("art017 site %d invalid for kind %v", i, spec.kind)
				return
			}
			if !a.placeStructureSite(site) {
				placeErr = fmt.Errorf("art017 site %d rejected for kind %v cells=%v", i, spec.kind, spec.cells)
				return
			}
			placed = append(placed, a.mapData.Structures[len(a.mapData.Structures)-1])
		}
	})
	app.Advance(16 * time.Millisecond)
	if placeErr != nil {
		t.Fatal(placeErr)
	}
	return placed
}

type art017GateInfo struct {
	OK     bool
	Detail bool
	Index  int
	Center geom.Vec2
	EndA   geom.Vec2
	EndB   geom.Vec2
	Width  float32
	PostN  int
}

// art017GateProbe mirrors the current fence.go gate selection without
// changing production code. It is used to record the 0.1.6 pre-fix behaviour:
// LOD0 and LOD1 choose different gates because their post spacing differs.
func art017GateProbe(st *build.Structure, heightAt func(float32, float32) float32, detail bool) art017GateInfo {
	info := art017GateInfo{Detail: detail}
	if st == nil || len(st.Poly) < 3 || len(st.Huts) == 0 || heightAt == nil {
		return info
	}
	poly := make([][2]float32, len(st.Poly))
	for i, p := range st.Poly {
		poly[i] = [2]float32{p.X, p.Z}
	}
	nodes := buildmesh.FencePostPositions(poly, heightAt, detail)
	info.PostN = len(nodes)
	n := len(nodes)
	if n == 0 {
		return info
	}
	h := st.Huts[0]
	best := float32(math.MaxFloat32)
	gate := -1
	for i, p := range nodes {
		q := nodes[(i+1)%n]
		mx, mz := (p.X+q.X)*0.5, (p.Z+q.Z)*0.5
		x, z := mx-h.Pos.X, mz-h.Pos.Z
		side := x*h.Right.X + z*h.Right.Z - h.Width*(-0.12)/4
		front := z*h.Right.X - x*h.Right.Z
		if score := front + 4*float32(math.Abs(float64(side))); front > h.Depth/2 && score < best {
			best, gate = score, i
		}
	}
	if gate < 0 {
		return info
	}
	a, c := nodes[gate], nodes[(gate+1)%n]
	info.OK = true
	info.Index = gate
	info.Center = geom.Vec2{X: (a.X + c.X) * 0.5, Z: (a.Z + c.Z) * 0.5}
	info.EndA = geom.Vec2{X: a.X, Z: a.Z}
	info.EndB = geom.Vec2{X: c.X, Z: c.Z}
	info.Width = float32(math.Hypot(float64(c.X-a.X), float64(c.Z-a.Z)))
	return info
}

// art017CurrentGate returns the LOD0 gate centre/endpoints for the proposal
// overlay only. It deliberately reuses the current 0.1.6 gate rule so the
// proposal shows the short path reaching the gate the player sees today.
func art017CurrentGate(st *build.Structure, heightAt func(float32, float32) float32) (center, endA, endB geom.Vec2, ok bool) {
	info := art017GateProbe(st, heightAt, true)
	if !info.OK {
		info = art017GateProbe(st, heightAt, false)
	}
	return info.Center, info.EndA, info.EndB, info.OK
}

func art017LogStructure(prefix string, m *mapgen.Map, st *build.Structure) {
	if st == nil {
		return
	}
	minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
	log.Printf("%s kind=%v cells=%d pos=(%.2f,%.2f,%.2f) bbox=(%.3f,%.3f)-(%.3f,%.3f) poly=%d huts=%d",
		prefix, st.Kind, len(st.Cells), st.Pos.X, st.Pos.Y, st.Pos.Z, minX, minZ, maxX, maxZ, len(st.Poly), len(st.Huts))
	for hi, h := range st.Huts {
		door := geom.Vec2{X: -h.Right.Z, Z: h.Right.X}
		log.Printf("%s hut%d pos=(%.3f,%.3f,%.3f) right=(%.3f,%.3f) door=(%.3f,%.3f) size=(%.3f,%.3f) seed=%d",
			prefix, hi, h.Pos.X, h.Pos.Y, h.Pos.Z, h.Right.X, h.Right.Z, door.X, door.Z, h.Width, h.Depth, h.Seed)
	}
	if st.Kind == build.StructureCottage && len(st.Huts) > 0 {
		for _, detail := range []bool{false, true} {
			gi := art017GateProbe(st, m.HeightAt, detail)
			log.Printf("%s gate detail=%v ok=%v idx=%d posts=%d center=(%.4f,%.4f) endA=(%.4f,%.4f) endB=(%.4f,%.4f) width=%.4f",
				prefix, detail, gi.OK, gi.Index, gi.PostN, gi.Center.X, gi.Center.Z, gi.EndA.X, gi.EndA.Z, gi.EndB.X, gi.EndB.Z, gi.Width)
		}
	}
}

// TestArt017Scenes captures the fixed 0.1.7 baseline preparation scenes. The
// public five scenes/five times/two presets continue through TestArtRenders;
// this test adds the six-season farm, gate three-state, narrow/concave/multi/
// cross-tile yards and placement-order scenes. It never searches for sites:
// every fixture is an explicit cell set and fails if invalid.
func TestArt017Scenes(t *testing.T) {
	key := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017"))
	if key == "" {
		t.Skip("set VALLEYHAVEN_ART017 and VALLEYHAVEN_SHOT to render a 0.1.7 fixture frame")
	}
	scene, ok := art017Scenes[key]
	if !ok {
		t.Fatalf("unknown VALLEYHAVEN_ART017=%q", key)
	}
	shotPath := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		t.Fatal("VALLEYHAVEN_SHOT is required for TestArt017Scenes")
	}
	if filepath.Base(shotPath) != scene.name+".png" {
		t.Fatalf("art017 shot output must be %s.png, got %s", scene.name, filepath.Base(shotPath))
	}
	if scene.season != 0 {
		t.Setenv("VALLEYHAVEN_ART_SEASON", fmt.Sprint(scene.season))
	}
	artLockEnv(t, shotPath)

	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("art017 scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if a.timePlayingDefault {
		t.Fatal("art017 scenes must start paused")
	}
	fixture := scene.fixture
	specs := art017FixtureSpecs(fixture)
	var placed []build.Structure
	switch fixture {
	case "order-full":
		p := a.params
		p.Season = art017SeasonSpring
		p.Sites = art017Sites(specs)
		m := mapgen.Generate(p)
		var genErr error
		// Ensure the renderer has an active map/current resource before the
		// full-generation swap, then upload the full map's albedo (its
		// SurfaceKey matches the empty map, while sites change albedo pixels).
		app.Advance(16 * time.Millisecond)
		app.Post(func() {
			if m == nil {
				genErr = errors.New("full-generation fixture failed")
				return
			}
			a.params = m.Params
			a.mapData = m
			a.mapDuration = m.Stats.Duration
			a.mapRev++
			if a.mapTick != nil {
				a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
			}
		})
		app.Advance(16 * time.Millisecond)
		if genErr != nil {
			t.Fatal(genErr)
		}
		allTiles := make([]int, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid)
		for i := range allTiles {
			allTiles[i] = i
		}
		app.Post(func() { a.render.UpdateAlbedoTiles(a.mapData, allTiles) })
		app.Advance(16 * time.Millisecond)
		placed = append([]build.Structure(nil), a.mapData.Structures...)
	case "order-load":
		art017PlaceSpecs(t, app, a, specs)
		var saveErr error
		app.Post(func() {
			a.saveSlot = "art017-order"
			if err := a.saveSession(); err != nil {
				saveErr = err
				return
			}
			if err := a.loadSave("art017-order"); err != nil {
				saveErr = err
			}
		})
		app.Advance(16 * time.Millisecond)
		if saveErr != nil {
			t.Fatalf("art017 save/load fixture: %v", saveErr)
		}
		placed = append([]build.Structure(nil), a.mapData.Structures...)
	case "order-incremental":
		placed = art017PlaceSpecs(t, app, a, specs)
	default:
		placed = art017PlaceSpecs(t, app, a, specs)
	}
	if len(placed) == 0 {
		t.Fatal("art017 fixture placed no structures")
	}

	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	a.cam.Clamp()
	art017Settle(app, a)
	// Verify the relevant structure centres are on screen with a guard band.
	// The farm close-up intentionally frames the farm, so the big cottage may
	// be outside the tighter frame there.
	cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
	for i := range a.mapData.Structures {
		st := &a.mapData.Structures[i]
		if strings.HasPrefix(key, "farm-") && st.Kind != build.StructureFarm {
			continue
		}
		x, z := st.Pos.X, st.Pos.Z
		if st.Kind == build.StructureRoad && len(st.Cells) > 0 {
			x, z = build.BuildingCellCenter(st.Cells[len(st.Cells)/2])
		}
		y := a.mapData.HeightAt(x, z)
		p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.viewW, a.viewH)
		if !vis || p.X < 28 || p.X > a.viewW-28 || p.Y < 60 || p.Y > a.viewH-84 {
			t.Fatalf("art017 %s structure %d centre out of frame at (%.0f,%.0f) vis=%v", key, i, p.X, p.Y, vis)
		}
	}
	img, captureMode := art017Capture(t, app, a)
	art017WritePNG(t, shotPath, img)
	sunAz, sunEl := artSunAzEl(a.timeOfDay)
	layers := a.render.ShadowLayers()
	degrade := a.render.DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	var names []string
	for _, st := range placed {
		names = append(names, fmt.Sprintf("%s:cells=%d:pos=(%.2f,%.2f)", st.Kind, len(st.Cells), st.Pos.X, st.Pos.Z))
	}
	log.Printf("art017 shot: name=%s fixture=%s capture=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs window=%dx%d pixels=%dx%d sites=[%s] shot=%s",
		scene.name, fixture, captureMode, terrain.Seed, terrain.Season, a.timeOfDay, a.timePlayingDefault, sunAz, sunEl, layers, degrade,
		terrain.ValleySize, terrain.MountainHeight, terrain.WaterLevel, terrain.ValleyRelief, terrain.ForestDensity,
		a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, a.elapsed.Seconds(), artWindowW, artWindowH, img.Bounds().Dx(), img.Bounds().Dy(),
		strings.Join(names, ";"), shotPath)
}

// ---- Step 1 proposal (test-only overlay) ----------------------------------

type art017RGB struct{ r, g, b float32 }

func (c art017RGB) bytes() [3]byte {
	cl := func(v float32) byte {
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		return byte(v*255 + 0.5)
	}
	return [3]byte{cl(c.r), cl(c.g), cl(c.b)}
}

func art017Mix(a, b art017RGB, t float32) art017RGB {
	return art017RGB{r: a.r + (b.r-a.r)*t, g: a.g + (b.g-a.g)*t, b: a.b + (b.b-a.b)*t}
}

func art017Clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func art017Smooth(lo, hi, v float32) float32 {
	if hi <= lo {
		if v >= hi {
			return 1
		}
		return 0
	}
	t := art017Clamp01((v - lo) / (hi - lo))
	return t * t * (3 - 2*t)
}

func art017Hash(ix, iz int, seed uint64) float32 {
	h := uint64(uint32(ix))*0x9e3779b97f4a7c15 ^ uint64(uint32(iz))*0xc2b2ae3d27d4eb4f ^ seed
	h ^= h >> 29
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	return float32(h>>40) / float32(1<<24)
}

func art017Noise(x, z float32, seed uint64) float32 {
	ix, iz := int(math.Floor(float64(x))), int(math.Floor(float64(z)))
	fx, fz := x-float32(ix), z-float32(iz)
	fx = fx * fx * (3 - 2*fx)
	fz = fz * fz * (3 - 2*fz)
	a := art017Hash(ix, iz, seed)
	b := art017Hash(ix+1, iz, seed)
	c := art017Hash(ix, iz+1, seed)
	d := art017Hash(ix+1, iz+1, seed)
	return (a + (b-a)*fx) + ((c+(d-c)*fx)-(a+(b-a)*fx))*fz
}

func art017PointSegDist(px, pz float32, a, b geom.Vec2) float32 {
	dx, dz := b.X-a.X, b.Z-a.Z
	l2 := dx*dx + dz*dz
	if l2 < 1e-9 {
		return float32(math.Hypot(float64(px-a.X), float64(pz-a.Z)))
	}
	t := art017Clamp01(((px-a.X)*dx + (pz-a.Z)*dz) / l2)
	qx, qz := a.X+dx*t, a.Z+dz*t
	return float32(math.Hypot(float64(px-qx), float64(pz-qz)))
}

func art017PathDistance(x, z float32, pts []geom.Vec2) float32 {
	best := float32(1e9)
	for i := 0; i+1 < len(pts); i++ {
		best = min(best, art017PointSegDist(x, z, pts[i], pts[i+1]))
	}
	return best
}

type art017ProposalStats struct {
	Mode           string
	YardArea       float32
	WeedsA         int
	WeedsC         int
	TallA          int
	TallC          int
	PathValid      bool
	PathPoints     int
	GateCenter     geom.Vec2
	GateOK         bool
	Marker         [3]byte
	MarkerX        geom.Vec2
	ProposalAlpha  byte
	ProposalSample art017RGB
}

type art017HutGeom struct {
	h              build.Cottage
	scale          float32
	wallX, wallZ   float32
	front          geom.Vec2
	doorFront      geom.Vec2
	wallFaceCenter geom.Vec2
}

func art017Hut(h build.Cottage) art017HutGeom {
	scale := h.Width / 4
	front := geom.Vec2{X: -h.Right.Z, Z: h.Right.X}
	// buildmesh applies frameOffset (-0.12) in local X before scaling.
	wallCX := float32(-0.12) * scale
	wise := geom.Vec2{X: h.Right.X, Z: h.Right.Z}
	door := geom.Vec2{
		X: h.Pos.X + wise.X*wallCX + front.X*0.80*scale,
		Z: h.Pos.Z + wise.Z*wallCX + front.Z*0.80*scale,
	}
	return art017HutGeom{
		h: h, scale: scale, wallX: 1.35 * scale, wallZ: 0.80 * scale,
		front: front, doorFront: door,
		wallFaceCenter: geom.Vec2{
			X: h.Pos.X + wise.X*wallCX + front.X*0.80*scale,
			Z: h.Pos.Z + wise.Z*wallCX + front.Z*0.80*scale,
		},
	}
}

func art017HutLocal(h art017HutGeom, x, z float32) (lx, lz float32) {
	dx, dz := x-h.h.Pos.X, z-h.h.Pos.Z
	return dx*h.h.Right.X + dz*h.h.Right.Z, dx*h.front.X + dz*h.front.Z
}

func art017BoxSDF(lx, lz, cx, hx, hz float32) float32 {
	qx := float32(math.Abs(float64(lx-cx))) - hx
	qz := float32(math.Abs(float64(lz))) - hz
	ox, oz := max(qx, 0), max(qz, 0)
	return float32(math.Hypot(float64(ox), float64(oz))) + min(max(qx, qz), 0)
}

// art017BuildPath returns a valid short path from the main cottage door front
// toward the inside of the current yard gate. Every sample must remain inside
// the yard polygon and outside all hut walls, otherwise the path is rejected.
func art017BuildPath(st *build.Structure, m *mapgen.Map) (pts []geom.Vec2, gate geom.Vec2, ok bool) {
	gate, _, _, gateOK := art017CurrentGate(st, m.HeightAt)
	if !gateOK || len(st.Huts) == 0 {
		return nil, gate, false
	}
	mainHut := art017Hut(st.Huts[0])
	start := geom.Vec2{X: mainHut.doorFront.X + mainHut.front.X*0.18, Z: mainHut.doorFront.Z + mainHut.front.Z*0.18}
	toYard := geom.Vec2{X: st.Pos.X - gate.X, Z: st.Pos.Z - gate.Z}
	l := float32(math.Hypot(float64(toYard.X), float64(toYard.Z)))
	if l < 1e-4 {
		return nil, gate, false
	}
	inward := geom.Vec2{X: toYard.X / l, Z: toYard.Z / l}
	end := geom.Vec2{X: gate.X + inward.X*0.58, Z: gate.Z + inward.Z*0.58}
	mid := geom.Vec2{X: (start.X + end.X) * 0.5, Z: (start.Z + end.Z) * 0.5}
	dx, dz := end.X-start.X, end.Z-start.Z
	perp := geom.Vec2{X: -dz, Z: dx}
	pl := float32(math.Hypot(float64(perp.X), float64(perp.Z)))
	curve := float32(0.22)
	if pl > 1e-4 {
		// Bend away from the nearest fence slightly, keeping the path short.
		mid.X += perp.X / pl * curve
		mid.Z += perp.Z / pl * curve
	}
	pts = make([]geom.Vec2, 0, 25)
	for i := 0; i <= 24; i++ {
		t := float32(i) / 24
		a := geom.Vec2{X: start.X + (mid.X-start.X)*t, Z: start.Z + (mid.Z-start.Z)*t}
		b := geom.Vec2{X: mid.X + (end.X-mid.X)*t, Z: mid.Z + (end.Z-mid.Z)*t}
		p := geom.Vec2{X: a.X + (b.X-a.X)*t, Z: a.Z + (b.Z-a.Z)*t}
		if !build.PointInPoly(p.X, p.Z, st.Poly) {
			return nil, gate, false
		}
		for _, h := range st.Huts {
			hg := art017Hut(h)
			lx, lz := art017HutLocal(hg, p.X, p.Z)
			sd := art017BoxSDF(lx, lz, -0.12*hg.scale, hg.wallX, hg.wallZ)
			if sd < -0.02 {
				return nil, gate, false
			}
		}
		pts = append(pts, p)
	}
	return pts, gate, true
}

func art017ApplyProposal(m *mapgen.Map, st *build.Structure, mode string) art017ProposalStats {
	stats := art017ProposalStats{Mode: mode}
	if st == nil || len(st.Poly) < 3 || len(st.Huts) == 0 {
		return stats
	}
	var area float32
	for i, p := range st.Poly {
		q := st.Poly[(i+1)%len(st.Poly)]
		area += (p.X-st.Pos.X)*(q.Z-st.Pos.Z) - (p.Z-st.Pos.Z)*(q.X-st.Pos.X)
	}
	stats.YardArea = float32(math.Abs(float64(area))) * 0.5
	savedTufts := append([]mapgen.Tuft(nil), m.Tufts...)
	for _, t := range savedTufts {
		if build.PointInPoly(t.Pos.X, t.Pos.Z, st.Poly) {
			if t.Kind == 1 {
				continue
			}
			stats.WeedsA++
			if t.Kind == 2 {
				stats.TallA++
			}
		}
	}
	gate, _, _, gateOK := art017CurrentGate(st, m.HeightAt)
	stats.GateCenter = gate
	stats.GateOK = gateOK
	stats.MarkerX = geom.Vec2{X: st.Pos.X*0.55 + gate.X*0.45, Z: st.Pos.Z*0.55 + gate.Z*0.45}
	if mode == "A" {
		stats.WeedsC = stats.WeedsA
		stats.TallC = stats.TallA
		return stats
	}

	pathPts, gate, pathOK := art017BuildPath(st, m)
	stats.PathValid = pathOK
	stats.PathPoints = len(pathPts)
	stats.GateCenter = gate
	stats.GateOK = pathOK

	size := m.AlbedoResolution()
	minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
	const margin = 1.2
	px0 := max(0, int(math.Floor(float64((minX-margin+mapgen.WorldHalf)/mapgen.WorldSize*float32(size)))))
	px1 := min(size-1, int(math.Ceil(float64((maxX+margin+mapgen.WorldHalf)/mapgen.WorldSize*float32(size)))))
	pz0 := max(0, int(math.Floor(float64((minZ-margin+mapgen.WorldHalf)/mapgen.WorldSize*float32(size)))))
	pz1 := min(size-1, int(math.Ceil(float64((maxZ+margin+mapgen.WorldHalf)/mapgen.WorldSize*float32(size)))))
	huts := make([]art017HutGeom, len(st.Huts))
	for i, h := range st.Huts {
		huts[i] = art017Hut(h)
	}
	// Fixed marker point inside the yard near the gate side, used by logs.
	markerSet := false
	for py := pz0; py <= pz1; py++ {
		z := ((float32(py)+0.5)/float32(size)*2 - 1) * mapgen.WorldHalf
		for px := px0; px <= px1; px++ {
			x := ((float32(px)+0.5)/float32(size)*2 - 1) * mapgen.WorldHalf
			if !build.PointInPoly(x, z, st.Poly) {
				continue
			}
			i := (py*size + px) * 4
			old := art017RGB{float32(m.Albedo[i]) / 255, float32(m.Albedo[i+1]) / 255, float32(m.Albedo[i+2]) / 255}
			col := old
			alpha := float32(m.Albedo[i+3]) / 255
			edgeDist := build.PolygonEdgeDistance(x, z, st.Poly)
			nWide := art017Noise(x*0.27+3.1, z*0.27+7.4, 0x1701)
			nMid := art017Noise(x*1.10+1.3, z*1.10+4.2, 0x1702)
			nFine := art017Noise(x*4.7+6.2, z*4.7+9.8, 0x1703)

			// B/C low-contrast worn yard ground inside the fence, fading in
			// from an irregular edge so it never reads as a hard decal.
			yardMask := art017Smooth(0.03, 0.85, edgeDist+0.26*(nMid-0.5))
			yardTint := art017RGB{0.710, 0.645, 0.425}
			col = art017Mix(col, yardTint, 0.40*yardMask*(0.80+0.22*nWide))
			alpha *= 1 - 0.10*yardMask

			// Irregular soil ring around each wall base.
			for _, hg := range huts {
				lx, lz := art017HutLocal(hg, x, z)
				sd := art017BoxSDF(lx, lz, -0.12*hg.scale, hg.wallX, hg.wallZ)
				if sd > 0.62 {
					continue
				}
				ring := 1 - art017Smooth(0.02, 0.46+0.15*nMid, max(sd, 0))
				ring *= 0.76 + 0.24*nFine
				if ring <= 0.001 {
					continue
				}
				soil := art017RGB{0.405, 0.320, 0.205}
				col = art017Mix(col, soil, 0.76*ring)
				alpha *= 1 - 0.78*ring

				// Front-door trample patch.
				dx := lx - (-0.12 * hg.scale)
				dz := lz - (0.80*hg.scale + 0.42)
				dn := float32(math.Hypot(float64(dx/(0.62+0.10*nMid)), float64(dz/0.62)))
				trample := 1 - art017Smooth(0.55, 1.12+0.10*nFine, dn)
				if trample > 0.001 {
					trample *= 0.80 + 0.20*nMid
					col = art017Mix(col, art017RGB{0.555, 0.450, 0.290}, 0.80*trample)
					alpha *= 1 - 0.86*trample
				}
			}

			// C: short worn path from the main door to the inside of the gate.
			if mode == "C" && pathOK {
				dist := art017PathDistance(x, z, pathPts)
				width := float32(0.42)
				pw := 1 - art017Smooth(width*0.45, width+0.16*nFine, dist+0.08*(nMid-0.5))
				if pw > 0.001 {
					pw *= 0.78 + 0.22*nWide
					// Leave a little grass right at the fence edge.
					pw *= 0.35 + 0.65*art017Smooth(0.15, 0.55, edgeDist)
					pathCol := art017RGB{0.850, 0.780, 0.580}
					col = art017Mix(col, pathCol, 0.90*pw)
					alpha *= 1 - 0.88*pw
				}
			}

			m.Albedo[i] = byte(art017Clamp01(col.r)*255 + 0.5)
			m.Albedo[i+1] = byte(art017Clamp01(col.g)*255 + 0.5)
			m.Albedo[i+2] = byte(art017Clamp01(col.b)*255 + 0.5)
			m.Albedo[i+3] = byte(art017Clamp01(alpha)*255 + 0.5)
			if !markerSet && math.Abs(float64(x-stats.MarkerX.X)) <= math.Abs(float64(mapgen.WorldSize/float32(size))) && math.Abs(float64(z-stats.MarkerX.Z)) <= math.Abs(float64(mapgen.WorldSize/float32(size))) {
				stats.ProposalSample = col
				stats.ProposalAlpha = m.Albedo[i+3]
				markerSet = true
			}
		}
	}

	// C: zone the surviving yard weeds. Keep survivors in original order.
	if mode == "C" {
		out := savedTufts[:0]
		changed := false
		for _, t := range savedTufts {
			keep := true
			if build.PointInPoly(t.Pos.X, t.Pos.Z, st.Poly) && t.Kind != 1 {
				edgeDist := build.PolygonEdgeDistance(t.Pos.X, t.Pos.Z, st.Poly)
				nearDoor := false
				for _, hg := range huts {
					lx, lz := art017HutLocal(hg, t.Pos.X, t.Pos.Z)
					dx := lx - (-0.12 * hg.scale)
					dz := lz - (0.80*hg.scale + 0.45)
					if dx*dx+dz*dz < 1.55*1.55 {
						nearDoor = true
						break
					}
				}
				pathDist := float32(1e9)
				if pathOK {
					pathDist = art017PathDistance(t.Pos.X, t.Pos.Z, pathPts)
				}
				onPath := pathOK && pathDist < 0.48 && edgeDist > 0.25
				if t.Kind == 2 {
					// Tall stalks are kept only as sparse grass right by the
					// fence, and never in the door/path corridor.
					if nearDoor || (pathOK && pathDist < 1.20) || edgeDist > 0.80 {
						keep = false
					}
				} else if t.Kind == 0 && onPath {
					keep = false
				}
				if !keep {
					changed = true
				}
			}
			if keep {
				out = append(out, t)
			}
		}
		if changed {
			m.Tufts = out
		}
		for _, t := range m.Tufts {
			if build.PointInPoly(t.Pos.X, t.Pos.Z, st.Poly) && t.Kind != 1 {
				stats.WeedsC++
				if t.Kind == 2 {
					stats.TallC++
				}
			}
		}
	} else {
		stats.WeedsC = stats.WeedsA
		stats.TallC = stats.TallA
	}
	return stats
}

func art017MarkerColor(m *mapgen.Map, at geom.Vec2) [3]byte {
	return albedoPixel(m, at.X, at.Z)
}

// TestArt017YardProposal renders the Step 1 A/B/C proposal in one fixed scene
// and camera. All three variants share the same seed, sites, clock and camera;
// B/C only alter the in-memory map inside this test process (no save, no
// production path) so the reviewer can choose the yard rule.
func TestArt017YardProposal(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PROPOSAL_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_PROPOSAL_DIR to render the 0.1.7 yard A/B/C proposal")
	}
	for _, mode := range []string{"A", "B", "C"} {
		if err := os.MkdirAll(filepath.Join(dir, "crops"), 0o755); err != nil {
			t.Fatal(err)
		}
		_ = mode
	}
	artLockEnv(t, filepath.Join(dir, "yard-A.png"))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("proposal scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	artPlaceVillage(t, app, a)
	cottages := structuresOf(a.mapData, build.StructureCottage)
	if len(cottages) < 1 || len(cottages[0].Huts) < 1 {
		t.Fatal("proposal main cottage missing")
	}
	mainYard := cottages[0]
	scene := artScenes["yard"]
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	a.cam.Clamp()
	art017Settle(app, a)

	origAlbedo := append([]byte(nil), a.mapData.Albedo...)
	origTufts := append([]mapgen.Tuft(nil), a.mapData.Tufts...)
	origSites := a.mapData.Params.Sites
	origDensity := a.mapData.Params.ForestDensity
	allTiles := make([]int, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid)
	for i := range allTiles {
		allTiles[i] = i
	}
	rejects := 0
	var recents [][]byte
	_ = rejects
	stats := make(map[string]art017ProposalStats, 3)
	var cropRects map[string]image.Rectangle
	var cropFiles = []string{"door", "wall", "fence", "gate"}

	upload := func(mode string, rebuildProps bool) {
		a.render.UpdateAlbedoTiles(a.mapData, allTiles)
		if rebuildProps {
			// Force only the prop/shadow batch to rebuild (PropKey includes
			// ForestDensity) so the filtered C tufts actually disappear.
			a.mapData.Params.ForestDensity = origDensity + 0.0001*float32(len(mode))
		}
		a.mapRev++
	}
	restore := func() {
		copy(a.mapData.Albedo, origAlbedo)
		a.mapData.Tufts = append([]mapgen.Tuft(nil), origTufts...)
		a.mapData.Params.Sites = origSites
		a.mapData.Params.ForestDensity = origDensity
	}

	for _, mode := range []string{"A", "B", "C"} {
		restore()
		if mode != "A" {
			stats[mode] = art017ApplyProposal(a.mapData, mainYard, mode)
		} else {
			stats[mode] = art017ApplyProposal(a.mapData, mainYard, "A")
		}
		marker := albedoPixel(a.mapData, stats[mode].MarkerX.X, stats[mode].MarkerX.Z)
		stTmp := stats[mode]
		stTmp.Marker = marker
		stats[mode] = stTmp
		if mode != "A" {
			upload(mode, mode == "C")
		} else {
			art017Settle(app, a)
		}
		if mode != "A" {
			art017Settle(app, a)
		}
		// Static proposal frame: use the composited window when available,
		// otherwise the direct GPU surface fallback (locked GUI session).
		img, captureMode := art017Capture(t, app, a)
		recents = append(recents, img.Pix)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		art017WritePNG(t, filepath.Join(dir, "yard-"+mode+".png"), img)

		// Compute crop rectangles once from the A frame and reuse them for all
		// three variants so the crops compare the same world area at 1:1.
		if mode == "A" {
			cropRects = art017ProposalCrops(t, app, a, img, mainYard, stats["A"], cropFiles)
		}
		for _, region := range cropFiles {
			rect, ok := cropRects[region]
			if !ok {
				t.Fatalf("proposal crop %s missing", region)
			}
			sub := img.SubImage(rect)
			art017WritePNG(t, filepath.Join(dir, "crops", "yard-"+mode+"-"+region+".png"), sub)
		}

		sunAz, sunEl := artSunAzEl(a.timeOfDay)
		layers := a.render.ShadowLayers()
		degrade := a.render.DegradeReason()
		if degrade == "" {
			degrade = "none"
		}
		st := stats[mode]
		log.Printf("PROPOSAL mode=%s capture=%s seed=%d season=%d time=%.4f cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs sun=(az=%.1f,el=%.1f) layers=%s degrade=%s yardArea=%.2f weedsA=%d weedsC=%d tallA=%d tallC=%d pathValid=%v pathPoints=%d gateOK=%v gate=(%.3f,%.3f) marker=(%.3f,%.3f) markerRGB=(%d,%d,%d) markerAlpha=%d cropDoor=%v cropWall=%v cropFence=%v cropGate=%v shot=%s",
			mode, captureMode, terrain.Seed, terrain.Season, a.timeOfDay, a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, a.elapsed.Seconds(), sunAz, sunEl, layers, degrade,
			st.YardArea, st.WeedsA, st.WeedsC, st.TallA, st.TallC, st.PathValid, st.PathPoints, st.GateOK, st.GateCenter.X, st.GateCenter.Z,
			stats[mode].MarkerX.X, stats[mode].MarkerX.Z, stats[mode].Marker[0], stats[mode].Marker[1], stats[mode].Marker[2], stats[mode].ProposalAlpha,
			cropRects["door"], cropRects["wall"], cropRects["fence"], cropRects["gate"], filepath.Join(dir, "yard-"+mode+".png"))
		_ = terrain
	}
	// Final proposal stats consistency check: B and C must not add weeds.
	if stats["C"].WeedsC > stats["A"].WeedsA || stats["B"].WeedsC != stats["A"].WeedsA {
		t.Fatalf("proposal weed rule violated: A=%d B=%d C=%d", stats["A"].WeedsA, stats["B"].WeedsC, stats["C"].WeedsC)
	}
	if stats["C"].TallC != 0 && stats["C"].PathValid {
		log.Printf("PROPOSAL note: C still has %d tall stalks inside yard (kept outside door/path corridor)", stats["C"].TallC)
	}
	_ = origSites
	_ = origDensity
	// Restore map state for cleanliness (no save was written).
	restore()
}

func art017ProposalCrops(t *testing.T, app *nsgotest.App, a *valleyApp, img *image.RGBA, st *build.Structure, stats art017ProposalStats, regions []string) map[string]image.Rectangle {
	t.Helper()
	cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
	physW, physH := img.Bounds().Dx(), img.Bounds().Dy()
	project := func(x, z float32) (int, int, bool) {
		y := a.mapData.HeightAt(x, z)
		p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.viewW, a.viewH)
		if !vis {
			return 0, 0, false
		}
		return int(p.X / a.viewW * float32(physW)), int(p.Y / a.viewH * float32(physH)), true
	}
	hg := art017Hut(st.Huts[0])
	wise := geom.Vec2{X: hg.h.Right.X, Z: hg.h.Right.Z}
	doorPoint := geom.Vec2{X: hg.doorFront.X + hg.front.X*0.55, Z: hg.doorFront.Z + hg.front.Z*0.55}
	wallPoint := geom.Vec2{X: hg.h.Pos.X + wise.X*(hg.wallX-0.12*hg.scale) + hg.front.X*hg.wallZ, Z: hg.h.Pos.Z + wise.Z*(hg.wallX-0.12*hg.scale) + hg.front.Z*hg.wallZ}
	// Fence edge: pick the polygon edge midpoint farthest from both the
	// houses and the gate so the crop shows a plain fence run and grass, not
	// a roof or the gate opening.
	fencePoint := st.Poly[0]
	best := float32(-1)
	for i, p := range st.Poly {
		q := st.Poly[(i+1)%len(st.Poly)]
		mid := geom.Vec2{X: (p.X + q.X) * 0.5, Z: (p.Z + q.Z) * 0.5}
		minHut := float32(1e9)
		for _, hs := range st.Huts {
			d := float32(math.Hypot(float64(mid.X-hs.Pos.X), float64(mid.Z-hs.Pos.Z))) - hs.Width*0.65
			if d < minHut {
				minHut = d
			}
		}
		dGate := float32(math.Hypot(float64(mid.X-stats.GateCenter.X), float64(mid.Z-stats.GateCenter.Z)))
		score := minHut + 0.6*dGate
		if score > best {
			best, fencePoint = score, mid
		}
	}
	gatePoint := stats.GateCenter
	centers := map[string]geom.Vec2{"door": doorPoint, "wall": wallPoint, "fence": fencePoint, "gate": gatePoint}
	out := make(map[string]image.Rectangle, len(regions))
	const cw, ch = 640, 440
	for _, region := range regions {
		c, ok := centers[region]
		if !ok {
			continue
		}
		cx, cy, vis := project(c.X, c.Z)
		if !vis {
			t.Fatalf("proposal crop center %s not visible", region)
		}
		r := image.Rect(cx-cw/2, cy-ch/2, cx+cw/2, cy+ch/2).Intersect(img.Bounds())
		// Keep crop dimensions fixed even near an edge by sliding inward.
		if r.Dx() < cw {
			if r.Min.X <= 0 {
				r.Max.X = min(physW, r.Min.X+cw)
			} else {
				r.Min.X = max(0, r.Max.X-cw)
			}
		}
		if r.Dy() < ch {
			if r.Min.Y <= 0 {
				r.Max.Y = min(physH, r.Min.Y+ch)
			} else {
				r.Min.Y = max(0, r.Max.Y-ch)
			}
		}
		out[region] = r
	}
	return out
}

// ---- Step 0 metrics and order consistency --------------------------------

func art017Digest(m *mapgen.Map) [32]byte {
	h := sha256.New()
	writeFloats := func(vs []float32) {
		var buf [4]byte
		for _, v := range vs {
			binary.LittleEndian.PutUint32(buf[:], math.Float32bits(v))
			h.Write(buf[:])
		}
	}
	writeFloats(m.Heights)
	writeFloats(m.WaterSurface)
	writeFloats(m.Slope)
	writeFloats(m.Moisture)
	writeFloats(m.Forest)
	writeFloats(m.Rim)
	h.Write(m.Albedo)
	h.Write(m.WaterMap)
	for _, st := range m.Structures {
		h.Write([]byte{byte(st.Kind)})
		writeFloats([]float32{st.Pos.X, st.Pos.Y, st.Pos.Z, st.Width, st.Depth, st.Rot})
		var seedBuf [8]byte
		binary.LittleEndian.PutUint64(seedBuf[:], st.Seed)
		h.Write(seedBuf[:])
		for _, c := range st.Cells {
			var cb [8]byte
			binary.LittleEndian.PutUint32(cb[0:], uint32(int32(c.X)))
			binary.LittleEndian.PutUint32(cb[4:], uint32(int32(c.Z)))
			h.Write(cb[:])
		}
		for _, p := range st.Poly {
			writeFloats([]float32{p.X, p.Z})
		}
		for _, hut := range st.Huts {
			writeFloats([]float32{hut.Pos.X, hut.Pos.Y, hut.Pos.Z, hut.Right.X, hut.Right.Z, hut.Width, hut.Depth})
			var hb [8]byte
			binary.LittleEndian.PutUint64(hb[:], hut.Seed)
			h.Write(hb[:])
		}
	}
	for _, t := range m.Trees {
		writeFloats([]float32{t.Pos.X, t.Pos.Y, t.Pos.Z, t.Scale, t.RotY})
		writeFloats(t.Color[:])
		h.Write([]byte{byte(t.Kind)})
	}
	for _, r := range m.Rocks {
		writeFloats([]float32{r.Pos.X, r.Pos.Y, r.Pos.Z, r.Scale, r.RotY})
		writeFloats(r.Color[:])
		h.Write([]byte{r.Variant})
	}
	for _, b := range m.Bushes {
		writeFloats([]float32{b.Pos.X, b.Pos.Y, b.Pos.Z, b.Scale, b.RotY})
		writeFloats(b.Color[:])
	}
	for _, t := range m.Tufts {
		writeFloats([]float32{t.Pos.X, t.Pos.Y, t.Pos.Z, t.Scale, t.RotY})
		writeFloats(t.Color[:])
		h.Write([]byte{t.Kind})
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func art017FarmSeasonMetrics(season int) {
	p := art017Params(season)
	p.Sites = art017Sites(artVillageSpecs())
	m := mapgen.Generate(p)
	farm := structuresOf(m, build.StructureFarm)
	if len(farm) == 0 {
		log.Printf("FARM season=%d missing farm", season)
		return
	}
	f := farm[0]
	minX, minZ, maxX, maxZ := build.PolyBounds(f.Poly)
	var sr, sg, sb, n float32
	for gz := 0; gz < 16; gz++ {
		z := minZ + (maxZ-minZ)*(float32(gz)+0.5)/16
		for gx := 0; gx < 16; gx++ {
			x := minX + (maxX-minX)*(float32(gx)+0.5)/16
			if !build.PointInPoly(x, z, f.Poly) || build.PolygonEdgeDistance(x, z, f.Poly) < 0.7 {
				continue
			}
			c := albedoPixel(m, x, z)
			sr += float32(c[0])
			sg += float32(c[1])
			sb += float32(c[2])
			n++
		}
	}
	if n == 0 {
		n = 1
	}
	mean := [3]byte{byte(sr/n + 0.5), byte(sg/n + 0.5), byte(sb/n + 0.5)}
	wheat := m.FarmWheat(f)
	var vc [3]int
	for _, w := range wheat {
		vc[int(w.Variant)%3]++
	}
	batches := 0
	for _, c := range vc {
		if c > 0 {
			batches++
		}
	}
	log.Printf("FARM season=%d stage=%s meanRGB=(%d,%d,%d) hex=#%02x%02x%02x samples=%d wheat_total=%d variants=[%d,%d,%d] batches=%d",
		season, m.WheatStage(), mean[0], mean[1], mean[2], mean[0], mean[1], mean[2], int(n), len(wheat), vc[0], vc[1], vc[2], batches)
}

func TestArt017Metrics(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_METRICS")) == "" {
		t.Skip("set VALLEYHAVEN_ART017_METRICS=1 to log the 0.1.7 baseline metrics")
	}
	// Fixed scene/site/camera table.
	keys := make([]string, 0, len(art017Scenes))
	for k := range art017Scenes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s := art017Scenes[k]
		log.Printf("SCENE key=%s name=%s fixture=%s season=%d camera=(%.2f,%.2f,%.2f,%.2f,%.2f)", k, s.name, s.fixture, s.season, s.targetX, s.targetZ, s.dist, s.yaw, s.pitch)
	}
	for _, k := range []string{"village", "wide", "yard", "forest", "bank"} {
		s := artScenes[k]
		log.Printf("SCENE key=%s name=%s camera=(%.2f,%.2f,%.2f,%.2f,%.2f)", k, s.name, s.targetX, s.targetZ, s.dist, s.yaw, s.pitch)
	}
	// Fixed fixtures: incremental dirty tiles, resolved huts and current gate
	// positions at both LOD post spacings.
	fixtures := []string{"village", "gate-none", "gate-road-first", "gate-house-first", "yard-narrow", "yard-concave", "yard-multi", "yard-cross-tile"}
	for _, fixture := range fixtures {
		specs := art017FixtureSpecs(fixture)
		p := art017Params(art017SeasonSpring)
		m := mapgen.Generate(p)
		log.Printf("FIXTURE %s specs=%d", fixture, len(specs))
		for i, spec := range specs {
			site, ok := build.NewStructureSite(spec.kind, spec.cells)
			if !ok {
				log.Printf("FIXTURE %s step=%d kind=%v INVALID SITE", fixture, i, spec.kind)
				continue
			}
			beforeKey := m.Params.GeometryKey()
			st, dirty, placed := m.PlaceStructure(site)
			log.Printf("FIXTURE %s step=%d kind=%v placed=%v cells=%d dirtyCount=%d dirty=%v noTerrainRegen=%v",
				fixture, i, spec.kind, placed, len(st.Cells), len(dirty), dirty, beforeKey == m.Params.GeometryKey())
			if placed {
				art017LogStructure(fmt.Sprintf("FIXTURE %s step=%d", fixture, i), m, &st)
			}
		}
	}
	// Six-season current farm colours / wheat counts.
	for _, season := range []int{art017SeasonSpring, art017SeasonSummer, art017SeasonEarlyAutumn, art017SeasonLateAutumn, art017SeasonEarlyWinter, art017SeasonDeepWinter} {
		art017FarmSeasonMetrics(season)
	}
}

func TestArt017OrderConsistency(t *testing.T) {
	disableRenderForTest = true
	defer func() { disableRenderForTest = false }()
	artLockEnv(t, filepath.Join(t.TempDir(), "art017-order.png"))
	specs := artVillageSpecs()
	sites := art017Sites(specs)
	p := art017Params(art017SeasonSpring)
	p.Sites = sites
	full := mapgen.Generate(p)
	if full == nil {
		t.Fatal("full generation failed")
	}
	// Incremental path in the live app (same deterministic order).
	app, a := startValley(t, nsgotest.Size(640, 480))
	app.Post(func() {
		for i, spec := range specs {
			site, ok := build.NewStructureSite(spec.kind, spec.cells)
			if !ok || !a.placeStructureSite(site) {
				t.Fatalf("incremental fixture step %d failed", i)
			}
		}
	})
	app.Advance(16 * time.Millisecond)
	inc := a.mapData
	// Save/load rebuild through the real persistence path.
	var ioErr error
	app.Post(func() {
		a.saveSlot = "art017-order"
		if err := a.saveSession(); err != nil {
			ioErr = err
			return
		}
		if err := a.loadSave("art017-order"); err != nil {
			ioErr = err
		}
	})
	app.Advance(16 * time.Millisecond)
	if ioErr != nil {
		t.Fatalf("save/load order fixture: %v", ioErr)
	}
	loaded := a.mapData
	incD, fullD, loadD := art017Digest(inc), art017Digest(full), art017Digest(loaded)
	log.Printf("ORDER incremental=%x full=%x load=%x incEqFull=%v incEqLoad=%v fullEqLoad=%v structures=(%d,%d,%d)",
		incD[:8], fullD[:8], loadD[:8], incD == fullD, incD == loadD, fullD == loadD, len(inc.Structures), len(full.Structures), len(loaded.Structures))
	if incD != fullD || incD != loadD {
		t.Fatalf("0.1.7 order consistency mismatch: inc=%x full=%x load=%x", incD[:8], fullD[:8], loadD[:8])
	}
	// Verify structural orientation and stats match too.
	for i := range full.Structures {
		if inc.Structures[i].Kind != full.Structures[i].Kind || len(inc.Structures[i].Huts) != len(full.Structures[i].Huts) {
			t.Fatalf("structure %d mismatch between incremental and full", i)
		}
		for hi := range full.Structures[i].Huts {
			if inc.Structures[i].Huts[hi].Right != full.Structures[i].Huts[hi].Right {
				t.Fatalf("structure %d hut %d orientation mismatch", i, hi)
			}
		}
	}
	_ = bytes.Equal(inc.Albedo, full.Albedo)
}
