package render

import "github.com/nsgo-dev/nsgo-game/pkg/render3d"

// sceneUniformSize is the byte size of sceneUniform: six vec4<f32>.
const sceneUniformSize = 96

// commonWGSL is shared by the terrain, water and prop shaders. It declares the
// per-frame scene uniform at @group(1), portable SRGB helpers, a small value
// noise for subtle world-space detail, and the stylized lighting model.
const commonWGSL = `
struct SceneUniform {
	sun_dir: vec4<f32>,
	sun_color: vec4<f32>,
	ambient: vec4<f32>,
	sky: vec4<f32>,
	misc: vec4<f32>,
	fade: vec4<f32>,
}

@group(1) @binding(0) var<uniform> scene: SceneUniform;

fn srgb_to_linear_channel(c: f32) -> f32 {
	let x = clamp(c, 0.0, 1.0);
	if (x <= 0.04045) {
		return x / 12.92;
	}
	return pow((x + 0.055) / 1.055, 2.4);
}

fn srgb_to_linear(rgb: vec3<f32>) -> vec3<f32> {
	return vec3<f32>(
		srgb_to_linear_channel(rgb.x),
		srgb_to_linear_channel(rgb.y),
		srgb_to_linear_channel(rgb.z),
	);
}

fn linear_to_srgb_channel(c: f32) -> f32 {
	let x = clamp(c, 0.0, 1.0);
	if (x <= 0.0031308) {
		return 12.92 * x;
	}
	return 1.055 * pow(x, 1.0 / 2.4) - 0.055;
}

fn linear_to_srgb(rgb: vec3<f32>) -> vec3<f32> {
	return vec3<f32>(
		linear_to_srgb_channel(rgb.x),
		linear_to_srgb_channel(rgb.y),
		linear_to_srgb_channel(rgb.z),
	);
}

fn hash21(p: vec2<f32>) -> f32 {
	var q = fract(p * vec2<f32>(123.34, 456.21));
	q += dot(q, q + 45.32);
	return fract(q.x * q.y);
}

fn value_noise2(p: vec2<f32>) -> f32 {
	let i = floor(p);
	let f = fract(p);
	let u = f * f * (3.0 - 2.0 * f);
	let a = hash21(i);
	let b = hash21(i + vec2<f32>(1.0, 0.0));
	let c = hash21(i + vec2<f32>(0.0, 1.0));
	let d = hash21(i + vec2<f32>(1.0, 1.0));
	return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
}

fn sky_distance_fog(lit: vec3<f32>, world_pos: vec3<f32>) -> vec3<f32> {
	let to_eye = camera.eye.xyz - world_pos * camera.eye.w;
	let dist = length(to_eye);
	let fog = clamp((dist - 130.0) * scene.sky.a, 0.0, 0.25);
	return mix(lit, scene.sky.rgb, fog);
}

fn stylized_light(base: vec3<f32>, normal: vec3<f32>, wrap: f32, hemi_lift: f32) -> vec3<f32> {
	let n = normalize(normal);
	let l = normalize(scene.sun_dir.xyz);
	let ndl = clamp((dot(n, l) + wrap) / (1.0 + wrap), 0.0, 1.0);
	let hemi = mix(vec3<f32>(0.56, 0.61, 0.72), vec3<f32>(0.90, 0.92, 0.88), clamp(n.y * 0.5 + 0.5 + hemi_lift, 0.0, 1.0));
	let ambient = scene.ambient.rgb * scene.ambient.a * hemi;
	let sun = scene.sun_color.rgb * scene.sun_dir.w * ndl;
	return base * (ambient + sun);
}
`

