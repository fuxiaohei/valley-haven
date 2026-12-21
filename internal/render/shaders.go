package render

import "github.com/nsgo-dev/nsgo-game/pkg/render3d"

// sceneUniformSize is the byte size of sceneUniform: five vec4<f32>.
const sceneUniformSize = 80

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
	let painted = textureSample(albedo_tex, albedo_samp, in.uv).rgb;
	let wp = in.world_pos.xz;
	let fine = value_noise2(wp * 1.45) * 0.055 + value_noise2(wp * 0.42 + vec2<f32>(7.1, 3.7)) * 0.055;
	let micro = value_noise2(wp * 4.7 + vec2<f32>(1.3, 9.2)) * 0.035;
	var base = painted * (0.93 + fine + micro);
	// Slight warm/cool drift with macro noise so open ground is never flat.
	let drift = value_noise2(wp * 0.16 + vec2<f32>(2.4, 5.1)) - 0.5;
	base = base * vec3<f32>(1.0 + drift * 0.07, 1.0 + drift * 0.04, 1.0 - drift * 0.03);
	var lit = stylized_light(base, in.normal, 0.22, 0.0);
	lit = sky_distance_fog(lit, in.world_pos);
	return vec4<f32>(linear_to_srgb(lit), 1.0);
}
`

// waterWGSL draws the flat water surface at the lake level. Depth and shore
// come from the generated water map; water only shows where the terrain lies
// below it because the terrain depth buffer occludes the rest.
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

	// Reference water: turquoise shallows fading into clear teal-blue depth.
	let shallow = srgb_to_linear(vec3<f32>(0.34, 0.80, 0.73));
	let midcol = srgb_to_linear(vec3<f32>(0.035, 0.62, 0.71));
	let deepcol = srgb_to_linear(vec3<f32>(0.01, 0.40, 0.58));
	var col = mix(shallow, midcol, smoothstep(0.03, 0.30, depth));
	col = mix(col, deepcol, smoothstep(0.34, 0.95, depth));

	// Slow small ripples for diffuse variation and a fine sun glint.
	let wx = sin(wp.x * 0.95 + t * 0.85) + sin(wp.x * 0.37 - wp.y * 1.13 + t * 0.55) * 0.7;
	let wz = cos(wp.y * 1.05 - t * 0.72) + sin(wp.x * 0.71 + wp.y * 0.52 + t * 0.43) * 0.7;
	let n = normalize(vec3<f32>(wx * 0.045, 1.0, wz * 0.045));
	let l = normalize(scene.sun_dir.xyz);
	let v = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
	let hvec = normalize(l + v);
	let spec = pow(max(dot(n, hvec), 0.0), 260.0) * 0.20;
	let diffuse = 0.92 + 0.08 * max(dot(n, l), 0.0);
	col = col * diffuse + scene.sun_color.rgb * spec;

	// Subtle shimmering caustic light in the shallows, never on deep water.
	let c1 = value_noise2(wp * 0.65 + vec2<f32>(t * 0.12, -t * 0.08));
	let c2 = value_noise2(wp * 1.15 + vec2<f32>(-t * 0.10, t * 0.14));
	let caustic = smoothstep(0.58, 0.86, c1 * 0.55 + c2 * 0.45);
	let shallowMask = 1.0 - smoothstep(0.14, 0.58, depth);
	col += srgb_to_linear(vec3<f32>(0.45, 0.90, 0.84)) * caustic * shallowMask * 0.045;

	// Faint slow ripple bands across the surface.
	let ripple = sin(wp.x * 0.52 + wp.y * 0.35 + t * 0.5) * 0.5 + 0.5;
	let ripple2 = sin(wp.y * 0.83 - wp.x * 0.41 - t * 0.35) * 0.5 + 0.5;
	col *= 0.965 + 0.045 * ripple + 0.020 * ripple2;

	// Soft aqua shallows and a thin broken foam line right at the waterline.
	col = mix(col, srgb_to_linear(vec3<f32>(0.55, 0.90, 0.82)), (1.0 - smoothstep(0.0, 0.12, depth)) * 0.10);
	let foamNoise = value_noise2(wp * 2.4 + vec2<f32>(t * 0.25, -t * 0.18));
	let band = smoothstep(0.0, 0.012, depth) * (1.0 - smoothstep(0.020, 0.050, depth));
	let foam = clamp(band * (0.35 + 0.65 * foamNoise), 0.0, 1.0);
	col = mix(col, srgb_to_linear(vec3<f32>(0.90, 0.97, 0.94)), foam * 0.30);

	// Sparse tiny sparkles near the shore, like the reference's white specks.
	let sparkle = smoothstep(0.940, 0.988, value_noise2(wp * 2.8 + vec2<f32>(-t * 0.4, t * 0.33)));
	col += srgb_to_linear(vec3<f32>(0.85, 0.96, 0.93)) * sparkle * 0.10 * shore;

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
	@location(3) tint: f32,
}

@vertex
fn vs_main(in: PropIn) -> PropOut {
	let model = mat4x4<f32>(in.m0, in.m1, in.m2, in.m3);
	let world = model * vec4<f32>(in.pos, 1.0);
	var out: PropOut;
	out.world_pos = world.xyz;
	out.clip = camera.view_proj * world;
	out.normal = (model * vec4<f32>(in.normal, 0.0)).xyz;
	// in.color.rgb is baked linear vertex color; alpha weights how much the
	// per-instance color tints it.
	out.color = in.color.rgb * mix(vec3<f32>(1.0), in.inst_color.rgb, in.color.a);
	out.tint = in.color.a;
	return out;
}

@fragment
fn fs_main(in: PropOut) -> @location(0) vec4<f32> {
	var n = normalize(in.normal);
	var lit = stylized_light(in.color, n, 0.22, 0.03);
	// A gentle warm rim on sun-facing foliage keeps canopies lively.
	if (in.tint > 0.5) {
		let l = normalize(scene.sun_dir.xyz);
		let to_eye = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
		let rim = pow(1.0 - max(dot(n, to_eye), 0.0), 3.0) * 0.12;
		lit += in.color * scene.sun_color.rgb * rim;
	}
	lit = sky_distance_fog(lit, in.world_pos);
	return vec4<f32>(linear_to_srgb(lit), 1.0);
}
`

// Compile-time references keep the shader strings visibly tied to render3d's
// camera declaration.
var _ = render3d.CameraWGSL
