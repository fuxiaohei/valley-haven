package artreview

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
)

func min32F(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func max32F(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func irregularBuildingCells() []build.GridCell {
	return []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 0, Z: 2},
	}
}

func irregularFarmCells() []build.GridCell {
	return []build.GridCell{
		{X: 0, Z: 0}, {X: 1, Z: 0}, {X: 2, Z: 0}, {X: 3, Z: 0},
		{X: 0, Z: 1}, {X: 1, Z: 1}, {X: 2, Z: 1}, {X: 3, Z: 1},
		{X: 0, Z: 2}, {X: 1, Z: 2}, {X: 2, Z: 2},
	}
}

func cellsBounds(cells []build.GridCell) (minX, minZ, maxX, maxZ float32) {
	first := cells[0]
	minX, minZ = float32(first.X)*build.BuildingModule, float32(first.Z)*build.BuildingModule
	maxX, maxZ = minX+build.BuildingModule, minZ+build.BuildingModule
	for _, c := range cells[1:] {
		x0, z0 := float32(c.X)*build.BuildingModule, float32(c.Z)*build.BuildingModule
		if x0 < minX {
			minX = x0
		}
		if z0 < minZ {
			minZ = z0
		}
		if x0+build.BuildingModule > maxX {
			maxX = x0 + build.BuildingModule
		}
		if z0+build.BuildingModule > maxZ {
			maxZ = z0 + build.BuildingModule
		}
	}
	return
}

func paintWalk(cells []build.GridCell) []build.GridCell {
	full := make(map[build.GridCell]bool)
	for _, c := range cells {
		full[c] = true
	}
	set := make(map[build.GridCell]struct{}, len(cells))
	for _, c := range cells {
		v := build.BrushCells(c)
		if full[v[1]] && full[v[2]] && full[v[3]] {
			set[c] = struct{}{}
		}
	}
	visited := make(map[build.GridCell]struct{}, len(cells))
	var walk []build.GridCell
	var dfs func(c build.GridCell)
	dfs = func(c build.GridCell) {
		visited[c] = struct{}{}
		walk = append(walk, c)
		for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if _, ok := set[n]; !ok {
				continue
			}
			if _, done := visited[n]; done {
				continue
			}
			dfs(n)
			walk = append(walk, c)
		}
	}
	dfs(cells[0])
	if len(cells) < 20 {
		return walk
	}
	var turns []build.GridCell
	for i, c := range walk {
		if i > 0 && i+1 < len(walk) && walk[i-1].X+walk[i+1].X == 2*c.X && walk[i-1].Z+walk[i+1].Z == 2*c.Z {
			continue
		}
		turns = append(turns, c)
	}
	return turns
}

func stampedCells(anchors []build.GridCell) []build.GridCell {
	var cells []build.GridCell
	for _, c := range anchors {
		v := build.BrushCells(c)
		cells = append(cells, v[:]...)
	}
	return cells
}

