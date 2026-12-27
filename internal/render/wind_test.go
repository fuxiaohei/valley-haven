package render

import (
	"encoding/binary"
	"math"
	"os"
	"sort"
	"strings"
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func TestWindUniformPackingAndPreviewCalm(t *testing.T) {
	w := environment.Wind{AxisX: 1, AxisZ: 0, Strength: 0.72, GustSeed: 0.25}
	if got := packSceneWind(w); !near4(got, [4]float32{1, 0, 0.72, 0.25}) {
		t.Fatalf("packSceneWind = %v, want axis/strength/seed order", got)
	}
	// Values are clamped at the uniform boundary.
	if got := packSceneWind(environment.Wind{AxisX: 3, AxisZ: 0, Strength: 9, GustSeed: -2}); !near4(got, [4]float32{3, 0, 1, 0}) {
		t.Fatalf("clamped wind = %v, want strength 1 and seed 0", got)
	}
	// Preview stays exactly still: no wind vector, no local turn and no CPU
	// wind state, so asset-preview composition cannot start swaying.
	st := previewSceneState(0.42, mapgen.SeasonSpring)
	if st.wind != ([4]float32{}) || st.windState != (environment.Wind{}) || st.windState.LocalTurn != 0 {
		t.Fatalf("preview wind = %v/%+v, want zero/calm", st.wind, st.windState)
	}
	// 0.2.5 appended the night vec4 after wind: 224 bytes, wind at 192, night at 208.
	if sceneUniformSize != 224 {
		t.Fatalf("sceneUniformSize = %d, want 224", sceneUniformSize)
	}
	for name, src := range map[string]string{"common": commonWGSL, "composite": compositeWGSL, "post": postWGSL} {
		if !strings.Contains(src, "wind: vec4<f32>,") {
			t.Fatalf("%s WGSL missing the appended wind vec4", name)
		}
	}
	drawSrc, err := os.ReadFile("draw.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, need := range []string{
		"put4(192, st.wind[0], st.wind[1], st.wind[2], st.wind[3])",
		"put4(144, light.DayShadow, st.aerial, st.windState.LocalTurn, 0)",
	} {
		if !strings.Contains(string(drawSrc), need) {
			t.Fatalf("scene uniform writer missing layout guard: %s", need)
		}
	}
}

func TestWindFrameTimeOverridesAndCrossfadeSides(t *testing.T) {
	minute := environment.MicrosecondsPerMinute
	noon := int64(10*60+5) * minute
	weather := environment.WeatherLocked(environment.WeatherClear)
	for _, tc := range []struct {
		name string
		mode environment.WindMode
	}{
		{"auto", environment.WindModeAuto},
		{"calm", environment.WindModeCalm},
		{"east", environment.WindModeEast},
		{"gust", environment.WindModeGust},
	} {
		ft := FrameTime{WorldUS: noon, Seed: 427, WindMode: tc.mode}
		want := environment.WindAtMode(427, noon, weather, tc.mode)
		if got := ft.windAt(weather); got != want {
			t.Fatalf("%s FrameTime wind = %+v, want %+v", tc.name, got, want)
		}
		r := &Renderer{}
		st := r.sceneStateAt(ft, mapgen.SeasonSpring, weather, environment.SurfaceState{}, environment.LightingAt(environment.DayFraction(noon), mapgen.SeasonSpring))
		if st.wind != packSceneWind(want) || st.windState != want {
			t.Fatalf("%s scene state wind = %v/%+v, want %v/%+v", tc.name, st.wind, st.windState, packSceneWind(want), want)
		}
		if st.windState.LocalTurn != want.LocalTurn {
			t.Fatalf("%s scene state lost local turn", tc.name)
		}
		if tc.mode == environment.WindModeCalm && (st.wind[2] != 0 || st.windState.Strength != 0 || st.windState.LocalTurn != 0) {
			t.Fatalf("calm scene state still has wind: %+v", st.windState)
		}
		if (tc.mode == environment.WindModeEast || tc.mode == environment.WindModeGust) && (st.wind[0] != 1 || st.wind[1] != 0 || st.windState.LocalTurn != 0) {
			t.Fatalf("%s scene state not fixed +X: %+v", tc.name, st.windState)
		}
	}
	// East/gust also steer the cloud sample sign: the offset delta points to
	// -X, so the shadow pattern moves toward +X like the ground wind.
	for _, mode := range []environment.WindMode{environment.WindModeEast, environment.WindModeGust} {
		x0, z0 := environment.CloudOffsetAtMode(427, noon, mode)
		x1, z1 := environment.CloudOffsetAtMode(427, noon+60*minute, mode)
		if x1 >= x0 || math.Abs(float64(z1-z0)) > 1e-4 {
			t.Fatalf("mode %s cloud offset delta = (%v,%v), want -X only", mode, x1-x0, z1-z0)
		}
	}
}

func TestWindShaderGuards(t *testing.T) {
	for _, need := range []string{
		"fn wind_main_axis() -> vec2<f32>",
		"fn wind_local_dir() -> vec2<f32>",
		"fn wind_gust_at(world_xz: vec2<f32>, t: f32, phase_jitter: f32) -> f32",
		"fn wind_strength_at(world_xz: vec2<f32>, t: f32, phase_jitter: f32) -> f32",
		"let along = dot(world_xz, scene.wind.xy);",
		"return base * (0.28 + 0.72 * wind_gust_at(world_xz, t, phase_jitter));",
		"let windAxis = wind_main_axis();",
		"let windNow = wind_strength_at(wp, t, 0.0);",
		"let waveGain = 0.72 + 0.58 * windNow;",
		"let iceAxis = wind_main_axis();",
	} {
		if !strings.Contains(commonWGSL+waterWGSL, need) {
			t.Fatalf("wind/water shader missing guarded behavior: %s", need)
		}
	}
	if strings.Contains(waterWGSL, "let axis = vec2<f32>(dot(wp,vec2<f32>(0.81,0.59))") ||
		strings.Contains(waterWGSL, "let wAxis = vec2<f32>(dot(wp, vec2<f32>(0.81, 0.59))") {
		t.Fatal("water shader still hard-codes the old short-wave axis")
	}
	for _, need := range []string{
		"let is_wheat = in.custom.y > 0.001 && in.custom.y < 0.5;",
		"let is_meadow = in.custom.y >= 0.5;",
		"let is_tree = in.custom.y <= 0.001 && in.custom.z < 0.5 && in.custom.w < 0.5;",
		"let wind_dir = wind_local_dir();",
		"let gust = wind_strength_at(clump, t - 0.12, phase*0.012);",
		"let gust = wind_strength_at(root, t, phase*0.018);",
		"let t0 = t - 0.42;",
		"let conifer = 1.0 - smoothstep(0.70, 0.98, in.inst_color.a);",
		"let amplitude = 0.15 * height_scale * (0.85 + 0.30 * id) * gust * weight * mix(1.0, 0.5, conifer);",
	} {
		if !strings.Contains(propsWGSL, need) {
			t.Fatalf("props wind shader missing guarded behavior: %s", need)
		}
	}
	if strings.Contains(propsWGSL, "world.xz +=") {
		t.Fatal("props wind shader uses a non-assignable vector swizzle compound assignment")
	}
	// The old independent random wheat direction must be gone.
	for _, bad := range []string{
		"let swayDir = vec2<f32>(cos(phase*1.7), sin(phase*1.7));",
		"dot(m3.xz,vec2<f32>(0.87,0.45))",
	} {
		if strings.Contains(propsWGSL, bad) {
			t.Fatalf("props shader still has per-object random sway: %s", bad)
		}
	}
	for _, need := range []string{
		"let vel_view = camera.view * vec4<f32>(in.vel.xyz, 0.0);",
		"let fallback = normalize(vec2<f32>(0.12, 1.0));",
		"let facing = smoothstep(0.55, 2.20, planar);",
		"let dir = normalize(mix(fallback, projected, facing));",
		"let streak_len = streak * mix(0.42, 1.0, facing);",
	} {
		if !strings.Contains(precipWGSL, need) {
			t.Fatalf("precip shader missing projected-streak guard: %s", need)
		}
	}
	if strings.Contains(precipWGSL, "let slant = 0.18") {
		t.Fatal("precip shader still uses the old screen-fixed rain slant")
	}
	// Falling is one instanced batch and its shader uses the shared alpha
	// pipeline; the source cache order is chunked + stable.
	for _, need := range []string{
		"struct FallingIn {",
		"let fold = select(0.74 + 0.26*abs(tumble), 0.30 + 0.70*abs(tumble), kind > 0.5);",
		"let vein = 1.0 - smoothstep(0.04, 0.24, abs(uv.x)/w);",
		"rgb = sky_distance_fog(rgb, in.world_pos);",
	} {
		if !strings.Contains(fallingWGSL, need) {
			t.Fatalf("falling shader missing 0.2.4 guard: %s", need)
		}
	}
	// The new tree alpha marker is used only as a kind hint, not opacity.
	if !strings.Contains(propsWGSL, "out.color = in.color.rgb * mix(vec3<f32>(1.0), in.inst_color.rgb, tint);") {
		t.Fatal("tree alpha marker accidentally entered the foliage tint path")
	}
}

// TestWindTreeSwayAmplitudeUsesRealScalesAndWind guards the second-review P2
// fix. The shader's height_scale is length(m1.xyz): the model matrix's Y basis
// column, i.e. the instance's vertical scale (~1.0), not the length of a
// 3-component scale vector. The test therefore reads the real treeInstanceScale
// of every broadleaf on the seed-427 early-autumn map and the actual clear-air
// gust envelope (WindEnvelopeAt at the front's peak == wind.Strength, ~0.508),
// instead of a made-up scalar. Target from the review: a typical broadleaf
// crown-top amplitude of 6–9 cm under a normal clear gust, without becoming
// wild in heavy rain.
func TestWindTreeSwayAmplitudeUsesRealScalesAndWind(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 427
	p.Season = mapgen.SeasonEarly
	m := mapgen.Generate(p)
	if m == nil || len(m.Trees) == 0 {
		t.Fatal("seed-427 early-autumn map has no trees for the sway amplitude check")
	}
	clearWeather := environment.WeatherLocked(environment.WeatherClear)
	wind := environment.WindAt(m.Params.Seed, 0, clearWeather)
	if math.Abs(float64(wind.Strength-0.5083)) > 0.01 {
		t.Fatalf("clear seed-427 wind strength = %.4f, want about 0.51 (review fixture)", wind.Strength)
	}

	// Shader amplitude mirror at the crown top: id = hash21(...) is 0..1, so
	// 0.85 + 0.30*id spans 0.85..1.15 and the typical mid value is 1.0. sway
	// (0.80 ± 0.27) and the cross/tip flutter are separate phase terms.
	amplitudes := func(w environment.Wind) (median, p90, worst float32) {
		out := make([]float32, 0, len(m.Trees))
		for i := range m.Trees {
			tr := &m.Trees[i]
			if tr.Kind != mapgen.TreeBroadleaf {
				continue
			}
			ts := treeInstanceScale(tr) // shader height_scale = ts.Y (Y basis length)
			crown := fallingBroadleafCrown(tr)
			weight := smoothstepF32(1.20, 8.60, crown.Top)
			along := tr.Pos.X*w.AxisX + tr.Pos.Z*w.AxisZ
			// The travelling front peaks at this tree at phase 0.5; add whole
			// periods so elapsed stays positive. At that instant the shared
			// envelope equals the base strength (0.28 + 0.72 = 1.0).
			elapsed := (0.5-w.GustSeed)*environment.WindGustPeriodSeconds + along/environment.WindGustSpeed + 4*environment.WindGustPeriodSeconds
			env := environment.WindEnvelopeAt(w, elapsed, tr.Pos.X, tr.Pos.Z)
			if math.Abs(float64(env-w.Strength)) > 1e-4 {
				t.Fatalf("envelope at the gust peak = %.4f, want wind.Strength %.4f", env, w.Strength)
			}
			out = append(out, 0.15*ts.Y*1.0*env*weight)
			// Worst natural tree: largest id factor and the strongest base
			// strength in this weather.
			w := 0.15 * ts.Y * 1.15 * env * weight
			if w > worst {
				worst = w
			}
		}
		if len(out) < 1000 {
			t.Fatalf("only %d broadleaf trees on the map, too few for a distribution check", len(out))
		}
		sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
		at := func(f float64) float32 { return out[int(f*float64(len(out)-1))] }
		return at(0.5), at(0.9), worst
	}

	median, p90, worst := amplitudes(wind)
	clearBroadleaf := 0
	for i := range m.Trees {
		if m.Trees[i].Kind == mapgen.TreeBroadleaf {
			clearBroadleaf++
		}
	}
	t.Logf("clear seed-427 gust peak: median crown-top amplitude=%.1f cm p90=%.1f cm worst=%.1f cm (n=%d broadleaf)", median*100, p90*100, worst*100, clearBroadleaf)
	if median < 0.06 || median > 0.09 {
		t.Fatalf("typical broadleaf crown-top amplitude = %.1f cm, want the review's 6–9 cm band", median*100)
	}
	if p90 > 0.10 {
		t.Fatalf("p90 crown-top amplitude = %.1f cm, upper typical trees should stay below 10 cm", p90*100)
	}

	rainWeather := environment.WeatherLocked(environment.WeatherHeavyRain)
	rainWind := environment.WindAt(m.Params.Seed, 0, rainWeather)
	rainMed, _, rainWorst := amplitudes(rainWind)
	t.Logf("heavy-rain gust peak: median=%.1f cm worst=%.1f cm (strength %.3f)", rainMed*100, rainWorst*100, rainWind.Strength)
	if rainMed > 0.12 || rainWorst > 0.18 {
		t.Fatalf("heavy-rain crown-top sway too large: median=%.1f cm worst=%.1f cm", rainMed*100, rainWorst*100)
	}
}

func precipPositions(t *testing.T, wind environment.Wind, surface [4]float32) [][3]float32 {
	t.Helper()
	cam := precipTestCam(0, 35, 55)
	elapsed := float32(8.0) // gust locked at +X, x≈0 => peak
	data, n := buildPrecipInstancesWithWind(nil, cam, 427, elapsed, surface, 1440, 900, wind)
	if n == 0 {
		t.Fatal("precip drift fixture built no particles")
	}
	out := make([][3]float32, n)
	for i := 0; i < n; i++ {
		off := i * precipInstanceStride
		u := func(at int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(data[off+at:])) }
		out[i] = [3]float32{u(0), u(4), u(8)}
	}
	return out
}

