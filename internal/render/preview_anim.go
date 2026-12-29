package render

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/preview"
)

// Preview animation controls used by DrawAssetPreviewState. They match the
// preview-state-* button IDs wired by the app in 0.3.0 step 9.
const (
	PreviewClipAuto      = "auto"
	PreviewBuildingBuild = "build"
	PreviewBuildingDone  = "done"

	// PreviewStateAuto cycles a nodes/stockpile state asset through its
	// transitions. Explicit state names ("full", "empty", "half", etc.) use
	// the asset's anchors. PreviewMotionInPlace/Move toggle actor root motion.
	PreviewStateAuto     = preview.StateAuto
	PreviewMotionInPlace = preview.MotionInPlace
	PreviewMotionMove    = preview.MotionMove

	// PreviewBuildLoopSeconds is the duration of one build-animation demo
	// cycle in the preview. Done mode holds progress at 1.0.
	PreviewBuildLoopSeconds = float32(6.0)
)

// PreviewAnimState selects the actor clip and building construction mode for
// the isolated asset preview. Paused freezes the animation clock without
// changing the current sampled frame.
type PreviewAnimState struct {
	Clip string
	// Asset selects the 0.3.1 preview asset (resident variant ID, etc.).
	// Existing categories ignore it.
	Asset string
	// Mount selects a preview hand/back mount mode for the items category
	// ("hand" or "back"). Empty/unknown values use the asset's default mount.
	Mount string
	// State selects a nodes/stockpile state ("full", "empty", etc., "add"/
	// "remove" transition steps or "auto"). Empty/unknown falls back to full.
	// State does not enter the preview upload cache key.
	State string
	// Motion selects in-place (default) or closed-path movement for actors
	// whose sampled clip is a loop with a positive registered RootSpeed.
	Motion       string
	BuildingMode string
	Paused       bool
	// UseSampleTime locks the GPU pose and the action label to the same
	// preview session, even when reopening an already uploaded scene.
	UseSampleTime bool
	SampleTime    float32
}

// DefaultPreviewAnimState plays actor clips automatically and loops the
// building construction demo.
func DefaultPreviewAnimState() PreviewAnimState {
	return PreviewAnimState{Clip: PreviewClipAuto, BuildingMode: PreviewBuildingBuild}
}

// NormalizePreviewAnimState fills empty fields with the default demo state;
// unknown non-empty clip/mode values are handled by the sampling helpers
// (clip falls back to idle, building mode falls back to done).
func NormalizePreviewAnimState(s PreviewAnimState) PreviewAnimState {
	if s.Clip == "" {
		s.Clip = PreviewClipAuto
	}
	if s.BuildingMode == "" {
		s.BuildingMode = PreviewBuildingBuild
	}
	return s
}

func previewFinite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// advancePreviewAnimTime advances the preview animation clock from the app's
// elapsed seconds. The first observed frame starts at t=0; while paused the
// clock holds its previous value (last elapsed still tracks to avoid a jump
// when resuming).
func advancePreviewAnimTime(animTime, lastElapsed, elapsed float32, paused, initialized bool) (nextTime, nextLast float32, nextInitialized bool) {
	if !previewFinite(animTime) {
		animTime = 0
	}
	if !previewFinite(elapsed) {
		elapsed = lastElapsed
	}
	if !initialized {
		return 0, elapsed, true
	}
	dt := elapsed - lastElapsed
	if !previewFinite(dt) || dt < 0 {
		dt = 0
	}
	if paused {
		dt = 0
	}
	nextTime = animTime + dt
	if !previewFinite(nextTime) {
		nextTime = 0
	}
	return nextTime, elapsed, true
}

