package preview

import (
	"math"
	"sort"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
)

// ActorAttachment binds a theme item mesh to a character mount (for example
// the crude axe on the right-hand tool mount). The renderer samples the mount
// transform from character.Pose every frame and draws the item with it.
type ActorAttachment struct {
	ItemID string
	Mount  character.MountID
	Mesh   *mesh.PropMesh
	Local  animation.Transform
	// ToolTag optionally limits the attachment to clips whose action metadata
	// uses the same tool tag. Empty means always shown (0.3.0 sample axe).
	ToolTag character.ToolTag
}

// ActorSpec describes one animated character/livestock actor in a preview
// diorama: its model (parts + clips), canonical clip order, default clip,
// world placement transform and mount attachments. The renderer samples
// character.Pose per frame.
type ActorSpec struct {
	Label       string
	AssetID     string
	Model       *character.Model
	DefaultClip animation.ClipID
	Clips       []animation.ClipID
	Attachments []ActorAttachment
	// LevelMount follows the palm position without inheriting forearm roll.
	LevelMount character.MountID
	Transform  math3d.Mat4
}

// BuildingSpec describes one animated building in a preview diorama: its
// stage meshes/timeline/mounts from the theme Bundle and its placement
// transform. The renderer samples the stage timeline per frame.
type BuildingSpec struct {
	Label     string
	AssetID   string
	Asset     kit.BuildingAsset
	Transform math3d.Mat4
}

// StatePartTint is the instance colour and shader material flags for one
// stage part of a state asset. It is set for reused Natural meshes (leaf,
// bush, grass, rock) whose vertex colours are tinted by the theme's seasonal
// palette; parts without an entry keep the opaque white general preview path.
// The material flags match the natural-prop shader contract: X = leaf tint,
// Y = meadow/grass bend, Z = stone shading.
type StatePartTint struct {
	Color    core.Color
	Material math3d.Vec4
}

// StateSpec describes one state-asset diorama entry (a resource node, prey
// habitat or stockpile) with its stage meshes/timeline, placement transform
// and optional embedded actor (prey habitats). The renderer samples the stage
// timeline from the selected state progress and, when Actor is present, draws
// the actor with the state asset's Actor.Visible opacity windows on a separate
// clip time source.
type StateSpec struct {
	Label     string
	AssetID   string
	Asset     kit.StateAsset
	Transform math3d.Mat4
	Actor     *ActorSpec
	PartTints map[animation.PartID]StatePartTint
}

// AnimatedScene is a preview diorama with both static batches and dynamic
// actors/buildings/states. Existing mixed/cottage categories return no
// actors, buildings or states and keep their static batches unchanged.
type AnimatedScene struct {
	Static    []Batch
	Actors    []ActorSpec
	Buildings []BuildingSpec
	States    []StateSpec
}

// AnimatedSceneWithTheme builds a preview diorama including dynamic
// actors/buildings when the category needs them. For CategoryMixed and
// CategoryCottage it returns only the static batches in Static.
func AnimatedSceneWithTheme(seed uint64, season int, category string, bundle kit.Bundle) AnimatedScene {
	return AnimatedSceneWithAsset(seed, season, category, "", bundle)
}

// AnimatedSceneWithAsset builds the preview scene for an optional selected
// asset ID. Existing categories ignore assetID; the 0.3.1 residents category
// uses it to choose the resident variant and falls back to the first valid
// variant for empty/unknown IDs.
func AnimatedSceneWithAsset(seed uint64, season int, category, assetID string, bundle kit.Bundle) AnimatedScene {
	return AnimatedSceneWithSelection(seed, season, category, assetID, "", bundle)
}

// AnimatedSceneWithSelection builds the preview scene for a selected asset
// and, for the items category, an optional hand/back mount mode. Residents
// and older categories ignore mountMode. Empty/unknown assets and mounts fall
// back deterministically as documented in ASSETS §4.9.
func AnimatedSceneWithSelection(seed uint64, season int, category, assetID, mountMode string, bundle kit.Bundle) AnimatedScene {
	seed, season, bundle, pal := normalizePreviewInputs(seed, season, bundle)
	if category == CategorySample {
		return sampleScene(seed, season, bundle, pal)
	}
	if category == CategoryResidents {
		return residentScene(seed, season, bundle, pal, assetID)
	}
	if category == CategoryItems {
		return itemScene(seed, season, bundle, pal, assetID, mountMode)
	}
	if category == CategoryLivestock {
		return livestockScene(seed, season, bundle, pal, assetID)
	}
	if category == CategoryNodes {
		return nodeScene(seed, season, bundle, pal, assetID)
	}
	return AnimatedScene{
		Static: staticSceneWithPalette(seed, season, category, bundle, pal),
	}
}

