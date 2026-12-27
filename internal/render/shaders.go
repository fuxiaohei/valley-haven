package render

import (
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
)

// sceneUniformSize is the byte size of sceneUniform: fourteen vec4<f32>.
const sceneUniformSize = 224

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
	extra: vec4<f32>,
	fog_color: vec4<f32>,
	layout: vec4<f32>,
	day_shadow: vec4<f32>,
	surface: vec4<f32>,
	atmosphere: vec4<f32>,
	wind: vec4<f32>,
	night: vec4<f32>,
}

@group(1) @binding(0) var<uniform> scene: SceneUniform;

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

fn hash22(p: vec2<f32>) -> vec2<f32> {
	var q = fract(p * vec2<f32>(123.34, 456.21));
	q += dot(q, q + 45.32);
	return fract(q * vec2<f32>(q.x + q.y + 0.7, 31.4));
}

// Distance to the nearest Voronoi cell border. Thresholding small values
// produces straight angular plates, useful for stylized ice fractures.
fn voronoi_edge(p: vec2<f32>) -> f32 {
	let n = floor(p);
	let f = fract(p);
	var d1 = 8.0;
	var d2 = 8.0;
	for (var j = -1; j <= 1; j = j + 1) {
		for (var i = -1; i <= 1; i = i + 1) {
			let g = vec2<f32>(f32(i), f32(j));
			let o = hash22(n + g);
			let r = g + o - f;
			let d = dot(r, r);
			if (d < d1) {
				d2 = d1;
				d1 = d;
			} else if (d < d2) {
				d2 = d;
			}
		}
	}
	return sqrt(d2) - sqrt(d1);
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

fn sky_fog_color() -> vec3<f32> {
	// Precomputed per frame in writeScene (sky mixed 0.65/0.35 with the
	// linear cool grey-green haze reference); avoids three pow() calls per
	// fragment in terrain, water and props.
	return scene.fog_color.rgb;
}

// cloud_shadow_direct is the 0.2.3 moving cloud-shadow field: a soft,
// world-space-only value-noise mask that reduces direct light inside a cloud
// and returns 1 outside it (or when the atmosphere strength is zero). The
// same world XZ field is read by terrain, props and water, so the shade slides
// across trees, roofs and the lake together and never follows the screen.
// Strength arrives already gated by daylight and damped by precipitation;
// at most it removes 30% of the direct term (r02 review range 26..30%), never
// the ambient/contact layer.
fn cloud_shadow_direct(world_pos: vec3<f32>) -> f32 {
	let strength = clamp(scene.atmosphere.z, 0.0, 0.30);
	if (strength <= 0.0005) {
		return 1.0;
	}
	let field = (world_pos.xz + scene.atmosphere.xy) * (1.0 / 45.0);
	let large = value_noise2(field);
	let detail = value_noise2(field * 2.17 + vec2<f32>(17.3, 5.1));
	let cover = smoothstep(0.44, 0.62, large * 0.78 + detail * 0.22);
	return 1.0 - strength * cover;
}

// 0.2.4 shared wind helpers. scene.wind = (main axis X, main axis Z, base
// strength, gust phase seed); day_shadow.z carries the slowly turning local
// deflection (radians). The main axis is fixed for the map/override, so the
// cloud field and travelling gust front never rotate with the local sway.
const WIND_GUST_PERIOD: f32 = 16.0;
const WIND_GUST_SPEED: f32 = 6.5;

fn wind_main_axis() -> vec2<f32> {
	let a = scene.wind.xy;
	let l = length(a);
	if (l < 0.001) {
		// Previews and zero-value fixtures have no wind vector; keep the old
		// water ripple axis as a safe fixed fallback so sampling never goes
		// degenerate, while zero strength still removes all new sway.
		return vec2<f32>(0.81, 0.59);
	}
	return a / l;
}

fn wind_local_dir() -> vec2<f32> {
	let c = cos(scene.day_shadow.z);
	let s = sin(scene.day_shadow.z);
	return vec2<f32>(
		scene.wind.x * c - scene.wind.y * s,
		scene.wind.x * s + scene.wind.y * c,
	);
}

// wind_gust_at is the travelling envelope in animation seconds. Along-axis
// distance delays the front by along/WIND_GUST_SPEED; the small per-instance
// phase_jitter only staggers the exact peak and never turns the front.
fn wind_gust_at(world_xz: vec2<f32>, t: f32, phase_jitter: f32) -> f32 {
	let along = dot(world_xz, scene.wind.xy);
	var phase = (t - along / WIND_GUST_SPEED) / WIND_GUST_PERIOD + scene.wind.w + phase_jitter;
	phase = phase - floor(phase);
	return smoothstep(0.36, 0.50, phase) * (1.0 - smoothstep(0.50, 0.64, phase));
}

// wind_strength_at returns the 0..1 ground response used by all swaying
// materials. Background periods keep a quiet share (0.28); the passing gust
// opens the remainder. Zero base strength returns exactly zero so calm has no
// lateral movement anywhere.
fn wind_strength_at(world_xz: vec2<f32>, t: f32, phase_jitter: f32) -> f32 {
	let base = clamp(scene.wind.z, 0.0, 1.0);
	if (base <= 0.0005) {
		return 0.0;
	}
	return base * (0.28 + 0.72 * wind_gust_at(world_xz, t, phase_jitter));
}

// low_fog_density is the 0.2.3 valley fog band: it fills below 1 m above the
// base water level and fades out by 7 m, broken up by low-frequency world
// noise at a different scale from the cloud field. Higher creeks therefore
// stay clear, while ground and roofs sink into the same band.
fn low_fog_density(world_pos: vec3<f32>) -> f32 {
	let strength = clamp(scene.atmosphere.w, 0.0, 1.0);
	if (strength <= 0.0005) {
		return 0.0;
	}
	let rise = world_pos.y - scene.misc.y;
	let altitude = 1.0 - smoothstep(1.0, 7.0, rise);
	if (altitude <= 0.0) {
		return 0.0;
	}
	let p = world_pos.xz * 0.075;
	let band = value_noise2(p + vec2<f32>(4.3, 1.9));
	let breakup = value_noise2(p * 2.6 + vec2<f32>(8.1, 3.3));
	let density = 0.34 + 0.66 * smoothstep(0.28, 0.72, band * 0.66 + breakup * 0.34);
	return strength * altitude * density;
}

// 0.2.5 window light. scene.night = (sunset window progress, sunrise window
// progress, rainy-night warmth, star visibility). A per-house offset (0..1,
// carried in the glass/vestibule material tag) staggers a 15-minute fade
// inside the one-hour dusk or dawn window. Dusk stays 1 through the following
// dawn window, so the (1 - dawn) factor turns the lights off in the morning
// and the product is exactly 0 throughout the day.
fn window_lamp_weight(house_offset: f32) -> f32 {
	let o = clamp(house_offset, 0.0, 1.0);
	let start = o * 0.75;
	let dusk = smoothstep(start, start + 0.25, clamp(scene.night.x, 0.0, 1.0));
	let dawn = smoothstep(start, start + 0.25, clamp(scene.night.y, 0.0, 1.0));
	return dusk * (1.0 - dawn);
}

fn sky_fog_mix(lit: vec3<f32>, world_pos: vec3<f32>, water_boost: f32) -> vec3<f32> {
	let to_eye = camera.eye.xyz - world_pos * camera.eye.w;
	let dist = length(to_eye);
	// scene.fade.z is the camera-target distance + ~22m set by the renderer, so
	// the focal ground stays clear while distant ridges fade into haze. Keep a
	// safe minimum for direct shader tests that leave the field at zero.
	let fog_start = max(scene.fade.z, 1.5);
	let d = max(dist - fog_start, 0.0);
	let fog = clamp(1.0 - exp(-d * scene.sky.a * 5.5), 0.0, 0.48);
	// The last layout.z metres of the square map dissolve into the same cool
	// haze so low camera pitches never expose a hard sand-table edge.
	let edge = min(scene.layout.x - abs(world_pos.x), scene.layout.x - abs(world_pos.z));
	let edge_fog = (1.0 - smoothstep(0.0, scene.layout.z, edge)) * scene.layout.w;
	// 0.2.3: the added low fog and distant air stay capped near the operating
	// focus (about 0.10 ground / 0.15 lake at the target) and open smoothly with
	// distance. The original edge band still wins via the same final max.
	let near_cap = mix(0.10, 0.22, smoothstep(0.0, 110.0, d)) * (1.0 + water_boost);
	let local_cap = min(low_fog_density(world_pos) * near_cap, 0.34);
	// r02: aerial perspective is a bounded ADDITIVE term on top of the existing
	// distance fog. Taking max(fog, aerial) swallowed it completely (spring's
	// 0.00082 fog rate at d=80 m: fog 30.29% > aerial 1.71%). Fold the aerial
	// weight into the distance coverage instead; it still backs off when the
	// weather fog is already thick (max 30% damping at the 0.48 fog cap). The
	// day_shadow.y gate is 1 in the live scene and 0 for previews / the
	// art-review effects-off fixture, keeping the pre-0.2.3 baseline intact.
	let aerial = smoothstep(5.0, 120.0, d) * 0.10 * scene.day_shadow.y
		* (1.0 - 0.30 * clamp(fog / 0.48, 0.0, 1.0));
	let distance_air = min(fog + aerial * (1.0 - fog), 0.52);
	let combined = max(distance_air, local_cap);
	let final_fog = max(combined, edge_fog);
	return mix(lit, sky_fog_color(), final_fog);
}

fn sky_distance_fog(lit: vec3<f32>, world_pos: vec3<f32>) -> vec3<f32> {
	return sky_fog_mix(lit, world_pos, 0.0);
}

fn sky_distance_fog_water(lit: vec3<f32>, world_pos: vec3<f32>, boost: f32) -> vec3<f32> {
	return sky_fog_mix(lit, world_pos, boost);
}

fn stylized_light(base: vec3<f32>, normal: vec3<f32>, wrap: f32, hemi_lift: f32, direct: f32) -> vec3<f32> {
	let n = normalize(normal);
	let l = normalize(scene.sun_dir.xyz);
	let ndl = clamp((dot(n, l) + wrap) / (1.0 + wrap), 0.0, 1.0);
	let hemi = mix(vec3<f32>(0.52, 0.58, 0.70), vec3<f32>(0.90, 0.92, 0.88), clamp(n.y * 0.5 + 0.5 + hemi_lift, 0.0, 1.0));
	let ambient = scene.ambient.rgb * hemi;
	let sun = scene.sun_color.rgb * ndl * direct;
	return base * (ambient + sun);
}
`

// terrainWGSL draws the heightfield mesh with the painted albedo texture,
// stylized sun/hemisphere lighting, fine world-space grass detail and fog.
const terrainWGSL = commonWGSL + `
@group(2) @binding(0) var albedo_tex: texture_2d<f32>;
@group(2) @binding(1) var albedo_samp: sampler;
@group(2) @binding(2) var<uniform> shadow_map: vec4<f32>;
@group(2) @binding(3) var shadow_tex: texture_2d<f32>;
@group(2) @binding(4) var shadow_post_tex: texture_2d<f32>;
@group(2) @binding(5) var shadow_samp: sampler;
@group(3) @binding(0) var shade_tex: texture_2d<f32>;
@group(3) @binding(1) var shade_samp: sampler;

fn directional_shadow_coverage(world_xz: vec2<f32>) -> f32 {
	// scene.fade.w gates the directional layer; when off skip sampling so the
	// uninitialised mask targets are never read.
	if (scene.fade.w < 0.5) {
		return 0.0;
	}
	let d = world_xz - shadow_map.xy;
	let uv = vec2<f32>(d.x / (2.0 * shadow_map.z) + 0.5, 0.5 - d.y / (2.0 * shadow_map.z));
	// Out-of-mask samples contribute no directional shadow.
	if (uv.x < 0.0 || uv.x > 1.0 || uv.y < 0.0 || uv.y > 1.0) {
		return 0.0;
	}
	// Large casters use the softer view-fitted mask; thin fence-post shadows
	// come from a higher-resolution mask of the same world rectangle. Taking
	// MAX preserves the single-tint composition across overlaps.
	return max(textureSample(shadow_tex, shadow_samp, uv).r, textureSample(shadow_post_tex, shadow_samp, uv).r);
}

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
	let cloud_direct = cloud_shadow_direct(in.world_pos);
	let fine = value_noise2(wp * 1.45) * 0.040 + value_noise2(wp * 0.42 + vec2<f32>(7.1, 3.7)) * 0.048;
	// Keep the fine world-space micro mottling restrained so close zoom does
	// not turn it into a sandpaper grain over the painted albedo.
	let microFade = 1.0 - smoothstep(0.65, 2.1, length(fwidth(wp * 3.7)));
	let micro = value_noise2(wp * 3.7 + vec2<f32>(1.3, 9.2)) * 0.012 * microFade;
	var base = painted * (0.94 + fine + micro);
	// Slight warm/cool drift with macro noise so open ground is never flat.
	let drift = value_noise2(wp * 0.16 + vec2<f32>(2.4, 5.1)) - 0.5;
	base = base * vec3<f32>(1.0 + drift * 0.07, 1.0 + drift * 0.04, 1.0 - drift * 0.03);
	let season = scene.fade.y;
	if (season > 5.5) {
		// Wind ripples and sparse glints across the snowfield.
		let ripple = value_noise2(wp * vec2<f32>(0.22, 1.35) + vec2<f32>(4.3, 1.1));
		base *= 0.975 + 0.05 * ripple;
		let snowUV = wp * 7.0;
		let glint = smoothstep(0.90, 0.99, value_noise2(snowUV + vec2<f32>(2.7, 8.2))) * (1.0 - smoothstep(0.42, 1.65, length(fwidth(snowUV))));
		base += vec3<f32>(0.035, 0.042, 0.05) * glint;
	}
	// The albedo alpha marks unpainted grass only. r02's GPU grass strokes
	// rotated absolute world coordinates by a spatially wandering angle
	// (ang = 0.38 + warp*1.35), which produced fingerprint/swirl patterns in
	// the meadow. 0.1.5-A removes that directional layer completely; the warm
	// albedo layer already paints subtle fixed blade grain, and only the
	// low-frequency clump colour drift stays here so big lawns are not flat.
	if (texel.a > 0.01) {
		let grassMask = clamp(texel.a, 0.0, 1.0);
		let clump = value_noise2(wp * 0.62 + vec2<f32>(1.9, 4.7)) - 0.5;
		base *= vec3<f32>(1.0 + grassMask * clump * 0.060, 1.0 + grassMask * clump * 0.040, 1.0 - grassMask * clump * 0.030);
	}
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
	let wet = clamp(scene.surface.z, 0.0, 1.0);
	let fresh = clamp(scene.surface.w, 0.0, 1.0);
	let view_dir = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
	let meadow_mask = clamp(texel.a, 0.0, 1.0);
	let hard_surface = 1.0 - meadow_mask;
	// Low-frequency world noise breaks wetness into damp/drier patches rather
	// than a uniform screen tint. Dirt lanes, yards and shore sand (low detail
	// alpha + warm albedo) darken into deep damp earth; grass keeps almost all
	// its brightness with a slight deep-green cast. Snow still applies after
	// the wet base and whitens upward slopes first.
	let wet_patch = value_noise2(wp * 0.23 + vec2<f32>(4.3, 2.1)) * 0.62
		+ value_noise2(wp * 0.71 + vec2<f32>(1.7, 8.4)) * 0.38;
	let dirt_mask = hard_surface * smoothstep(0.10, 0.34, base.r - base.b);
	let grass_wet = wet * meadow_mask;
	let hard_wet = wet * hard_surface;
	let dirt_wet = clamp(wet * dirt_mask * (0.55 + 0.45 * wet_patch) * 1.15, 0.0, 1.0);
	base *= mix(vec3<f32>(1.0), vec3<f32>(0.94, 1.015, 0.89), grass_wet * 0.80);
	base *= 1.0 - 0.10 * hard_wet * (0.65 + 0.35 * wet_patch);
	base = mix(base, base * vec3<f32>(0.64, 0.58, 0.50), dirt_wet);
	let low_snow = value_noise2(wp * 0.105 + vec2<f32>(3.1, 7.4)) * 0.64
		+ value_noise2(wp * 0.37 + vec2<f32>(8.2, 1.6)) * 0.36;
	let up_snow = smoothstep(0.30, 0.90, in.normal.y);
	let snow_cap = select(mix(0.30, 0.64, meadow_mask), mix(0.22, 0.46, meadow_mask), season > 5.5);
	let snow_cover = smoothstep(0.18, 0.94,
		fresh * 1.18 + (low_snow - 0.50) * 0.38 + (up_snow - 0.72) * 0.32)
		* up_snow * snow_cap;
	let snow_col = mix(vec3<f32>(0.72, 0.79, 0.86), vec3<f32>(0.86, 0.90, 0.93), low_snow);
	base = mix(base, snow_col * (0.94 + 0.10 * low_snow), snow_cover);
	// 0.1.9-2 keeps the stylized 0.1.6 2D shadows: a restrained terrain wrap
	// keeps slopes gentle while canopy shade and the directional mask carry
	// the forest-floor contrast.
	var lit = stylized_light(base, in.normal, 0.10, 0.0, cloud_direct);
	// 0.1.6 canopy shade layer: low-frequency coverage built from the live
	// tree crowns darkens the forest floor one step below the lawn. The map is
	// clamped, so dense forest bottoms out instead of staining black.
	let shade = textureSample(shade_tex, shade_samp, in.uv).r;
	lit *= 1.0 - 0.26 * shade;
	let wet_sheen = pow(1.0 - clamp(dot(normalize(in.normal), view_dir), 0.0, 1.0), 2.0);
	let sheen_light = scene.ambient.rgb * 0.55 + scene.sun_color.rgb * 0.30 * cloud_direct;
	let sheen_amt = mix(0.016, 0.044, hard_surface)
		+ dirt_mask * 0.035 * (0.45 + 0.55 * wet_patch);
	lit += sheen_light * wet * sheen_amt * (0.35 + 0.65 * wet_sheen)
		* (1.0 - 0.55 * snow_cover);
	lit = sky_distance_fog(lit, in.world_pos);
	// The scene alpha channel accumulates directional shadow coverage directly
	// in the terrain pass (MAX blend); the contact layer MAX-blends its own
	// coverage on top, and the apply pass restores opaque alpha before props.
	return vec4<f32>(linear_to_srgb(lit), directional_shadow_coverage(in.world_pos.xz));
}
`

// waterWGSL shades the lake and its sloping tributary. scene.misc.zw points
// upstream; increasing the phase over time moves the crests toward the lake.
const waterWGSL = commonWGSL + `
const WATER_MODE: i32 = 0;
@group(2) @binding(0) var water_tex: texture_2d<f32>;
@group(2) @binding(1) var water_samp: sampler;

