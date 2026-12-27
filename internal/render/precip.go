package render

import (
	"encoding/binary"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

const (
	precipMaxInstances   = 1000
	precipInstanceStride = 48 // pos vec4 + misc vec4 + world velocity vec4
	precipCellSize       = 2.4
	precipLayers         = 2
	precipFieldHeight    = 16.0
	precipFieldBottom    = -1.0
	// 0.2.4 bounded wind drift: rain moves a little over its short fall, snow
	// drifts farther over its longer one. Both are capped so a looping
	// particle cannot leave its world cell behind.
	precipRainDriftPerSecond = float32(0.85)
	precipSnowDriftPerSecond = float32(0.32)
	precipRainMaxDrift       = float32(1.40)
	precipSnowMaxDrift       = float32(3.20)
)

// precipDraw carries the per-pass particle inputs. slot 0 is used by the main
// scene and the previous side of a season crossfade, slot 1 by the new side,
// so both passes can upload independent instance batches before submit.
type precipDraw struct {
	cam     *scene3d.Camera
	elapsed float32
	surface [4]float32 // rain intensity, snow intensity, wetness, fresh snow
	slot    int
	hide    bool
	wind    environment.Wind
	falling bool
	lowSpec bool
	// 0.2.5 ambient life: this season side's resolved activity weights (the
	// build-preview rule is already folded into them). Drawn after falling and
	// before precipitation in the same scene pass.
	life environment.AmbientLife
	// worldUS is the shared world clock for the bird day/slot schedule (both
	// sides of a season crossfade use the same instant).
	worldUS int64
}

func precipInstanceLayout() gpu.VertexBufferLayout {
	return gpu.VertexBufferLayout{
		Stride:   precipInstanceStride,
		StepMode: gpu.StepInstance,
		Attributes: []gpu.VertexAttribute{
			{Format: gpu.VertexFloat32x4, Offset: 0, Location: 0},
			{Format: gpu.VertexFloat32x4, Offset: 16, Location: 1},
			{Format: gpu.VertexFloat32x4, Offset: 32, Location: 2},
		},
	}
}

func precipHash(seed uint64, cx, cz int64, layer int, salt uint64) uint64 {
	x := seed + 0x9e3779b97f4a7c15
	x ^= uint64(cx) * 0xbf58476d1ce4e5b9
	x ^= uint64(cz) * 0x94d049bb133111eb
	x ^= uint64(int64(layer)+3) * 0xd6e8feb86659fd93
	x ^= salt * 0xa0761d6478bd642f
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func precipUnit(h uint64) float32 {
	return float32(h>>40) / float32(uint64(1)<<24)
}

func precipHashFB(seed uint64, cx, cz int64, layer int, salt uint64) float32 {
	return precipUnit(precipHash(seed, cx, cz, layer, salt))
}

// precipViewFocus returns the horizontal ground focus the orbit camera is
// looking at, plus its eye-to-target distance. It mirrors Draw's fog target
// ray/plane intersection so particles cluster around what the player sees.
func precipViewFocus(cam *scene3d.Camera) (float32, float32, float32) {
	if cam == nil {
		return 0, 0, 60
	}
	fwd := cam.Forward()
	dist := float32(60)
	if fwd.Y < -0.05 {
		if d := (1.5 - cam.Pos.Y) / fwd.Y; d > 0 {
			dist = d
		}
	}
	return cam.Pos.X + fwd.X*dist, cam.Pos.Z + fwd.Z*dist, dist
}

// buildPrecipInstances builds deterministic nearby rain/snow instances on a
// stable world grid around the camera focus. Each cell/layer has a fixed seed
// hash, sub-cell origin, fall speed and phase; playback only rotates the
// cycling position with animation time, so camera moves reuse overlapping
// cells and paused camera turns never redraw random particles. dst may be
// reused between frames; the returned slice has count*precipInstanceStride
// bytes and count is hard-capped by both intensity and the viewport budget.
func buildPrecipInstances(dst []byte, cam *scene3d.Camera, seed uint64, elapsed float32, surface [4]float32, width, height int) ([]byte, int) {
	return buildPrecipInstancesWithWind(dst, cam, seed, elapsed, surface, width, height, environment.Wind{})
}

// buildPrecipInstancesWithWind extends buildPrecipInstances with the shared
// wind. It is the production path; the windless wrapper above keeps the
// existing pure tests and deterministic cell behavior intact.
func buildPrecipInstancesWithWind(dst []byte, cam *scene3d.Camera, seed uint64, elapsed float32, surface [4]float32, width, height int, wind environment.Wind) ([]byte, int) {
	if cam == nil || width <= 0 || height <= 0 {
		return dst[:0], 0
	}
	rain := clamp01F32(surface[0])
	snow := clamp01F32(surface[1])
	kind := float32(0)
	intensity := rain
	if snow > rain {
		kind = 1
		intensity = snow
	}
	if intensity <= 0.002 {
		return dst[:0], 0
	}
	area := float32(width*height) / float32(1440*900)
	if area > 1 {
		area = 1
	}
	if area < 0.20 {
		area = 0.20
	}
	maxBudget := int(float32(precipMaxInstances)*area + 0.5)
	if maxBudget < 64 {
		maxBudget = 64
	}
	if maxBudget > precipMaxInstances {
		maxBudget = precipMaxInstances
	}
	desired := int(float32(maxBudget)*intensity + 0.5)
	if desired > maxBudget {
		desired = maxBudget
	}
	if desired < 12 {
		desired = 12
		if desired > maxBudget {
			desired = maxBudget
		}
	}

	fx, fz, dist := precipViewFocus(cam)
	radius := dist * 0.55
	if radius < 14 {
		radius = 14
	}
	if radius > 44 {
		radius = 44
	}
	half := int(math.Ceil(float64(radius / precipCellSize)))
	if half < 3 {
		half = 3
	}
	side := 2*half + 1
	totalCandidates := side * side * precipLayers
	accept := float32(desired) / float32(totalCandidates)
	if accept > 1 {
		accept = 1
	}
	centerCX := int64(math.Floor(float64(fx / precipCellSize)))
	centerCZ := int64(math.Floor(float64(fz / precipCellSize)))
	needBytes := desired * precipInstanceStride
	if cap(dst) < needBytes {
		dst = make([]byte, needBytes)
	} else {
		dst = dst[:needBytes]
	}
	count := 0
	for layer := 0; layer < precipLayers; layer++ {
		for dz := -half; dz <= half; dz++ {
			for dx := -half; dx <= half; dx++ {
				cx := centerCX + int64(dx)
				cz := centerCZ + int64(dz)
				if precipHashFB(seed, cx, cz, layer, 0x11) >= accept {
					continue
				}
				if count >= desired || count >= precipMaxInstances {
					break
				}
				hx := precipHashFB(seed, cx, cz, layer, 0x23)
				hz := precipHashFB(seed, cx, cz, layer, 0x37)
				phase := precipHashFB(seed, cx, cz, layer, 0x51)
				hspd := precipHashFB(seed, cx, cz, layer, 0x73)
				hsize := precipHashFB(seed, cx, cz, layer, 0x91)
				halpha := precipHashFB(seed, cx, cz, layer, 0xa7)
				x := (float32(cx) + hx) * precipCellSize
				z := (float32(cz) + hz) * precipCellSize
				baseX, baseZ := x, z
				var speed, size, length, alpha float32
				var driftPerSecond float32
				if kind < 0.5 {
					speed = 7.5 + 4.5*hspd
					size = 0.026 + 0.020*hsize
					length = 0.36 + 0.26*precipHashFB(seed, cx, cz, layer, 0xb1)
					alpha = 0.34 + 0.24*halpha
					driftPerSecond = precipRainDriftPerSecond
				} else {
					speed = 1.05 + 0.65*hspd
					size = 0.050 + 0.040*hsize
					length = 0.0
					alpha = 0.50 + 0.26*halpha
					driftPerSecond = precipSnowDriftPerSecond
				}
				fall := elapsed * speed / precipFieldHeight
				yFrac := phase - fall
				yFrac = yFrac - float32(math.Floor(float64(yFrac)))
				y := precipFieldBottom + yFrac*precipFieldHeight
				// One fall's age: 0 at the top, 1 at the bottom. Bounded
				// downwind displacement grows with this age and the shared
				// local wind envelope, not with accumulated world time; a
				// paused camera turn therefore keeps every particle's path.
				ageFrac := 1 - yFrac
				cycleSeconds := precipFieldHeight / speed
				// One fall's horizontal displacement is fixed at its birth: the
				// shared gust envelope is sampled when this fall started, not
				// at the current frame. A fading gust then adds no further
				// drift without pulling a particle that has already moved
				// downwind back upwind. The streak velocity below is the exact
				// derivative of this displacement (zero once the drift cap is
				// reached), so the projected rain direction matches the path.
				birthTime := elapsed - ageFrac*cycleSeconds
				envBirth := environment.WindEnvelopeAt(wind, birthTime, baseX, baseZ)
				wdx, wdz := wind.LocalDir()
				driftSpeed := driftPerSecond * envBirth
				drift := driftSpeed * ageFrac * cycleSeconds
				maxDrift := precipRainMaxDrift
				if kind >= 0.5 {
					maxDrift = precipSnowMaxDrift
				}
				clamped := false
				if drift > maxDrift {
					drift = maxDrift
					clamped = true
				}
				velX, velZ := wdx*driftSpeed, wdz*driftSpeed
				if clamped {
					velX, velZ = 0, 0
				}
				x = baseX + wdx*drift
				z = baseZ + wdz*drift
				if kind >= 0.5 {
					// Keep the old gentle snow wobble as a small secondary
					// motion on top of the shared wind drift; calm removes the
					// wind displacement but not this existing flutter.
					sway := math.Sin(float64(elapsed)*1.15+float64(phase)*6.2831853+float64(hx)*4.7) * 0.20
					x += float32(sway)
					z += float32(math.Cos(float64(elapsed)*0.83+float64(hz)*5.1) * 0.08)
				}
				off := count * precipInstanceStride
				putPrecip4 := func(at int, a, b, c, d float32) {
					binary.LittleEndian.PutUint32(dst[at+0:], math.Float32bits(a))
					binary.LittleEndian.PutUint32(dst[at+4:], math.Float32bits(b))
					binary.LittleEndian.PutUint32(dst[at+8:], math.Float32bits(c))
					binary.LittleEndian.PutUint32(dst[at+12:], math.Float32bits(d))
				}
				putPrecip4(off, x, y, z, kind)
				putPrecip4(off+16, size, length, alpha, phase)
				// World velocity is the same trajectory derivative used for
				// the drift above, so rain streaks can project the actual
				// fall+wind direction in the vertex shader.
				putPrecip4(off+32, velX, -speed, velZ, 0)
				count++
			}
		}
	}
	return dst[:count*precipInstanceStride], count
}

func (r *Renderer) drawPrecipitation(pass *gpu.RenderPass, sceneGroup *gpu.BindGroup, res *mapResources, p precipDraw) {
	if r == nil || pass == nil || res == nil || p.hide || r.precipPipe == nil || !r.precipPipe.Valid() {
		return
	}
	if p.cam == nil || p.slot < 0 || p.slot >= len(r.precipBufs) {
		return
	}
	if clamp01F32(p.surface[0]) <= 0.002 && clamp01F32(p.surface[1]) <= 0.002 {
		return
	}
	buf := r.precipBufs[p.slot]
	if buf == nil || !buf.Valid() {
		return
	}
	seed := res.params.Seed
	if seed == 0 {
		seed = uint64(mapgen.WorldHalf)
	}
	var count int
	r.precipScratch, count = buildPrecipInstancesWithWind(r.precipScratch, p.cam, seed, p.elapsed, p.surface, r.width, r.height, p.wind)
	if count == 0 {
		return
	}
	r.dev.WriteBuffer(buf, 0, r.precipScratch[:count*precipInstanceStride])
	pass.SetPipeline(r.precipPipe)
	pass.SetBindGroup(0, r.camBuf.BindGroup())
	if sceneGroup != nil {
		pass.SetBindGroup(1, sceneGroup)
	}
	pass.SetVertexBuffer(0, buf, 0)
	pass.DrawInstanced(6, uint32(count), 0, 0)
	r.countDraw(count*2, count)
}

// precipWGSL expands one instanced point into a view-facing streak (rain) or
// soft flake (snow) quad. It is appended to CameraWGSL + commonWGSL so it can
// reuse the scene lighting for weather-aware particle brightness.
const precipWGSL = `
struct PrecipIn {
	@location(0) pos: vec4<f32>,
	@location(1) misc: vec4<f32>,
	@location(2) vel: vec4<f32>,
}

struct PrecipOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) uv: vec2<f32>,
	@location(1) color: vec4<f32>,
	@location(2) shape: f32,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32, in: PrecipIn) -> PrecipOut {
	var corners = array<vec2<f32>, 6>(
		vec2<f32>(-1.0, -1.0), vec2<f32>(1.0, -1.0), vec2<f32>(-1.0, 1.0),
		vec2<f32>(-1.0, 1.0), vec2<f32>(1.0, -1.0), vec2<f32>(1.0, 1.0)
	);
	let corner = corners[vid];
	let kind = in.pos.w;
	let size = in.misc.x;
	let streak = in.misc.y;
	let alpha = in.misc.z;
	let seed = in.misc.w;
	let center_view = camera.view * vec4<f32>(in.pos.xyz, 1.0);
	var offset = vec2<f32>(0.0);
	if (kind < 0.5) {
		// Project the actual world fall+wind velocity into view space and
		// orient the streak along it. When the camera looks nearly straight
		// down the trajectory, the projected 2D length collapses; fall back to
		// a short, gently tilted vertical dash rather than normalising zero.
		let vel_view = camera.view * vec4<f32>(in.vel.xyz, 0.0);
		let planar = length(vel_view.xy);
		let fallback = normalize(vec2<f32>(0.12, 1.0));
		let facing = smoothstep(0.55, 2.20, planar);
		let projected = select(fallback, vel_view.xy / max(planar, 0.0001), planar > 0.0001);
		let dir = normalize(mix(fallback, projected, facing));
		let perp = vec2<f32>(-dir.y, dir.x);
		let streak_len = streak * mix(0.42, 1.0, facing);
		offset = dir * (corner.y * streak_len * 0.5) + perp * (corner.x * size);
	} else {
		// Small low-alpha snow flake with a gentle lateral wobble. The shared
		// wind drift is already baked into in.pos.xz.
		let wobble = 0.14 * sin(seed * 31.0 + scene.misc.x * 1.7);
		offset.x = (corner.x + corner.y * wobble) * size;
		offset.y = corner.y * size * 0.92;
	}
	var view_pos = center_view;
	view_pos.x += offset.x;
	view_pos.y += offset.y;
	var out: PrecipOut;
	out.clip = camera.proj * view_pos;
	out.uv = corner;
	let light = clamp(scene.ambient.rgb * 1.55 + scene.sun_color.rgb * 0.28, vec3<f32>(0.18), vec3<f32>(1.10));
	let tint = select(vec3<f32>(0.70, 0.82, 0.94), vec3<f32>(0.94, 0.97, 1.0), kind > 0.5);
	out.color = vec4<f32>(linear_to_srgb(tint * light), alpha);
	out.shape = kind;
	return out;
}

@fragment
fn fs_main(in: PrecipOut) -> @location(0) vec4<f32> {
	var a = in.color.a;
	if (in.shape > 0.5) {
		let r = length(in.uv);
		a *= 1.0 - smoothstep(0.38, 1.0, r);
	} else {
		let edge = 1.0 - smoothstep(0.30, 1.0, abs(in.uv.x));
		let ends = 1.0 - smoothstep(0.70, 1.0, abs(in.uv.y));
		a *= edge * ends;
	}
	if (a <= 0.012) {
		discard;
	}
	return vec4<f32>(in.color.rgb, a);
}
`
