package theme

func rgb(r, g, b float32) Ramp { return Ramp{r, g, b} }

// ValleyPalette is the 0.2.5 baseline palette transcribed value-for-value
// from internal/mapgen/ground.go and ecology.go. Default theme rendering must
// stay byte-identical to the pre-theme baseline.
func ValleyPalette() Palette {
	base := GroundPalette{
		Dry:        rgb(0.610, 0.660, 0.390),
		Light:      rgb(0.570, 0.630, 0.360),
		Mid:        rgb(0.490, 0.590, 0.330),
		Lush:       rgb(0.390, 0.540, 0.310),
		Deep:       rgb(0.290, 0.470, 0.270),
		Sand:       rgb(0.820, 0.760, 0.560),
		WetSand:    rgb(0.640, 0.590, 0.430),
		Under:      rgb(0.190, 0.360, 0.330),
		RockLight:  rgb(0.824, 0.788, 0.714),
		RockMid:    rgb(0.647, 0.616, 0.553),
		RockDark:   rgb(0.435, 0.416, 0.373),
		Snow:       rgb(0.965, 0.957, 0.929),
		SnowShade:  rgb(0.831, 0.843, 0.847),
		ShadowTint: [3]byte{52, 78, 48},
	}

	var p Palette
	for i := range p.Ground {
		p.Ground[i] = base
	}

	// SeasonSpring: neutral-cool spring meadow base.
	spring := base
	spring.Dry = rgb(0.545, 0.635, 0.357)
	spring.Light = rgb(0.518, 0.612, 0.341)
	spring.Mid = rgb(0.455, 0.561, 0.314)
	spring.Lush = rgb(0.365, 0.522, 0.290)
	spring.Deep = rgb(0.275, 0.439, 0.255)
	p.Ground[4] = spring

	summer := base
	summer.Mid = rgb(0.460, 0.610, 0.300)
	p.Ground[1] = summer

	late := base
	late.Light = rgb(0.660, 0.640, 0.360)
	late.Mid = rgb(0.550, 0.570, 0.310)
	p.Ground[3] = late

	earlyWinter := GroundPalette{
		Dry:        rgb(0.760, 0.752, 0.700),
		Light:      rgb(0.704, 0.728, 0.682),
		Mid:        rgb(0.626, 0.674, 0.640),
		Lush:       rgb(0.548, 0.620, 0.596),
		Deep:       rgb(0.466, 0.552, 0.542),
		Sand:       rgb(0.820, 0.800, 0.722),
		WetSand:    rgb(0.640, 0.642, 0.604),
		Under:      rgb(0.228, 0.360, 0.392),
		RockLight:  rgb(0.822, 0.804, 0.764),
		RockMid:    rgb(0.622, 0.624, 0.594),
		RockDark:   rgb(0.420, 0.432, 0.420),
		Snow:       rgb(0.944, 0.952, 0.958),
		SnowShade:  rgb(0.804, 0.852, 0.900),
		ShadowTint: [3]byte{58, 72, 84},
	}
	p.Ground[5] = earlyWinter

	deepWinter := GroundPalette{
		Dry:        rgb(0.800, 0.846, 0.886),
		Light:      rgb(0.880, 0.912, 0.940),
		Mid:        rgb(0.916, 0.938, 0.956),
		Lush:       rgb(0.854, 0.896, 0.934),
		Deep:       rgb(0.774, 0.842, 0.900),
		Sand:       rgb(0.840, 0.872, 0.892),
		WetSand:    rgb(0.672, 0.742, 0.800),
		Under:      rgb(0.402, 0.562, 0.662),
		RockLight:  rgb(0.860, 0.860, 0.852),
		RockMid:    rgb(0.642, 0.672, 0.702),
		RockDark:   rgb(0.422, 0.452, 0.492),
		Snow:       rgb(0.970, 0.974, 0.976),
		SnowShade:  rgb(0.820, 0.880, 0.940),
		DeepDrift:  rgb(0.860, 0.906, 0.946),
		DeepHollow: rgb(0.776, 0.836, 0.886),
		ShadowTint: [3]byte{92, 122, 170},
	}
	p.Ground[6] = deepWinter

	defaultGrass := []uint32{0x7f9b4d, 0x89a558, 0x738e45, 0x91aa5d, 0x819d50}
	springGrass := []uint32{0x849e52, 0x8ea958, 0x7b974d, 0x92ab5c, 0x869f54}
	earlyWinterGrass := []uint32{0xaba57c, 0xb9b288, 0x959571, 0xc3ba90, 0x8e916f}
	deepWinterGrass := []uint32{0xd2d7d3, 0xc4cdce, 0xdfe2db, 0xbcc6c7}
	for i := range p.GrassTufts {
		p.GrassTufts[i] = append([]uint32(nil), defaultGrass...)
	}
	p.GrassTufts[4] = append([]uint32(nil), springGrass...)
	p.GrassTufts[5] = append([]uint32(nil), earlyWinterGrass...)
	p.GrassTufts[6] = append([]uint32(nil), deepWinterGrass...)

	cloneGroups := func(groups [][]uint32) [][]uint32 {
		out := make([][]uint32, len(groups))
		for i := range groups {
			out[i] = append([]uint32(nil), groups[i]...)
		}
		return out
	}
	flowerDefault := [][]uint32{
		{0xf2ead2, 0xefe6cc, 0xeedda0},
		{0xfbd04b, 0xff8867, 0xffb36b},
		{0x9f9afa, 0x8cb6fc, 0xb8c8ff},
	}
	flowerSpring := [][]uint32{
		{0xf2ead2, 0xeedd9e, 0xeadcc0},
		{0xffd7e4, 0xf7a8c4, 0xf3b6c6},
		{0xfbd04b, 0xff9f8a, 0xffc266},
		{0xd9c4ff, 0xb8d4ff, 0xc9bdf2},
	}
	for i := range p.FlowerGroups {
		p.FlowerGroups[i] = cloneGroups(flowerDefault)
	}
	p.FlowerGroups[4] = cloneGroups(flowerSpring)

	stalkDefault := []uint32{0xefd374, 0xdbc251, 0xf8de72}
	stalkEarlyWinter := []uint32{0xb9a676, 0xa79668, 0xc8b585}
	stalkDeepWinter := []uint32{0xb3a07b, 0xa3906c, 0xc2b08b}
	for i := range p.StalkColors {
		p.StalkColors[i] = append([]uint32(nil), stalkDefault...)
	}
	p.StalkColors[5] = append([]uint32(nil), stalkEarlyWinter...)
	p.StalkColors[6] = append([]uint32(nil), stalkDeepWinter...)

	bushDefault := []uint32{0x5a803d, 0x527738, 0x6d9046, 0x648a42, 0x486d38}
	bushSpring := []uint32{0x557a3d, 0x4e7037, 0x648743, 0x577e3b, 0x476936}
	bushEarlyWinter := []uint32{0x8a8763, 0x7c7a5a, 0x998a60, 0xa17c56, 0x6e7257}
	bushDeepWinter := []uint32{0xe9eef0, 0xdbe4e8, 0xf4f5f2, 0xcfdbdf}
	for i := range p.BushColors {
		p.BushColors[i] = append([]uint32(nil), bushDefault...)
	}
	p.BushColors[4] = append([]uint32(nil), bushSpring...)
	p.BushColors[5] = append([]uint32(nil), bushEarlyWinter...)
	p.BushColors[6] = append([]uint32(nil), bushDeepWinter...)

	folDefault := FoliagePalette{
		Green: []uint32{0x4f7a38, 0x5c8840, 0x497336, 0x648e45, 0x547f3c, 0x6a9148, 0x4b773a},
		Gold:  []uint32{0xe2a83b, 0xd48c32, 0xc9762e, 0xdcb04c, 0xcf7f36},
		Rust:  []uint32{0xd9783f, 0xce6a36, 0xc26032, 0xd97e46, 0xb85a2e},
	}
	folSpring := FoliagePalette{
		Green:      []uint32{0x5b7d3b, 0x668b42, 0x527438, 0x6f9448, 0x5d8240, 0x688d45},
		Blossom:    []uint32{0xf6d6de, 0xf2c2d0, 0xf8dde2, 0xedb3c4, 0xf5e4d6},
		Chartreuse: []uint32{0x97a95e, 0xa3b36a, 0x8d9f57, 0xaabd74},
	}
	folEarlyWinter := FoliagePalette{
		Sage:      []uint32{0x7f8d7b, 0x738374, 0x8b9885, 0x6b7b6e, 0x89927f},
		Straw:     []uint32{0xb4aa8c, 0xa89e80, 0xc0b596, 0x9b9174},
		FadedRust: []uint32{0x97745d, 0x8b6955, 0xa27d65, 0x81614f},
	}
	folDeepWinter := FoliagePalette{
		Snow:   []uint32{0xf2f4f2, 0xe5ecef, 0xf8f7f1, 0xdce5eb, 0xeff2f3},
		Copper: []uint32{0xb8895c, 0xaa7850, 0xc49668, 0x9f7049},
	}
	cloneFoliage := func(f FoliagePalette) FoliagePalette {
		out := f
		out.Green = append([]uint32(nil), f.Green...)
		out.Blossom = append([]uint32(nil), f.Blossom...)
		out.Chartreuse = append([]uint32(nil), f.Chartreuse...)
		out.Gold = append([]uint32(nil), f.Gold...)
		out.Rust = append([]uint32(nil), f.Rust...)
		out.Sage = append([]uint32(nil), f.Sage...)
		out.Straw = append([]uint32(nil), f.Straw...)
		out.FadedRust = append([]uint32(nil), f.FadedRust...)
		out.Snow = append([]uint32(nil), f.Snow...)
		out.Copper = append([]uint32(nil), f.Copper...)
		return out
	}
	for i := range p.Foliage {
		p.Foliage[i] = cloneFoliage(folDefault)
	}
	p.Foliage[4] = cloneFoliage(folSpring)
	p.Foliage[5] = cloneFoliage(folEarlyWinter)
	p.Foliage[6] = cloneFoliage(folDeepWinter)

	coniferDefault := []uint32{0x2c5a48, 0x32624f, 0x356a55, 0x27503f, 0x3d745e}
	coniferSpring := []uint32{0x2f5846, 0x355f4c, 0x284d3f, 0x2d5c4c, 0x31624f}
	coniferEarlyWinter := []uint32{0x547663, 0x4b6d5a, 0x5f7f6b, 0x456753, 0x5a7c67}
	coniferDeepWinter := []uint32{0x396558, 0x335e52, 0x416e62, 0x2e564b, 0x3c6a5c}
	for i := range p.Conifers {
		p.Conifers[i] = append([]uint32(nil), coniferDefault...)
	}
	p.Conifers[4] = append([]uint32(nil), coniferSpring...)
	p.Conifers[5] = append([]uint32(nil), coniferEarlyWinter...)
	p.Conifers[6] = append([]uint32(nil), coniferDeepWinter...)

	p.Road = RoadPalette{
		Light: rgb(0.878, 0.776, 0.545),
		Mid:   rgb(0.742, 0.602, 0.372),
		Dark:  rgb(0.494, 0.376, 0.228),
		Deep:  rgb(0.392, 0.300, 0.184),
		Wear:  rgb(0.800, 0.705, 0.520),
	}
	p.Yard = YardPalette{
		Tint:    rgb(0.710, 0.645, 0.425),
		Ring:    rgb(0.405, 0.320, 0.205),
		Trample: rgb(0.555, 0.450, 0.290),
		Path:    rgb(0.850, 0.780, 0.580),
	}
	reedDefault := []uint32{0x6f8f45, 0x5f8240, 0x8ca35a}
	reedSpring := []uint32{0x78994a, 0x6d8e46, 0x93ad62}
	reedEarlyWinter := []uint32{0xb5a980, 0xa59973, 0xc3b78d}
	reedDeepWinter := []uint32{0xc4baa0, 0xb5ab92, 0xd0c7af}
	for i := range p.Reeds {
		p.Reeds[i] = append([]uint32(nil), reedDefault...)
	}
	p.Reeds[4] = append([]uint32(nil), reedSpring...)
	p.Reeds[5] = append([]uint32(nil), reedEarlyWinter...)
	p.Reeds[6] = append([]uint32(nil), reedDeepWinter...)

	previewSpring := PreviewPalette{
		BroadleafA: 0x5d8240, BroadleafB: 0x688d45, Conifer: 0x2f5846, Bush: 0x557a3d, Grass: 0x849e52,
		GroundA: 0x5d794f, GroundB: 0x708a59, GroundC: 0x506e45, Dirt: 0x6d6348,
	}
	p.Preview[0] = previewSpring
	p.Preview[4] = previewSpring
	p.Preview[1] = PreviewPalette{BroadleafA: 0x4f7a38, BroadleafB: 0x648e45, Conifer: 0x2c5a48, Bush: 0x5a803d, Grass: 0x7f9b4d, GroundA: 0x4f7845, GroundB: 0x648a50, GroundC: 0x456c3d, Dirt: 0x6d6348}
	p.Preview[2] = PreviewPalette{BroadleafA: 0x547f3c, BroadleafB: 0xdcb04c, Conifer: 0x2c5a48, Bush: 0x5a803d, Grass: 0x7f9b4d, GroundA: 0x66764a, GroundB: 0x7a8553, GroundC: 0x576a42, Dirt: 0x6d6348}
	p.Preview[3] = PreviewPalette{BroadleafA: 0xdcb04c, BroadleafB: 0xc26032, Conifer: 0x2c5a48, Bush: 0x5a803d, Grass: 0x7f9b4d, GroundA: 0x6e6d48, GroundB: 0x817c52, GroundC: 0x5f5c3e, Dirt: 0x6d5c44}
	p.Preview[5] = PreviewPalette{BroadleafA: 0x7f8d7b, BroadleafB: 0xb4aa8c, Conifer: 0x547663, Bush: 0x8a8763, Grass: 0xaba57c, GroundA: 0x8b8d78, GroundB: 0x9c9b84, GroundC: 0x7b7d6b, Dirt: 0x7a7464}
	p.Preview[6] = PreviewPalette{BroadleafA: 0xf2f4f2, BroadleafB: 0xdce5eb, Conifer: 0x396558, Bush: 0xe9eef0, Grass: 0xd2d7d3, GroundA: 0xdfe5e2, GroundB: 0xeef2ee, GroundC: 0xd2dad8, Dirt: 0x9c9a92}

	// Final farm underlay colours per season. The shared stage/season
	// weights stay in mapgen; only the resulting colours live in the theme.
	p.Farm[0] = FarmPalette{
		BaseA: rgb(0.59, 0.47, 0.23), BaseB: rgb(0.80, 0.67, 0.34),
		Shade: rgb(0.41, 0.33, 0.17), Highlight: rgb(0.93, 0.82, 0.50),
		EdgeSoil: rgb(0.56, 0.48, 0.26), EdgeGreen: rgb(0.47, 0.53, 0.27),
	}
	p.Farm[2] = p.Farm[0]
	p.Farm[4] = FarmPalette{
		BaseA: rgb(0.32, 0.25, 0.165), BaseB: rgb(0.54, 0.43, 0.285),
		Shade: rgb(0.21, 0.16, 0.105), Highlight: rgb(0.66, 0.56, 0.39),
		EdgeSoil: rgb(0.40, 0.33, 0.22), EdgeGreen: rgb(0.42, 0.45, 0.26),
	}
	p.Farm[1] = FarmPalette{
		BaseA: rgb(0.30, 0.30, 0.16), BaseB: rgb(0.49, 0.48, 0.24),
		Shade: rgb(0.19, 0.21, 0.12), Highlight: rgb(0.69, 0.65, 0.35),
		EdgeSoil: rgb(0.43, 0.39, 0.24), EdgeGreen: rgb(0.45, 0.54, 0.26),
	}
	p.Farm[3] = FarmPalette{
		BaseA: rgb(0.44, 0.37, 0.26), BaseB: rgb(0.63, 0.55, 0.39),
		Shade: rgb(0.28, 0.24, 0.17), Highlight: rgb(0.75, 0.68, 0.52),
		EdgeSoil: rgb(0.47, 0.42, 0.30), EdgeGreen: rgb(0.48, 0.47, 0.31),
	}
	p.Farm[5] = FarmPalette{
		BaseA: rgb(0.56, 0.54, 0.46), BaseB: rgb(0.72, 0.70, 0.61),
		Shade: rgb(0.40, 0.40, 0.36), Highlight: rgb(0.82, 0.82, 0.76),
		EdgeSoil: rgb(0.55, 0.54, 0.47), EdgeGreen: rgb(0.56, 0.58, 0.48),
	}
	p.Farm[6] = FarmPalette{
		BaseA: rgb(0.76, 0.82, 0.88), BaseB: rgb(0.90, 0.93, 0.96),
		Shade: rgb(0.58, 0.66, 0.77), Highlight: rgb(0.96, 0.98, 1.0),
		EdgeSoil: rgb(0.72, 0.78, 0.84), EdgeGreen: rgb(0.78, 0.83, 0.88),
	}
	p.RockGain = rgb(1, 1, 1)
	p.UplandRocks = []uint32{0xa3a299, 0x8e9088, 0xb4ae9d, 0x8c8f88}
	p.BankRocks = []uint32{0x898e86, 0x7a827c, 0x93968b, 0x80857e}
	return p
}