fn water_env_light(direct: f32) -> vec3<f32> {
	let amb = scene.ambient.rgb;
	let key = scene.sun_color.rgb;
	return (amb * 0.85 + key * 0.62 * direct) * vec3<f32>(1.12, 1.18, 1.28);
}

// rain_ripples scatters short-lived expanding rings on a stable world XZ
// grid. Each cycle picks a fresh bounded center/radius inside its cell, so a
// ring always fades before reaching a cell edge and is never clipped. The
// antialias width comes from continuous world-coordinate screen footprints
// (never the varying distance-to-center footprint, which spikes when the
// nearest cell center changes) and is clamped so distant pixels cannot bloom
// into thick blobs.
fn rain_ripples(wp: vec2<f32>, t: f32, rain: f32) -> f32 {
	let pixel = clamp(max(fwidth(wp.x), fwidth(wp.y)), 0.0, 0.25);
	if (rain <= 0.01) {
		return 0.0;
	}
	let cell = vec2<f32>(1.6);
	let id = floor(wp / cell);
	let seed = hash22(id + vec2<f32>(11.3, 7.1));
	let active_threshold = clamp(0.06 + 0.52 * rain, 0.0, 0.58);
	let active = select(0.0, 1.0, seed.x < active_threshold);
	if (active <= 0.0) {
		return 0.0;
	}
	let life = mix(1.55, 1.02, rain) * (0.80 + 0.40 * seed.y);
	let phase_time = t / life + seed.x * 13.7 + seed.y * 5.3;
	let cycle = floor(phase_time);
	let phase = fract(phase_time);
	// Keep the hash argument small while still giving every cycle a distinct
	// center, radius and lifetime offset.
	let cyc = cycle - floor(cycle / 2048.0) * 2048.0;
	let rnd = hash22(id * 1.37 + vec2<f32>(cyc * 3.71 + 2.4, cyc * 5.23 + 7.9));
	let rnd2 = hash22(id + vec2<f32>(cyc * 1.31 + 8.6, cyc * 2.17 + 1.2));
	let center = (id + vec2<f32>(0.5)) * cell + (rnd - vec2<f32>(0.5)) * vec2<f32>(0.56, 0.56);
	let max_radius = 0.20 + 0.25 * rnd2.x;
	let radius = (0.04 + 0.96 * phase) * max_radius;
	let d = length(wp - center);
	let edge_w = clamp(pixel * 1.25, 0.008, 0.022);
	let ring = 1.0 - smoothstep(edge_w * 0.55, edge_w * 1.75, abs(d - radius));
	let fade = smoothstep(0.0, 0.10, phase) * (1.0 - phase) * (1.0 - phase);
	let far_fade = 1.0 - smoothstep(0.040, 0.115, pixel);
	return active * ring * fade * far_fade;
}