func samplePlacement(x, y, z, rotY, scale float32) math3d.Mat4 {
	return math3d.TRS(
		math3d.Vec3{X: x, Y: y, Z: z},
		math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY),
		math3d.Vec3{X: scale, Y: scale, Z: scale},
	)
}

func sampleShadow(cx, cz, rx, rz, strength, contact, dirt float32) shadowSpec {
	return shadowSpec{
		x: cx - rx*0.18, z: cz + rz*0.22, rx: rx, rz: rz,
		strength: strength, contact: contact, contactR: max(rx, rz) * 0.55,
		dirt: dirt, dirtR: max(rx, rz) * 0.95,
		cx: cx, cz: cz,
	}
}

func sampleSolidBatch(label string, m *mesh.PropMesh, tf math3d.Mat4) Batch {
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	return Batch{
		Label:      label,
		Mesh:       m,
		Transforms: []math3d.Mat4{tf},
		Colors:     []core.Color{white},
		Materials:  []math3d.Vec4{{}},
	}
}

// sampleScene builds the 0.3.0 "角色样板 / sample" diorama:
// static meadow + thatched cottage yard + tree + log,
// one resident actor and three animated sample buildings (main hall, lumber
// camp, stockpile yard). The seed only jitters placement/rotation/extra
// cosmetic choices; asset IDs, meshes and animation data come unchanged from
// the theme Bundle.
func sampleScene(seed uint64, season int, bundle kit.Bundle, pal seasonPalette) AnimatedScene {
	rng := mesh.Rand{State: seed*0x9e3779b97f4a7c15 + 0x51a3}
	jitter := func(amount float32) float32 { return rng.Range(-amount, amount) }

	mainX, mainZ := 0.0+jitter(0.18), -4.6+jitter(0.18)
	mainRot := -0.12 + jitter(0.035)

	cottageX, cottageZ := -9.4+jitter(0.25), 1.5+jitter(0.25)
	cottageRot := 0.12 + jitter(0.08)

	lumberX, lumberZ := 7.6+jitter(0.25), -2.4+jitter(0.25)
	lumberRot := -0.12 + jitter(0.08)

	stockX, stockZ := 6.6+jitter(0.22), 2.8+jitter(0.22)
	stockRot := 0.19 + jitter(0.10)

	treeX, treeZ := -11.9+jitter(0.35), 5.6+jitter(0.35)
	treeRot := rng.Range(0, 2*math.Pi)
	treeScale := rng.Range(0.55, 0.63)

	actorX, actorZ := 0.5+jitter(0.18), 1.0+jitter(0.18)
	actorRot := -.34 + jitter(0.10)

	logX, logZ := 2.55+jitter(0.15), 0.55+jitter(0.15)
	logRot := 0.30 + jitter(0.20)

	shadows := []shadowSpec{
		sampleShadow(mainX, mainZ, 5.8, 3.7, 0.26, 0.16, 0.14),
		sampleShadow(cottageX, cottageZ, 4.2, 3.4, 0.24, 0.16, 0.14),
		sampleShadow(lumberX, lumberZ, 3.4, 2.6, 0.24, 0.16, 0.12),
		sampleShadow(stockX, stockZ, 3.2, 2.4, 0.22, 0.14, 0.10),
		treeShadow(treeX, treeZ, 2.9*treeScale),
		shadowSpec{
			x: actorX - 0.22, z: actorZ + 0.28, rx: 0.62, rz: 0.48,
			strength: 0.16, contact: 0.34, contactR: 0.62, dirt: 0.14, dirtR: 0.75,
			cx: actorX, cz: actorZ,
		},
	}
	clearings := shadows[:4]
	static := make([]Batch, 0, 24)

	// Cottage yard: reuse the existing themed yard/fence builder, placed with a
	// slight rotation so it reads as a separate homestead.
	yardMesh := cottageYardMesh(seed*0x9e3779b1+0x51c07, bundle.Structures)
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	structureMat := math3d.Vec4{Z: 1, W: 1}
	static = append(static, Batch{
		Label:      "cottage",
		Mesh:       yardMesh,
		Transforms: []math3d.Mat4{samplePlacement(cottageX, 0, cottageZ, cottageRot, 1)},
		Colors:     []core.Color{white},
		Materials:  []math3d.Vec4{structureMat},
	})

	// Broadleaf tree resource node: reuse Natural.Broadleaf[0] with leaf tint.
	if len(bundle.Natural.Broadleaf) > 0 {
		static = append(static, Batch{
			Label:      "tree",
			Mesh:       bundle.Natural.Broadleaf[0],
			Transforms: []math3d.Mat4{samplePlacement(treeX, 0, treeZ, treeRot, treeScale)},
			Colors:     []core.Color{pal.broadleaf[0]},
			Materials:  []math3d.Vec4{{X: 1}},
		})
	}

	// Ground item mesh from the theme's ItemSet. The crude axe is attached to
	// the resident's right hand below instead of being a ground prop.
	if logMesh, ok := bundle.Items.Find("item-log"); ok && logMesh != nil {
		static = append(static, sampleSolidBatch("item-log", logMesh, samplePlacement(logX, 0, logZ, logRot, 1)))
	}

	// Scatter grass around the clearings without intruding into footprints.
	grassRng := mesh.Rand{State: seed*0x94d049bb133111eb + 0x19a7}
	cos, sin := float32(math.Cos(float64(mainRot))), float32(math.Sin(float64(mainRot)))
	hallLocal := func(x, z float32) (float32, float32) {
		return (x-mainX)*cos - (z-mainZ)*sin, (x-mainX)*sin + (z-mainZ)*cos
	}
	avoid := func(x, z float32) bool {
		hx, hz := hallLocal(x, z)
		if hz > 2.4 && hz < 4.65 && mesh.Abs32(hx) < 1.19 {
			return true
		}
		if math.Abs(float64(x-mainX)) < 5.3 && math.Abs(float64(z-mainZ)) < 3.6 {
			return true
		}
		if math.Hypot(float64(x-cottageX), float64(z-cottageZ)) < 4.2 {
			return true
		}
		if math.Hypot(float64(x-lumberX), float64(z-lumberZ)) < 3.6 {
			return true
		}
		if math.Hypot(float64(x-stockX), float64(z-stockZ)) < 3.5 {
			return true
		}
		if math.Hypot(float64(x-treeX), float64(z-treeZ)) < 1.4 {
			return true
		}
		if math.Hypot(float64(x-actorX), float64(z-actorZ)) < 1.1 {
			return true
		}
		return false
	}
	if bundle.Natural.Grass != nil {
		scatterGrass(&grassRng, 850, 0, -20, 20, -19, 11, avoid, &static, 0.79, pal.grass, bundle.Natural.Grass)
	}

	// A broken tree line frames the work yard; keep the foreground open.
	for i, p := range [][2]float32{{-14, -6}, {-10, -9}, {-8, -7}, {-6, -12}, {-3, -14}, {0, -12}, {3, -14}, {6, -10}, {8, -8}, {11, -11}, {13, -5}, {15, 1}, {-16, 4}} {
		trees, tint := bundle.Natural.Broadleaf, pal.broadleaf[i%2]
		if i%3 != 1 {
			trees, tint = bundle.Natural.Conifer, pal.conifer
		}
		if len(trees) == 0 {
			continue
		}
		x, z, sc := p[0]+jitter(.45), p[1]+jitter(.65), rng.Range(.53, .93)
		static = append(static, singleBatch("grove-"+string(rune('a'+i)), trees[i%len(trees)], specimen{x: x, z: z, scale: sc, rot: rng.Range(0, 6)}, math3d.Vec4{X: 1}, tint))
		shadows = append(shadows, treeShadow(x, z, 3.8*sc))
	}
	for i, p := range [][2]float32{{-6, -4}, {-5, -5}, {-4, 4}, {-8, 5}, {-3, 6}, {4, -8}, {5, -6}, {10, -3}, {10, 4}, {4, 5}, {9, 5}, {-12, -4}, {12, 0}, {-2, -9}, {1, -9}} {
		bushes := bundle.Natural.Bush
		if len(bushes) == 0 {
			break
		}
		sc := rng.Range(.68, 1.32)
		static = append(static, singleBatch("hedge-"+string(rune('a'+i)), bushes[i%len(bushes)], specimen{x: p[0], z: p[1], scale: sc, rot: rng.Range(0, 6)}, math3d.Vec4{X: 1}, pal.bush))
		shadow := shrubShadow(p[0], p[1], 1.36*sc)
		shadow.cx, shadow.cz = p[0], p[1]
		shadows = append(shadows, shadow)
	}
	flowers := bundle.Palette.FlowerGroups[season]
	if bundle.Natural.Flower != nil && len(flowers) > 0 && season != SeasonDeepWinter {
		patch := Batch{Label: "wildflowers", Mesh: bundle.Natural.Flower}
		for i := 0; i < 58; i++ {
			x, z := rng.Range(-15, 15), rng.Range(-10, 9)
			group := flowers[i%len(flowers)]
			if len(group) == 0 {
				continue
			}
			for j := 0; j < 4; j++ {
				px, pz := x+jitter(.75), z+jitter(.52)
				if avoid(px, pz) || math.Abs(float64(px)) < 1.1 {
					continue
				}
				patch.Transforms = append(patch.Transforms, samplePlacement(px, 0, pz, rng.Range(0, 6), rng.Range(.53, .91)))
				patch.Colors = append(patch.Colors, instanceColor(group[j%len(group)]))
				patch.Materials = append(patch.Materials, math3d.Vec4{Y: 1})
			}
		}
		if len(patch.Transforms) > 0 {
			static = append(static, patch)
		}
	}
	// Grow small clumps at the ends of the facade, leaving the workbench,
	// stairs and scaffold ladder open. Keep the offsets in hall space.
	hall := samplePlacement(mainX, 0, mainZ, mainRot, 1)
	border := mesh.Rand{State: seed*0x64301 + 617}
	for i := range static {
		batch := &static[i]
		if batch.Label != "grass" && batch.Label != "wildflowers" {
			continue
		}
		paletteSize := len(batch.Colors)
		for _, center := range [][2]float32{{-4.18, 2.91}, {-3.72, 3.03}, {1.93, 2.97}, {3.78, 2.91}, {4.51, 1.83}, {4.46, -1.75}} {
			count := 10
			if batch.Label == "wildflowers" {
				count = 3
			}
			for j := 0; j < count; j++ {
				x, z := center[0]+border.Range(-.29, .29), center[1]+border.Range(-.21, .25)
				batch.Transforms = append(batch.Transforms, hall.Mul(samplePlacement(x, 0, z, border.Range(0, 6.28), border.Range(.53, .97))))
				batch.Colors = append(batch.Colors, batch.Colors[j%paletteSize])
				batch.Materials = append(batch.Materials, math3d.Vec4{Y: 1})
			}
		}
	}

	ground := groundBatch(meadowGrid(shadows, pal, 216, func(x, z float32, c math3d.Vec3) math3d.Vec3 {
		// Wheel-worn lane bends past the hall, with dirt concentrated at gates.
		lane := float32(math.Abs(float64(z - .51 - .72*float32(math.Sin(float64(.42*x))))))
		path := float32(math.Abs(float64(x - .34 - .46*float32(math.Sin(float64(z*.7))))))
		if z < -2 {
			path = 10
		}
		if z < -3 || x > 9 || x < -10 {
			lane = 10
		}
		grain := mesh.Hash(uint64(int(x*101)*127 + int(z*97)))
		wear := smooth01(1.25 - min(lane, path)*.94 + .48*(grain-.5))
		for _, site := range clearings {
			dx, dz := (x-site.cx)/site.rx, (z-site.cz)/site.rz
			wear = max(wear, smooth01((1.06-dx*dx-dz*dz)*2+.36*(grain-.5)))
		}
		// Retain the contact shadows on worn patches as well as on grass.
		shade := float32(1)
		for _, s := range clearings {
			dx, dz := (x-s.cx)/s.contactR, (z-s.cz)/s.contactR
			shade *= 1 - .32*smooth01(1-dx*dx-dz*dz)
		}
		// Project back onto the seeded facade axes for the drip line,
		// worn doorstep and short fork into the main lane.
		hx, hz := hallLocal(x, z)
		foot := smooth01(1.25-mesh.Abs32(hx-.23*(hz-3))+.34*(grain-.5)) * smooth01(hz-2) * smooth01(6-hz)
		drip := smooth01(1.15-mesh.Abs32(hz-2.56)*1.8) * smooth01(4.6-mesh.Abs32(hx))
		shade *= 1 - .39*drip*(1-foot)
		if hz > 2 && hz < 3.5 {
			// Broad penumbra below the bench, steps and stacked billets.
			for _, prop := range [][3]float32{{-2.62, 2.76, 1.17}, {-1.58, 2.8, .35}, {0, 3.08, 1.46}, {2.73, 2.76, .71}} {
				dx, dz := (hx-prop[0])/prop[2], (hz-prop[1])/.40
				shade *= 1 - .46*smooth01(1-dx*dx-dz*dz)
			}
		}
		turf := lerp3(c, pal.dirt, wear*.70)
		turf = lerp3(turf, pal.dirt.Scale(1.51), foot*.76)
		return turf.Scale((.84 + .27*grain) * shade)
	}))
	static = append([]Batch{ground}, static...)

	// Animated sample buildings from the theme's BuildingSet.
	buildings := make([]BuildingSpec, 0, 3)
	for _, def := range []struct {
		label, id string
		x, z, rot float32
	}{
		{"main-hall", "bld-main-hall-lv1", mainX, mainZ, mainRot},
		{"lumber-camp", "bld-lumber-camp", lumberX, lumberZ, lumberRot},
		{"stockpile", "bld-stockpile-yard", stockX, stockZ, stockRot},
	} {
		asset, ok := bundle.Buildings.Find(def.id)
		if !ok || asset.ID == "" {
			continue
		}
		buildings = append(buildings, BuildingSpec{
			Label:     def.label,
			AssetID:   def.id,
			Asset:     asset,
			Transform: samplePlacement(def.x, 0, def.z, def.rot, 1),
		})
	}

	// One resident actor with the four canonical clips; fall back to the
	// built-in default model only if a custom bundle has no character provider.
	actorModel, ok := bundle.Characters.Find("resident-base")
	if !ok || actorModel == nil {
		actorModel = character.DefaultModel()
	}
	clips := make([]animation.ClipID, 0, len(actorModel.Clips))
	seenClip := map[animation.ClipID]bool{}
	for _, id := range character.ClipIDs() {
		if _, ok := actorModel.Clips[id]; ok {
			clips = append(clips, id)
			seenClip[id] = true
		}
	}
	extra := make([]animation.ClipID, 0)
	for id := range actorModel.Clips {
		if !seenClip[id] {
			extra = append(extra, id)
		}
	}
	sort.Slice(extra, func(i, j int) bool { return string(extra[i]) < string(extra[j]) })
	clips = append(clips, extra...)
	defaultClip := character.ClipIdle
	if _, ok := actorModel.Clips[defaultClip]; !ok && len(clips) > 0 {
		defaultClip = clips[0]
	}
	var attachments []ActorAttachment
	if axe, ok := bundle.Items.Find("item-axe-crude"); ok && axe != nil {
		attachments = append(attachments, ActorAttachment{
			ItemID: "item-axe-crude",
			Mount:  character.MountHandRTool,
			Mesh:   axe,
			// 右手系，列向量。世界变换 = 挂点矩阵 × Rz(-π/2) × Rx(π/2)。
			// 先把柄轴 +Y 转到手部 +Z，再绕此柄轴转 -90°，让刃向 +X
			// 变成手部 -Y（沿前臂），握心原点不动。斧面落在挥动的 YZ 平面。
			// 下劈时绕 +X 正转，刃向 = +X × 柄轴，正好是斧头相对握心
			// 的切向速度方向。只转 Rx 会让刃朝身体侧面，变成用斧面拍打。
			Local: animation.NewTransform(animation.V(0, 0, 0), animation.V(math.Pi/2, 0, -math.Pi/2), animation.V(1, 1, 1)),
		})
	}
	actors := []ActorSpec{{
		Label:       "resident",
		AssetID:     actorModel.ID,
		Model:       actorModel,
		DefaultClip: defaultClip,
		Clips:       clips,
		Attachments: attachments,
		Transform:   samplePlacement(actorX, 0, actorZ, actorRot, 1),
	}}

	return AnimatedScene{
		Static:    static,
		Actors:    actors,
		Buildings: buildings,
	}
}
