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

	"road-seam-none":  {name: "art-road-seam-none", fixture: "road-seam-none", targetX: 0.0, targetZ: 17.25, dist: 28, yaw: -0.62, pitch: 0.72},
	"road-seam-fence": {name: "art-road-seam-fence", fixture: "road-seam-fence", targetX: 0.0, targetZ: 17.25, dist: 28, yaw: -0.62, pitch: 0.72},
	"road-seam-gate":  {name: "art-road-seam-gate", fixture: "road-seam-gate", targetX: 0.0, targetZ: 17.25, dist: 28, yaw: -0.62, pitch: 0.72},

	"yard-narrow":     {name: "art-yard-narrow", fixture: "yard-narrow", targetX: -14.25, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.72},
	"yard-concave":    {name: "art-yard-concave", fixture: "yard-concave", targetX: -11.2, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.72},
	"yard-multi":      {name: "art-yard-multi", fixture: "yard-multi", targetX: -9.0, targetZ: 19.5, dist: 30, yaw: -0.62, pitch: 0.72},
	"yard-cross-tile": {name: "art-yard-cross-tile", fixture: "yard-cross-tile", targetX: 0.75, targetZ: 18.0, dist: 28, yaw: -0.62, pitch: 0.72},

	"order-incremental": {name: "art-order-incremental", fixture: "order-incremental", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},
	"order-full":        {name: "art-order-full", fixture: "order-full", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},
	"order-load":        {name: "art-order-load", fixture: "order-load", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},

	// Hidden-HUD auxiliary views matching the public art-yard / art-village
	// cameras (used only with VALLEYHAVEN_ART017_NO_HUD=1).
	"no-hud-yard":    {name: "art-no-hud-yard", fixture: "village", targetX: -5.5, targetZ: 19.5, dist: 30, yaw: -0.62, pitch: 0.72},
	"no-hud-village": {name: "art-no-hud-village", fixture: "village", targetX: -2.0, targetZ: 19.0, dist: 56, yaw: -0.62, pitch: 0.78},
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
	art017GateCells     = art017RectCells(-1, 10, 2, 2)
	art017GateRoad      = []build.GridCell{{X: -1, Z: 12}, {X: 0, Z: 12}}
	art017SeamFarRoad   = []build.GridCell{{X: -1, Z: 14}, {X: 0, Z: 14}}
	art017SeamFenceRoad = []build.GridCell{{X: -1, Z: 12}, {X: 0, Z: 12}}
	art017SeamGateRoad  = []build.GridCell{{X: 1, Z: 10}, {X: 1, Z: 11}}
	art017ConcaveU      = []build.GridCell{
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
	case "road-seam-none":
		return []artStructureSpec{cottage(art017GateCells), road(art017SeamFarRoad)}
	case "road-seam-fence":
		return []artStructureSpec{cottage(art017GateCells), road(art017SeamFenceRoad)}
	case "road-seam-gate":
		return []artStructureSpec{cottage(art017GateCells), road(art017SeamGateRoad)}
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
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_NO_HUD")) == "1" {
		img, err := art017ReadSurface(t, app, a)
		if err != nil {
			t.Fatalf("art017 no-hud capture: %v", err)
		}
		if err := artCheckWorldPixels(img); err != nil {
			t.Fatalf("art017 no-hud capture: %v", err)
		}
		if err := artCheckFrameEdges(img); err != nil {
			t.Fatalf("art017 no-hud capture: %v", err)
		}
		return img, "gpu-surface-no-hud"
	}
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

// art017LogGateHook is installed by candidate-only test files to record the
// formal build.YardGate + FencePostPositions alignment and active gate seams.
// The baseline fixture patch keeps this shared fixture file compatible with
// 0.1.6 (where YardGate does not exist yet), leaving the hook nil there.
var art017LogGateHook func(prefix string, st *build.Structure, m *mapgen.Map)

func art017LogStructure(prefix string, m *mapgen.Map, st *build.Structure) {
	if st == nil {
		return
	}
	minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
	var cellList strings.Builder
	for i, c := range st.Cells {
		if i > 0 {
			cellList.WriteByte(';')
		}
		fmt.Fprintf(&cellList, "%d,%d", c.X, c.Z)
	}
	log.Printf("%s kind=%v cells=%d cellList=[%s] pos=(%.2f,%.2f,%.2f) bbox=(%.3f,%.3f)-(%.3f,%.3f) poly=%d huts=%d",
		prefix, st.Kind, len(st.Cells), cellList.String(), st.Pos.X, st.Pos.Y, st.Pos.Z, minX, minZ, maxX, maxZ, len(st.Poly), len(st.Huts))
	for hi, h := range st.Huts {
		door := geom.Vec2{X: -h.Right.Z, Z: h.Right.X}
		log.Printf("%s hut%d pos=(%.3f,%.3f,%.3f) right=(%.3f,%.3f) door=(%.3f,%.3f) size=(%.3f,%.3f) seed=%d",
			prefix, hi, h.Pos.X, h.Pos.Y, h.Pos.Z, h.Right.X, h.Right.Z, door.X, door.Z, h.Width, h.Depth, h.Seed)
	}
	if art017LogGateHook != nil {
		art017LogGateHook(prefix, st, m)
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
	for i := range placed {
		art017LogStructure(fmt.Sprintf("SHOT %s step=%d", scene.name, i), a.mapData, &placed[i])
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
	fixtures := []string{"village", "gate-none", "gate-road-first", "gate-house-first", "road-seam-none", "road-seam-fence", "road-seam-gate", "yard-narrow", "yard-concave", "yard-multi", "yard-cross-tile"}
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
	// Incremental path in the live app (same deterministic order). The 0.1.11
	// expanded layout has a different lake/valley floor, so translate the
	// legacy village fixture to a dry buildable area of the live map.
	app, a := startValley(t, nsgotest.Size(640, 480))
	specs := artVillageSpecs()
	found := false
	for dz := -60; dz <= 60 && !found; dz += 2 {
		for dx := -80; dx <= 80 && !found; dx += 2 {
			shifted := make([]artStructureSpec, 0, len(specs))
			occupied := map[build.GridCell]bool{}
			okAll := true
			for _, spec := range specs {
				cells := make([]build.GridCell, len(spec.cells))
				for i, c := range spec.cells {
					c = build.GridCell{X: c.X + dx, Z: c.Z + dz}
					if occupied[c] {
						okAll = false
						break
					}
					cells[i] = c
				}
				if !okAll {
					break
				}
				site, ok := build.NewStructureSite(spec.kind, cells)
				if !ok || !a.mapData.CanPlaceStructure(site) {
					okAll = false
					break
				}
				for _, c := range cells {
					occupied[c] = true
				}
				next := spec
				next.cells = cells
				shifted = append(shifted, next)
			}
			if okAll {
				specs = shifted
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no dry buildable area found for village fixture on expanded map")
	}
	sites := art017Sites(specs)
	p := a.params
	p.Sites = sites
	full := mapgen.Generate(p)
	if full == nil {
		t.Fatal("full generation failed")
	}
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
	if !bytes.Equal(inc.Albedo, full.Albedo) {
		t.Fatal("order consistency: incremental albedo differs from full generation")
	}
	if !bytes.Equal(inc.Albedo, loaded.Albedo) {
		t.Fatal("order consistency: saved/loaded albedo differs from incremental")
	}
}