struct WaterIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct WaterOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world_pos: vec3<f32>,
	@location(1) uv: vec2<f32>,
	@location(2) flow: vec2<f32>,
}

@vertex
fn vs_main(in: WaterIn) -> WaterOut {
	var out: WaterOut;
	out.world_pos = in.pos;
	out.clip = camera.view_proj * vec4<f32>(in.pos, 1.0);
	out.uv = in.uv;
	// Water vertex normal.xz carries this vertex's upstream stream direction.
	out.flow = in.normal.xz;
	return out;
}

@fragment
fn fs_main(in: WaterOut) -> @location(0) vec4<f32> {
	let maps = textureSample(water_tex, water_samp, in.uv);
	let depth = clamp(maps.r, 0.0, 1.0);
	let shore = maps.g;
	let season = scene.fade.y;
	let t = scene.misc.x;
	let wp = in.world_pos.xz;
	let cloud_direct = cloud_shadow_direct(in.world_pos);
	let envLight = water_env_light(cloud_direct);

	if (WATER_MODE == 2) {
		// Deep winter: a frozen lake built in layers — smooth depth-tinted ice,
		// angular Voronoi fracture plates, soft frost bloom and elongated
		// wind-blown snow drifts that gather along the banks.
		let iceT = smoothstep(0.06, 0.88, depth);
		var ice = mix(vec3<f32>(0.36, 0.58, 0.67), vec3<f32>(0.032, 0.16, 0.27), iceT);
		ice = mix(ice, vec3<f32>(0.16, 0.36, 0.47), 0.42 * smoothstep(0.25, 0.75, 1.0 - depth));
		// Broad, soft color bloom inside the thick ice instead of fine noise.
		let bloom = value_noise2(wp * 0.075 + vec2<f32>(1.7, 4.9));
		let bloom2 = value_noise2(wp * 0.19 + vec2<f32>(5.6, 2.4));
		ice *= 0.88 + 0.15 * bloom + 0.07 * bloom2;
		// Angular ice plates: large primary cracks are broken into zones so the
		// lake never reads as one uniform polygon net; smaller fractures stay
		// mostly near the shallow margins and selected stress patches.
		let jitter = vec2<f32>(value_noise2(wp * 0.06 + vec2<f32>(4.1, 2.3)), value_noise2(wp * 0.06 + vec2<f32>(8.7, 6.1))) - 0.5;
		let edgeA = voronoi_edge(wp * 0.075 + jitter * 0.62 + vec2<f32>(3.7, 1.3));
		let edgeB = voronoi_edge(wp * 0.235 + jitter * 0.40 + vec2<f32>(8.1, 5.9));
		let wA = clamp(fwidth(edgeA), 0.0012, 0.030);
		let wB = clamp(fwidth(edgeB), 0.0010, 0.028);
		let crackA = 1.0 - smoothstep(wA * 0.65, wA * 2.4, edgeA);
		let crackB = 1.0 - smoothstep(wB * 0.60, wB * 2.2, edgeB);
		let zoneA = smoothstep(0.36, 0.66, value_noise2(wp * 0.052 + vec2<f32>(6.2, 5.4)));
		let zoneB = smoothstep(0.48, 0.76, value_noise2(wp * 0.10 + vec2<f32>(1.9, 7.3)));
		let edgeBias = 0.55 + 0.45 * zoneA;
		let crack = clamp(crackA * edgeBias * 0.50 + crackB * (0.14 + 0.34 * zoneB + 0.26 * smoothstep(0.55, 0.95, shore)), 0.0, 0.72);
		ice = mix(ice, vec3<f32>(0.12, 0.28, 0.38), crack);
		// Subtle pale halo where fractures catch frost and light.
		let haloA = (1.0 - smoothstep(wA * 1.2, wA * 6.0, edgeA)) * (1.0 - crackA) * zoneA;
		ice = mix(ice, vec3<f32>(0.62, 0.77, 0.84), haloA * 0.17);
		// Pale frosted sheen over shallow ice and around frost bloom.
		let frost = value_noise2(wp * 0.44 + vec2<f32>(2.8, 9.1));
		let bloomFrost = smoothstep(0.48, 0.80, 0.52 * value_noise2(wp * 0.31 + vec2<f32>(5.1, 2.2)) + 0.48 * frost) * (1.0 - iceT * 0.50);
		ice = mix(ice, vec3<f32>(0.58, 0.73, 0.80), bloomFrost * 0.36);
		// Wind-aligned snow drifts elongated along the fixed main wind axis;
		// they gather against the banks and leave broad clear-ice windows open.
		// Deep winter stays static: no flowing ripple phase is added here.
		let iceAxis = wind_main_axis();
		let wAxis = vec2<f32>(dot(wp, iceAxis), dot(wp, vec2<f32>(-iceAxis.y, iceAxis.x)));
		let driftA = 0.62 * value_noise2(wAxis * vec2<f32>(0.11, 0.34) + vec2<f32>(2.3, 7.1)) + 0.38 * value_noise2(wAxis * vec2<f32>(0.27, 0.86) + vec2<f32>(6.6, 3.9));
		let driftB = value_noise2(wAxis * vec2<f32>(0.36, 1.25) + vec2<f32>(9.2, 1.4));
		let snowGrain = value_noise2(wAxis * vec2<f32>(1.35, 4.4) + vec2<f32>(4.8, 3.3));
		let wisp = value_noise2(wAxis * vec2<f32>(0.22, 1.35) + vec2<f32>(4.4, 9.7));
		let shoreSnow = smoothstep(0.44, 0.88, shore + 0.16 * (driftA - 0.5) + 0.05 * (snowGrain - 0.5));
		let driftField = driftA + 0.30 * shoreSnow + 0.10 * (driftB - 0.5) + 0.14 * (wisp - 0.5);
		let snowDepth = smoothstep(0.55, 0.77, driftField);
		let snowAlpha = snowDepth * (0.80 + 0.16 * smoothstep(0.32, 0.78, snowGrain));
		let snowShade = mix(vec3<f32>(0.66, 0.78, 0.88), vec3<f32>(0.93, 0.95, 0.95), smoothstep(0.28, 0.78, 0.55 * driftB + 0.45 * snowGrain));
		ice = mix(ice, snowShade, clamp(snowAlpha, 0.0, 0.96));
		// Feather the snow into the bank.
		ice = mix(ice, vec3<f32>(0.84, 0.90, 0.94), smoothstep(0.84, 0.99, shore + 0.08 * (driftA - 0.5)) * 0.50);
		ice *= envLight;
		let v = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
		let fresnel = pow(1.0 - clamp(v.y, 0.0, 1.0), 3.0);
		ice = mix(ice, scene.sky.rgb, fresnel * 0.16);
		ice = sky_distance_fog(ice, in.world_pos);
		return vec4<f32>(linear_to_srgb(ice), 0.0);
	}

	// Depth governs absorption, while distance to the bank gives the shallows
	// a consistent width on both the steep creek bed and the flat lake floor.
	let surface = value_noise2(wp * 0.85 + vec2<f32>(0.09*t, -0.13*t));
	let water = clamp(0.5 * depth + 0.5 * (1.0 - shore) + 0.055 * (surface-0.5), 0.0, 1.0);
	// 0.1.4 B: emerald-green shallows and a greyer lake blue narrow the
	// luminance jump against bank grass while preserving depth and ripples.
	let pool = mix(vec3<f32>(0.028,0.13,0.135), vec3<f32>(0.020,0.095,0.115), maps.b);
	var col = mix(vec3<f32>(0.045,0.17,0.115), pool, smoothstep(0.12,0.93,water));
	col = mix(col, vec3<f32>(0.16,0.30,0.20), (1.0-smoothstep(0.0,0.135,water))*0.22);

	// Short wind-aligned ripples follow the fixed main axis (never the slowly
	// turning local deflection), so their phase does not rotate or jump. The
	// travelling gust modulates their amplitude and glints; it never feeds the
	// time term of the coordinate. Break the glints into dashes with a second,
	// slower wave instead of a single broad specular spot over the lake.
	let windAxis = wind_main_axis();
	let windCross = vec2<f32>(-windAxis.y, windAxis.x);
	let windNow = wind_strength_at(wp, t, 0.0);
	let axis = vec2<f32>(dot(wp, windAxis), dot(wp, windCross));
	let q = axis * vec2<f32>(1.55,7.5) + vec2<f32>(-0.18*t,0.73*t+surface*1.8);
	let wave = value_noise2(q);
	let chop = value_noise2(q * 0.51 + vec2<f32>(0.42*t,-0.6*t));
	let v = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
	let fresnel = pow(1.0-clamp(v.y,0.0,1.0),3.0);
	let waveGain = 0.72 + 0.58 * windNow;
	let glint = smoothstep(0.86 - 0.028*windNow, 0.97, 0.72*wave+0.28*chop) * (1.0 - 0.55*smoothstep(4.2, 4.9, season));
	col *= 0.88 + 0.14*surface + 0.11*wave*waveGain;
	col = mix(col, mix(scene.sky.rgb, vec3<f32>(0.10,0.20,0.19), 0.45), fresnel*(0.22+0.16*chop));
	col += vec3<f32>(0.76,0.96,1.0) * (0.20*glint*(0.78+0.35*windNow) + 0.010*smoothstep(0.70,0.94,wave));
	let wash = abs(depth - 0.047 - 0.038*surface - 0.015*sin(2.0*t+4.0*surface));
	let foam = (1.0 - smoothstep(0.001,0.021,wash))*smoothstep(0.32,0.76,chop)*shore;
	col = mix(col, vec3<f32>(0.83,0.98,0.91), foam*0.30);

	// The actual mesh slope controls whitewater. Use falling elevation in
	// the phase as well as plan distance so streaks travel over the lips.
	let face = normalize(cross(dpdx(in.world_pos),dpdy(in.world_pos)));
	let rapid = 1.0 - smoothstep(0.57,0.99,abs(face.y));
	let lift = in.world_pos.y - scene.misc.y;
	let run = smoothstep(0.0,0.32,lift);
	var upstream = in.flow;
	if (length(upstream) < 0.01) {
		upstream = scene.misc.zw;
	}
	let along = dot(wp,upstream) + 0.45*lift;
	let across = dot(wp,vec2<f32>(upstream.y,-upstream.x));
	let streak = value_noise2(vec2<f32>(across*6.2 + surface,along*0.83+t*1.7));
	let crest = value_noise2(vec2<f32>(across*2.6,along*3.3+t*4.2) + streak);
	let spray = smoothstep(0.42,0.79,0.54*streak+0.46*crest);
	let white = run*(0.035+0.10*spray) + rapid*(0.21+0.65*spray);
	col = mix(col,vec3<f32>(0.78,0.96,1.0),clamp(white,0.0,0.95));

	var ripple_gain = 1.0;
	var mist_gain = 1.0;
	if (WATER_MODE == 1) {
		// Early winter: cold slate-blue water with a thin skim of ice along
		// the shallow banks and duller highlights.
		let luma = dot(col, vec3<f32>(0.30, 0.59, 0.11));
		col = mix(vec3<f32>(luma), col, 0.64) * vec3<f32>(0.72, 0.84, 0.98);
		let skimNoise = value_noise2(wp * 0.9 + vec2<f32>(2.6, 5.8));
		let skim = smoothstep(0.24, 0.76, shore + 0.24 * (depth - 0.3) + 0.16 * (skimNoise - 0.5));
		col = mix(col, vec3<f32>(0.62, 0.78, 0.86), clamp(skim, 0.0, 1.0) * 0.78);
		ripple_gain = 1.0 - clamp(skim, 0.0, 1.0) * 0.85;
		mist_gain = 1.0 - clamp(skim, 0.0, 1.0) * 0.85;
	}

	// Open-water rain rings only: deep winter returned in the ice branch above,
	// early-winter thin ice attenuates them, and a stopped rain (surface.x = 0)
	// creates no new rings while wetness lingers. Rings mostly perturb the
	// existing reflection/brightness instead of drawing bright white discs.
	let rain_now = clamp(scene.surface.x, 0.0, 1.0);
	let ripple = rain_ripples(wp, t, rain_now) * ripple_gain;
	let ripple_tint = mix(vec3<f32>(0.52, 0.68, 0.78), scene.sky.rgb, 0.25);
	col *= 1.0 + ripple * (0.04 + 0.045 * rain_now);
	col += ripple_tint * ripple * (0.04 + 0.07 * rain_now);

	col *= envLight;
	// 0.2.3 low fog: only open, low-elevation water gets a slightly stronger
	// mist cap than the 0.10 ground ceiling (about 0.15 at the focus). Thin
	// early-winter ice damps it and high creeks fade it by elevation; the deep
	// winter ice branch returned above with no water-vapour boost.
	let open_water = (1.0 - smoothstep(0.12, 0.62, shore))
		* (0.35 + 0.65 * smoothstep(0.05, 0.55, depth));
	let low_lake = 1.0 - smoothstep(0.4, 2.2, lift);
	let water_boost = clamp(open_water * low_lake * mist_gain, 0.0, 1.0) * 0.5;
	col = sky_distance_fog_water(col, in.world_pos, water_boost);
	return vec4<f32>(linear_to_srgb(col), 0.0);
}
`

// propsWGSL draws instanced low-poly trees, bushes, rocks, grass tufts and
// flowers. Vertex color carries baked shading with alpha as the instance-tint
// weight (1 = foliage tinted by instance color, 0 = fixed trunk/stem color).
const propsWGSL = commonWGSL + `
const PROP_MODE: i32 = 0;
struct PropIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) color: vec4<f32>,
	// Compact 68-byte instance layout: 12 affine matrix floats packed into
	// three vec4s, then colour (unorm8x4) and custom material vec4.
	@location(3) m01: vec4<f32>,
	@location(4) m23: vec4<f32>,
	@location(5) m4: vec4<f32>,
	@location(6) inst_color: vec4<f32>,
	@location(7) custom: vec4<f32>,
}

