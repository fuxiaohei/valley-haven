package render

import (
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"valleyhaven/internal/theme/kit"
)

// sceneUniformSize is the byte size of sceneUniform: fourteen vec4<f32>.
const sceneUniformSize = 224

// commonWGSL is shared by the terrain, water and prop shaders. It declares the
// per-frame scene uniform at @group(1), portable SRGB helpers, a small value
// noise for subtle world-space detail, and the stylized lighting model.
const commonWGSL = kit.CommonWGSL

// terrainWGSL draws the heightfield mesh with the painted albedo texture,
// stylized sun/hemisphere lighting, fine world-space grass detail and fog.
const terrainWGSL = kit.TerrainWGSL

// waterWGSL shades the lake and its sloping tributary. scene.misc.zw points
// upstream; increasing the phase over time moves the crests toward the lake.
const waterWGSL = kit.WaterWGSL

// propsWGSL draws instanced low-poly trees, bushes, rocks, grass tufts and
// flowers. Vertex color carries baked shading with alpha as the instance-tint
// weight (1 = foliage tinted by instance color, 0 = fixed trunk/stem color).
const propsWGSL = kit.PropsWGSL

// heightSamplingWGSL decodes the packed 16-bit terrain height grid
// ((Cells+1)² texels over the layout's square world) as the same triangulated
// piecewise-linear surface buildTerrainMesh renders. The r02 shadow receiver samples only at
// terrain grid nodes (so its triangles coincide with the terrain triangles);
// the triangle rule here keeps those node heights exact and is also used by
// the contact/dir helpers that evaluate terrain surface heights.
const heightSamplingWGSL = `
@group(2) @binding(0) var height_tex: texture_2d<f32>;
@group(2) @binding(1) var height_samp: sampler;

fn height_decode(t: vec4<f32>) -> f32 {
	let v = floor(t.r * 255.0 + 0.5) * 256.0 + floor(t.g * 255.0 + 0.5);
	return v / 65535.0 * 64.0 - 8.0;
}

// height_node fetches one terrain grid node directly (single nearest texel,
// no bilinear taps); the r02 shadow receiver maps its vertices onto nodes.
fn height_node(node: vec2<f32>) -> f32 {
	let cells = scene.layout.y;
	let stride = cells + 1.0;
	let n = clamp(node, vec2<f32>(0.0), vec2<f32>(cells));
	let uv = (n + vec2<f32>(0.5)) / stride;
	return height_decode(textureSampleLevel(height_tex, height_samp, uv, 0.0));
}

fn height_sample(xz: vec2<f32>) -> f32 {
	let half = scene.layout.x;
	let cells = scene.layout.y;
	let stride = cells + 1.0;
	let f = clamp((xz + vec2<f32>(half)) * (cells / (half * 2.0)), vec2<f32>(0.0), vec2<f32>(cells));
	let i = min(floor(f), vec2<f32>(cells - 1.0));
	let t = f - i;
	let lo = vec2<f32>(0.5 / stride);
	let hi = vec2<f32>((cells - 0.5) / stride);
	let u00 = clamp((i + vec2<f32>(0.5, 0.5)) / stride, lo, hi);
	let u10 = clamp((i + vec2<f32>(1.5, 0.5)) / stride, lo, hi);
	let u01 = clamp((i + vec2<f32>(0.5, 1.5)) / stride, lo, hi);
	let u11 = clamp((i + vec2<f32>(1.5, 1.5)) / stride, lo, hi);
	let h00 = height_decode(textureSampleLevel(height_tex, height_samp, u00, 0.0));
	let h10 = height_decode(textureSampleLevel(height_tex, height_samp, u10, 0.0));
	let h01 = height_decode(textureSampleLevel(height_tex, height_samp, u01, 0.0));
	let h11 = height_decode(textureSampleLevel(height_tex, height_samp, u11, 0.0));
	if (t.x + t.y <= 1.0) {
		return h00 + (h10 - h00) * t.x + (h01 - h00) * t.y;
	}
	return h11 + (h01 - h11) * (1.0 - t.x) + (h10 - h11) * (1.0 - t.y);
}
`

