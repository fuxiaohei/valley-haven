package mapgen

import (
	"runtime"
	"sync"
)

// smoothNoiseRes is the resolution of the cached low-frequency noise fields.
// They are sampled from smooth fbm functions whose highest octave still has
// several samples per cycle at 1024², then bilinearly upsampled for the 3072²
// albedo. This keeps the full texture resolution while cutting most per-pixel
// fbm work.
const smoothNoiseRes = 1024

type smoothNoiseFields struct {
	macro []float32
	meso  []float32
	shade []float32
	band  []float32
}

type smoothNoiseKey struct {
	seed    uint64
	version int
}

var (
	smoothNoiseMu    sync.Mutex
	smoothNoiseCache = make(map[smoothNoiseKey]*smoothNoiseFields)
)

// smoothNoiseFor returns the cached seed- and layout-dependent smooth noise
// fields. The cache keeps the two most recently used keys (about 33 MB at
// 1024²); layouts never share a cache entry even for the same seed.
func smoothNoiseFor(seed uint64, l Layout) *smoothNoiseFields {
	key := smoothNoiseKey{seed: seed, version: l.Version}
	smoothNoiseMu.Lock()
	if f, ok := smoothNoiseCache[key]; ok {
		smoothNoiseMu.Unlock()
		return f
	}
	smoothNoiseMu.Unlock()

	const res = smoothNoiseRes
	half := l.Half
	f := &smoothNoiseFields{
		macro: make([]float32, res*res),
		meso:  make([]float32, res*res),
		shade: make([]float32, res*res),
		band:  make([]float32, res*res),
	}
	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := worker; j < res; j += workers {
				v := (float32(j)+0.5)/float32(res)*2 - 1
				z := v * half
				for i := 0; i < res; i++ {
					u := (float32(i)+0.5)/float32(res)*2 - 1
					x := u * half
					idx := j*res + i
					f.macro[idx] = fbm(x*0.028+7.1, z*0.028+2.3, seed^0x101, 3)
					f.meso[idx] = fbm(x*0.11+1.9, z*0.11+5.7, seed^0x202, 3)
					f.shade[idx] = fbm(x*0.017+4.4, z*0.017+1.8, seed^0x606, 2)
					f.band[idx] = fbm(x*0.07+1.3, z*0.07+4.9, seed^0x505, 3)
				}
			}
		}(worker)
	}
	wg.Wait()

	smoothNoiseMu.Lock()
	if len(smoothNoiseCache) >= 2 {
		for k := range smoothNoiseCache {
			delete(smoothNoiseCache, k)
			break
		}
	}
	smoothNoiseCache[key] = f
	smoothNoiseMu.Unlock()
	return f
}

// sampleSmoothNoise bilinearly samples a cached smooth noise grid at world
// coordinates. Grid node centers match pixel centers of the same UV mapping,
// so a 1024² preview samples exact nodes while the 3072² albedo interpolates.
func sampleSmoothNoise(grid []float32, x, z float32, l Layout) float32 {
	const res = smoothNoiseRes
	fx := (x+l.Half)/l.Span()*float32(res) - 0.5
	fz := (z+l.Half)/l.Span()*float32(res) - 0.5
	if fx < 0 {
		fx = 0
	} else if fx > float32(res-1) {
		fx = float32(res - 1)
	}
	if fz < 0 {
		fz = 0
	} else if fz > float32(res-1) {
		fz = float32(res - 1)
	}
	ix := int(fx)
	iz := int(fz)
	if ix >= res-1 {
		ix = res - 2
	}
	if iz >= res-1 {
		iz = res - 2
	}
	tx := fx - float32(ix)
	tz := fz - float32(iz)
	i := iz*res + ix
	a := grid[i] + (grid[i+1]-grid[i])*tx
	b := grid[i+res] + (grid[i+res+1]-grid[i+res])*tx
	return a + (b-a)*tz
}