struct PropOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) world_pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) color: vec3<f32>,
	@location(3) leaf: f32,
	@location(4) local: vec3<f32>,
	@location(5) stone: f32,
	@location(6) straw_u: f32,
	@location(7) yard: f32,
}

@vertex
fn vs_main(in: PropIn) -> PropOut {
	// Rebuild the exact affine columns from the compact packed layout: column
	// w is fixed at 0 and the bottom row is fixed at (0,0,0,1), so no float
	// value changes versus the old 16-float mat4 instance attribute.
	let m0 = vec4<f32>(in.m01.x, in.m01.y, in.m01.z, 0.0);
	let m1 = vec4<f32>(in.m01.w, in.m23.x, in.m23.y, 0.0);
	let m2 = vec4<f32>(in.m23.z, in.m23.w, in.m4.x, 0.0);
	let m3 = vec4<f32>(in.m4.y, in.m4.z, in.m4.w, 1.0);
	let model = mat4x4<f32>(m0, m1, m2, m3);
	var world = model * vec4<f32>(in.pos, 1.0);
	let wind_dir = wind_local_dir();
	let wind_cross = vec2<f32>(-wind_dir.y, wind_dir.x);
	let t = scene.misc.x;
	let is_wheat = in.custom.y > 0.001 && in.custom.y < 0.5;
	let is_meadow = in.custom.y >= 0.5;
	// Trees are the only natural slot with all custom flags clear: rocks use
	// custom.z, buildings use custom.w, grass/wheat use custom.y and fences use
	// the stone flag. Bushes share the tree material but have zero height
	// weight below their low crown, so their roots and leaves stay still.
	let is_tree = in.custom.y <= 0.001 && in.custom.z < 0.5 && in.custom.w < 0.5;
	if (is_wheat) {
		// Farm wheat: most clumps stay quiet in the background; the passing
		// gust opens the sparse subset to a shared downwind bow. The phase and
		// direction come from the clump root, while the fixed main axis makes
		// adjacent rows meet the same front in order.
		let clump = m3.xz;
		let phase = hash21(clump * 0.37 + vec2<f32>(3.1, 7.7)) * 6.2831853;
		let rarity = hash21(clump * 1.13 + vec2<f32>(9.4, 1.7));
		let breath = 0.5 + 0.5*sin(0.31*t + phase*1.8);
		let gust = wind_strength_at(clump, t - 0.12, phase*0.012);
		let active = smoothstep(0.62, 1.02, rarity*0.58 + breath*0.22 + gust*0.82);
		let sway = 0.80 + 0.20*sin(2.0*t + phase*2.6);
		let y = max(in.pos.y, 0.0);
		let bow = (0.86 * in.custom.y * active * gust * sway * y * y);
		let flutter = 0.14 * in.custom.y * active * gust * sin(1.25*t + phase*4.1) * y * y;
		let wheat_delta = wind_dir * bow + wind_cross * flutter;
		world.x += wheat_delta.x;
		world.z += wheat_delta.y;
	} else if (is_meadow) {
		// Grass, flowers and tall stalks: tips move quickly along the wind,
		// roots stay at zero because the weight starts at the local base. A
		// small cross-axis flutter is phase-lagged behind the shared bow.
		let root = m3.xz;
		let phase = hash21(root * 0.71 + vec2<f32>(5.3, 2.9)) * 6.2831853;
		let activity = mix(0.26, 1.0, smoothstep(0.18, 0.86, hash21(root * 1.37 + vec2<f32>(1.7, 8.4))));
		let gust = wind_strength_at(root, t, phase*0.018);
		let y = max(in.pos.y, 0.0);
		let bend = 0.56 + 0.22*sin(2.35*t + phase*6.283) + 0.10*sin(4.1*t + phase*2.7);
		let offset = wind_dir * (0.24 * in.custom.y * activity * gust * bend * y * y)
			+ wind_cross * (0.055 * in.custom.y * activity * gust * sin(2.9*t + phase*5.1) * y * y);
		world.x += offset.x;
		world.z += offset.y;
	} else if (is_tree) {
		// Broadleaf and conifer crowns share one continuous height weight: the
		// trunk base stays fixed, branches bend gradually and the crown top
		// carries the full stroke. A delayed gust sample makes the canopy
		// return a beat after the grass/wheat has already recovered. The
		// conifer instance alpha marker (0.5 vs 1.0) halves its amplitude.
		let root = m3.xz;
		let phase = hash21(root * 0.173 + vec2<f32>(3.1, 7.7)) * 6.2831853;
		let t0 = t - 0.42;
		let gust = wind_strength_at(root, t0, phase*0.012);
		let height_scale = length(vec3<f32>(m1.x, m1.y, m1.z));
		let weight = smoothstep(1.20, 8.60, max(in.pos.y, 0.0));
		let conifer = 1.0 - smoothstep(0.70, 0.98, in.inst_color.a);
		let id = hash21(root * 0.61 + vec2<f32>(8.4, 4.2));
		// World-metre amplitude. height_scale is the length of the model
		// matrix's Y basis (the instance's vertical scale, ~1.0 for these
		// trees); the clear-weather gust envelope at the peak is ~0.51 for the
		// review seed. With 0.15 the median broadleaf crown-top amplitude is
		// ~7 cm (~0.8% of its ~8.5 m height; p90 ~8.8 cm) at that gust peak,
		// and the conifer instance marker (alpha 0.5) halves it. The height
		// weight keeps the root at zero and ramps branches up to the crown top.
		let amplitude = 0.15 * height_scale * (0.85 + 0.30 * id) * gust * weight * mix(1.0, 0.5, conifer);
		let sway = 0.80 + 0.20*sin(1.05*t0 + phase*1.4) + 0.07*sin(2.35*t0 + phase*3.7);
		let tree_delta = wind_dir * (amplitude * sway)
			+ wind_cross * (amplitude * 0.17 * sin(1.7*t0 + phase*3.1));
		world.x += tree_delta.x;
		world.z += tree_delta.y;
		if (in.color.a * in.custom.x > 0.5) {
			// Let the outer leaf tips carry a little extra flutter (cross and
			// along the wind) without opening seams at the weight transition.
			let tip_delta = wind_cross * (amplitude * 0.12 * sin(2.9*t0 + phase*5.3))
				+ wind_dir * (amplitude * 0.06 * sin(4.3*t0 + phase*2.2));
			world.x += tip_delta.x;
			world.z += tip_delta.y;
		}
	}
	var out: PropOut;
	out.world_pos = world.xyz;
	out.clip = camera.view_proj * world;
	out.normal = (model * vec4<f32>(in.normal, 0.0)).xyz;
	// Yards have baked colors: use the spare tint channel for the coordinate
	// along each roof's ridge, preserved across world-space mesh batching.
	out.straw_u = select(-1.0, in.color.a, in.custom.w > 0.5);
	out.yard = in.custom.w;
	let tint = (1.0 - in.custom.w) * in.color.a;
	out.color = in.color.rgb * mix(vec3<f32>(1.0), in.inst_color.rgb, tint);
	out.leaf = in.color.a * in.custom.x;
	out.local = in.pos;
	out.stone = in.custom.z;
	return out;
}