// shadowMaskWGSL renders the moving directional shadow silhouettes into the
// world-space orthographic coverage texture (r02 R1/R2). Each instance is one
// caster: a swept rounded box for a cottage roof, a swept disc for a post, a
// multi-lobe canopy for broadleaf/bush, a tapering tier stack for conifers and
// an irregular faceted footprint for rocks. The receiver patch is still the
// cheap 14x6 swept rectangle; the silhouette itself is evaluated per fragment
// in world xz. Coverage is written with MAX blending so overlaps never stack.
// custom = (castHeight, footU, footV, strength); color = (shape, corner/3, seed, 1).
const shadowMaskWGSL = commonWGSL + `
const SHADOW_MODE: i32 = 0;
@group(2) @binding(0) var<uniform> shadow_map: vec4<f32>; // center.x, center.z, half extent, unused

struct ShadowIn {
	@location(0) corner: vec2<f32>,
	@location(3) m0: vec4<f32>,
	@location(4) m1: vec4<f32>,
	@location(5) m2: vec4<f32>,
	@location(6) m3: vec4<f32>,
	@location(7) color: vec4<f32>,
	@location(8) custom: vec4<f32>,
}

struct ShadowOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world: vec4<f32>,     // xz, strength, box corner radius (m)
	@location(1) base_half: vec4<f32>, // base xz, footU, footV
	@location(2) sweep: vec4<f32>,     // shadow dir xz, sweep length
	@location(3) frame: vec4<f32>,     // footprint U.xz, V.xz
	@location(4) style: vec4<f32>,     // shape kind, variant seed, castHeight
}

@vertex
fn vs_main(in: ShadowIn) -> ShadowOut {
	var out: ShadowOut;
	let base = in.m3.xyz;
	let sun = normalize(scene.sun_dir.xyz);
	let horiz = length(sun.xz);
	var dir = vec2<f32>(1.0, 0.0);
	if (horiz > 0.0001) {
		dir = sun.xz / horiz;
	}
	let shadowDir = -dir;
	let perp = vec2<f32>(-shadowDir.y, shadowDir.x);
	// Low sun clamps the throw so dawn/dusk stay controlled; the fragment
	// fades the strength with the active light at the same time.
	let denom = max(sun.y, 0.24);
	let sweepLen = in.custom.x * horiz / denom;
	let footU = max(in.custom.y, 0.05);
	let footV = max(in.custom.z, 0.05);
	let diag = length(vec2<f32>(footU, footV));
	// The swept footprint plus soft-edge room. The 14x6 patch only has to
	// cover the silhouette; the orthographic mask removes terrain-depth
	// sensitivity completely (the receiver is the terrain mesh itself).
	let alongHalf = sweepLen * 0.5 + diag + 0.22;
	let acrossHalf = diag * 1.25 + 0.22;
	let along = in.corner.x * alongHalf + sweepLen * 0.5;
	let across = in.corner.y * acrossHalf;
	let xz = base.xz + shadowDir * along + perp * across;
	let d = xz - shadow_map.xy;
	out.clip = vec4<f32>(d.x / shadow_map.z, d.y / shadow_map.z, 0.0, 1.0);
	let cornerR = floor(in.color.y * 255.0 + 0.5) * (3.0 / 255.0);
	out.world = vec4<f32>(xz.x, xz.y, in.custom.w, cornerR);
	out.base_half = vec4<f32>(base.x, base.z, footU, footV);
	out.sweep = vec4<f32>(shadowDir.x, shadowDir.y, sweepLen, 0.0);
	// Footprint U/V axes are the local X and Z matrix columns on the ground.
	out.frame = vec4<f32>(in.m0.x, in.m0.z, in.m2.x, in.m2.z);
	out.style = vec4<f32>(floor(in.color.x * 255.0 + 0.5), floor(in.color.z * 255.0 + 0.5), in.custom.x, 0.0);
	return out;
}

fn sd_circle(p: vec2<f32>, c: vec2<f32>, r: f32) -> f32 {
	return length(p - c) - r;
}

fn sd_segment(p: vec2<f32>, a: vec2<f32>, b: vec2<f32>) -> f32 {
	let pa = p - a;
	let ba = b - a;
	let h = clamp(dot(pa, ba) / max(dot(ba, ba), 0.00001), 0.0, 1.0);
	return length(pa - ba * h);
}

// sd_lobe projects a sphere-like foliage clump along the sun as an ellipse:
// the projection stretches along the shadow direction by sqrt(1+stretch^2)
// while keeping its minor radius r, so low-sun crown shadows stay connected/
// tapered with curved ends instead of straight-sided capsule bands.
fn sd_lobe(p: vec2<f32>, c: vec2<f32>, r: f32, axis: vec2<f32>, stretch: f32) -> f32 {
	let perp = vec2<f32>(-axis.y, axis.x);
	let a = r * sqrt(1.0 + stretch * stretch);
	let d = p - c;
	let u = dot(d, axis);
	let v = dot(d, perp);
	let k0 = length(vec2<f32>(u / a, v / max(r, 0.0001)));
	if (k0 < 0.0001) {
		return -min(a, r);
	}
	let k1 = length(vec2<f32>(u / (a * a), v / (r * r)));
	return k0 * (k0 - 1.0) / max(k1, 0.0001);
}

fn rock_dist(p: vec2<f32>, seed: f32) -> f32 {
	var d = -10.0;
	for (var i = 0; i < 5; i = i + 1) {
		let fi = f32(i);
		let a = seed * 1.31 + fi * 1.256637 + 0.17 * sin(seed * 5.3 + fi * 2.1);
		let n = vec2<f32>(cos(a), sin(a));
		let r = 0.84 + 0.13 * sin(seed * 9.1 + fi * 1.9 + 0.4);
		d = max(d, dot(p, n) - r);
	}
	return d;
}

@fragment
fn fs_main(in: ShadowOut) -> @location(0) vec4<f32> {
	let p = in.world.xy;
	let rel = p - in.base_half.xy;
	let foot = max(in.base_half.zw, vec2<f32>(0.05));
	let ux = in.frame.xy;
	let vx = in.frame.zw;
	let shape = in.style.x;
	let seed = in.style.y;
	var d = 100.0;
	if ((SHADOW_MODE == 0 || SHADOW_MODE == 1) && shape < 0.5) {
		// Cottage roof: oriented rounded rectangle swept along the sun.
		let s = clamp(dot(rel, in.sweep.xy), 0.0, in.sweep.z);
		let q = rel - in.sweep.xy * s;
		let lu = dot(q, ux);
		let lv = dot(q, vx);
		let cornerR = max(in.world.w, 0.02);
		d = length(max(abs(vec2<f32>(lu, lv)) - foot + cornerR, vec2<f32>(0.0))) - cornerR;
	} else if ((SHADOW_MODE == 0 || SHADOW_MODE == 2) && shape < 1.5) {
		// Fence post: narrow swept disc / thin upright shadow.
		let s = clamp(dot(rel, in.sweep.xy), 0.0, in.sweep.z);
		let q = rel - in.sweep.xy * s;
		d = length(vec2<f32>(dot(q, ux), dot(q, vx))) - foot.x;
	} else if ((SHADOW_MODE == 0 || SHADOW_MODE == 3 || SHADOW_MODE == 4) && shape < 5.5) {
		let lp = vec2<f32>(dot(rel, ux) / foot.x, dot(rel, vx) / foot.y);
		let sweepN = vec2<f32>(dot(in.sweep.xy, ux) / foot.x, dot(in.sweep.xy, vx) / foot.y) * in.sweep.z;
		let stretch = in.sweep.z / max(in.style.z, 0.05);
		let axisRaw = vec2<f32>(dot(in.sweep.xy, ux) / foot.x, dot(in.sweep.xy, vx) / foot.y);
		let axis = axisRaw / max(length(axisRaw), 0.0001);
		if ((SHADOW_MODE == 0 || SHADOW_MODE == 3) && shape < 2.5) {
			// Broadleaf: irregular crown clusters plus a narrow trunk line.
			d = sd_lobe(lp, vec2<f32>(0.0), 0.68, axis, stretch * 0.72);
			let phase = seed * 1.7 + 0.4;
			for (var i = 0; i < 3; i = i + 1) {
				let fi = f32(i);
				let a = phase + fi * 2.094395;
				let off = vec2<f32>(cos(a), sin(a)) * (0.34 + 0.04 * sin(seed * 3.0 + fi * 1.7));
				let r = 0.55 + 0.05 * sin(seed * 4.1 + fi * 2.3);
				let frac = 0.60 + 0.22 * fract(seed * 0.37 + fi * 0.31 + 0.12);
				d = min(d, sd_lobe(lp, off + sweepN * frac, r, axis, stretch * 0.82));
			}
			let a2 = phase + 4.35;
			let off2 = vec2<f32>(cos(a2), sin(a2)) * 0.30;
			let r2 = 0.45 + 0.04 * sin(seed * 5.0);
			d = min(d, sd_lobe(lp, off2 + sweepN * (0.40 + 0.10 * sin(seed * 2.0)), r2, axis, stretch * 0.70));
			d = min(d, sd_segment(lp, vec2<f32>(0.0), sweepN * (0.55 + 0.12 * sin(seed * 1.3))) - 0.065);
		} else if ((SHADOW_MODE == 0 || SHADOW_MODE == 3) && shape < 3.5) {
			// Conifer: tapering stack of tier ellipses (bottom wide -> tip narrow).
			for (var i = 0; i < 5; i = i + 1) {
				let fi = f32(i);
				let t = fi / 4.0;
				let frac = 0.32 + 0.60 * t;
				let r = (0.96 - 0.74 * t) * (1.0 + 0.07 * sin(seed * 3.3 + fi * 1.5));
				let ang = seed * 1.1 + fi * 1.6;
				let off = vec2<f32>(cos(ang), sin(ang)) * (0.035 + 0.035 * t);
				d = min(d, sd_lobe(lp, off + sweepN * frac, r, axis, stretch * 0.80));
			}
			d = min(d, sd_segment(lp, vec2<f32>(0.0), sweepN * 0.45) - 0.055);
		} else if ((SHADOW_MODE == 0 || SHADOW_MODE == 4) && shape < 4.5) {
			// Bush: three crown lobes matching the three-spray shrub mesh.
			let phase = seed * 2.1 + 0.3;
			for (var i = 0; i < 3; i = i + 1) {
				let fi = f32(i);
				let a = phase + fi * 2.094395;
				let off = vec2<f32>(cos(a), sin(a)) * (0.30 + 0.04 * sin(seed * 2.7 + fi * 1.3));
				let r = 0.58 + 0.05 * sin(seed * 4.3 + fi * 2.1);
				let frac = 0.48 + 0.14 * fract(seed * 0.29 + fi * 0.37 + 0.2);
				d = min(d, sd_lobe(lp, off + sweepN * frac, r, axis, stretch * 0.70));
			}
			d = min(d, sd_lobe(lp, vec2<f32>(0.0), 0.50, axis, stretch * 0.55));
		} else {
			// Rock: irregular faceted polygon footprint swept by its low height.
			let s = clamp(dot(rel, in.sweep.xy), 0.0, in.sweep.z);
			let q = rel - in.sweep.xy * s;
			let ql = vec2<f32>(dot(q, ux) / foot.x, dot(q, vx) / foot.y);
			d = rock_dist(ql, seed);
		}
	} else if (SHADOW_MODE == 0 || SHADOW_MODE == 2) {
		let s = clamp(dot(rel, in.sweep.xy), 0.0, in.sweep.z);
		let q = rel - in.sweep.xy * s;
		d = length(vec2<f32>(dot(q, ux), dot(q, vx))) - foot.x;
	}
	var fall = 1.0 - smoothstep(-0.10, 0.22, d);
	if (shape > 1.5 && shape < 5.5) {
		fall = 1.0 - smoothstep(-0.07, 0.18, d);
	} else if (shape > 0.5 && shape < 1.5) {
		// Fence post: a post is ~0.11 m wide. Match its own radius and a much
		// tighter fade so a row of posts reads as individual thin shadows
		// instead of wide flat-ended bars, and the fade finishes inside the
		// padded receiver patch (r01 R2).
		fall = 1.0 - smoothstep(-0.030, 0.055, d);
	}
	if fall <= 0.001 {
		discard;
	}
	let noise = value_noise2(p * 1.7 + vec2<f32>(3.1, 7.4));
	// Fade with the active light: full strength through the day, weak moon
	// shadow at night. Near the horizon the sweep is clamped (vertex shader)
	// and the opacity eases with the sun's elevation, so dawn/dusk keep a
	// readable direction without laying dark slabs across the whole yard.
	let lowFade = smoothstep(0.06, 0.34, scene.sun_dir.y);
	let lightFade = smoothstep(0.10, 0.26, scene.sun_dir.w);
	// DayShadow is a daylight-only projection weight: it fades to zero at the
	// horizon so moonlight lights the valley without drawing directional moon
	// shadows. Moonlit contact patches remain from contactWGSL.
	let dayShadow = clamp(scene.day_shadow.x, 0.0, 1.0);
	let fade = lightFade * dayShadow * mix(0.30, 1.0, lowFade);
	let amt = in.world.z * fall * (0.86 + 0.24 * noise) * fade;
	let alpha = clamp(amt * 1.30, 0.0, 0.52) * scene.extra.a;
	return vec4<f32>(alpha, alpha, alpha, alpha);
}
`