// previewActorClipAt resolves the clip and clip-local sample time for an
// actor at animTime. "auto" cycles through the actor's canonical clip list in
// order using each clip's duration; an explicit clip uses animTime directly
// (clips loop internally); an unknown clip falls back to idle.
func previewActorClipAt(actor preview.ActorSpec, animTime float32, state PreviewAnimState) (animation.ClipID, float32) {
	state = NormalizePreviewAnimState(state)
	if actor.Model == nil {
		return "", 0
	}
	if state.Clip == PreviewClipAuto {
		entries := make([]animation.ClipDuration, 0, len(actor.Clips))
		for _, cid := range actor.Clips {
			clip, ok := actor.Model.Clips[cid]
			if !ok {
				continue
			}
			entries = append(entries, animation.ClipDuration{ID: cid, Duration: clip.Duration})
		}
		if id, local := animation.AutoClipAt(entries, animTime); id != "" {
			return id, local
		}
		// No usable canonical clips: fall through to idle/fallback below.
	}
	if state.Clip != "" && state.Clip != PreviewClipAuto {
		requested := animation.ClipID(state.Clip)
		if _, ok := actor.Model.Clips[requested]; ok {
			return requested, animTime
		}
	}
	if _, ok := actor.Model.Clips["idle"]; ok {
		return "idle", animTime
	}
	if actor.DefaultClip != "" {
		if _, ok := actor.Model.Clips[actor.DefaultClip]; ok {
			return actor.DefaultClip, animTime
		}
	}
	for _, cid := range actor.Clips {
		if _, ok := actor.Model.Clips[cid]; ok {
			return cid, animTime
		}
	}
	keys := make([]string, 0, len(actor.Model.Clips))
	for cid := range actor.Model.Clips {
		keys = append(keys, string(cid))
	}
	sort.Strings(keys)
	if len(keys) > 0 {
		return animation.ClipID(keys[0]), animTime
	}
	return "", 0
}

// previewBuildingProgress maps the building mode and animation clock to a
// 0..1 construction progress. "build" loops over PreviewBuildLoopSeconds;
// "done" and unknown modes hold the finished building at 1.0.
func previewBuildingProgress(mode string, animTime float32) float32 {
	if mode == PreviewBuildingBuild {
		if !previewFinite(animTime) {
			return 0
		}
		loop := float64(PreviewBuildLoopSeconds)
		t := math.Mod(float64(animTime), loop)
		if math.IsNaN(t) || math.IsInf(t, 0) {
			t = 0
		}
		if t < 0 {
			t += loop
		}
		return float32(t / loop)
	}
	return 1
}

// animationTransformMat4 converts an animation.Transform to a math3d model
// matrix using the same Euler convention as character pose composition:
// R = Rz(z) * Ry(y) * Rx(x), local scale applied first, then rotation, then
// translation. Non-finite transforms fall back to identity.
func animationTransformMat4(t animation.Transform) math3d.Mat4 {
	if !t.IsFinite() {
		return math3d.Mat4Identity()
	}
	scale := t.EffectiveScale()
	pos := math3d.Vec3{X: t.Pos.X, Y: t.Pos.Y, Z: t.Pos.Z}
	rot := math3d.RotateZ(t.Rot.Z).Mul(math3d.RotateY(t.Rot.Y)).Mul(math3d.RotateX(t.Rot.X))
	scaleM := math3d.Scale(math3d.Vec3{X: scale.X, Y: scale.Y, Z: scale.Z})
	return math3d.Translate(pos).Mul(rot).Mul(scaleM)
}

// previewActorFrame is one sampled actor frame: clip/time, actor-space part
// matrices and mount matrices already multiplied by the actor placement.
type previewActorFrame struct {
	Clip   animation.ClipID
	Time   float32
	Parts  map[animation.PartID]math3d.Mat4
	Mounts map[character.MountID]math3d.Mat4
}

// samplePreviewActor resolves the clip, samples character.Pose and composes
// both part and mount transforms into preview world space.
func samplePreviewActor(actor preview.ActorSpec, animTime float32, state PreviewAnimState) previewActorFrame {
	frame := previewActorFrame{
		Parts:  map[animation.PartID]math3d.Mat4{},
		Mounts: map[character.MountID]math3d.Mat4{},
	}
	if actor.Model == nil {
		return frame
	}
	clip, seconds := previewActorClipAt(actor, animTime, state)
	frame.Clip = clip
	frame.Time = seconds
	var turn float32
	base := actor.Transform
	if state.Motion == PreviewMotionMove {
		if c, ok := actor.Model.Clips[clip]; ok {
			if pos, yaw, active := preview.PreviewRootMotion(c, animTime, state.Motion); active {
				// Apply the closed-path motion in the actor's own placement
				// frame so it orbits its base position (identity placements
				// behave exactly like a world-space path).
				turn = 2 * math.Pi / preview.PreviewRootMotionLaps
				base = actor.Transform.Mul(math3d.Translate(pos).Mul(math3d.RotateY(yaw)))
			}
		}
	}
	pose := actor.Model.PoseOnArc(clip, seconds, turn)
	for _, part := range actor.Model.Parts {
		tr, ok := pose.Actor[part.ID]
		if !ok {
			tr = animation.IdentityTransform()
		}
		frame.Parts[part.ID] = base.Mul(animationTransformMat4(tr))
	}
	for id, tr := range pose.Mounts {
		if id == actor.LevelMount {
			tr.Rot = animation.V(0, 0, 0)
		}
		frame.Mounts[id] = base.Mul(animationTransformMat4(tr))
	}
	return frame
}