@fragment
fn fs_main(in: PropOut) -> @location(0) vec4<f32> {
	let n = normalize(in.normal);
	let season = scene.fade.y;
	let cloud_direct = cloud_shadow_direct(in.world_pos);
	var lit = stylized_light(in.color, n, 0.12, 0.03, cloud_direct);
	let yardMat = in.straw_u;
	let wet = clamp(scene.surface.z, 0.0, 1.0);
	let fresh = clamp(scene.surface.w, 0.0, 1.0);
	let thatch_roof = in.yard > 0.5 && yardMat > 0.6;
	// 0.2.5 window light state, filled only by the glass/vestibule branch.
	var lamp_offset = 0.0;
	var lamp_strength = 0.0;
	if (PROP_MODE == 0 && in.yard > 0.5) {
		let p = in.world_pos;
		if (yardMat > 0.6) {
			// Combed thatch. Alpha stores the local across-slope coordinate in
			// metres; the downslope run follows world Y on the main roof and
			// world X on the lean-to, matching the normals of each roof.
			let u = (yardMat - 0.75) * 20.0;
			let along = select(p.y, p.x, abs(n.x) > abs(n.z));
			let pixelU = fwidth(u);
			let fibreFade = 1.0 - smoothstep(0.45, 1.5, pixelU*72.0);
			let fineFade = 1.0 - smoothstep(0.55, 1.6, pixelU*150.0);
			let warp = value_noise2(vec2<f32>(u*2.7, along*2.1));
			let clump = value_noise2(vec2<f32>(u*7.5+warp*1.5, along*3.2));
			let patch = value_noise2(vec2<f32>(u*1.55+3.7+warp*0.4, along*0.92));
			let fibre = value_noise2(vec2<f32>(u*72.0+clump*2.8, along*6.2));
			let fine = value_noise2(vec2<f32>(u*150.0+clump*4.2, along*10.5));
			let streak = value_noise2(vec2<f32>(u*24.0+clump*1.5, along*1.8));
			let groove = smoothstep(0.54, 0.76, streak);
			lit *= 0.90 + 0.18*clump + 0.08*(patch-0.5)
				+ 0.24*fibreFade*(fibre-0.5) + 0.07*fineFade*(fine-0.5)
				- 0.08*groove*(0.5+0.5*(1.0-clump));
			lit *= mix(vec3<f32>(1.04,0.99,0.88), vec3<f32>(1.04,1.02,0.97), smoothstep(0.25,0.82,clump));
			// Thatch drinks rainwater and darkens toward a cooler tone without
			// turning glossy; broad dry/wet patches keep the roof from reading
			// as a single flat tint. Roofs also catch fresh snow first because
			// their upward faces pass a lower threshold than ground or fences.
			let roof_patch = smoothstep(0.24, 0.78,
				value_noise2(vec2<f32>(u * 1.1 + along * 0.43 + 2.7, along * 0.75)));
			let roof_wet = wet * mix(0.55, 1.18, roof_patch);
			lit *= 1.0 - 0.36 * roof_wet * (0.62 + 0.38 * clump);
			lit = mix(lit, lit * vec3<f32>(0.80, 0.88, 1.0), clamp(roof_wet, 0.0, 1.0) * 0.48);
			if (fresh > 0.01) {
				let snow_field = value_noise2(vec2<f32>(u * 3.4 + warp * 0.7, along * 1.5));
				let snow_mask = smoothstep(0.06, 0.42,
					fresh * 1.10 + (n.y - 0.48) * 0.36 + (snow_field - 0.5) * 0.18);
				let snow_col = mix(vec3<f32>(0.80, 0.86, 0.92), vec3<f32>(0.94, 0.96, 0.98),
					clamp(0.50 + 0.40 * (clump - 0.5) + 0.20 * (snow_field - 0.5), 0.0, 1.0));
				let snow_lit = stylized_light(snow_col, n, 0.12, 0.03, cloud_direct) * (0.94 + 0.08 * clump - 0.05 * groove);
				lit = mix(lit, snow_lit, snow_mask * 0.94);
			}
		} else if (yardMat > 0.45) {
			// Ridge sod: tiny chlorophyl variation, no timber grain.
			let bladeN = value_noise2(vec2<f32>(p.x*38.0+p.z*19.0, p.y*22.0+p.z*37.0));
			lit *= 0.94 + 0.12*(bladeN-0.5);
			lit *= vec3<f32>(1.02,1.03,0.94);
		} else if (yardMat > 0.41) {
			// Twisted pale cord: light fibres catch the sun on the ridge.
			let strand = value_noise2(vec2<f32>(p.x*74.0+p.z*38.0, p.y*48.0-p.x*17.0));
			lit *= 0.95 + 0.18*(strand-0.5);
			lit *= vec3<f32>(1.07,1.02,0.90);
		} else if (yardMat > 0.30) {
			// Deep window panes and the vestibule: soft reflected sky sheen by
			// day; the warm self-lit contribution is added after wet/snow and
			// before distance fog below. Glass tags sit at 0.360 + step*0.001
			// and vestibule tags at 0.330 + step*0.001 (0..7), so the narrow
			// band stays inside this branch and never reaches plaster, rope,
			// grass or timber.
			let is_glass = yardMat >= 0.345;
			let lamp_index = round(select((yardMat - 0.33) * 1000.0, (yardMat - 0.36) * 1000.0, is_glass));
			lamp_offset = clamp(lamp_index / 7.0, 0.0, 1.0);
			lamp_strength = select(0.20, 1.0, is_glass);
			let sheen = value_noise2(vec2<f32>(p.x*2.4+p.z*1.6, p.y*4.2+p.z*0.8));
			let glint = smoothstep(0.62, 0.88, sheen);
			lit += vec3<f32>(0.040,0.036,0.030) * glint;
			lit *= 0.92 + 0.15*value_noise2(vec2<f32>(p.x*1.3, p.y*1.8));
		} else if (yardMat > 0.26) {
			// Lime plaster: a quiet hand-trowelled surface. Broad warmth keeps
			// the wall readable as a light plane without competing with the
			// actual thatch facets or timber texture.
			let broad = value_noise2(vec2<f32>(p.x*2.1+p.z*1.1, p.y*2.7));
			let trowel = value_noise2(vec2<f32>(p.x*8.0+p.z*3.6, p.y*6.4+p.z*2.2));
			let grainFade = 1.0 - smoothstep(0.55, 1.7, fwidth(p.y)*18.0);
			lit *= 0.955 + 0.075*(broad-0.5) + 0.055*(trowel-0.5) + 0.030*grainFade*(value_noise2(vec2<f32>((p.x-p.z)*27.0, p.y*21.0))-0.5);
			lit *= mix(vec3<f32>(0.985,0.975,0.945), vec3<f32>(1.025,1.005,0.955), smoothstep(0.30,0.78,broad));
		} else if (yardMat > 0.17) {
			// Timber grain runs across each board and stretches along it.
			let vertical = 1.0 - smoothstep(0.4, 0.9, abs(n.y));
			let across = select(p.x, p.z, abs(n.x) > abs(n.z));
			let warp = value_noise2(vec2<f32>(across*4.0, p.y*1.2));
			let streak = value_noise2(vec2<f32>(across*24.0+warp*2.4, p.y*2.6));
			let fine = value_noise2(vec2<f32>(across*57.0+warp*1.8, p.y*6.0));
			let rings = value_noise2(vec2<f32>(across*7.0+warp, p.y*3.4));
			let horiz = value_noise2(vec2<f32>(p.x*21.0+p.z*5.0, p.z*2.8-p.x*1.6));
			let grain = mix(horiz, streak, vertical);
			let grainFine = mix(value_noise2(vec2<f32>(p.x*61.0+p.z*17.0, p.z*7.0-p.x*3.0)), fine, vertical);
			let woodFade = 1.0 - smoothstep(0.45, 1.4, fwidth(p.y)*6.0);
			lit *= 0.92 + 0.11*(rings-0.5) + 0.13*(grain-0.5) + 0.06*woodFade*(grainFine-0.5);
			let warm = smoothstep(0.35, 0.80, value_noise2(vec2<f32>(across*2.2+1.3, p.y*1.3)));
			lit *= mix(vec3<f32>(0.955,0.98,1.02), vec3<f32>(1.045,1.01,0.95), warm);
		} else if (yardMat > 0.04) {
			// Limestone aggregate with warm and cool mottling.
			let broad = value_noise2(vec2<f32>(p.x*2.2+p.z*1.3, p.y*4.4));
			let mid = value_noise2(vec2<f32>((p.x-p.z)*11.0, p.y*14.0+broad*2.1));
			let speck = value_noise2(vec2<f32>((p.x+p.z)*43.0, p.y*47.0));
			let stoneFade = 1.0 - smoothstep(0.6, 2.0, fwidth(p.y*47.0));
			lit *= 0.90 + 0.16*broad + 0.11*(mid-0.5) + 0.11*stoneFade*(speck-0.5);
			lit *= mix(vec3<f32>(0.94,0.97,1.025), vec3<f32>(1.045,1.015,0.955), smoothstep(0.32,0.78,broad));
		}
	}
	if (PROP_MODE != 1 && PROP_MODE != 3 && in.stone > 0.5) {
		// Chiselled limestone: mottled mineral patches, fine grit, thin strata
		// seams and a little damp moss low on shaded faces. Coordinates are
		// local to the block so the grain stays attached as instances rotate.
		let sp = in.local;
		let broad = value_noise2(sp.xz * 1.7 + vec2<f32>(sp.y * 1.3, 3.7));
		let mid = value_noise2(vec2<f32>((sp.x - sp.z) * 4.6, sp.y * 5.2 + broad * 1.8));
		let fine = value_noise2(vec2<f32>((sp.x + sp.z) * 13.0, sp.y * 15.5 + mid * 2.2));
		let strata = value_noise2(vec2<f32>(sp.x * 2.6 + sp.z * 1.4, sp.y * 9.5 + broad * 2.5));
		let seam = smoothstep(0.45, 0.51, strata) * (1.0 - smoothstep(0.51, 0.59, strata));
		let grit = value_noise2(sp.xz * 27.0 + vec2<f32>(sp.y * 21.0, 4.1));
		lit *= 0.72 + 0.34 * broad + 0.30 * (mid - 0.5) + 0.14 * (fine - 0.5) + 0.08 * (grit - 0.5);
		lit *= 1.0 - 0.20 * seam;
		lit *= mix(vec3<f32>(0.90, 0.97, 1.08), vec3<f32>(1.08, 1.02, 0.91), smoothstep(0.32, 0.78, broad));
		// Sink the foot of each boulder into the turf with a soft lower AO.
		lit *= mix(0.78, 1.0, smoothstep(-0.5, 0.35, sp.y));
		let mossNoise = value_noise2(sp.xz * 3.1 + vec2<f32>(sp.y * 4.3, 8.2));
		let moss = smoothstep(0.46, 0.74, mossNoise + 0.16 * n.y) * smoothstep(0.85, -0.35, sp.y) * 0.60;
		let mossLight = (scene.ambient.rgb + scene.sun_color.rgb * 0.55 * cloud_direct);
		lit = mix(lit, vec3<f32>(0.11, 0.21, 0.09) * mossLight, moss);
		if (wet > 0.01) {
			let rock_view = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
			let rock_sheen = pow(1.0 - clamp(dot(n, rock_view), 0.0, 1.0), 3.0);
			let rock_reflect = scene.sky.rgb * 0.45 + scene.ambient.rgb * 0.55;
			lit += rock_reflect * wet * (0.030 + 0.080 * rock_sheen);
		}
	}
	if (PROP_MODE != 2 && PROP_MODE != 3 && in.leaf > 0.5) {
		// Soft, warm upper leaves over cooler undersides. Pigment marks use
		// local coordinates so they stay attached when instances rotate.
		let uv = in.local.xz + vec2<f32>(0.31,-0.66)*in.local.y;
		let patch = value_noise2(uv*3.4);
		let dots = value_noise2((in.local.xz + vec2<f32>(-0.64,0.72)*in.local.y)*6.2 + vec2<f32>(patch,0.0));
		let dabs = smoothstep(0.52,0.74,patch*0.45+dots*0.55);
		let leafSunDir = normalize(scene.sun_dir.xyz);
		let leafWrap = 0.14;
		let ndl = clamp((dot(n, leafSunDir) + leafWrap) / (1.0 + leafWrap), 0.0, 1.0);
		let amb = scene.ambient.rgb;
		let key = scene.sun_color.rgb;
		let hemi = mix(vec3<f32>(0.42, 0.50, 0.66), vec3<f32>(1.0, 1.0, 0.98), clamp(n.y * 0.5 + 0.5, 0.0, 1.0));
		let leafLight = amb * hemi + key * ndl * cloud_direct;
		let sunAmt = smoothstep(-0.55,0.91,dot(n,leafSunDir));
		let detail = 0.86 + patch*0.12 + dabs*0.07;
		let eye = normalize(camera.eye.xyz - in.world_pos * camera.eye.w);
		let rim = pow(1.0-clamp(dot(n,eye),0.0,1.0),3.0);
		// Directional rim light follows direct intensity with no residual
		// floor: at the sun/moon handoff key is zero so the glow fades away
		// before the primary light direction flips.
		let rimGlow = clamp(key.g * 1.3, 0.0, 1.0);
		var leafBase = in.color;
		if (season > 4.5) {
			let snowNoise = value_noise2(in.local.xz * 2.7 + vec2<f32>(in.local.y * 1.9, 3.1));
			if (season > 5.5) {
				// Deep winter: snow settles on upward leaf faces, turning
				// broadleaf crowns white and dusting the conifer tiers. Warm
				// copper crowns resist the snow so they still read as foliage.
				let warm = clamp((leafBase.r - leafBase.b) * 2.4, 0.0, 1.0);
				let snowAmt = smoothstep(0.26, 0.80, n.y + 0.24 * (snowNoise - 0.5)) * 0.78 * (1.0 - 0.72 * warm);
				leafBase = mix(leafBase, vec3<f32>(0.70, 0.79, 0.88), snowAmt);
			} else {
				// Early winter: a light hoarfrost rimes upward leaf faces,
				// strongest on the high slopes.
				let high = smoothstep(11.0, 21.0, in.world_pos.y - scene.misc.y);
				let rime = smoothstep(0.55, 0.95, n.y + 0.2 * (snowNoise - 0.5)) * (0.16 + 0.40 * high);
				leafBase = mix(leafBase, vec3<f32>(0.62, 0.72, 0.80), rime);
			}
		}
		if (wet > 0.01) {
			leafBase *= mix(vec3<f32>(1.0), vec3<f32>(0.87, 0.96, 0.85), wet * 0.80);
		}
		lit = leafBase * (leafLight * detail + vec3<f32>(0.17,0.115,0.045) * rim * sunAmt * rimGlow * cloud_direct);
	} else if (PROP_MODE != 1 && PROP_MODE != 3 && in.stone > 0.5 && season > 5.5) {
		// Snow caps on boulders; trunks keep their bark color.
		let snowNoise = value_noise2(in.local.xz * 3.1 + vec2<f32>(in.local.y * 2.3, 1.7));
		let cap = smoothstep(0.42, 0.88, n.y + 0.22 * (snowNoise - 0.5)) * 0.88;
		let snowLit = stylized_light(vec3<f32>(0.70, 0.79, 0.89), n, 0.12, 0.03, cloud_direct);
		lit = mix(lit, snowLit, cap);
	}
	if (wet > 0.01 && !thatch_roof) {
		// Walls, fences, rocks and grass darken only slightly when wet so
		// timber does not mirror like the puddled ground.
		lit *= 1.0 - 0.045 * wet;
	}
	if (fresh > 0.01 && !thatch_roof) {
		// Outside roofs snow settles only on upward faces and stays sparse, so
		// wall planes, windows and fence silhouettes keep their definition.
		let snow_field = value_noise2(in.world_pos.xz * 1.9 + vec2<f32>(in.world_pos.y * 1.3, 4.7));
		let up_face = smoothstep(0.50, 0.96, n.y + 0.12 * (snow_field - 0.5));
		let snow_cover = smoothstep(0.12, 0.72,
			fresh * 1.04 + (n.y - 0.78) * 0.32 + (snow_field - 0.5) * 0.18) * up_face * 0.42;
		let snow_col = mix(vec3<f32>(0.80, 0.86, 0.92), vec3<f32>(0.92, 0.95, 0.98), snow_field);
		let snow_lit = stylized_light(snow_col, n, 0.12, 0.03, cloud_direct);
		lit = mix(lit, snow_lit, snow_cover);
	}
	if (PROP_MODE == 0 && lamp_strength > 0.01) {
		// 0.2.5 window light: a restrained linear self-glow on the glass and a
		// dimmer version on the recessed vestibule. Added after wet/snow so
		// weather never removes it, and before distance fog so far haze still
		// softens it. Timber, plaster and fences keep their original colour.
		let lamp = window_lamp_weight(lamp_offset);
		let warm = clamp(scene.night.z, 0.0, 1.0);
		let amber = mix(vec3<f32>(1.0, 0.72, 0.40), vec3<f32>(1.0, 0.56, 0.25), warm);
		let glow = amber * (lamp * lamp_strength * 0.62 * (1.0 - 0.12 * warm));
		lit += glow;
	}
	lit = sky_distance_fog(lit, in.world_pos);
	return vec4<f32>(linear_to_srgb(lit), 1.0);
}
`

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
const postWGSL = `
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
@group(1) @binding(0) var scene_tex: texture_2d<f32>;
@group(1) @binding(1) var scene_samp: sampler;

