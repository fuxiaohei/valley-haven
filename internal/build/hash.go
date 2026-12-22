package build

import "math"

// keyMix is the deterministic fingerprint mixer shared by structure keys.
func keyMix(h, v uint64) uint64 {
	h ^= v
	h *= 0x9e3779b97f4a7c15
	h ^= h >> 29
	return h
}

func keyFloat(h uint64, v float32) uint64 {
	return keyMix(h, uint64(math.Float32bits(v)))
}

func hashCells(cells []GridCell) uint64 {
	h := uint64(0x6d5a56d2c7e1a9f3)
	for _, c := range cells {
		h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
	}
	return keyMix(h, uint64(len(cells)))
}

// HashBoundaryOptions fingerprints one structure's boundary configuration.
func HashBoundaryOptions(h uint64, o BoundaryOptions) uint64 {
	var flags uint64
	if o.Smooth {
		flags |= 1
	}
	if o.Organic {
		flags |= 2
	}
	h = keyMix(h, flags)
	h = keyMix(h, uint64(uint32(o.CornerCuts)))
	h = keyFloat(h, o.Simplify)
	return h
}

// HashStructureSites fingerprints one structure kind for cache checks.
// Structures are overlays and do not alter terrain or natural prop placement.
func HashStructureSites(h uint64, kind StructureKind, s *Sites) uint64 {
	if s == nil {
		return h
	}
	found := false
	for _, st := range s.Structures {
		if st.Kind != kind {
			continue
		}
		if !found {
			h = keyMix(h, 0x51a7e5c3^uint64(kind)*0x9e37)
			found = true
		}
		h = keyMix(h, st.Seed)
		h = HashBoundaryOptions(h, st.Boundary)
		h = keyMix(h, uint64(len(st.Cells)))
		for _, c := range st.Cells {
			h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
		}
	}
	return h
}
