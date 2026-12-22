package mapgen

// rng is a small deterministic pseudo-random generator (SplitMix64). It has
// no global state, so the same Seed always produces the same map.
type rng struct {
	state uint64
}

func newRNG(seed uint64) rng {
	return rng{state: seed ^ 0x9e3779b97f4a7c15}
}

func (r *rng) nextUint64() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// float returns a value in [0, 1).
func (r *rng) float() float32 {
	return float32(r.nextUint64()>>40) / float32(1<<24)
}

// rangeFloat returns a value in [lo, hi).
func (r *rng) rangeFloat(lo, hi float32) float32 {
	return lo + (hi-lo)*r.float()
}

// intn returns a value in [0, n).
func (r *rng) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.nextUint64() % uint64(n))
}

func (r *rng) chance(p float32) bool {
	if p <= 0 {
		return false
	}
	if p >= 1 {
		return true
	}
	return r.float() < p
}

// hash2 mixes integer grid coordinates and a seed into a uint64.
func hash2(x, y int32, seed uint64) uint64 {
	h := uint64(uint32(x))*0x9e3779b185ebca87 ^ uint64(uint32(y))*0xc2b2ae3d27d4eb4f
	h ^= seed * 0x165667b19e3779f9
	h ^= h >> 29
	h *= 0x94d049bb133111eb
	h ^= h >> 32
	return h
}

// hashFloat returns a deterministic value in [0, 1] for integer coordinates.
func hashFloat(x, y int32, seed uint64) float32 {
	return float32(hash2(x, y, seed)>>40) / float32(1<<24)
}

func fade(t float32) float32 {
	return t * t * t * (t*(t*6-15) + 10)
}

func lerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

// valueNoise returns smooth 2D value noise in [0, 1].
func valueNoise(x, y float32, seed uint64) float32 {
	xi := int32(x)
	if float32(xi) > x {
		xi--
	}
	yi := int32(y)
	if float32(yi) > y {
		yi--
	}
	xf := x - float32(xi)
	yf := y - float32(yi)
	u := fade(xf)
	v := fade(yf)
	a := hashFloat(xi, yi, seed)
	b := hashFloat(xi+1, yi, seed)
	c := hashFloat(xi, yi+1, seed)
	d := hashFloat(xi+1, yi+1, seed)
	ab := a + (b-a)*u
	cd := c + (d-c)*u
	return ab + (cd-ab)*v
}

// fbm returns fractal value noise roughly in [0, 1].
func fbm(x, y float32, seed uint64, octaves int) float32 {
	var sum, amp, norm float32
	amp = 1
	norm = 0
	for i := 0; i < octaves; i++ {
		sum += valueNoise(x, y, seed+uint64(i)*0x632be59bd9b4e019) * amp
		norm += amp
		amp *= 0.5
		x *= 2.03
		y *= 2.03
	}
	return sum / norm
}

// ridgedFbm returns sharp-creased ridged noise roughly in [0, 1].
func ridgedFbm(x, y float32, seed uint64, octaves int) float32 {
	var sum, amp, norm float32
	amp = 1
	norm = 0
	for i := 0; i < octaves; i++ {
		n := valueNoise(x, y, seed+uint64(i)*0x9e3779b97f4a7c15)
		n = 1 - abs32(n*2-1)
		n *= n
		sum += n * amp
		norm += amp
		amp *= 0.5
		x *= 2.07
		y *= 2.07
	}
	return sum / norm
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