// previewActorMatrices samples the actor pose at animTime and returns each
// part's model matrix in preview world space (actor placement * actor-space
// part transform).
func previewActorMatrices(actor preview.ActorSpec, animTime float32, state PreviewAnimState) map[animation.PartID]math3d.Mat4 {
	return samplePreviewActor(actor, animTime, state).Parts
}

// previewAttachmentMatrix places an attached item by a mount matrix and its
// local offset. With an identity local offset the item origin (for the axe,
// the grip centre) coincides exactly with the mount origin.
func previewAttachmentMatrix(mount math3d.Mat4, local animation.Transform) math3d.Mat4 {
	return mount.Mul(animationTransformMat4(local))
}

// previewBuildingStageState samples a building's stage timeline at animTime
// with the current building mode (build loop or done).
func previewBuildingStageState(spec preview.BuildingSpec, animTime float32, state PreviewAnimState) animation.StageState {
	state = NormalizePreviewAnimState(state)
	progress := previewBuildingProgress(state.BuildingMode, animTime)
	return spec.Asset.Timeline.Sample(progress, animTime)
}

// previewStateProgress resolves the selected nodes/stockpile state to timeline
// progress at animTime. Empty state means the stable full anchor; explicit
// anchors, add/remove steps and auto cycling are resolved by preview.StateProgress.
func previewStateProgress(spec preview.StateSpec, state string, animTime float32) float32 {
	if state == "" {
		state = "full"
	}
	return preview.StateProgress(spec.Asset, state, animTime)
}

// previewStateStageState samples a state asset's stage timeline at the state
// progress and composes its optional idle clip with the shared helper.
func previewStateStageState(spec preview.StateSpec, progress, animTime float32) animation.StageState {
	return preview.SampleStateParts(spec.Asset, progress, animTime)
}

// previewPartGPU is one uploaded stage/character part mesh with its own
// one-instance dynamic buffer updated per frame.
type previewPartGPU struct {
	part     animation.PartID
	prop     *customProp
	color    core.Color
	material math3d.Vec4
}

func (p *previewPartGPU) close() {
	if p != nil && p.prop != nil {
		p.prop.close()
		p.prop = nil
	}
}

type previewAttachmentGPU struct {
	mount   character.MountID
	local   animation.Transform
	toolTag character.ToolTag
	prop    *customProp
}

func (p *previewAttachmentGPU) close() {
	if p != nil && p.prop != nil {
		p.prop.close()
		p.prop = nil
	}
}

type previewActorGPU struct {
	spec        preview.ActorSpec
	parts       []previewPartGPU
	attachments []previewAttachmentGPU
}

func (a *previewActorGPU) close() {
	if a == nil {
		return
	}
	for i := range a.parts {
		a.parts[i].close()
	}
	for i := range a.attachments {
		a.attachments[i].close()
	}
	a.parts = nil
	a.attachments = nil
}

type previewBuildingGPU struct {
	spec  preview.BuildingSpec
	parts []previewPartGPU
}

// previewStateGPU holds one uploaded StateAsset (resource node, prey habitat
// or stockpile): its stage meshes and optional embedded actor. Only the
// one-instance buffers are rewritten per frame when the state or action
// changes; meshes and static batches stay uploaded.
type previewStateGPU struct {
	spec  preview.StateSpec
	parts []previewPartGPU
	actor *previewActorGPU
}

func (s *previewStateGPU) close() {
	if s == nil {
		return
	}
	for i := range s.parts {
		s.parts[i].close()
	}
	s.parts = nil
	if s.actor != nil {
		s.actor.close()
		s.actor = nil
	}
}