func findValidSites(a *valleyApp, demo bool) (build.StructureSite, build.StructureSite, bool) {
	bRel := stampedCells(irregularBuildingCells())
	fRel := stampedCells(irregularFarmCells())
	if demo {
		var anchors []build.GridCell
		for z := 0; z < 4; z++ {
			for x := 0; x < 7; x++ {
				if z < 2 || x < 3 || x > 4 {
					anchors = append(anchors, build.GridCell{X: x, Z: z})
				}
			}
		}
		bRel = stampedCells(anchors)
	}
	var bSite build.StructureSite
	foundB := false
	m := a.Map()
	params := a.Params()
	for r := float32(0); r < 75 && !foundB; r += 3 {
		for ang := 0.0; ang < 2*math.Pi; ang += math.Pi / 10 {
			cx := r * float32(math.Cos(ang))
			cz := r * float32(math.Sin(ang))
			anchor := build.BuildingCellAt(cx, cz)
			if demo && params.Seed == 427 && r == 0 {
				anchor = build.GridCell{X: -10, Z: 10}
			}
			cells := make([]build.GridCell, len(bRel))
			for i, rc := range bRel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			bs, ok := build.NewStructureSite(build.StructureCottage, cells)
			if !ok || !m.CanPlaceStructure(bs) {
				continue
			}
			allOK := true
			for _, c := range bs.Cells {
				if !m.CellPlaceable(c, build.StructureCottage) {
					allOK = false
					break
				}
			}
			if allOK {
				bSite, foundB = bs, true
				break
			}
		}
	}
	if !foundB {
		return build.StructureSite{}, build.StructureSite{}, false
	}
	bx0, bz0, bx1, bz1 := cellsBounds(bSite.Cells)
	bcx, bcz := (bx0+bx1)*0.5, (bz0+bz1)*0.5
	for fr := float32(10); fr < 70; fr += 4 {
		for fa := 0.0; fa < 2*math.Pi; fa += math.Pi / 10 {
			anchor := build.BuildingCellAt(bcx+fr*float32(math.Cos(fa)), bcz+fr*float32(math.Sin(fa)))
			if demo && params.Seed == 427 && fr == 10 && fa == 0 {
				anchor = build.GridCell{X: 0, Z: 10}
			}
			cells := make([]build.GridCell, len(fRel))
			for i, rc := range fRel {
				cells[i] = build.GridCell{X: anchor.X + rc.X, Z: anchor.Z + rc.Z}
			}
			fs, ok := build.NewStructureSite(build.StructureFarm, cells)
			if !ok || !m.CanPlaceStructure(fs) {
				continue
			}
			fx0, fz0, fx1, fz1 := cellsBounds(fs.Cells)
			if fx0 < bx1+1.5 && fx1 > bx0-1.5 && fz0 < bz1+1.5 && fz1 > bz0-1.5 {
				continue
			}
			allOK := true
			for _, c := range fs.Cells {
				if !m.CellPlaceable(c, build.StructureFarm) {
					allOK = false
					break
				}
			}
			if allOK {
				return bSite, fs, true
			}
		}
	}
	return build.StructureSite{}, build.StructureSite{}, false
}

func screenWorld(a *valleyApp, x, z float32) (core.Point, bool) {
	cam := a.Cam().Frame(a.ViewAspect(), a.ViewW(), a.ViewH())
	m := a.Map()
	y := m.HeightAt(x, z)
	if w := m.WaterAt(x, z); w > y {
		y = w
	}
	p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.ViewW(), a.ViewH())
	if !vis {
		return core.Point{}, false
	}
	return core.Point{X: core.Points(p.X), Y: core.Points(p.Y)}, true
}

func cellScreenPoint(a *valleyApp, c build.GridCell) (core.Point, bool) {
	return screenWorld(a, float32(c.X+1)*build.BuildingModule, float32(c.Z+1)*build.BuildingModule)
}

func cellCenterScreenPoint(a *valleyApp, c build.GridCell) (core.Point, bool) {
	return screenWorld(a, (float32(c.X)+0.5)*build.BuildingModule, (float32(c.Z)+0.5)*build.BuildingModule)
}

func pressBuildTool(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	if !app.Exists("id:" + id) {
		app.Press("id:open-build-menu")
		app.Advance(16 * time.Millisecond)
		app.Find("id:build-menu")
	}
	app.Press("id:" + id)
	app.Advance(16 * time.Millisecond)
}

func paintCellsWithInput(t *testing.T, app *nsgotest.App, a *valleyApp, buttonID string, cells []build.GridCell) bool {
	t.Helper()
	minX, minZ, maxX, maxZ := cellsBounds(cells)
	a.Cam().TargetX, a.Cam().TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.Cam().Dist = 25
	a.Cam().Pitch = 0.74
	a.Cam().Clamp()
	app.Advance(32 * time.Millisecond)
	pressBuildTool(t, app, buttonID)
	wantKind := build.StructureCottage
	if buttonID == "place-farm" {
		wantKind = build.StructureFarm
	}
	if !a.PlaceActive() || a.PlaceKind() != wantKind {
		return false
	}
	walk := paintWalk(cells)
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			return false
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	return true
}

