package app

import (
	"log"
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/app/hud"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/preview"
	"valleyhaven/internal/render"
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/ui"
)

// Asset Preview is an isolated title-screen viewer for the valley's vegetation
// assets. It deliberately shares no geometry with the live map except the
// natural prop meshes it displays: the in-game trees, shrubs and grass are
// shown on a preview meadow under the selected season's light and palette.
// Shuffle rearranges the specimens.

type previewCameraPreset struct {
	minDist, maxDist, focusY float32
	targetX, targetZ         float32
	dist, pitch, yaw         float32
	panX, panZ               float32
}

const (
	previewCategoryMixed     = "mixed"
	previewCategoryCottage   = "cottage"
	previewCategorySample    = "sample"
	previewCategoryResidents = "residents"
	previewCategoryItems     = "items"
	previewCategoryLivestock = "livestock"
	previewCategoryNodes     = "nodes"

	previewClipAuto    = "auto"
	previewClipIdle    = "idle"
	previewClipWalk    = "walk"
	previewClipCarry   = "carry-walk"
	previewClipChop    = "chop"
	previewClipStartle = "startle"
	previewClipRun     = "run"

	previewAnimBuild = "build"
	previewAnimDone  = "done"

	previewStateAuto     = preview.StateAuto
	previewStateFull     = "full"
	previewMotionInPlace = preview.MotionInPlace
	previewMotionMove    = preview.MotionMove
)

var previewCameras = map[string]previewCameraPreset{
	previewCategoryMixed: {
		minDist: 16, maxDist: 110, focusY: 2.7,
		targetX: 0, targetZ: 0, dist: 42, pitch: 0.64, yaw: 0,
		panX: 12, panZ: 8,
	},
	previewCategoryCottage: {
		minDist: 9, maxDist: 75, focusY: 1.5,
		targetX: 0, targetZ: 0, dist: 23, pitch: 0.62, yaw: 0,
		panX: 9, panZ: 7,
	},
	previewCategorySample: {
		minDist: 4, maxDist: 95, focusY: 1.1,
		targetX: 0, targetZ: -1.0, dist: 31, pitch: 0.50, yaw: 0.10,
		panX: 12, panZ: 9,
	},
	previewCategoryResidents: {
		minDist: 2.4, maxDist: 14, focusY: 0.95,
		targetX: 0, targetZ: 0, dist: 4.6, pitch: 0.38, yaw: 0.18,
		panX: 1.2, panZ: 1.2,
	},
	previewCategoryItems: {
		minDist: 2.4, maxDist: 14, focusY: 1.0,
		targetX: -0.18, targetZ: 0.87, dist: 5.2, pitch: 0.26, yaw: 1.24,
		panX: 1.2, panZ: 1.2,
	},
	previewCategoryLivestock: {
		minDist: 1.2, maxDist: 14, focusY: 0.72,
		targetX: 0, targetZ: 0.05, dist: 5.4, pitch: 0.30, yaw: 0.78,
		panX: 1.8, panZ: 1.5,
	},
	previewCategoryNodes: {
		minDist: 1.2, maxDist: 36, focusY: 0.55,
		targetX: 0, targetZ: 0, dist: 4.5, pitch: 0.34, yaw: 0.62,
		panX: 1.8, panZ: 1.8,
	},
}

func previewCameraPresetFor(category string) previewCameraPreset {
	if p, ok := previewCameras[category]; ok {
		return p
	}
	return previewCameras[previewCategoryMixed]
}

// livestockCameraPreset frames the selected species instead of using one
// fixed distance for a 1.65 m cow and a 0.44 m chicken. Camera limits and pan
// bounds stay shared for the category; full automatic bounding-box framing
// arrives with the preview runtime in 0.3.1 steps 13/14.
func livestockCameraPreset(assetID string) previewCameraPreset {
	p := previewCameras[previewCategoryLivestock]
	switch assetID {
	case "animal-sheep":
		p.focusY, p.targetZ, p.dist, p.pitch, p.yaw = .43, .02, 3.4, .30, .72
	case "animal-pig":
		p.focusY, p.targetZ, p.dist, p.pitch, p.yaw = .32, .02, 3.0, .30, .72
	case "animal-rooster":
		p.focusY, p.targetZ, p.dist, p.pitch, p.yaw = .255, -.025, 1.97, .26, .83
	case "animal-chicken":
		p.focusY, p.targetZ, p.dist, p.pitch, p.yaw = .20, .01, 1.75, .27, .68
	}
	return p
}

// nodesCameraPreset frames the selected node/stockpile/prey asset from its
// rest mesh extent. The bounds come from the state asset's parts plus an
// embedded prey actor; state selection never changes the framing. The result
// stays inside the shared camera min/max distance and pan limits.
func (a *valleyApp) nodesCameraPreset() previewCameraPreset {
	p := previewCameras[previewCategoryNodes]
	id := a.previewAssetValue()
	bundle := a.themeKit()
	width, height, depth := preview.NodeAssetExtent(bundle, id)
	// 鹿角会拉高单独取景的包围盒，令矮壮的野猪看起来反而更大。
	// 两者共享最大外廓，以相同视距、焦点高度和地面基线展示。兔子保留特写。
	if id == "resource-game-deer" || id == "resource-game-boar" {
		other := "resource-game-deer"
		if id == other {
			other = "resource-game-boar"
		}
		w, h, d := preview.NodeAssetExtent(bundle, other)
		width, height, depth = max(width, w), max(height, h), max(depth, d)
	}
	if width <= 0 && height <= 0 && depth <= 0 {
		return p
	}
	radius := max(width, depth) * .5
	extent := max(height, radius*1.45)
	// 2.6 puts the tallest/turn-most extent at about two-thirds of the
	// vertical field: tall stockpiles (tool rack) and tree crowns keep clear
	// of the title/preview bars while small ground patches still use the
	// closer minimum distance.
	dist := extent * 2.6
	if dist < 2.0 {
		dist = 2.0
	}
	if dist > 34 {
		dist = 34
	}
	p.focusY = max(.18, height*.5)
	p.dist = dist
	p.panX = min(12, max(1.2, radius*1.5))
	p.panZ = p.panX
	// The preview HUD card covers the left ~40% of a 16:9 viewport. Aim the
	// orbit target left of the asset along the camera's screen-right vector so
	// the asset sits around 66% of the width; tree crowns, wide bushes and the
	// tool rack then stay clear of the card. Narrower windows see a smaller
	// visible width, which only increases the rightward margin in screen
	// terms. Clamp to the preset's own pan bounds.
	const previewAspect = 16.0 / 9.0
	visibleW := 2 * dist * float32(math.Tan(float64(camera.FOV)/2)) * previewAspect
	shift := visibleW * .16
	rightX := float32(math.Cos(float64(p.yaw)))
	rightZ := -float32(math.Sin(float64(p.yaw)))
	if rightX > 0.001 {
		shift = min(shift, p.panX/rightX)
	}
	if rightZ < -0.001 {
		shift = min(shift, p.panZ/(-rightZ))
	}
	p.targetX = -rightX * shift
	p.targetZ = -rightZ * shift
	return p
}

// previewCameraPreset returns the active framing for the current category.
func (a *valleyApp) previewCameraPreset() previewCameraPreset {
	switch a.previewCategoryValue() {
	case previewCategoryLivestock:
		return livestockCameraPreset(a.previewAssetValue())
	case previewCategoryNodes:
		return a.nodesCameraPreset()
	default:
		return previewCameraPresetFor(a.previewCategoryValue())
	}
}

func (a *valleyApp) previewActive() bool {
	return a.previewOpen != nil && a.previewOpen.GetUntracked() && a.titleOpen != nil && a.titleOpen.GetUntracked()
}

func (a *valleyApp) previewCategoryValue() string {
	if a.previewCategory != nil {
		if c := a.previewCategory.GetUntracked(); c != "" {
			return c
		}
	}
	return previewCategoryMixed
}

func (a *valleyApp) previewSeasonValue() int {
	if a.previewSeason != nil {
		if s := a.previewSeason.GetUntracked(); s != 0 {
			return s
		}
	}
	return mapgen.SeasonSpring
}