func TestPrecipWindDriftsRainLessThanSnow(t *testing.T) {
	calm := environment.Wind{AxisX: 1, AxisZ: 0, Strength: 0, GustSeed: 0}
	east := environment.Wind{AxisX: 1, AxisZ: 0, Strength: 0.90, GustSeed: 0}
	rain := [4]float32{0.85, 0, 0.6, 0}
	snow := [4]float32{0, 0.90, 0, 0.8}
	rainCalm := precipPositions(t, calm, rain)
	rainWind := precipPositions(t, east, rain)
	snowCalm := precipPositions(t, calm, snow)
	snowWind := precipPositions(t, east, snow)
	if len(rainCalm) != len(rainWind) || len(snowCalm) != len(snowWind) {
		t.Fatal("wind changed the deterministic precipitation count")
	}
	mean := func(a, b [][3]float32, axis int) float32 {
		var sum float32
		for i := range a {
			sum += b[i][axis] - a[i][axis]
		}
		return sum / float32(len(a))
	}
	rainDX := mean(rainCalm, rainWind, 0)
	snowDX := mean(snowCalm, snowWind, 0)
	if rainDX <= 0.08 {
		t.Fatalf("rain did not drift toward +X under east wind: mean dx = %.3f", rainDX)
	}
	if math.Abs(float64(mean(rainCalm, rainWind, 2))) > 0.02 {
		t.Fatalf("east wind produced unexpected rain Z drift: %.3f", mean(rainCalm, rainWind, 2))
	}
	if snowDX <= rainDX*1.4 {
		t.Fatalf("snow drift %.3f is not clearly larger than rain drift %.3f", snowDX, rainDX)
	}
	// Rain's stored world velocity follows the same +X drift, so the projected
	// streak cannot point opposite to the actual trajectory.
	cam := precipTestCam(0, 35, 55)
	data, n := buildPrecipInstancesWithWind(nil, cam, 427, 8, rain, 1440, 900, east)
	if n == 0 {
		t.Fatal("rain velocity fixture built no particles")
	}
	positive, zero, negative := 0, 0, 0
	for i := 0; i < n; i++ {
		off := i*precipInstanceStride + 32
		vx := math.Float32frombits(binary.LittleEndian.Uint32(data[off:]))
		vy := math.Float32frombits(binary.LittleEndian.Uint32(data[off+4:]))
		if vy < -1 {
			switch {
			case vx > 0:
				positive++
			case vx == 0:
				zero++ // born at a gust lull: this fall has not started drifting
			default:
				negative++
			}
		}
	}
	if positive == 0 || negative != 0 {
		t.Fatalf("rain world velocity not aligned with +X drift: positive=%d zero=%d negative=%d", positive, zero, negative)
	}
}