// contactWGSL draws the static ground-contact layer: one small, terrain-
// conforming darkening patch per caster foot (tree roots, wall bases, rocks,
// shrubs, fence posts). Vertices are baked in world space on the exact terrain
// surface the terrain mesh renders (the same triangulated heights), lifted a
// few centimetres so it follows slopes instead of floating or clipping, and
// submerged vertices fade to zero strength at the waterline. Vertex packing: position = world position on the terrain,
// normal.x = normalized corner radius (1 = disc, smaller = rounded rectangle),
// normal.y = per-caster strength, uv = patch-local coordinate.
const contactWGSL = commonWGSL + heightSamplingWGSL + `
struct ContactIn {
	@location(0) pos: vec3<f32>,
	@location(1) attr: vec3<f32>,
	@location(2) local: vec2<f32>,
}

struct ContactOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) local: vec2<f32>,
	@location(1) strength: f32,
	@location(2) corner: f32,
	@location(3) world_xz: vec2<f32>,
}

@vertex
fn vs_main(in: ContactIn) -> ContactOut {
	var out: ContactOut;
	out.clip = camera.view_proj * vec4<f32>(in.pos, 1.0);
	out.local = in.local;
	out.strength = in.attr.y;
	out.corner = clamp(in.attr.x, 0.0, 1.0);
	out.world_xz = in.pos.xz;
	return out;
}

@fragment
fn fs_main(in: ContactOut) -> @location(0) vec4<f32> {
	// Signed distance to a rounded box that fills [-1,1]^2; corner=1 gives
	// the disc used for trees, shrubs, rocks and posts, smaller corners give
	// the oriented rounded wall foot of a cottage.
	let a = abs(in.local);
	let q = a - vec2<f32>(1.0 - in.corner);
	let d = length(max(q, vec2<f32>(0.0))) + min(max(q.x, q.y), 0.0) - in.corner;
	let fall = 1.0 - smoothstep(-0.70, 0.0, d);
	if fall <= 0.0 || in.strength <= 0.0 {
		discard;
	}
	let noise = value_noise2(in.world_xz * 2.6 + vec2<f32>(5.2, 1.7));
	let alpha = clamp(in.strength * fall * (0.82 + 0.34 * noise) * 1.30, 0.0, 0.52) * scene.extra.a;
	return vec4<f32>(scene.extra.rgb, alpha);
}
`