// terrainWGSL draws the heightfield mesh with the painted albedo texture,
// stylized sun/hemisphere lighting, fine world-space grass detail and fog.
const terrainWGSL = commonWGSL + `
@group(2) @binding(0) var albedo_tex: texture_2d<f32>;
@group(2) @binding(1) var albedo_samp: sampler;

struct TerrainIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct TerrainOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world_pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

@vertex
fn vs_main(in: TerrainIn) -> TerrainOut {
	var out: TerrainOut;
	out.world_pos = in.pos;
	out.clip = camera.view_proj * vec4<f32>(in.pos, 1.0);
	out.normal = in.normal;
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: TerrainOut) -> @location(0) vec4<f32> {
	let texel = textureSample(albedo_tex, albedo_samp, in.uv);
	let painted = texel.rgb;
	let wp = in.world_pos.xz;
	let fine = value_noise2(wp * 1.45) * 0.055 + value_noise2(wp * 0.42 + vec2<f32>(7.1, 3.7)) * 0.055;
	let micro = value_noise2(wp * 4.7 + vec2<f32>(1.3, 9.2)) * 0.035;
	var base = painted * (0.93 + fine + micro);
	// Slight warm/cool drift with macro noise so open ground is never flat.
	let drift = value_noise2(wp * 0.16 + vec2<f32>(2.4, 5.1)) - 0.5;
	base = base * vec3<f32>(1.0 + drift * 0.07, 1.0 + drift * 0.04, 1.0 - drift * 0.03);
	// The albedo alpha marks unpainted grass only. Fine tapered strokes
	// disappear into the base texture once they become smaller than a pixel.
	let grassUV = vec2<f32>(wp.x*14.0 + wp.y*4.0, wp.y*5.0 - wp.x*1.5);
	let fade = 1.0-smoothstep(0.42,1.65,length(fwidth(grassUV)));
	let blade = value_noise2(grassUV + vec2<f32>(fine*20.0,0.0));
	let marks = smoothstep(0.53,0.78,blade) - smoothstep(0.58,0.81,1.0-blade);
	base *= 1.0+texel.a*fade*0.105*marks;
	// World-height strata continue across steep slopes without stretching
	// the top-down terrain texture into vertical streaks.
	let cliff = (1.0-smoothstep(0.62,0.93,in.normal.y))*(1.0-texel.a);
	if (cliff>0.0) {
		let rockUV = vec2<f32>(wp.x+wp.y*0.63, in.world_pos.y);
		let split = value_noise2(rockUV*vec2<f32>(1.5,0.46));
		let layer = fract(in.world_pos.y*0.66+0.39*split + 0.14*drift+0.075*wp.x);
		let seam = smoothstep(0.0,0.09,layer)*(1.0-smoothstep(0.12,0.22,layer));
		let grit = value_noise2(rockUV*vec2<f32>(5.1,7.2));
		base *= 1.0 + cliff*(0.28*(split-0.5)+0.17*(grit-0.5)-0.26*seam);
	}
	var lit = stylized_light(base, in.normal, 0.22, 0.0);
	lit = sky_distance_fog(lit, in.world_pos);
	return vec4<f32>(linear_to_srgb(lit), 1.0);
}
`

// waterWGSL shades the lake and its sloping tributary. scene.misc.zw points
// upstream; increasing the phase over time moves the crests toward the lake.
const waterWGSL = commonWGSL + `
@group(2) @binding(0) var water_tex: texture_2d<f32>;
@group(2) @binding(1) var water_samp: sampler;

struct WaterIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct WaterOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world_pos: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

@vertex
fn vs_main(in: WaterIn) -> WaterOut {
	var out: WaterOut;
	out.world_pos = in.pos;
	out.clip = camera.view_proj * vec4<f32>(in.pos, 1.0);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: WaterOut) -> @location(0) vec4<f32> {
	let maps = textureSample(water_tex, water_samp, in.uv);
	let depth = clamp(maps.r, 0.0, 1.0);
	let shore = maps.g;
	let t = scene.misc.x;
	let wp = in.world_pos.xz;

	// Depth governs absorption, while distance to the bank gives the shallows
	// a consistent width on both the steep creek bed and the flat lake floor.
	let surface = value_noise2(wp * 0.85 + vec2<f32>(0.09*t, -0.13*t));
	let water = clamp(0.5 * depth + 0.5 * (1.0 - shore) + 0.055 * (surface-0.5), 0.0, 1.0);
	let pool = mix(vec3<f32>(0.002,0.237,0.326), vec3<f32>(0.001,0.177,0.336), maps.b);
	var col = mix(vec3<f32>(0.008,0.485,0.366), pool, smoothstep(0.12,0.93,water));
	col = mix(col, vec3<f32>(0.49,0.77,0.54), (1.0-smoothstep(0.0,0.135,water))*0.51);

	// Short wind-aligned ripples. Break the glints into dashes with a second,
	// slower wave instead of a single broad specular spot over the lake.
	let axis = vec2<f32>(dot(wp,vec2<f32>(0.81,0.59)),dot(wp,vec2<f32>(-0.59,0.81)));
	let q = axis * vec2<f32>(1.55,7.5) + vec2<f32>(-0.18*t,0.73*t+surface*1.8);
	let wave = value_noise2(q);
	let chop = value_noise2(q * 0.51 + vec2<f32>(0.42*t,-0.6*t));
	let v = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
	let fresnel = pow(1.0-clamp(v.y,0.0,1.0),3.0);
	let glint = smoothstep(0.86,0.97,0.72*wave+0.28*chop);
	col *= 0.88 + 0.14*surface + 0.11*wave;
	col = mix(col,scene.sky.rgb,fresnel*(0.32+0.24*chop));
	col += vec3<f32>(0.76,0.96,1.0) * (0.34*glint + 0.018*smoothstep(0.70,0.94,wave));
	let wash = abs(depth - 0.047 - 0.038*surface - 0.015*sin(2.0*t+4.0*surface));
	let foam = (1.0 - smoothstep(0.001,0.021,wash))*smoothstep(0.32,0.76,chop)*shore;
	col = mix(col, vec3<f32>(0.83,0.98,0.91), foam*0.36);

	// The actual mesh slope controls whitewater. Use falling elevation in
	// the phase as well as plan distance so streaks travel over the lips.
	let face = normalize(cross(dpdx(in.world_pos),dpdy(in.world_pos)));
	let rapid = 1.0 - smoothstep(0.57,0.99,abs(face.y));
	let lift = in.world_pos.y - scene.misc.y;
	let run = smoothstep(0.0,0.32,lift);
	let upstream = scene.misc.zw;
	let along = dot(wp,upstream) + 0.45*lift;
	let across = dot(wp,vec2<f32>(upstream.y,-upstream.x));
	let streak = value_noise2(vec2<f32>(across*6.2 + surface,along*0.83+t*1.7));
	let crest = value_noise2(vec2<f32>(across*2.6,along*3.3+t*4.2) + streak);
	let spray = smoothstep(0.42,0.79,0.54*streak+0.46*crest);
	let white = run*(0.035+0.10*spray) + rapid*(0.21+0.65*spray);
	col = mix(col,vec3<f32>(0.78,0.96,1.0),clamp(white,0.0,0.95));

	col = sky_distance_fog(col, in.world_pos);
	return vec4<f32>(linear_to_srgb(col), 1.0);
}
`