// previewResidentIDs lists the resident variants exposed by the active theme
// bundle, falling back to the built-in 0.3.1 catalog.
func (a *valleyApp) previewResidentIDs() []string {
	b := a.themeKit()
	ids := make([]string, 0, 20)
	for _, id := range b.Characters.IDs {
		if m, ok := b.Characters.Find(id); ok && m != nil && m.PreviewGroup == "residents" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		for _, m := range character.ResidentVariants() {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

// previewLivestockIDs lists the livestock rigs exposed by the active theme
// bundle, falling back to the built-in 0.3.1 catalog.
func (a *valleyApp) previewLivestockIDs() []string {
	b := a.themeKit()
	ids := make([]string, 0, 4)
	for _, id := range b.Characters.IDs {
		if m, ok := b.Characters.Find(id); ok && m != nil && m.PreviewGroup == "livestock" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		for _, m := range character.Livestock() {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

func (a *valleyApp) previewResidentModel(id string) *character.Model {
	b := a.themeKit()
	if m, ok := b.Characters.Find(id); ok && m != nil {
		return m
	}
	for _, m := range character.ResidentVariants() {
		if m.ID == id {
			return m
		}
	}
	return nil
}

// previewItemAssetIDs lists the 24 tools and 29 items exposed by the active
// theme's Items provider in frozen preview order.
func (a *valleyApp) previewItemAssetIDs() []string {
	return preview.ItemAssetIDs(a.themeKit())
}

// previewNodeGroupValue returns the selected nodes-category group
// (resources or stockpiles), defaulting to resources.
func (a *valleyApp) previewNodeGroupValue() string {
	if a.previewNodeGroup != nil {
		switch v := a.previewNodeGroup.GetUntracked(); v {
		case preview.NodeGroupResources, preview.NodeGroupStockpiles:
			return v
		}
	}
	return preview.NodeGroupResources
}

// previewNodeAssetValue resolves the selected resource node, prey habitat or
// stockpile metadata from the active theme.
func (a *valleyApp) previewNodeAssetValue() (kit.StateAsset, bool) {
	id := a.previewAssetValue()
	if id == "" {
		return kit.StateAsset{}, false
	}
	return preview.NodeAsset(a.themeKit(), id)
}

// previewNodeStates returns the explicit state choices for the selected
// node/stockpile in anchors order. Stockpiles append the add/remove transition
// steps; "auto" is offered separately by the Auto button.
func (a *valleyApp) previewNodeStates(asset kit.StateAsset) []string {
	out := make([]string, 0, len(asset.Anchors)+2)
	seen := make(map[string]bool, len(asset.Anchors)+2)
	for _, an := range asset.Anchors {
		if an.State != "" && !seen[an.State] {
			out = append(out, an.State)
			seen[an.State] = true
		}
	}
	if asset.PreviewGroup == preview.NodeGroupStockpiles {
		for _, state := range []string{"add", "remove"} {
			if _, ok := asset.Duration(state); ok && !seen[state] {
				out = append(out, state)
				seen[state] = true
			}
		}
	}
	return out
}

// previewStateValue resolves the node/stockpile state selected in the panel.
// An empty selection starts playback. Unknown states fall back to full. Auto is
// preserved as the auto-cycle request.
func (a *valleyApp) previewStateValue() string {
	asset, ok := a.previewNodeAssetValue()
	allowed := []string(nil)
	if ok {
		allowed = a.previewNodeStates(asset)
	}
	if a.previewNodeState != nil {
		// Prey play their actor clips at full population. Other nodes and
		// piles need the timeline running, even if they have no idle track.
		if v := a.previewNodeState.GetUntracked(); v == "" && ok && asset.Actor == nil && a.previewCategoryValue() == previewCategoryNodes {
			return previewStateAuto
		} else if v == previewStateAuto {
			return v
		} else if v != "" {
			for _, state := range allowed {
				if state == v {
					return v
				}
			}
		}
	}
	if len(allowed) == 0 {
		return previewStateFull
	}
	for _, state := range allowed {
		if state == previewStateFull {
			return previewStateFull
		}
	}
	return allowed[0]
}

// previewNodeCurrentStateValue returns the state name shown in the panel.
// Explicit selections use their own name; Auto resolves the nearest anchor to
// the currently sampled state progress so the label follows the loop.
func (a *valleyApp) previewNodeCurrentStateValue() string {
	state := a.previewStateValue()
	if state != previewStateAuto {
		return state
	}
	asset, ok := a.previewNodeAssetValue()
	if !ok {
		return previewStateFull
	}
	progress := preview.StateProgress(asset, previewStateAuto, a.previewSeconds())
	best := previewStateFull
	bestDiff := float32(2)
	for _, anchor := range asset.Anchors {
		diff := anchor.Progress - progress
		if diff < 0 {
			diff = -diff
		}
		if diff < bestDiff {
			bestDiff = diff
			best = anchor.State
		}
	}
	return best
}

// previewStateLabelKey maps a state value to its localized label key.
func previewStateLabelKey(state string) string {
	switch state {
	case previewStateAuto:
		return "preview.state.auto"
	case "grow", "full", "depleted", "regrow", "empty", "half", "add", "remove":
		return "preview.state." + state
	default:
		return "preview.state.full"
	}
}

// previewMotionValue returns the in-place/move selection for moving clips.
func (a *valleyApp) previewMotionValue() string {
	if a.previewMotion != nil && a.previewMotion.GetUntracked() == previewMotionMove {
		return previewMotionMove
	}
	return previewMotionInPlace
}

// previewActionModel resolves the character/livestock/prey actor model that
// owns the action row for the current category. Other categories have none.
func (a *valleyApp) previewActionModel() *character.Model {
	if a.previewCategoryValue() == previewCategoryNodes {
		if asset, ok := a.previewNodeAssetValue(); ok && asset.Actor != nil {
			return asset.Actor.Model
		}
		return nil
	}
	return a.previewResidentModel(a.previewAssetValue())
}

// previewMotionApplies reports whether the in-place/move switch is relevant
// for the current selection: the selected action is a moving loop, or Auto is
// active and the action list contains one. Nodes show it only for a visible
// prey actor in the full state.
func (a *valleyApp) previewMotionApplies() bool {
	switch a.previewCategoryValue() {
	case previewCategoryResidents, previewCategoryLivestock:
	case previewCategoryNodes:
		asset, ok := a.previewNodeAssetValue()
		if !ok || asset.Actor == nil || a.previewStateValue() != previewStateFull {
			return false
		}
	default:
		return false
	}
	model := a.previewActionModel()
	if model == nil {
		return false
	}
	selected := a.previewResidentActionValue()
	if selected != previewClipAuto {
		clip, ok := model.Clips[animation.ClipID(selected)]
		return ok && clip.Loop && clip.RootSpeed > 0
	}
	for _, id := range a.previewResidentActions() {
		if clip, ok := model.Clips[id]; ok && clip.Loop && clip.RootSpeed > 0 {
			return true
		}
	}
	return false
}

// previewNodeActionVisible reports whether the embedded prey actor's
// idle/startle/run switch is shown: only when the habitat is in its full state.
func (a *valleyApp) previewNodeActionVisible() bool {
	asset, ok := a.previewNodeAssetValue()
	return ok && asset.Actor != nil && a.previewStateValue() == previewStateFull
}

// previewAssetIDs returns the selectable assets for the current preview
// category. sample/mixed/cottage have no asset stepper and return none.
func (a *valleyApp) previewAssetIDs() []string {
	switch a.previewCategoryValue() {
	case previewCategoryResidents:
		return a.previewResidentIDs()
	case previewCategoryItems:
		return a.previewItemAssetIDs()
	case previewCategoryLivestock:
		return a.previewLivestockIDs()
	case previewCategoryNodes:
		return preview.NodeAssetIDs(a.themeKit(), a.previewNodeGroupValue())
	default:
		return nil
	}
}

func (a *valleyApp) previewAssetValue() string {
	ids := a.previewAssetIDs()
	if len(ids) == 0 {
		return ""
	}
	if a.previewAsset != nil {
		if v := a.previewAsset.GetUntracked(); v != "" {
			for _, id := range ids {
				if id == v {
					return v
				}
			}
		}
	}
	return ids[0]
}

func (a *valleyApp) previewResidentActionValue() string {
	if a.previewResidentAction != nil {
		if v := a.previewResidentAction.GetUntracked(); v != "" {
			return v
		}
	}
	return previewClipAuto
}

func (a *valleyApp) previewPausedValue() bool {
	return a.previewPaused != nil && a.previewPaused.GetUntracked()
}

// previewItemAssetValue resolves the current items-preview asset metadata.
func (a *valleyApp) previewItemAssetValue() (kit.ItemAsset, bool) {
	id := a.previewAssetValue()
	if id == "" {
		return kit.ItemAsset{}, false
	}
	asset, ok := a.themeKit().Items.Asset(id)
	if !ok || asset.PreviewGroup != "items" {
		return kit.ItemAsset{}, false
	}
	return asset, true
}

// previewItemMountRawValue is the category-local hand/back selection. An
// empty value means "use the asset's default mount".
func (a *valleyApp) previewItemMountRawValue() string {
	if a.previewMount != nil {
		return a.previewMount.GetUntracked()
	}
	return ""
}

// previewItemMountValue resolves the effective hand/back mode, falling back
// to the asset's default mount for an unknown or unavailable selection.
func (a *valleyApp) previewItemMountValue() string {
	asset, ok := a.previewItemAssetValue()
	if !ok {
		return ""
	}
	mount, ok := preview.ItemMountFor(asset, a.previewItemMountRawValue())
	if !ok {
		return ""
	}
	return preview.ItemMountMode(mount.Mount)
}

// previewItemMount resolves the actual character mount binding selected for
// the current item (right or left hand, or the back carry point).
func (a *valleyApp) previewItemMount() (kit.ItemMount, bool) {
	asset, ok := a.previewItemAssetValue()
	if !ok {
		return kit.ItemMount{}, false
	}
	return preview.ItemMountFor(asset, a.previewItemMountRawValue())
}

// previewItemClipValue is the clip the renderer's one-clip auto list loops:
// the tool use clip, an item's hand-held use clip, or idle.
func (a *valleyApp) previewItemClipValue() string {
	asset, ok := a.previewItemAssetValue()
	if !ok {
		return string(character.ClipIdle)
	}
	mount, ok := a.previewItemMount()
	if !ok {
		return string(character.ClipIdle)
	}
	return string(preview.ItemClipFor(asset, mount))
}

// previewItemHasMountChoice reports whether the selected asset offers both a
// hand and a back mount, which is when the items preview shows the switch.
func (a *valleyApp) previewItemHasMountChoice() bool {
	asset, ok := a.previewItemAssetValue()
	return ok && preview.ItemHasMountChoice(asset)
}

// previewItemActionLabelKey is the current action name for the items
// preview. Tools and hand-held food/herb/flour show their use action; items
// without a dedicated action (or carried on the back) show their mount name.
func (a *valleyApp) previewItemActionLabelKey() string {
	asset, ok := a.previewItemAssetValue()
	if !ok {
		return "preview.action.idle"
	}
	if mount, ok := a.previewItemMount(); ok && asset.UseClip != "" && mount.Mount != character.MountBackCarry &&
		preview.ItemClipFor(asset, mount) == asset.UseClip {
		return previewClipLabelKey(string(asset.UseClip))
	}
	if a.previewItemMountValue() == preview.ItemMountBack {
		return "preview.mount.back"
	}
	return "preview.mount.hand"
}

// setPreviewItemMount selects hand or back for items that support both. An
// unavailable mode falls back to the asset's default (empty selection).
func (a *valleyApp) setPreviewItemMount(mode string) {
	if a.previewMount == nil {
		return
	}
	raw := ""
	if asset, ok := a.previewItemAssetValue(); ok && mode != "" {
		if mount, ok := preview.ItemMountFor(asset, mode); ok && preview.ItemMountMode(mount.Mount) == mode {
			raw = mode
		}
	}
	if a.previewMount.GetUntracked() != raw {
		a.previewMount.Set(raw)
	}
	a.resetPreviewClock()
	log.Printf("item preview mount: %s", a.previewItemMountValue())
}

// jumpPreviewItemGroup selects the first asset of the tools or items group.
// The frozen list order stays tools-then-items; this only provides a direct
// shortcut so the 29 ordinary items do not require 24 Next presses to reach.
func (a *valleyApp) jumpPreviewItemGroup(group string) {
	if group != preview.ItemKindTools && group != preview.ItemKindItems {
		return
	}
	for _, id := range a.previewItemAssetIDs() {
		if preview.ItemAssetKind(id) != group {
			continue
		}
		if a.previewAsset != nil {
			a.previewAsset.Set(id)
		}
		if a.previewMount != nil && a.previewMount.GetUntracked() != "" {
			a.previewMount.Set("")
		}
		a.resetPreviewClock()
		log.Printf("preview item group: %s", group)
		return
	}
}

// previewPauseApplies reports whether the current category exposes the
// auto/pause controls (residents, items and livestock).
func (a *valleyApp) previewPauseApplies() bool {
	c := a.previewCategoryValue()
	return c == previewCategoryResidents || c == previewCategoryItems || c == previewCategoryLivestock || c == previewCategoryNodes
}

func (a *valleyApp) previewResidentActions() []animation.ClipID {
	m := a.previewActionModel()
	if m == nil {
		return nil
	}
	out := make([]animation.ClipID, 0, len(m.ClipOrder))
	seen := make(map[animation.ClipID]bool, len(m.ClipOrder))
	for _, id := range m.ClipOrder {
		if _, ok := m.Clips[id]; ok && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	if len(out) == 0 {
		for _, id := range character.ResidentClipIDs() {
			if _, ok := m.Clips[id]; ok {
				out = append(out, id)
			}
		}
	}
	return out
}

func (a *valleyApp) previewResidentCurrentClip() string {
	action := a.previewResidentActionValue()
	if action != previewClipAuto {
		return action
	}
	m := a.previewActionModel()
	if m != nil {
		if clip, _ := character.AutoClipAt(m, a.previewSeconds()); clip != "" {
			return string(clip)
		}
	}
	return string(character.ClipIdle)
}

func (a *valleyApp) resetPreviewClock() {
	if a.previewPaused != nil && a.previewPaused.GetUntracked() {
		a.previewPaused.Set(false)
	}
	a.previewPauseStarted = 0
	a.previewClockStart = a.elapsed
}

func (a *valleyApp) resetPreviewAssetSelection() {
	if a.previewAsset != nil && a.previewAsset.GetUntracked() != "" {
		a.previewAsset.Set("")
	}
	if a.previewMount != nil && a.previewMount.GetUntracked() != "" {
		a.previewMount.Set("")
	}
	if a.previewResidentAction != nil && a.previewResidentAction.GetUntracked() != previewClipAuto {
		a.previewResidentAction.Set(previewClipAuto)
	}
	if a.previewNodeGroup != nil && a.previewNodeGroup.GetUntracked() != preview.NodeGroupResources {
		a.previewNodeGroup.Set(preview.NodeGroupResources)
	}
	if a.previewNodeState != nil && a.previewNodeState.GetUntracked() != "" {
		a.previewNodeState.Set("")
	}
	if a.previewMotion != nil && a.previewMotion.GetUntracked() != preview.MotionInPlace {
		a.previewMotion.Set(preview.MotionInPlace)
	}
	if a.previewPaused != nil && a.previewPaused.GetUntracked() {
		a.previewPaused.Set(false)
	}
	a.previewPauseStarted = 0
}

func (a *valleyApp) stepPreviewAsset(delta int) {
	ids := a.previewAssetIDs()
	if len(ids) == 0 {
		return
	}
	cur := a.previewAssetValue()
	index := -1
	for i, id := range ids {
		if id == cur {
			index = i
			break
		}
	}
	if index < 0 {
		index = 0
	}
	next := (index + delta) % len(ids)
	if next < 0 {
		next += len(ids)
	}
	if a.previewAsset != nil {
		a.previewAsset.Set(ids[next])
	}
	// A new asset starts from its default mount; the hand/back choice is
	// per-asset rather than sticky across the list.
	if a.previewCategoryValue() == previewCategoryItems && a.previewMount != nil && a.previewMount.GetUntracked() != "" {
		a.previewMount.Set("")
	}
	if a.previewCategoryValue() == previewCategoryNodes {
		if a.previewNodeState != nil && a.previewNodeState.GetUntracked() != "" {
			a.previewNodeState.Set("")
		}
		if a.previewResidentAction != nil && a.previewResidentAction.GetUntracked() != previewClipAuto {
			a.previewResidentAction.Set(previewClipAuto)
		}
		if a.previewMotion != nil && a.previewMotion.GetUntracked() != preview.MotionInPlace {
			a.previewMotion.Set(preview.MotionInPlace)
		}
	}
	a.resetPreviewCamera()
	// A category may share action IDs across some assets only (livestock:
	// graze for cow/sheep/pig, peck for chicken). If the selected action is
	// not available on the new asset, return to auto instead of showing a
	// label the renderer will silently replace with idle.
	if a.previewResidentAction != nil {
		cur := a.previewResidentAction.GetUntracked()
		if cur != "" && cur != previewClipAuto {
			available := false
			for _, id := range a.previewResidentActions() {
				if string(id) == cur {
					available = true
					break
				}
			}
			if !available {
				a.previewResidentAction.Set(previewClipAuto)
			}
		}
	}
	a.resetPreviewClock()
	log.Printf("preview asset: %s", ids[next])
}

func (a *valleyApp) setPreviewResidentAction(action string) {
	valid := action == previewClipAuto
	if !valid {
		for _, id := range a.previewResidentActions() {
			if string(id) == action {
				valid = true
				break
			}
		}
	}
	if !valid {
		action = previewClipAuto
	}
	if a.previewResidentAction != nil {
		a.previewResidentAction.Set(action)
	}
	a.resetPreviewClock()
	log.Printf("resident preview action: %s", action)
}

func (a *valleyApp) stepPreviewResidentAction(delta int) {
	actions := a.previewResidentActions()
	if len(actions) == 0 {
		return
	}
	cur := a.previewResidentActionValue()
	index := -1
	for i, id := range actions {
		if string(id) == cur {
			index = i
			break
		}
	}
	if index < 0 {
		if delta >= 0 {
			index = -1
		} else {
			index = 0
		}
	}
	next := (index + delta) % len(actions)
	if next < 0 {
		next += len(actions)
	}
	a.setPreviewResidentAction(string(actions[next]))
}

// setPreviewNodeGroup switches between the resources and stockpiles groups.
// A different group resets to its first asset (empty selection), the default
// full state, automatic action and in-place motion, and recomputes framing.
func (a *valleyApp) setPreviewNodeGroup(group string) {
	if group != preview.NodeGroupResources && group != preview.NodeGroupStockpiles {
		return
	}
	if a.previewNodeGroupValue() == group {
		return
	}
	if a.previewNodeGroup != nil {
		a.previewNodeGroup.Set(group)
	}
	if a.previewAsset != nil && a.previewAsset.GetUntracked() != "" {
		a.previewAsset.Set("")
	}
	if a.previewNodeState != nil && a.previewNodeState.GetUntracked() != "" {
		a.previewNodeState.Set("")
	}
	if a.previewResidentAction != nil && a.previewResidentAction.GetUntracked() != previewClipAuto {
		a.previewResidentAction.Set(previewClipAuto)
	}
	if a.previewMotion != nil && a.previewMotion.GetUntracked() != preview.MotionInPlace {
		a.previewMotion.Set(preview.MotionInPlace)
	}
	a.resetPreviewClock()
	a.resetPreviewCamera()
	log.Printf("preview node group: %s", group)
}

// setPreviewState selects an explicit node/stockpile state or auto cycling.
// Unknown or unavailable states fall back to full. The preview clock restarts
// so the chosen state/transition begins deterministically.
func (a *valleyApp) setPreviewState(state string) {
	valid := state == previewStateAuto
	if asset, ok := a.previewNodeAssetValue(); ok {
		for _, allowed := range a.previewNodeStates(asset) {
			if allowed == state {
				valid = true
				break
			}
		}
	}
	if !valid {
		state = previewStateFull
	}
	if a.previewNodeState != nil {
		a.previewNodeState.Set(state)
	}
	a.resetPreviewClock()
	log.Printf("preview node state: %s", state)
}

// stepPreviewState cycles through the explicit states of the selected asset
// (anchors plus stockpile add/remove steps). Auto is selected by its button.
func (a *valleyApp) stepPreviewState(delta int) {
	asset, ok := a.previewNodeAssetValue()
	if !ok {
		return
	}
	states := a.previewNodeStates(asset)
	if len(states) == 0 {
		return
	}
	cur := a.previewStateValue()
	index := -1
	for i, state := range states {
		if state == cur {
			index = i
			break
		}
	}
	if index < 0 {
		if delta >= 0 {
			index = -1
		} else {
			index = 0
		}
	}
	next := (index + delta) % len(states)
	if next < 0 {
		next += len(states)
	}
	a.setPreviewState(states[next])
}

// setPreviewMotion selects in-place or closed-path movement for actors whose
// selected clip is a registered moving loop.
func (a *valleyApp) setPreviewMotion(mode string) {
	if mode != previewMotionMove {
		mode = previewMotionInPlace
	}
	if a.previewMotion != nil {
		a.previewMotion.Set(mode)
	}
	log.Printf("preview motion: %s", mode)
}

func (a *valleyApp) togglePreviewPause() {
	if a.previewPaused == nil {
		return
	}
	if a.previewPaused.GetUntracked() {
		if d := a.elapsed - a.previewPauseStarted; d > 0 {
			a.previewClockStart += d
		}
		a.previewPauseStarted = 0
		a.previewPaused.Set(false)
		log.Printf("preview resumed")
		return
	}
	a.previewPauseStarted = a.elapsed
	a.previewPaused.Set(true)
	log.Printf("preview paused")
}

func (a *valleyApp) resetPreviewCamera() {
	if a.previewCam == nil {
		a.previewCam = camera.NewCamera()
	}
	p := a.previewCameraPreset()
	c := a.previewCam
	c.SetOrbitLimits(p.minDist, p.maxDist, p.focusY)
	c.TargetX, c.TargetZ = p.targetX, p.targetZ
	c.Dist = p.dist
	c.Yaw = p.yaw
	c.Pitch = p.pitch
	a.clampPreviewCamera()
}

func (a *valleyApp) clampPreviewCamera() {
	c := a.previewCam
	if c == nil {
		return
	}
	p := a.previewCameraPreset()
	c.TargetX = max(-p.panX, min(p.panX, c.TargetX))
	c.TargetZ = max(-p.panZ, min(p.panZ, c.TargetZ))
	c.Clamp()
}

func (a *valleyApp) setPreviewCategory(category string) {
	switch category {
	case previewCategoryMixed, previewCategoryCottage, previewCategorySample, previewCategoryResidents, previewCategoryItems, previewCategoryLivestock, previewCategoryNodes:
	default:
		category = previewCategoryMixed
	}
	if a.previewCategory != nil {
		a.previewCategory.Set(category)
	}
	a.resetPreviewAnimation()
	a.resetPreviewAssetSelection()
	a.previewClockStart = a.elapsed
	a.resetPreviewCamera()
	a.dragging = false
	a.pinchScale = 0
	// The preview HUD stays mounted under the pointer across category
	// switches. Keep its hover flag: NSGo only fires OnMouseEnter when the
	// pointer re-enters the card, so clearing it here would let the next
	// click inside the same card start a camera drag.
}

func (a *valleyApp) previewClipValue() string {
	if a.previewClip != nil {
		if v := a.previewClip.GetUntracked(); v != "" {
			return v
		}
	}
	return previewClipAuto
}

func (a *valleyApp) previewBuildingModeValue() string {
	if a.previewBuildingMode != nil {
		if v := a.previewBuildingMode.GetUntracked(); v != "" {
			return v
		}
	}
	return previewAnimBuild
}

func (a *valleyApp) resetPreviewAnimation() {
	if a.previewClip != nil && a.previewClip.GetUntracked() != previewClipAuto {
		a.previewClip.Set(previewClipAuto)
	}
	if a.previewBuildingMode != nil && a.previewBuildingMode.GetUntracked() != previewAnimBuild {
		a.previewBuildingMode.Set(previewAnimBuild)
	}
}

func (a *valleyApp) setPreviewClip(clip string) {
	switch clip {
	case previewClipAuto, previewClipIdle, previewClipWalk, previewClipCarry, previewClipChop:
	default:
		clip = previewClipAuto
	}
	if a.previewClip != nil {
		a.previewClip.Set(clip)
	}
	log.Printf("asset preview clip: %s", clip)
}

func (a *valleyApp) setPreviewBuildingMode(mode string) {
	switch mode {
	case previewAnimBuild, previewAnimDone:
	default:
		mode = previewAnimBuild
	}
	if a.previewBuildingMode != nil {
		a.previewBuildingMode.Set(mode)
	}
	log.Printf("asset preview building: %s", mode)
}

// previewAnimState converts the app's preview button state into the renderer's
// dynamic preview animation input. Pause is not exposed by the 0.3.0 panel.
func (a *valleyApp) previewAnimState() render.PreviewAnimState {
	state := render.PreviewAnimState{
		Clip:          a.previewClipValue(),
		UseSampleTime: true,
		SampleTime:    a.previewSeconds(),
		BuildingMode:  a.previewBuildingModeValue(),
	}
	if a.previewCategoryValue() == previewCategoryResidents {
		state.Clip = a.previewResidentActionValue()
		state.Asset = a.previewAssetValue()
		state.Paused = a.previewPausedValue()
		state.Motion = a.previewMotionValue()
	}
	if a.previewCategoryValue() == previewCategoryItems {
		// The items preview always auto-plays the single resolved use/display
		// clip (including once clips such as hunt-bow), so the renderer loops
		// the item scene's one-clip actor list.
		state.Clip = previewClipAuto
		state.Asset = a.previewAssetValue()
		state.Mount = a.previewItemMountValue()
		state.Paused = a.previewPausedValue()
	}
	if a.previewCategoryValue() == previewCategoryLivestock {
		state.Clip = a.previewResidentActionValue()
		state.Asset = a.previewAssetValue()
		state.Paused = a.previewPausedValue()
		state.Motion = a.previewMotionValue()
	}
	if a.previewCategoryValue() == previewCategoryNodes {
		state.Asset = a.previewAssetValue()
		state.Paused = a.previewPausedValue()
		state.State = a.previewStateValue()
		state.Motion = a.previewMotionValue()
		state.Clip = previewClipAuto
		if asset, ok := a.previewNodeAssetValue(); ok && asset.Actor != nil {
			state.Clip = a.previewResidentActionValue()
		}
	}
	return state
}

// previewSeconds is the shared UI and renderer preview animation
// clock: it starts at 0 whenever the preview cache key resets (open, shuffle,
// category or season switch) and advances with elapsed.
func (a *valleyApp) previewSeconds() float32 {
	end := a.elapsed
	if a.previewPauseApplies() && a.previewPausedValue() {
		end = a.previewPauseStarted
	}
	d := end - a.previewClockStart
	if d < 0 {
		d = 0
	}
	return float32(d.Seconds())
}

// previewCurrentClipValue returns the clip actually being sampled for the
// resident. In auto mode it resolves the current cycle clip so the panel can
// display the real action name while the Auto button stays highlighted.
func (a *valleyApp) previewCurrentClipValue() string {
	clip := a.previewClipValue()
	if clip != previewClipAuto {
		return clip
	}
	if id, _ := character.DefaultAutoClipAt(a.previewSeconds()); id != "" {
		return string(id)
	}
	return previewClipIdle
}

func previewClipLabelKey(clip string) string {
	switch clip {
	case previewClipIdle:
		return "preview.action.idle"
	case previewClipWalk:
		return "preview.action.walk"
	case previewClipCarry:
		return "preview.action.carry"
	case previewClipChop:
		return "preview.action.chop"
	case previewClipAuto, "":
		return "preview.action.auto"
	}
	if info, ok := character.ActionInfoFor(animation.ClipID(clip)); ok {
		return info.NameKey
	}
	// 0.3.1 livestock clips (graze/peck/startle/rest) share the
	// preview.action.<clip> name convention but are not resident actions.
	switch animation.ClipID(clip) {
	case character.ClipGraze, character.ClipPeck, character.ClipStartle, character.ClipRest, character.ClipRun:
		return "preview.action." + clip
	}
	return "preview.action.auto"
}

func previewBuildingLabelKey(mode string) string {
	if mode == previewAnimDone {
		return "preview.building.done"
	}
	return "preview.building.build"
}

func (a *valleyApp) openAssetsPreview() {
	if a.previewOpen == nil || a.titleOpen == nil || !a.titleOpen.GetUntracked() {
		return
	}
	a.Hud.ClearUIHover()
	a.dragging = false
	a.pinchScale = 0
	if a.previewSeed == 0 {
		a.previewSeed = 1
	}
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	a.resetPreviewAnimation()
	a.resetPreviewAssetSelection()
	a.previewClockStart = a.elapsed
	a.resetPreviewCamera()
	a.previewOpen.Set(true)
	log.Printf("asset preview opened: category=%s seed=%d season=%d", a.previewCategoryValue(), a.previewSeed, a.previewSeasonValue())
}

func (a *valleyApp) closeAssetsPreview() {
	if a.previewOpen == nil {
		return
	}
	if a.previewOpen.GetUntracked() {
		log.Printf("asset preview closed")
	}
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	a.previewOpen.Set(false)
	a.resetPreviewAnimation()
	a.resetPreviewAssetSelection()
	a.dragging = false
	a.pinchScale = 0
	a.Hud.ClearUIHover()
}

func (a *valleyApp) randomizePreview() {
	a.previewSeed++
	if a.previewSeed == 0 {
		a.previewSeed = 1
	}
	// Shuffle changes the preview cache key (seed), resetting the renderer's
	// animation clock and our matching UI clock. Resident selections stay.
	a.resetPreviewClock()
	log.Printf("asset preview shuffled: category=%s seed=%d", a.previewCategoryValue(), a.previewSeed)
}

func (a *valleyApp) togglePreviewSeasonPanel() {
	if a.previewSeasonOpen == nil {
		return
	}
	a.previewSeasonOpen.Update(func(open bool) bool { return !open })
}

func (a *valleyApp) setPreviewSeason(season int) {
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	if a.previewSeason != nil {
		a.previewSeason.Set(season)
	}
	// Season changes the preview cache key (fresh renderer animation clock);
	// reset manual sample action/building selections, but keep the resident
	// variant/action selection as the season picker is presentation-only.
	a.resetPreviewAnimation()
	a.resetPreviewClock()
	log.Printf("asset preview season: %d", season)
}

func (a *valleyApp) openPreviewSettings() {
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	a.Settings.OpenSettings()
}

func (a *valleyApp) previewSeasonOption() hud.SeasonOption {
	current := a.previewSeasonValue()
	for _, s := range hud.SeasonOptions() {
		if s.Value == current {
			return s
		}
	}
	return hud.SeasonOptions()[0]
}

func (a *valleyApp) assetsPreviewView() core.Node {
	return core.Show{
		When: func() bool {
			// Read tracked signals here so the overlay mounts/unmounts when the
			// title preview opens, closes, or the title screen disappears.
			return a.previewOpen != nil && a.previewOpen.Get() &&
				a.titleOpen != nil && a.titleOpen.Get()
		},
		Then: func(cx *core.Scope) core.Node {
			cx.Cleanup(func() {
				delete(a.uiHover, "preview-hud")
				delete(a.uiHover, "preview-top-bar")
				delete(a.uiHover, "preview-season-panel")
			})
			winW := float32(cx.Env().Window().Width)
			winH := float32(cx.Env().Window().Height)
			scale := min(float32(1.5), winW/1280, winH/720)
			if scale < 0.5 {
				scale = 0.5
			}
			pt := func(v float32) core.Points { return core.Points(v * scale) }
			sz := pt
			localized := func(key string) string {
				if a.locale != nil {
					_ = a.locale.Get()
				}
				return a.t(key)
			}

			// ---- top bar (mirrors the in-game HUD title bar) -------------
			insets := desktop.TitleBar(cx)
			left, right := insets.Left, insets.Right
			macWindow := cx.Env().OS() == core.OSMacOS && !desktop.FullScreen(cx) && !cx.Env().Simulated()
			if macWindow && left == 0 {
				left = 78
			}
			barH := max(hud.TitleBarHeight, insets.Top)
			availW := winW - float32(left) - float32(right)
			topSt := core.Style{
				Position:     core.Absolute,
				Top:          core.Pt(0),
				Left:         core.Pt(0),
				Right:        core.Pt(0),
				Height:       core.Pt(barH),
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          10,
				Padding:      core.Edges{Left: left + 14, Right: right + 14},
				Background:   core.RGB(ui.Pine),
				ShadowColor:  core.RGBA(0x16261a, 0.30),
				ShadowRadius: 7,
				ShadowOffset: core.Point{Y: 3},
			}
			brandSt := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 9, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
			logo := core.View{
				TestID:        "brand-logo",
				PointerEvents: core.PointerEventsNone,
				Style:         core.Style{Width: core.Pt(35), Height: core.Pt(35)},
				Children:      []core.Node{ui.Valley.Icon(35)},
			}
			title := core.Text{
				TestID:        "preview-title",
				ContentFunc:   func() string { return localized("preview.title") },
				MaxLines:      1,
				EllipsizeMode: core.EllipsizeTail,
				Style: core.Style{
					Color:      core.RGB(ui.PaperLight),
					FontSize:   16,
					FontWeight: core.FontWeightMedium,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
				},
			}
			barButton := func(id, key string, press func(), children ...core.Node) core.Node {
				st := core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            7,
					Height:         core.Pt(32),
					MinWidth:       core.Pt(32),
					Padding:        core.Symmetric(0, 7),
					CornerRadius:   9,
					Hover:          &core.Style{Background: core.RGB(ui.PineLight)},
					Active:         &core.Style{Opacity: core.Alpha(0.75)},
				}
				return base.Button{
					TestID:    id,
					LabelFunc: func() string { return localized(key) },
					OnPress:   func(core.PressEvent) { press() },
					Style:     st,
					Children:  children,
				}
			}
			showSeasonName := availW >= 520
			seasonTrigger := core.Dynamic(func(*core.Scope) core.Node {
				if a.previewSeason != nil {
					_ = a.previewSeason.Get()
				}
				opt := a.previewSeasonOption()
				children := []core.Node{opt.Icon.Icon(23)}
				if showSeasonName {
					children = append(children, core.Text{
						TestID:      "preview-season-label",
						ContentFunc: func() string { return localized(opt.Key) },
						Style: core.Style{
							Color:      core.RGB(ui.PaperLight),
							FontSize:   13,
							FontWeight: core.FontWeightMedium,
						},
					})
				}
				children = append(children, ui.Down.Icon(11))
				return barButton("choose-season", "label.season", func() { a.togglePreviewSeasonPanel() }, children...)
			})
			settingsBtn := barButton("open-settings", "settings", func() { a.openPreviewSettings() }, ui.Gear.Icon(21))
			topBar := ui.HoverCard("preview-top-bar", a.Hud.OnHover, topSt,
				core.View{TestID: "brand", Style: brandSt, Children: []core.Node{logo, title}},
				core.View{Style: core.Style{FlexGrow: 1}},
				core.View{
					TestID:   "preview-actions",
					Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
					Children: []core.Node{seasonTrigger, settingsBtn},
				},
				core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Height: core.Pt(2), Background: core.RGB(ui.Brass)}},
			)
			topBar.Desktop = core.DesktopViewProps{WindowDrag: core.WindowDragOn}

			// ---- left tool card: what to view + controls -----------------
			back := base.Button{
				TestID:    "preview-back",
				LabelFunc: func() string { return localized("preview.back") },
				OnPress:   func(core.PressEvent) { a.closeAssetsPreview() },
				Style: core.Style{
					Padding:      core.Symmetric(pt(4), pt(10)),
					CornerRadius: pt(8),
					Background:   core.RGBA(0xfad99b, 0.96),
					BorderWidth:  pt(1),
					BorderColor:  core.RGBA(0xd3a24b, 0.95),
					Hover:        &core.Style{Background: core.RGB(0xffe5a8)},
					Active:       &core.Style{Opacity: core.Alpha(0.82)},
				},
				Children: []core.Node{core.Text{
					ContentFunc: func() string { return localized("preview.back") },
					Style: core.Style{
						Color:      core.RGB(0x1f4b3d),
						FontSize:   sz(12.5),
						FontWeight: core.FontWeightMedium,
					},
				}},
			}
			subtitle := core.Text{
				TestID: "preview-subtitle",
				ContentFunc: func() string {
					if a.previewCategory != nil {
						switch a.previewCategory.Get() {
						case previewCategoryCottage:
							return localized("preview.subtitle.cottage")
						case previewCategorySample:
							return localized("preview.subtitle.sample")
						case previewCategoryResidents:
							return localized("preview.subtitle.residents")
						case previewCategoryItems:
							return localized("preview.subtitle.items")
						case previewCategoryLivestock:
							return localized("preview.subtitle.livestock")
						case previewCategoryNodes:
							return localized("preview.subtitle.nodes")
						}
					}
					return localized("preview.subtitle")
				},
				Style: core.Style{
					Color:    core.RGB(0xcadbd0),
					FontSize: sz(10.5),
				},
			}
			hint := core.Text{
				TestID: "preview-hint",
				ContentFunc: func() string {
					return localized("preview.hint")
				},
				Style: core.Style{
					Color:    core.RGBA(0xf2e8cf, 0.80),
					FontSize: sz(10.0),
				},
			}

			// Asset-type tabs + shuffle. The active tab is filled gold and
			// the others stay translucent; Shuffle rearranges the selected type.
			type tabDef struct{ key, labelKey string }
			tabs := []tabDef{
				{previewCategoryMixed, "preview.cat.mixed"},
				{previewCategoryCottage, "preview.cat.cottage"},
				{previewCategorySample, "preview.cat.sample"},
				{previewCategoryResidents, "preview.cat.residents"},
				{previewCategoryItems, "preview.cat.items"},
				{previewCategoryLivestock, "preview.cat.livestock"},
				{previewCategoryNodes, "preview.cat.nodes"},
			}
			tabRow := core.Dynamic(func(cx *core.Scope) core.Node {
				current := previewCategoryMixed
				if a.previewCategory != nil {
					current = a.previewCategory.Get()
				}
				children := make([]core.Node, 0, len(tabs)+1)
				for _, tab := range tabs {
					key := tab.key
					labelKey := tab.labelKey
					active := current == key
					st := core.Style{
						Padding:      core.Symmetric(pt(4), pt(9)),
						CornerRadius: pt(7),
						Background:   core.RGBA(0xf5e5bc, 0.10),
						BorderWidth:  pt(1),
						BorderColor:  core.RGBA(0xe8dcc0, 0.20),
						Hover:        &core.Style{Background: core.RGBA(0xf5e5bc, 0.20)},
						Active:       &core.Style{Opacity: core.Alpha(0.82)},
					}
					fg := uint32(0xf2e8cf)
					if active {
						st.Background = core.RGBA(0xfad99b, 0.96)
						st.BorderColor = core.RGBA(0xd3a24b, 0.95)
						st.Hover = &core.Style{Background: core.RGB(0xffe5a8)}
						fg = 0x1f4b3d
					}
					children = append(children, base.Button{
						TestID: "preview-cat-" + key,
						LabelFunc: func() string {
							return localized(labelKey)
						},
						OnPress: func(core.PressEvent) { a.setPreviewCategory(key) },
						Style:   st,
						Children: []core.Node{core.Text{
							ContentFunc: func() string { return localized(labelKey) },
							Style: core.Style{
								Color:      core.RGB(fg),
								FontSize:   sz(11.0),
								FontWeight: core.FontWeightMedium,
							},
						}},
					})
				}
				children = append(children, base.Button{
					TestID:    "preview-random",
					LabelFunc: func() string { return localized("preview.random") },
					OnPress:   func(core.PressEvent) { a.randomizePreview() },
					Style: core.Style{
						Padding:      core.Symmetric(pt(4), pt(9)),
						CornerRadius: pt(7),
						Background:   core.RGBA(0x47735f, 0.72),
						BorderWidth:  pt(1),
						BorderColor:  core.RGBA(0xffffff, 0.16),
						Hover:        &core.Style{Background: core.RGBA(0x5c8b75, 0.82)},
						Active:       &core.Style{Opacity: core.Alpha(0.8)},
					},
					Children: []core.Node{core.Text{
						ContentFunc: func() string { return localized("preview.random") },
						Style: core.Style{
							Color:      core.RGB(0xf7e8c2),
							FontSize:   sz(11.0),
							FontWeight: core.FontWeightMedium,
						},
					}},
				})
				return core.View{
					TestID:   "preview-tabs",
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: pt(5), MaxWidth: core.Pt(pt(640))},
					Children: children,
				}
			})

			// Sample-only animation controls: two rows of state buttons below
			// the category tabs. Hidden completely for mixed/cottage so it takes
			// no layout space there.
			type previewStateDef struct{ id, value, labelKey string }
			clipDefs := []previewStateDef{
				{"preview-state-auto", previewClipAuto, "preview.action.auto"},
				{"preview-state-idle", previewClipIdle, "preview.action.idle"},
				{"preview-state-walk", previewClipWalk, "preview.action.walk"},
				{"preview-state-carry", previewClipCarry, "preview.action.carry"},
				{"preview-state-chop", previewClipChop, "preview.action.chop"},
			}
			animDefs := []previewStateDef{
				{"preview-state-build", previewAnimBuild, "preview.building.build"},
				{"preview-state-done", previewAnimDone, "preview.building.done"},
			}
			// Selection getters are intentionally called only inside leaf bindings
			// (Selected/StyleFunc/ContentFunc). The buttons themselves are built
			// once when the sample category opens, so a press can span frames and
			// a state change updates style/text without replacing the control.
			selectedClip := func() string {
				if a.previewClip != nil {
					if v := a.previewClip.Get(); v != "" {
						return v
					}
				}
				return previewClipAuto
			}
			selectedMode := func() string {
				if a.previewBuildingMode != nil {
					if v := a.previewBuildingMode.Get(); v != "" {
						return v
					}
				}
				return previewAnimBuild
			}
			stateStyle := func(active bool) core.Style {
				st := core.Style{
					Padding:      core.Symmetric(pt(3), pt(8)),
					CornerRadius: pt(6),
					Background:   core.RGBA(0xf5e5bc, 0.10),
					BorderWidth:  pt(1),
					BorderColor:  core.RGBA(0xe8dcc0, 0.20),
					Hover:        &core.Style{Background: core.RGBA(0xf5e5bc, 0.20)},
					Active:       &core.Style{Opacity: core.Alpha(0.82)},
				}
				if active {
					st.Background = core.RGBA(0xfad99b, 0.96)
					st.BorderColor = core.RGBA(0xd3a24b, 0.95)
					st.Hover = &core.Style{Background: core.RGB(0xffe5a8)}
				}
				return st
			}
			stateTextStyle := func(active bool) core.Style {
				fg := uint32(0xf2e8cf)
				if active {
					fg = 0x1f4b3d
				}
				return core.Style{
					Color:      core.RGB(fg),
					FontSize:   sz(10.5),
					FontWeight: core.FontWeightMedium,
				}
			}
			stateButton := func(d previewStateDef, selected func() bool, onPress func()) core.Node {
				isSelected := func() bool { return selected != nil && selected() }
				return base.Button{
					TestID:    d.id,
					LabelFunc: func() string { return localized(d.labelKey) },
					Selected:  isSelected,
					OnPress:   func(core.PressEvent) { onPress() },
					StyleFunc: func() core.Style { return stateStyle(isSelected()) },
					Children: []core.Node{core.Text{
						ContentFunc: func() string { return localized(d.labelKey) },
						StyleFunc:   func() core.Style { return stateTextStyle(isSelected()) },
					}},
				}
			}
			makeRow := func(testID, labelKey, currentID string, defs []previewStateDef, selected func(string) bool, onSelect func(string), currentText func() string) core.Node {
				children := make([]core.Node, 0, len(defs)+2)
				children = append(children, core.Text{
					TestID:      testID + "-label",
					ContentFunc: func() string { return localized(labelKey) },
					Style: core.Style{
						Color:      core.RGBA(0xf2e8cf, 0.78),
						FontSize:   sz(10.0),
						FontWeight: core.FontWeightMedium,
					},
				})
				for _, def := range defs {
					d := def
					children = append(children, stateButton(d, func() bool { return selected(d.value) }, func() { onSelect(d.value) }))
				}
				children = append(children, core.Text{
					TestID:      currentID,
					ContentFunc: currentText,
					Style: core.Style{
						Color:    core.RGBA(0xfad99b, 0.94),
						FontSize: sz(10.0),
					},
				})
				return core.View{
					TestID:   testID,
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: pt(4)},
					Children: children,
				}
			}
			// Auto mode displays the clip actually being sampled. Only this leaf
			// text subscribes to the frame clock; the buttons do not.
			currentActionText := func() string {
				clip := selectedClip()
				if clip == previewClipAuto {
					_ = a.frame.Get()
					clip = a.previewCurrentClipValue()
				}
				return localized(previewClipLabelKey(clip))
			}
			currentBuildingText := func() string {
				return localized(previewBuildingLabelKey(selectedMode()))
			}
			sampleControls := core.Show{
				When: func() bool {
					return a.previewCategory != nil && a.previewCategory.Get() == previewCategorySample
				},
				Then: func(*core.Scope) core.Node {
					actionRow := makeRow("preview-action-row", "preview.sample.action", "preview-current-action", clipDefs,
						func(v string) bool { return selectedClip() == v }, a.setPreviewClip, currentActionText)
					buildingRow := makeRow("preview-building-row", "preview.sample.building", "preview-current-building", animDefs,
						func(v string) bool { return selectedMode() == v }, a.setPreviewBuildingMode, currentBuildingText)
					return core.View{
						TestID: "preview-sample-controls",
						Style:  core.Style{Direction: core.Column, AlignItems: core.AlignStart, Gap: pt(4), MaxWidth: core.Pt(pt(640))},
						Children: []core.Node{actionRow, buildingRow, core.View{Style: core.Style{Direction: core.Row, Gap: pt(4)}, Children: []core.Node{
							stateButton(previewStateDef{id: "preview-focus-resident", labelKey: "preview.focus.resident"}, nil, func() {
								a.resetPreviewCamera()
								a.previewCam.TargetX, a.previewCam.TargetZ = .5, 1
								a.previewCam.Dist, a.previewCam.Pitch, a.previewCam.Yaw = 4.4, .42, -.23
								a.clampPreviewCamera()
							}),
							stateButton(previewStateDef{id: "preview-focus-yard", labelKey: "preview.focus.yard"}, nil, a.resetPreviewCamera),
						}}},
					}
				},
			}

			// 0.3.1 interim resident preview: one variant and one action at a
			// time with prev/next steppers, auto cycle and pause. All buttons are
			// built once per category mount; only leaf texts read signals/frame.
			selectedResidentAction := func() string {
				if a.previewResidentAction != nil {
					if v := a.previewResidentAction.Get(); v != "" {
						return v
					}
				}
				return previewClipAuto
			}
			selectedResidentPaused := func() bool {
				return a.previewPaused != nil && a.previewPaused.Get()
			}
			currentResidentAssetText := func() string {
				if a.previewAsset != nil {
					_ = a.previewAsset.Get()
				}
				id := a.previewAssetValue()
				key := "preview.asset." + id
				if m := a.previewResidentModel(id); m != nil && m.NameKey != "" {
					key = m.NameKey
				}
				return localized(key)
			}
			currentResidentActionText := func() string {
				if a.previewResidentAction != nil {
					_ = a.previewResidentAction.Get()
				}
				action := a.previewResidentActionValue()
				if action == previewClipAuto {
					_ = a.frame.Get()
					action = a.previewResidentCurrentClip()
				}
				return localized(previewClipLabelKey(action))
			}
			residentRowStyle := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: pt(4)}
			residentRowLabel := func(key string) core.Node {
				return core.Text{
					ContentFunc: func() string { return localized(key) },
					Style: core.Style{
						Color:      core.RGBA(0xf2e8cf, 0.78),
						FontSize:   sz(10.0),
						FontWeight: core.FontWeightMedium,
					},
				}
			}
			// Motion switch: shown only when the selected action (or the
			// Auto clip list) contains a registered moving loop. It reads only
			// selection signals, never the per-frame clock.
			motionRow := func() core.Show {
				return core.Show{
					When: func() bool {
						// Low-frequency selection signals only; the row mounts
						// when a moving clip (or an Auto list with one) is active.
						if a.previewCategory != nil {
							_ = a.previewCategory.Get()
						}
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						if a.previewNodeGroup != nil {
							_ = a.previewNodeGroup.Get()
						}
						if a.previewNodeState != nil {
							_ = a.previewNodeState.Get()
						}
						if a.previewResidentAction != nil {
							_ = a.previewResidentAction.Get()
						}
						return a.previewMotionApplies()
					},
					Then: func(*core.Scope) core.Node {
						return core.View{
							TestID: "preview-motion-row",
							Style:  residentRowStyle,
							Children: []core.Node{
								residentRowLabel("preview.motion"),
								stateButton(previewStateDef{id: "preview-motion-inplace", labelKey: "preview.motion.inplace"},
									func() bool { return a.previewMotionValue() == previewMotionInPlace },
									func() { a.setPreviewMotion(previewMotionInPlace) }),
								stateButton(previewStateDef{id: "preview-motion-move", labelKey: "preview.motion.move"},
									func() bool { return a.previewMotionValue() == previewMotionMove },
									func() { a.setPreviewMotion(previewMotionMove) }),
							},
						}
					},
				}
			}
			characterControls := func(containerID, assetRowID, actionRowID, currentActionID, assetLabelKey, actionLabelKey, category string) core.Show {
				return core.Show{
					When: func() bool {
						return a.previewCategory != nil && a.previewCategory.Get() == category
					},
					Then: func(*core.Scope) core.Node {
						assetRow := core.View{
							TestID: assetRowID,
							Style:  residentRowStyle,
							Children: []core.Node{
								residentRowLabel(assetLabelKey),
								stateButton(previewStateDef{id: "preview-asset-prev", labelKey: "preview.prev"}, nil, func() {
									a.stepPreviewAsset(-1)
								}),
								core.Text{
									TestID:      "preview-current-asset",
									ContentFunc: currentResidentAssetText,
									Style: core.Style{
										Color:      core.RGB(0xfad99b),
										FontSize:   sz(10.5),
										FontWeight: core.FontWeightMedium,
									},
								},
								stateButton(previewStateDef{id: "preview-asset-next", labelKey: "preview.next"}, nil, func() {
									a.stepPreviewAsset(1)
								}),
							},
						}
						actionRow := core.View{
							TestID: actionRowID,
							Style:  residentRowStyle,
							Children: []core.Node{
								residentRowLabel(actionLabelKey),
								stateButton(previewStateDef{id: "preview-state-prev", labelKey: "preview.prev"}, nil, func() {
									a.stepPreviewResidentAction(-1)
								}),
								core.Text{
									TestID:      currentActionID,
									ContentFunc: currentResidentActionText,
									Style: core.Style{
										Color:      core.RGB(0xfad99b),
										FontSize:   sz(10.5),
										FontWeight: core.FontWeightMedium,
									},
								},
								stateButton(previewStateDef{id: "preview-state-next", labelKey: "preview.next"}, nil, func() {
									a.stepPreviewResidentAction(1)
								}),
								stateButton(previewStateDef{id: "preview-state-auto", labelKey: "preview.action.auto"},
									func() bool { return selectedResidentAction() == previewClipAuto },
									func() { a.setPreviewResidentAction(previewClipAuto) }),
								base.Button{
									TestID: "preview-state-pause",
									LabelFunc: func() string {
										if selectedResidentPaused() {
											return localized("preview.resume")
										}
										return localized("preview.pause")
									},
									Selected:  selectedResidentPaused,
									OnPress:   func(core.PressEvent) { a.togglePreviewPause() },
									StyleFunc: func() core.Style { return stateStyle(selectedResidentPaused()) },
									Children: []core.Node{core.Text{
										ContentFunc: func() string {
											if selectedResidentPaused() {
												return localized("preview.resume")
											}
											return localized("preview.pause")
										},
										StyleFunc: func() core.Style { return stateTextStyle(selectedResidentPaused()) },
									}},
								},
							},
						}
						return core.View{
							TestID:   containerID,
							Style:    core.Style{Direction: core.Column, AlignItems: core.AlignStart, Gap: pt(4), MaxWidth: core.Pt(pt(640))},
							Children: []core.Node{assetRow, actionRow, motionRow()},
						}
					},
				}
			}
			residentControls := characterControls(
				"preview-resident-controls", "preview-resident-asset-row", "preview-resident-action-row",
				"preview-resident-current-action", "preview.resident.asset", "preview.resident.action", previewCategoryResidents)
			livestockControls := characterControls(
				"preview-livestock-controls", "preview-livestock-asset-row", "preview-livestock-action-row",
				"preview-livestock-current-action", "preview.livestock.asset", "preview.livestock.action", previewCategoryLivestock)

			// Nodes/stockpiles preview (0.3.1 steps 10–14 assets): one resource
			// node, prey habitat or stockpile; the resources group has node and
			// prey assets, the stockpiles group has the eight layered piles.
			// Controls are built once per category mount; labels, selected
			// styles and current text resolve through low-frequency signals.
			nodesControls := core.Show{
				When: func() bool {
					return a.previewCategory != nil && a.previewCategory.Get() == previewCategoryNodes
				},
				Then: func(*core.Scope) core.Node {
					selectedNodeGroup := func() string {
						if a.previewNodeGroup != nil {
							_ = a.previewNodeGroup.Get()
						}
						return a.previewNodeGroupValue()
					}
					selectedNodeState := func() string {
						if a.previewNodeState != nil {
							_ = a.previewNodeState.Get()
						}
						return a.previewStateValue()
					}
					selectedNodePaused := func() bool {
						return a.previewPaused != nil && a.previewPaused.Get()
					}
					selectedNodeAction := func() string {
						if a.previewResidentAction != nil {
							_ = a.previewResidentAction.Get()
						}
						return a.previewResidentActionValue()
					}
					currentNodeAssetText := func() string {
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						if a.previewNodeGroup != nil {
							_ = a.previewNodeGroup.Get()
						}
						id := a.previewAssetValue()
						key := "preview.asset." + id
						if asset, ok := a.previewNodeAssetValue(); ok && asset.NameKey != "" {
							key = asset.NameKey
						}
						return localized(key)
					}
					currentNodeStateText := func() string {
						if a.previewNodeState != nil {
							_ = a.previewNodeState.Get()
						}
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						if a.previewNodeGroup != nil {
							_ = a.previewNodeGroup.Get()
						}
						state := a.previewStateValue()
						if state == previewStateAuto {
							_ = a.frame.Get()
							state = a.previewNodeCurrentStateValue()
						}
						return localized(previewStateLabelKey(state))
					}
					currentNodeActionText := func() string {
						if a.previewResidentAction != nil {
							_ = a.previewResidentAction.Get()
						}
						action := a.previewResidentActionValue()
						if action == previewClipAuto {
							_ = a.frame.Get()
							action = a.previewResidentCurrentClip()
						}
						return localized(previewClipLabelKey(action))
					}
					valueText := func(testID string, content func() string) core.Node {
						return core.Text{
							TestID:      testID,
							ContentFunc: content,
							Style: core.Style{
								Color:      core.RGB(0xfad99b),
								FontSize:   sz(10.5),
								FontWeight: core.FontWeightMedium,
							},
						}
					}
					groupRow := core.View{
						TestID: "preview-node-group-row",
						Style:  residentRowStyle,
						Children: []core.Node{
							residentRowLabel("preview.node.group"),
							stateButton(previewStateDef{id: "preview-group-resources", labelKey: "preview.group.resources"},
								func() bool { return selectedNodeGroup() == preview.NodeGroupResources },
								func() { a.setPreviewNodeGroup(preview.NodeGroupResources) }),
							stateButton(previewStateDef{id: "preview-group-stockpiles", labelKey: "preview.group.stockpiles"},
								func() bool { return selectedNodeGroup() == preview.NodeGroupStockpiles },
								func() { a.setPreviewNodeGroup(preview.NodeGroupStockpiles) }),
						},
					}
					assetRow := core.View{
						TestID: "preview-node-asset-row",
						Style:  residentRowStyle,
						Children: []core.Node{
							residentRowLabel("preview.node.asset"),
							stateButton(previewStateDef{id: "preview-asset-prev", labelKey: "preview.prev"}, nil, func() {
								a.stepPreviewAsset(-1)
							}),
							valueText("preview-current-asset", currentNodeAssetText),
							stateButton(previewStateDef{id: "preview-asset-next", labelKey: "preview.next"}, nil, func() {
								a.stepPreviewAsset(1)
							}),
						},
					}
					stateRow := core.View{
						TestID: "preview-node-state-row",
						Style:  residentRowStyle,
						Children: []core.Node{
							residentRowLabel("preview.node.state"),
							stateButton(previewStateDef{id: "preview-state-prev", labelKey: "preview.prev"}, nil, func() {
								a.stepPreviewState(-1)
							}),
							valueText("preview-node-current-state", currentNodeStateText),
							stateButton(previewStateDef{id: "preview-state-next", labelKey: "preview.next"}, nil, func() {
								a.stepPreviewState(1)
							}),
							stateButton(previewStateDef{id: "preview-state-auto", labelKey: "preview.state.auto"},
								func() bool { return selectedNodeState() == previewStateAuto },
								func() { a.setPreviewState(previewStateAuto) }),
							base.Button{
								TestID: "preview-state-pause",
								LabelFunc: func() string {
									if selectedNodePaused() {
										return localized("preview.resume")
									}
									return localized("preview.pause")
								},
								Selected:  selectedNodePaused,
								OnPress:   func(core.PressEvent) { a.togglePreviewPause() },
								StyleFunc: func() core.Style { return stateStyle(selectedNodePaused()) },
								Children: []core.Node{core.Text{
									ContentFunc: func() string {
										if selectedNodePaused() {
											return localized("preview.resume")
										}
										return localized("preview.pause")
									},
									StyleFunc: func() core.Style { return stateTextStyle(selectedNodePaused()) },
								}},
							},
						},
					}
					actionRow := core.Show{
						When: func() bool {
							if a.previewAsset != nil {
								_ = a.previewAsset.Get()
							}
							if a.previewNodeGroup != nil {
								_ = a.previewNodeGroup.Get()
							}
							if a.previewNodeState != nil {
								_ = a.previewNodeState.Get()
							}
							return a.previewNodeActionVisible()
						},
						Then: func(*core.Scope) core.Node {
							return core.View{
								TestID: "preview-node-action-row",
								Style:  residentRowStyle,
								Children: []core.Node{
									residentRowLabel("preview.node.action"),
									stateButton(previewStateDef{id: "preview-state-idle", labelKey: "preview.action.idle"},
										func() bool { return selectedNodeAction() == previewClipIdle },
										func() { a.setPreviewResidentAction(previewClipIdle) }),
									stateButton(previewStateDef{id: "preview-state-startle", labelKey: "preview.action.startle"},
										func() bool { return selectedNodeAction() == previewClipStartle },
										func() { a.setPreviewResidentAction(previewClipStartle) }),
									stateButton(previewStateDef{id: "preview-state-run", labelKey: "preview.action.run"},
										func() bool { return selectedNodeAction() == previewClipRun },
										func() { a.setPreviewResidentAction(previewClipRun) }),
									stateButton(previewStateDef{id: "preview-node-action-auto", labelKey: "preview.action.auto"},
										func() bool { return selectedNodeAction() == previewClipAuto },
										func() { a.setPreviewResidentAction(previewClipAuto) }),
									valueText("preview-node-current-action", currentNodeActionText),
								},
							}
						},
					}
					return core.View{
						TestID:   "preview-node-controls",
						Style:    core.Style{Direction: core.Column, AlignItems: core.AlignStart, Gap: pt(4), MaxWidth: core.Pt(pt(640))},
						Children: []core.Node{groupRow, assetRow, stateRow, actionRow, motionRow()},
					}
				},
			}

			// Item preview (0.3.1 steps 7/8 assets): one tool or item on the
			// fixed resident-start-a. Tools play their registered use clip,
			// items play their hand-held use clip or idle; assets that support
			// both grips offer the hand/back switch. Controls are built once
			// per category mount and only leaf text/selection reads signals.
			itemControls := core.Show{
				When: func() bool {
					return a.previewCategory != nil && a.previewCategory.Get() == previewCategoryItems
				},
				Then: func(*core.Scope) core.Node {
					itemRowStyle := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: pt(4)}
					itemRowLabel := func(key string) core.Node {
						return core.Text{
							ContentFunc: func() string { return localized(key) },
							Style: core.Style{
								Color:      core.RGBA(0xf2e8cf, 0.78),
								FontSize:   sz(10.0),
								FontWeight: core.FontWeightMedium,
							},
						}
					}
					selectedItemGroup := func() string {
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						return preview.ItemAssetKind(a.previewAssetValue())
					}
					selectedItemMount := func() string {
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						if a.previewMount != nil {
							_ = a.previewMount.Get()
						}
						return a.previewItemMountValue()
					}
					currentItemAssetText := func() string {
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						id := a.previewAssetValue()
						key := "preview.asset." + id
						if asset, ok := a.previewItemAssetValue(); ok && asset.NameKey != "" {
							key = asset.NameKey
						}
						return localized(key)
					}
					currentItemActionText := func() string {
						if a.previewAsset != nil {
							_ = a.previewAsset.Get()
						}
						if a.previewMount != nil {
							_ = a.previewMount.Get()
						}
						return localized(a.previewItemActionLabelKey())
					}
					groupRow := core.View{
						TestID: "preview-item-group-row",
						Style:  itemRowStyle,
						Children: []core.Node{
							itemRowLabel("preview.item.group"),
							stateButton(previewStateDef{id: "preview-item-group-tools", labelKey: "preview.item.group.tools"},
								func() bool { return selectedItemGroup() == preview.ItemKindTools },
								func() { a.jumpPreviewItemGroup(preview.ItemKindTools) }),
							stateButton(previewStateDef{id: "preview-item-group-items", labelKey: "preview.item.group.items"},
								func() bool { return selectedItemGroup() == preview.ItemKindItems },
								func() { a.jumpPreviewItemGroup(preview.ItemKindItems) }),
						},
					}
					assetRow := core.View{
						TestID: "preview-item-asset-row",
						Style:  itemRowStyle,
						Children: []core.Node{
							itemRowLabel("preview.item.asset"),
							stateButton(previewStateDef{id: "preview-asset-prev", labelKey: "preview.prev"}, nil, func() {
								a.stepPreviewAsset(-1)
							}),
							core.Text{
								TestID:      "preview-current-asset",
								ContentFunc: currentItemAssetText,
								Style: core.Style{
									Color:      core.RGB(0xfad99b),
									FontSize:   sz(10.5),
									FontWeight: core.FontWeightMedium,
								},
							},
							stateButton(previewStateDef{id: "preview-asset-next", labelKey: "preview.next"}, nil, func() {
								a.stepPreviewAsset(1)
							}),
						},
					}
					mountRow := core.Show{
						When: func() bool {
							if a.previewAsset != nil {
								_ = a.previewAsset.Get()
							}
							return a.previewItemHasMountChoice()
						},
						Then: func(*core.Scope) core.Node {
							return core.View{
								TestID: "preview-item-mount-row",
								Style:  itemRowStyle,
								Children: []core.Node{
									itemRowLabel("preview.item.mount"),
									stateButton(previewStateDef{id: "preview-mount-hand", labelKey: "preview.mount.hand"},
										func() bool { return selectedItemMount() == preview.ItemMountHand },
										func() { a.setPreviewItemMount(preview.ItemMountHand) }),
									stateButton(previewStateDef{id: "preview-mount-back", labelKey: "preview.mount.back"},
										func() bool { return selectedItemMount() == preview.ItemMountBack },
										func() { a.setPreviewItemMount(preview.ItemMountBack) }),
								},
							}
						},
					}
					actionRow := core.View{
						TestID: "preview-item-action-row",
						Style:  itemRowStyle,
						Children: []core.Node{
							itemRowLabel("preview.item.action"),
							stateButton(previewStateDef{id: "preview-state-auto", labelKey: "preview.action.auto"}, func() bool { return true }, func() {
								a.resetPreviewClock()
							}),
							base.Button{
								TestID: "preview-state-pause",
								LabelFunc: func() string {
									if selectedResidentPaused() {
										return localized("preview.resume")
									}
									return localized("preview.pause")
								},
								Selected:  selectedResidentPaused,
								OnPress:   func(core.PressEvent) { a.togglePreviewPause() },
								StyleFunc: func() core.Style { return stateStyle(selectedResidentPaused()) },
								Children: []core.Node{core.Text{
									ContentFunc: func() string {
										if selectedResidentPaused() {
											return localized("preview.resume")
										}
										return localized("preview.pause")
									},
									StyleFunc: func() core.Style { return stateTextStyle(selectedResidentPaused()) },
								}},
							},
							core.Text{
								TestID:      "preview-item-current-action",
								ContentFunc: currentItemActionText,
								Style: core.Style{
									Color:      core.RGB(0xfad99b),
									FontSize:   sz(10.5),
									FontWeight: core.FontWeightMedium,
								},
							},
						},
					}
					return core.View{
						TestID:   "preview-item-controls",
						Style:    core.Style{Direction: core.Column, AlignItems: core.AlignStart, Gap: pt(4), MaxWidth: core.Pt(pt(640))},
						Children: []core.Node{groupRow, assetRow, mountRow, actionRow},
					}
				},
			}

			hudStyle := core.Style{
				Position:        core.Absolute,
				Left:            core.Pt(pt(20)),
				Top:             core.Pt(barH + pt(10)),
				Direction:       core.Column,
				AlignItems:      core.AlignStart,
				Gap:             pt(6),
				Padding:         core.Edges{Top: pt(10), Right: pt(14), Bottom: pt(10), Left: pt(12)},
				Background:      core.RGBA(0x16342e, 0.82),
				BorderWidth:     pt(1),
				BorderColor:     core.RGBA(0xd6ad5d, 0.58),
				CornerRadius:    pt(10),
				ShadowColor:     core.RGBA(0x04110c, 0.40),
				ShadowOffset:    core.Point{Y: pt(4)},
				ShadowRadius:    pt(12),
				BackdropFilters: []core.Filter{core.Blur(pt(6))},
			}
			topRow := core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        pt(10),
				},
				Children: []core.Node{back, subtitle},
			}
			hudCard := ui.HoverCard("preview-hud", a.Hud.OnHover, hudStyle, topRow, tabRow, sampleControls, residentControls, itemControls, livestockControls, nodesControls, hint)

			seasonPanel := core.Show{
				When: func() bool {
					return a.previewSeasonOpen != nil && a.previewSeasonOpen.Get()
				},
				Then: func(cx *core.Scope) core.Node {
					cx.Cleanup(func() { delete(a.uiHover, "preview-season-panel") })
					st := ui.PaperCard()
					pi := desktop.TitleBar(cx)
					st.Position = core.Absolute
					st.Top = core.Pt(max(hud.TitleBarHeight, pi.Top) + 10)
					st.Right = core.Pt(pi.Right + 12)
					st.Gap = 9
					headerRow := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 10}
					closeBtn := base.Button{
						TestID:    "preview-season-close",
						LabelFunc: func() string { return localized("button.close") },
						OnPress: func(core.PressEvent) {
							if a.previewSeasonOpen != nil {
								a.previewSeasonOpen.Set(false)
							}
						},
						Style: core.Style{
							Padding:      core.All(4),
							CornerRadius: 7,
							Hover:        &core.Style{Background: core.RGB(ui.Track)},
						},
						Children: []core.Node{ui.Close.Icon(18)},
					}
					header := core.View{
						Style: headerRow,
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return localized("label.season") },
								Style: core.Style{
									Color:      core.RGB(ui.Pine),
									FontSize:   17,
									FontWeight: core.FontWeightMedium,
								},
							},
							closeBtn,
						},
					}
					children := []core.Node{header}
					for _, opt := range hud.SeasonOptions() {
						o := opt
						children = append(children, ui.ToggleButton(ui.ToggleButtonConfig{
							ID:    o.ID,
							Label: func() string { return localized(o.Key) },
							Icon:  o.Icon,
							Selected: func() bool {
								_ = a.previewSeason.Get()
								return a.previewSeasonValue() == o.Value
							},
							OnPress: func() { a.setPreviewSeason(o.Value) },
						}))
					}
					return ui.HoverCard("preview-season-panel", a.Hud.OnHover, st, children...)
				},
			}

			return core.View{
				TestID: "preview-screen",
				Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Width: core.Pct(100), Height: core.Pct(100)},
				Children: []core.Node{
					topBar,
					hudCard,
					seasonPanel,
				},
			}
		},
	}
}