// previewAlphaPropsSource injects a preview-only opacity output into the
// general props shader: vertex passes inst_color.a through to a new fragment
// input and the fragment returns it as alpha for alpha-blended preview stage
// fading. The theme's own PropsPatches are already applied to src.
func previewAlphaPropsSource(src string) (string, error) {
	replacements := []struct{ old, next string }{
		{
			"@location(7) yard: f32,\n}",
			"@location(7) yard: f32,\n\t@location(8) alpha: f32,\n}",
		},
		{
			"out.leaf = in.color.a * in.custom.x;",
			"out.leaf = in.color.a * in.custom.x;\n\tout.alpha = in.inst_color.a;",
		},
		{
			"return vec4<f32>(linear_to_srgb(lit), 1.0);",
			"return vec4<f32>(linear_to_srgb(lit), in.alpha);",
		},
	}
	for _, r := range replacements {
		if strings.Count(src, r.old) != 1 {
			return "", fmt.Errorf("preview alpha shader anchor %q occurs %d times", r.old, strings.Count(src, r.old))
		}
		src = strings.Replace(src, r.old, r.next, 1)
	}
	return src, nil
}

func (r *Renderer) setupPreviewAlphaPipe(cx *core.Scope, dev *gpu.Device) error {
	base, err := r.materialPropsSource(propModeGeneral)
	if err != nil {
		return fmt.Errorf("preview alpha material: %w", err)
	}
	src, err := previewAlphaPropsSource(base)
	if err != nil {
		return fmt.Errorf("preview alpha shader: %w", err)
	}
	mod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.preview.alpha", Source: render3d.CameraWGSL + src})
	if err != nil {
		return fmt.Errorf("preview alpha shader compile: %w", err)
	}
	pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:    "valley.preview.alpha",
		Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{
			mesh.PropVertexLayout(),
			propInstanceLayout(),
		},
		Primitive: gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil: &gpu.DepthStencilState{
			Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual,
		},
		Targets:     []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: gpu.BlendAlpha()}},
		SampleCount: r.samples,
		Retained:    true,
	})
	if err != nil {
		return fmt.Errorf("preview alpha pipeline: %w", err)
	}
	r.previewAlphaPipe = pipe
	return nil
}

// appendPreviewPartInstance packs one preview dynamic part instance. opacity
// maps to the instance color alpha byte consumed by previewAlphaPipe. The
// material flags identify the shader path: W=1 (the default for characters,
// buildings and built parts) selects the general shader without tree wind or
// instance tint; natural stage meshes pass their leaf/grass/rock flags and a
// seasonal tint colour instead.
func appendPreviewPartInstance(dst []byte, tf math3d.Mat4, opacity float32, color core.Color, material math3d.Vec4) ([]byte, bool) {
	if !previewFinite(opacity) || opacity <= 0.004 {
		return dst, false
	}
	if opacity > 1 {
		opacity = 1
	}
	a := uint32(math.Round(float64(opacity) * 255))
	col := core.Color(uint32(color)&0xffffff00 | a)
	return appendPropInstanceRecord(dst, tf, col, material), true
}

// setPreviewPartInstance writes the default white/general instance for actor,
// building and built stage parts.
func (r *Renderer) setPreviewPartInstance(p *customProp, tf math3d.Mat4, visible bool, opacity float32) {
	r.setPreviewPartInstanceColored(p, tf, visible, opacity, core.Color(0xffffffff), math3d.Vec4{W: 1})
}

// setPreviewPartInstanceColored writes one dynamic part instance with an
// explicit tint and shader material. Nodes/stockpiles keep the per-part tint
// in previewPartGPU so state changes never need to reupload the mesh.
func (r *Renderer) setPreviewPartInstanceColored(p *customProp, tf math3d.Mat4, visible bool, opacity float32, color core.Color, material math3d.Vec4) {
	if p == nil {
		return
	}
	if !visible || p.instances == nil || !p.instances.Valid() {
		p.count = 0
		p.alphaBlend = false
		return
	}
	var scratch [propInstanceStride]byte
	data, ok := appendPreviewPartInstance(scratch[:0], tf, opacity, color, material)
	if !ok {
		p.count = 0
		p.alphaBlend = false
		return
	}
	if err := p.instances.UploadBytes(data); err != nil {
		p.count = 0
		p.alphaBlend = false
		return
	}
	p.count = 1
	p.alphaBlend = opacity < 0.999
}