func placeDemoHover(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	bs, fs, ok := findValidSites(a, true)
	if !ok {
		t.Fatal("could not find hover demo site")
	}
	button := "place-building"
	cells := bs.Cells
	if val := envOr("VALLEYHAVEN_DEMO_HOVER", ""); val == "farm" {
		button = "place-farm"
		cells = fs.Cells
	}
	minX, minZ, maxX, maxZ := cellsBounds(cells)
	a.Cam().TargetX, a.Cam().TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.Cam().Dist = 25
	a.Cam().Pitch = 0.74
	a.Cam().Clamp()
	app.Advance(32 * time.Millisecond)
	pressBuildTool(t, app, button)
	walk := paintWalk(cells)
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok {
			t.Fatal("hover demo cell not visible")
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.Advance(32 * time.Millisecond)
	if !a.PaintActive() || a.PaintCellCount() != len(cells) {
		t.Fatalf("hover demo painted %d/%d cells (active=%v)", a.PaintCellCount(), len(cells), a.PaintActive())
	}
}

func placeDemoSites(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	bs, fs, ok := findValidSites(a, true)
	if !ok {
		t.Fatal("could not find demo sites")
	}
	farmsBefore := len(structuresOf(a.Map(), build.StructureFarm))
	if !paintCellsWithInput(t, app, a, "place-farm", fs.Cells) {
		t.Fatalf("demo farm paint rejected at cells=%d", len(fs.Cells))
	}
	if len(structuresOf(a.Map(), build.StructureFarm)) != farmsBefore+1 {
		t.Fatalf("demo farm was not added incrementally: farms=%d", len(structuresOf(a.Map(), build.StructureFarm)))
	}
	if !paintCellsWithInput(t, app, a, "place-building", bs.Cells) {
		t.Fatalf("demo building paint rejected at cells=%d", len(bs.Cells))
	}
	cottages := structuresOf(a.Map(), build.StructureCottage)
	if len(cottages) == 0 {
		t.Fatal("demo building was not added to map")
	}
	bx0, bz0, bx1, bz1 := cellsBounds(cottages[0].Cells)
	bcx, bcz := (bx0+bx1)*0.5, (bz0+bz1)*0.5
	farms := structuresOf(a.Map(), build.StructureFarm)
	farm := farms[len(farms)-1]
	fx0, fz0, fx1, fz1 := cellsBounds(farm.Cells)
	fcx, fcz := (fx0+fx1)*0.5, (fz0+fz1)*0.5
	a.Cam().Yaw = -0.62
	switch envOr("VALLEYHAVEN_DEMO_CAM", "") {
	case "building":
		a.Cam().TargetX, a.Cam().TargetZ = bcx, bcz
		a.Cam().Dist = 22
		a.Cam().Pitch = 0.72
	case "farm":
		a.Cam().TargetX, a.Cam().TargetZ = fcx, fcz
		a.Cam().Dist = 24
		a.Cam().Pitch = 0.76
	default:
		a.Cam().TargetX, a.Cam().TargetZ = (bcx+fcx)*0.5, (bcz+fcz)*0.5
		sep := float32(math.Hypot(float64(bcx-fcx), float64(bcz-fcz)))
		a.Cam().Dist = min32F(76, 32+sep*0.85)
		a.Cam().Pitch = 0.78
	}
	a.Cam().Clamp()
	app.Advance(80 * time.Millisecond)
}

func placeDemoRoad(t *testing.T, app *nsgotest.App, a *valleyApp) {
	t.Helper()
	cottages := structuresOf(a.Map(), build.StructureCottage)
	farms := structuresOf(a.Map(), build.StructureFarm)
	if len(cottages) == 0 || len(farms) == 0 {
		t.Fatal("road demo needs a placed cottage and farm")
	}
	cottage, farm := cottages[0], farms[len(farms)-1]
	ccx0, ccz0 := cottage.Cells[0].X, cottage.Cells[0].Z
	for _, c := range cottage.Cells {
		if c.X < ccx0 {
			ccx0 = c.X
		}
		if c.Z > ccz0 {
			ccz0 = c.Z
		}
	}
	path := demoRoadPath(t, a, build.GridCell{X: ccx0 - 4, Z: ccz0 + 8}, cottage.Cells, farm.Cells)
	if len(path) < 8 {
		t.Fatalf("demo road path too short: %d cells", len(path))
	}
	all := append([]build.GridCell{}, cottage.Cells...)
	all = append(all, farm.Cells...)
	all = append(all, path...)
	minX, minZ, maxX, maxZ := cellsBounds(all)
	a.Cam().TargetX, a.Cam().TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	span := max32F(maxX-minX, maxZ-minZ)
	a.Cam().Dist = min32F(74, 28+span*0.78)
	a.Cam().Pitch = 0.78
	a.Cam().Clamp()
	app.Advance(32 * time.Millisecond)

	pressBuildTool(t, app, "place-road")
	if !a.PlaceActive() || a.PlaceKind() != build.StructureRoad {
		t.Fatal("road tool did not activate")
	}
	pts := make([]core.Point, len(path))
	for i, c := range path {
		p, ok := cellCenterScreenPoint(a, c)
		if !ok {
			t.Fatalf("road demo cell %+v not visible", c)
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	if len(structuresOf(a.Map(), build.StructureRoad)) != 1 {
		t.Fatalf("demo road was not placed: roads=%d", len(structuresOf(a.Map(), build.StructureRoad)))
	}
	a.Cam().TargetX, a.Cam().TargetZ = (minX+maxX)*0.5, (minZ+maxZ)*0.5
	a.Cam().Dist = min32F(74, 28+span*0.78)
	a.Cam().Yaw = -0.62
	a.Cam().Pitch = 0.78
	a.Cam().Clamp()
	app.Advance(80 * time.Millisecond)
}

func demoRoadPath(t *testing.T, a *valleyApp, desired build.GridCell, cottage, farm []build.GridCell) []build.GridCell {
	t.Helper()
	blocked := map[build.GridCell]bool{}
	for _, c := range cottage {
		blocked[c] = true
	}
	for _, c := range farm {
		blocked[c] = true
	}
	m := a.Map()
	adjacent := func(cells []build.GridCell) []build.GridCell {
		seen := map[build.GridCell]bool{}
		var out []build.GridCell
		for _, c := range cells {
			for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
				n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
				if blocked[n] || seen[n] || !m.CellRoadable(n) {
					continue
				}
				seen[n] = true
				out = append(out, n)
			}
		}
		return out
	}
	target := map[build.GridCell]bool{}
	for _, c := range adjacent(farm) {
		target[c] = true
	}
	if len(target) == 0 {
		return nil
	}
	var start build.GridCell
	bestDist := int(1e9)
	foundStart := false
	for r := 0; r <= 10 && !foundStart; r++ {
		for dz := -r; dz <= r; dz++ {
			for dx := -r; dx <= r; dx++ {
				if absInt(dx) != r && absInt(dz) != r {
					continue
				}
				c := build.GridCell{X: desired.X + dx, Z: desired.Z + dz}
				if blocked[c] || !m.CellRoadable(c) {
					continue
				}
				d := absInt(dx) + absInt(dz)
				if d < bestDist {
					bestDist, start, foundStart = d, c, true
				}
			}
		}
	}
	if !foundStart {
		return nil
	}
	loX, loZ, hiX, hiZ := start.X, start.Z, start.X, start.Z
	for src := range target {
		if src.X < loX {
			loX = src.X
		}
		if src.X > hiX {
			hiX = src.X
		}
		if src.Z < loZ {
			loZ = src.Z
		}
		if src.Z > hiZ {
			hiZ = src.Z
		}
	}
	loX -= 8
	loZ -= 8
	hiX += 8
	hiZ += 8
	parent := map[build.GridCell]build.GridCell{}
	seen := map[build.GridCell]bool{start: true}
	queue := []build.GridCell{start}
	var end build.GridCell
	found := false
	for len(queue) > 0 && !found {
		c := queue[0]
		queue = queue[1:]
		if target[c] {
			end, found = c, true
			break
		}
		for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if n.X < loX || n.X > hiX || n.Z < loZ || n.Z > hiZ || seen[n] || blocked[n] || !m.CellRoadable(n) {
				continue
			}
			seen[n] = true
			parent[n] = c
			queue = append(queue, n)
		}
	}
	if !found {
		return nil
	}
	var rev []build.GridCell
	for c := end; ; {
		rev = append(rev, c)
		prev, ok := parent[c]
		if !ok {
			break
		}
		c = prev
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func art019CamState(a *valleyApp) [5]float32 {
	return [5]float32{a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch}
}

func practiceTypeSeed(t *testing.T, app *nsgotest.App, seed string) {
	t.Helper()
	app.Press("id:title-new-game")
	app.Advance(32 * time.Millisecond)
	app.Find("id:new-game-card")
	app.PressAt("id:new-game-seed-field", core.Point{X: 30, Y: 15})
	app.Advance(16 * time.Millisecond)
	for _, ch := range seed {
		keyStep(app, string(ch))
	}
	keyStep(app, "enter")
	if txt := app.Find("id:new-game-seed-text").Text; txt != seed {
		t.Fatalf("new game seed field = %q, want %s", txt, seed)
	}
}

func practicePanToCell(t *testing.T, app *nsgotest.App, a *valleyApp, cell build.GridCell) bool {
	t.Helper()
	center := core.Point{X: 720, Y: 450}
	const safeW, safeH = 360.0, 260.0
	project := func() (core.Point, bool) {
		cam := a.Cam().Frame(a.ViewAspect(), a.ViewW(), a.ViewH())
		x := float32(cell.X+1) * build.BuildingModule
		z := float32(cell.Z+1) * build.BuildingModule
		m := a.Map()
		y := m.HeightAt(x, z)
		if w := m.WaterAt(x, z); w > y {
			y = w
		}
		p, _, inView := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.ViewW(), a.ViewH())
		return core.Point{X: core.Points(p.X), Y: core.Points(p.Y)}, inView
	}
	inSafe := func(p core.Point, inView bool) bool {
		return inView && p.X > 720-safeW && p.X < 720+safeW && p.Y > 450-safeH && p.Y < 450+safeH
	}
	for iter := 0; iter < 24; iter++ {
		p, inView := project()
		if inSafe(p, inView) {
			return true
		}
		dx := float64(720 - p.X)
		dy := float64(450 - p.Y)
		if math.IsNaN(dx) || math.IsNaN(dy) || math.Abs(dx) > 2000 || math.Abs(dy) > 2000 {
			dx, dy = 220, 140
		}
		if math.Abs(dx) < 1 && math.Abs(dy) < 1 {
			dx, dy = 80, 0
		}
		const maxDragX, maxDragY = 260.0, 180.0
		dx = math.Max(-maxDragX, math.Min(maxDragX, dx))
		dy = math.Max(-maxDragY, math.Min(maxDragY, dy))
		end := core.Point{X: center.X + core.Points(dx), Y: center.Y + core.Points(dy)}
		app.HoverAt("id:valley-root", center)
		app.Advance(16 * time.Millisecond)
		app.MouseDownAt("id:valley-root", center, core.MouseButtonLeft)
		app.Advance(16 * time.Millisecond)
		app.HoverAt("id:valley-root", end)
		app.Advance(16 * time.Millisecond)
		app.MouseUpAt("id:valley-root", end, core.MouseButtonLeft)
		app.Advance(16 * time.Millisecond)
	}
	p, inView := project()
	return inSafe(p, inView)
}

func practicePaintCells(t *testing.T, app *nsgotest.App, a *valleyApp, buttonID string, cells []build.GridCell, wantKind build.StructureKind) bool {
	t.Helper()
	before := len(a.Map().Structures)
	app.Advance(32 * time.Millisecond)
	pressBuildTool(t, app, buttonID)
	if !a.PlaceActive() || a.PlaceKind() != wantKind {
		return false
	}
	walk := paintWalk(cells)
	if len(walk) == 0 {
		walk = cells
	}
	pts := make([]core.Point, len(walk))
	for i, c := range walk {
		p, ok := cellScreenPoint(a, c)
		if !ok || p.X < 24 || p.X > 1416 || p.Y < 80 || p.Y > 820 {
			return false
		}
		pts[i] = p
	}
	app.HoverAt("id:valley-root", pts[0])
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", pts[0], core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	for _, p := range pts[1:] {
		app.HoverAt("id:valley-root", p)
		app.Advance(8 * time.Millisecond)
	}
	app.MouseUpAt("id:valley-root", pts[len(pts)-1], core.MouseButtonLeft)
	app.Advance(32 * time.Millisecond)
	keyStep(app, "escape")
	app.Advance(16 * time.Millisecond)
	return len(a.Map().Structures) > before
}

func practicePanZoomInput(app *nsgotest.App) {
	center := core.Point{X: 720, Y: 450}
	app.HoverAt("id:valley-root", center)
	app.Advance(16 * time.Millisecond)
	app.MouseDownAt("id:valley-root", center, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	app.HoverAt("id:valley-root", core.Point{X: 820, Y: 500})
	app.Advance(16 * time.Millisecond)
	app.MouseUpAt("id:valley-root", core.Point{X: 820, Y: 500}, core.MouseButtonLeft)
	app.Advance(16 * time.Millisecond)
	app.Wheel("id:valley-root", core.Point{Y: -40}, core.Modifiers{})
	app.Advance(32 * time.Millisecond)
}