struct PostIn {
	@location(0) pos: vec2<f32>,
	@location(1) uv: vec2<f32>,
}

struct PostOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(in: PostIn) -> PostOut {
	var out: PostOut;
	out.clip = vec4<f32>(in.pos, 0.0, 1.0);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: PostOut) -> @location(0) vec4<f32> {
	let col = textureSample(scene_tex, scene_samp, in.uv).rgb;
	let lum = dot(col, vec3<f32>(0.2126, 0.7152, 0.0722));
	var c = mix(vec3<f32>(lum), col, 0.96);
	// Cooler shadows, warmer highlights.
	let shadowW = 1.0 - smoothstep(0.0, 0.58, lum);
	let highW = smoothstep(0.52, 1.0, lum);
	c += vec3<f32>(-0.012, 0.004, 0.020) * shadowW;
	c += vec3<f32>(0.026, 0.013, -0.015) * highW;
	// Gentle contrast curve and a soft corner vignette.
	c = (c - 0.44) * 1.09 + 0.44;
	let d = (in.uv - vec2<f32>(0.5)) * vec2<f32>(1.0, 0.82);
	let vig = 1.0 - 0.12 * smoothstep(0.28, 0.78, length(d));
	c *= vig;
	return vec4<f32>(clamp(c, vec3<f32>(0.0), vec3<f32>(1.0)), 1.0);
}
`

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