// shadowApplyWGSL applies the accumulated shadow/contact coverage stored in
// the scene alpha channel once, before props are drawn. Coverage was written
// with MAX blending so overlapping casters never darken each other; here the
// destination alpha is consumed as the blend factor and reset to opaque.
const shadowApplyWGSL = commonWGSL + `
struct ApplyOut {
	@builtin(position) clip: vec4<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> ApplyOut {
	var out: ApplyOut;
	let x = select(-1.0, 3.0, vid == 1u);
	let y = select(-1.0, 3.0, vid == 2u);
	out.clip = vec4<f32>(x, y, 0.0, 1.0);
	return out;
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(scene.extra.rgb, 1.0);
}
`

// compositeWGSL mixes the previous and current map frames during a season
// crossfade. scene.fade.x goes from 0 (old map) to 1 (new map).
const compositeWGSL = `
struct SceneUniform {
	sun_dir: vec4<f32>,
	sun_color: vec4<f32>,
	ambient: vec4<f32>,
	sky: vec4<f32>,
	misc: vec4<f32>,
	fade: vec4<f32>,
	extra: vec4<f32>,
	fog_color: vec4<f32>,
	layout: vec4<f32>,
	day_shadow: vec4<f32>,
	surface: vec4<f32>,
	atmosphere: vec4<f32>,
	wind: vec4<f32>,
	night: vec4<f32>,
}

@group(0) @binding(0) var<uniform> scene: SceneUniform;
@group(1) @binding(0) var old_tex: texture_2d<f32>;
@group(1) @binding(1) var new_tex: texture_2d<f32>;
@group(1) @binding(2) var samp: sampler;

struct CompositeIn {
	@location(0) pos: vec2<f32>,
	@location(1) uv: vec2<f32>,
}

struct CompositeOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(in: CompositeIn) -> CompositeOut {
	var out: CompositeOut;
	out.clip = vec4<f32>(in.pos, 0.0, 1.0);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: CompositeOut) -> @location(0) vec4<f32> {
	let old_col = textureSample(old_tex, samp, in.uv);
	let new_col = textureSample(new_tex, samp, in.uv);
	return mix(old_col, new_col, clamp(scene.fade.x, 0.0, 1.0));
}
`