// TestPrecipGustFadeDoesNotReverseFallDrift guards the P2-3 rework: a fall's
// horizontal drift is fixed from the shared gust envelope at its birth, so a
// gust fading after that birth must not pull the particle back upwind. The
// sweep covers a full 16 s gust period at 20 Hz; a particle is the same fall
// only while its y keeps descending (a wrap back to the top is a new birth).
func TestPrecipGustFadeDoesNotReverseFallDrift(t *testing.T) {
	cam := precipTestCam(0, 35, 55)
	wind := environment.Wind{AxisX: 1, AxisZ: 0, Strength: 0.72, GustSeed: 0}
	rain := [4]float32{0.95, 0, 0.6, 0}
	type rec struct{ x, y float32 }
	read := func(elapsed float32) map[uint32]rec {
		data, n := buildPrecipInstancesWithWind(nil, cam, 427, elapsed, rain, 1440, 900, wind)
		out := make(map[uint32]rec, n)
		for i := 0; i < n; i++ {
			off := i * precipInstanceStride
			f := func(at int) float32 {
				return math.Float32frombits(binary.LittleEndian.Uint32(data[off+at:]))
			}
			if f(12) > 0.5 { // rain only; snow keeps its deliberate lattice wobble
				continue
			}
			out[math.Float32bits(f(16+12))] = rec{x: f(0), y: f(4)}
		}
		return out
	}
	prev := read(0)
	matched, advanced, backward := 0, 0, 0
	const dt = float32(0.05)
	for step := 1; step <= 400; step++ {
		cur := read(float32(step) * dt)
		for k, a := range prev {
			b, ok := cur[k]
			if !ok || b.y >= a.y { // disappeared or wrapped to the top: a new fall
				continue
			}
			matched++
			dx := b.x - a.x
			if dx < -1e-5 {
				backward++
			}
			if dx > 1e-4 {
				advanced++
			}
		}
		prev = cur
	}
	t.Logf("gust-fade sweep: steps=400 matched=%d advanced=%d backward=%d", matched, advanced, backward)
	if matched == 0 || advanced == 0 {
		t.Fatalf("drift sweep saw no continuous rain falls: matched=%d advanced=%d", matched, advanced)
	}
	if backward != 0 {
		t.Fatalf("gust fade pulled %d of %d ongoing rain falls backward (upwind)", backward, matched)
	}
}
