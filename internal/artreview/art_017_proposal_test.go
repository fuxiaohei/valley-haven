package artreview

import (
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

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
	gate := build.YardGate(st)
	stats.GateCenter = gate.Center
	stats.GateOK = gate.Valid
	stats.MarkerX = geom.Vec2{X: st.Pos.X*0.55 + gate.Center.X*0.45, Z: st.Pos.Z*0.55 + gate.Center.Z*0.45}
	if mode == "A" {
		stats.WeedsC = stats.WeedsA
		stats.TallC = stats.TallA
		return stats
	}

	pathPts, pathOK := mapgen.YardGatePath(st, gate)
	stats.PathValid = pathOK
	stats.PathPoints = len(pathPts)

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
	if a.Map() == nil {
		t.Fatal("proposal scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	artPlaceVillage(t, app, a)
	cottages := structuresOf(a.Map(), build.StructureCottage)
	if len(cottages) < 1 || len(cottages[0].Huts) < 1 {
		t.Fatal("proposal main cottage missing")
	}
	mainYard := cottages[0]
	scene := artScenes["yard"]
	a.Cam().TargetX, a.Cam().TargetZ = scene.targetX, scene.targetZ
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	art017Settle(app, a)

	origAlbedo := append([]byte(nil), a.Map().Albedo...)
	origTufts := append([]mapgen.Tuft(nil), a.Map().Tufts...)
	origSites := a.Map().Params.Sites
	origDensity := a.Map().Params.ForestDensity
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
		a.Render().UpdateAlbedoTiles(a.Map(), allTiles)
		if rebuildProps {
			// Force only the prop/shadow batch to rebuild (PropKey includes
			// ForestDensity) so the filtered C tufts actually disappear.
			a.Map().Params.ForestDensity = origDensity + 0.0001*float32(len(mode))
		}
		a.BumpMapRev()
	}
	restore := func() {
		copy(a.Map().Albedo, origAlbedo)
		a.Map().Tufts = append([]mapgen.Tuft(nil), origTufts...)
		a.Map().Params.Sites = origSites
		a.Map().Params.ForestDensity = origDensity
	}

	for _, mode := range []string{"A", "B", "C"} {
		restore()
		if mode != "A" {
			stats[mode] = art017ApplyProposal(a.Map(), mainYard, mode)
		} else {
			stats[mode] = art017ApplyProposal(a.Map(), mainYard, "A")
		}
		marker := albedoPixel(a.Map(), stats[mode].MarkerX.X, stats[mode].MarkerX.Z)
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

		sunAz, sunEl := artSunAzEl(a.TimeOfDay())
		layers := a.Render().ShadowLayers()
		degrade := a.Render().DegradeReason()
		if degrade == "" {
			degrade = "none"
		}
		st := stats[mode]
		log.Printf("PROPOSAL mode=%s capture=%s seed=%d season=%d time=%.4f cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs sun=(az=%.1f,el=%.1f) layers=%s degrade=%s yardArea=%.2f weedsA=%d weedsC=%d tallA=%d tallC=%d pathValid=%v pathPoints=%d gateOK=%v gate=(%.3f,%.3f) marker=(%.3f,%.3f) markerRGB=(%d,%d,%d) markerAlpha=%d cropDoor=%v cropWall=%v cropFence=%v cropGate=%v shot=%s",
			mode, captureMode, terrain.Seed, terrain.Season, a.TimeOfDay(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, a.Elapsed().Seconds(), sunAz, sunEl, layers, degrade,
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
	cam := a.Cam().Frame(a.ViewAspect(), a.ViewW(), a.ViewH())
	physW, physH := img.Bounds().Dx(), img.Bounds().Dy()
	project := func(x, z float32) (int, int, bool) {
		y := a.Map().HeightAt(x, z)
		p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.ViewW(), a.ViewH())
		if !vis {
			return 0, 0, false
		}
		return int(p.X / a.ViewW() * float32(physW)), int(p.Y / a.ViewH() * float32(physH)), true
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