// updatePreviewActor applies one sampled actor frame to its uploaded parts
// and attachments. opacity is used by embedded state actors (node state
// visibility) and is 1 for ordinary preview actors.
func (r *Renderer) updatePreviewActor(actor *previewActorGPU, frame previewActorFrame, opacity float32) {
	if actor == nil {
		return
	}
	if !previewFinite(opacity) || opacity < 0 {
		opacity = 0
	}
	for pi := range actor.parts {
		part := &actor.parts[pi]
		mat, ok := frame.Parts[part.part]
		if !ok || opacity <= 0.004 {
			r.setPreviewPartInstance(part.prop, math3d.Mat4Identity(), false, 0)
			continue
		}
		r.setPreviewPartInstance(part.prop, mat, true, opacity)
	}
	for pi := range actor.attachments {
		att := &actor.attachments[pi]
		if att.toolTag != "" {
			info, ok := character.ActionInfoFor(frame.Clip)
			if !ok || info.ToolTag != att.toolTag {
				r.setPreviewPartInstance(att.prop, math3d.Mat4Identity(), false, 0)
				continue
			}
		}
		mountMat, ok := frame.Mounts[att.mount]
		if !ok || opacity <= 0.004 {
			r.setPreviewPartInstance(att.prop, math3d.Mat4Identity(), false, 0)
			continue
		}
		r.setPreviewPartInstance(att.prop, previewAttachmentMatrix(mountMat, att.local), true, opacity)
	}
}

// previewDynamicInstances counts the single-instance part updates one preview
// frame performs: actor parts and attachments, state stage parts and their
// embedded actors, and building stage parts. Static preview batches are not
// dynamic and are not counted.
func previewDynamicInstances(r *Renderer) int {
	n := 0
	for i := range r.previewActors {
		n += len(r.previewActors[i].parts) + len(r.previewActors[i].attachments)
	}
	for i := range r.previewStates {
		n += len(r.previewStates[i].parts)
		if r.previewStates[i].actor != nil {
			n += len(r.previewStates[i].actor.parts) + len(r.previewStates[i].actor.attachments)
		}
	}
	for i := range r.previewBuildings {
		n += len(r.previewBuildings[i].parts)
	}
	return n
}

// recordPreviewDynamic keeps the peak per-frame dynamic instance count for
// diagnostics. It is the only work done on top of the normal preview update.
func (r *Renderer) recordPreviewDynamic(count int) {
	for {
		cur := r.perf.previewDynamicPeak.Load()
		if int64(count) <= cur || r.perf.previewDynamicPeak.CompareAndSwap(cur, int64(count)) {
			return
		}
	}
}

// updatePreviewAnimation samples every actor/building/state part at the
// current preview animation time and updates only dynamic instance buffers.
// Meshes and static batches are not rebuilt or re-uploaded by action/state/
// motion switches.
func (r *Renderer) updatePreviewAnimation(state PreviewAnimState) {
	state = NormalizePreviewAnimState(state)
	r.recordPreviewDynamic(previewDynamicInstances(r))
	for ai := range r.previewActors {
		actor := &r.previewActors[ai]
		frame := samplePreviewActor(actor.spec, r.previewAnimTime, state)
		r.updatePreviewActor(actor, frame, 1)
	}
	for si := range r.previewStates {
		st := &r.previewStates[si]
		progress := previewStateProgress(st.spec, state.State, r.previewAnimTime)
		ss := previewStateStageState(st.spec, progress, r.previewAnimTime)
		for pi := range st.parts {
			part := &st.parts[pi]
			ps, ok := ss.Parts[part.part]
			visible := ok && ps.Visible && ps.Alpha > 0.004
			if !visible {
				r.setPreviewPartInstance(part.prop, math3d.Mat4Identity(), false, 0)
				continue
			}
			mat := st.spec.Transform.Mul(animationTransformMat4(ps.Transform))
			r.setPreviewPartInstanceColored(part.prop, mat, true, ps.Alpha, part.color, part.material)
		}
		if st.actor != nil {
			alpha := preview.StateActorAlpha(st.spec.Asset, progress)
			frame := samplePreviewActor(st.actor.spec, r.previewAnimTime, state)
			r.updatePreviewActor(st.actor, frame, alpha)
		}
	}
	for bi := range r.previewBuildings {
		b := &r.previewBuildings[bi]
		ss := previewBuildingStageState(b.spec, r.previewAnimTime, state)
		for pi := range b.parts {
			part := &b.parts[pi]
			ps, ok := ss.Parts[part.part]
			visible := ok && ps.Visible && ps.Alpha > 0.004
			if !visible {
				r.setPreviewPartInstance(part.prop, math3d.Mat4Identity(), false, 0)
				continue
			}
			local := animationTransformMat4(ps.Transform)
			mat := b.spec.Transform.Mul(local)
			r.setPreviewPartInstance(part.prop, mat, true, ps.Alpha)
		}
	}
}
