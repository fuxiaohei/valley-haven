package worldname

// namePool lists the 40 preset valley names. Each key maps to a localized name
// pair under worldNames.<key> in the app's strings/*.yaml catalogs. The order
// is persisted through seed-based fallbacks for old saves, so append new keys
// or change it only with a migration/test update.
var namePool = []string{
	"morningmist", "pinewatch", "brooksong", "sunwarm",
	"moonwell", "windbell", "deersong", "cloudrest",
	"maplerise", "mistveil", "stonewell", "blossomrun",
	"starfall", "pinewind", "creekbend", "goldenreed",
	"snowcedar", "firefly", "lakemere", "birchlight",
	"mossgrove", "duskglow", "dawnbreak", "rainwhisper",
	"berrywild", "wheatwave", "birdrest", "autumnleaf",
	"springmeadow", "summerbough", "wintergreen", "clearpond",
	"timberbridge", "millwind", "stonebridge", "lanternbrook",
	"honeywood", "sheepfold", "belltone", "farview",
}

// Keys returns a copy of the ordered preset key list so callers cannot modify
// the package's preset pool.
func Keys() []string {
	return append([]string(nil), namePool...)
}

// IsPresetKey reports whether key names a built-in preset valley.
func IsPresetKey(key string) bool {
	for _, candidate := range namePool {
		if candidate == key {
			return true
		}
	}
	return false
}

// Fallback assigns a deterministic preset name from the seed, used for
// CLI-created worlds and older saves that predate world names.
func Fallback(seed uint64) Name {
	if len(namePool) == 0 {
		return Name{}
	}
	return Name{Key: namePool[seed%uint64(len(namePool))]}
}

// Pick picks a preset name starting from the supplied seed value, skipping
// excludeKey whenever another name exists so opening setup or pressing Random
// visibly changes the name. It never reads clocks or random state itself.
func Pick(seed uint64, excludeKey string) Name {
	n := len(namePool)
	if n == 0 {
		return Name{}
	}
	start := int(seed % uint64(n))
	for i := 0; i < n; i++ {
		key := namePool[(start+i)%n]
		if key != excludeKey {
			return Name{Key: key}
		}
	}
	return Name{Key: namePool[0]}
}