// propsWGSL draws instanced low-poly trees, bushes, rocks, grass tufts and
// flowers. Vertex color carries baked shading with alpha as the instance-tint
// weight (1 = foliage tinted by instance color, 0 = fixed trunk/stem color).
const propsWGSL = commonWGSL + `
struct PropIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) color: vec4<f32>,
	@location(3) m0: vec4<f32>,
	@location(4) m1: vec4<f32>,
	@location(5) m2: vec4<f32>,
	@location(6) m3: vec4<f32>,
	@location(7) inst_color: vec4<f32>,
	@location(8) custom: vec4<f32>,
}

struct PropOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world_pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) color: vec3<f32>,
	@location(3) leaf: f32,
	@location(4) local: vec3<f32>,
}

@vertex
fn vs_main(in: PropIn) -> PropOut {
	let model = mat4x4<f32>(in.m0, in.m1, in.m2, in.m3);
	var world = model * vec4<f32>(in.pos, 1.0);
	if (in.custom.y > 0.5) {
		let wind = sin(1.75*scene.misc.x + dot(in.m3.xz,vec2<f32>(0.87,0.45)));
		world.x += 0.14 * wind * max(in.pos.y,0.0) * in.pos.y;
	}
	var out: PropOut;
	out.world_pos = world.xyz;
	out.clip = camera.view_proj * world;
	out.normal = (model * vec4<f32>(in.normal, 0.0)).xyz;
	// in.color.rgb is baked linear vertex color; alpha weights how much the
	// per-instance color tints it.
	out.color = in.color.rgb * mix(vec3<f32>(1.0), in.inst_color.rgb, in.color.a);
	out.leaf = in.color.a * in.custom.x;
	out.local = in.pos;
	return out;
}

@fragment
fn fs_main(in: PropOut) -> @location(0) vec4<f32> {
	let n = normalize(in.normal);
	var lit = stylized_light(in.color, n, 0.22, 0.03);
	if (in.leaf > 0.5) {
		// Soft, warm upper leaves over cooler undersides. Pigment marks use
		// local coordinates so they stay attached when instances rotate.
		let uv = in.local.xz + vec2<f32>(0.31,-0.66)*in.local.y;
		let patch = value_noise2(uv*4.2);
		let dots = value_noise2((in.local.xz + vec2<f32>(-0.64,0.72)*in.local.y)*10.0 + vec2<f32>(patch,0.0));
		let dabs = smoothstep(0.51,0.69,patch*0.45+dots*0.55);
		let sun = smoothstep(-0.55,0.91,dot(n,scene.sun_dir.xyz));
		let shade = mix(vec3<f32>(0.40,0.46,0.60),vec3<f32>(1.18,1.09,0.93),sun);
		let detail = 0.85 + patch*0.16 + dabs*0.24;
		let eye = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
		let rim = pow(1.0-clamp(dot(n,eye),0.0,1.0),3.0);
		lit = in.color * (shade*detail + vec3<f32>(0.24,0.16,0.06)*rim*sun);
	}
	lit = sky_distance_fog(lit, in.world_pos);
	return vec4<f32>(linear_to_srgb(lit), 1.0);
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

// Compile-time references keep the shader strings visibly tied to render3d's
// camera declaration.
var _ = render3d.CameraWGSL
