package mapgen

// gridCount, cellSize and gridIndex are the legacy 240 m grid helpers for
// hand-built legacy-layout test maps. Production paths use the map's Layout.
const (
	gridCount = GridResolution + 1
	cellSize  = WorldSize / GridResolution
)

func gridIndex(ix, iz int) int { return iz*gridCount + ix }