// postWGSL grades the rendered scene in one fullscreen pass: a restrained
// split-tone grade (cooler shadows, warmer highlights), slight desaturation
// and contrast, and a soft vignette that pulls the eye toward the valley.
const postWGSL = kit.PostWGSL

// Prop material specialization modes. The const PROP_MODE / WATER_MODE values
// let the shader compiler fold away material/season branches without changing
// the arithmetic executed by any material that uses the pipeline.
const (
	propModeGeneral = iota
	propModeLeaf
	propModeStone
	propModeSimple
)

const (
	waterModeNormal = iota
	waterModeEarlyWinter
	waterModeDeepWinter
)

const (
	shadowModeGeneral = iota
	shadowModeRoof
	shadowModePost
	shadowModeTree
	shadowModeSmall
)

const (
	propsModeMarker  = "const PROP_MODE: i32 = 0;"
	waterModeMarker  = "const WATER_MODE: i32 = 0;"
	shadowModeMarker = "const SHADOW_MODE: i32 = 0;"
)

func modeSource(base, marker string, mode int) string {
	if mode == 0 {
		return base
	}
	return strings.Replace(base, marker, marker[:len(marker)-2]+string(rune('0'+mode))+";", 1)
}

func propsWGSLForMode(mode int) string {
	return modeSource(propsWGSL, propsModeMarker, mode)
}

func waterWGSLForMode(mode int) string {
	return modeSource(waterWGSL, waterModeMarker, mode)
}

func shadowMaskWGSLForMode(mode int) string {
	return modeSource(shadowMaskWGSL, shadowModeMarker, mode)
}

func waterModeForSeason(season int) int {
	switch {
	case season > 5:
		return waterModeDeepWinter
	case season > 4:
		return waterModeEarlyWinter
	default:
		return waterModeNormal
	}
}

// Compile-time references keep the shader strings visibly tied to render3d's
// camera declaration.
var _ = render3d.CameraWGSL
