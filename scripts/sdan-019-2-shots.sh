#!/usr/bin/env bash
# Re-render all 0.1.9-2 final comparison originals (seed 427, spring, 10:05,
# paused, fixed cameras/sites) into OUT (default .shots/sdan/0.1.9-2/r01/final).
# Only calls the macOS target test runner; no extra dependencies.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

out="${1:-.shots/sdan/0.1.9-2/r01/final}"
mkdir -p "$out/.tmp"
out=$(cd "$out" && pwd)
log="$out/../logs/sdan-019-2-shots.log"
mkdir -p "$(dirname "$log")"
: > "$log"

run_art() {
  local scene="$1" file="$2" season="${3:-}" time="${4:-}"
  local dest="$out/$file"
  local suffix=""
  if [ -n "$time" ]; then suffix="-${time//:/}"; fi
  local tmp="$out/.tmp/art-$scene$suffix.png"
  rm -f "$dest" "$tmp"
  env VALLEYHAVEN_ART="$scene" VALLEYHAVEN_SHOT="$tmp" \
    VALLEYHAVEN_ART_SEASON="${season:-4}" \
    go tool nsgo test -target macos -v -run '^TestArtRenders$' ./internal/artreview >>"$log" 2>&1
  mv "$tmp" "$dest"
  echo "ok $file"
}

run_sdan() {
  local scene="$1" file="$2"
  local dest="$out/$file"
  rm -f "$dest"
  env VALLEYHAVEN_SDAN_SCENE="$scene" VALLEYHAVEN_SHOT="$dest" \
    go tool nsgo test -target macos -v -run '^TestSdanCompareRenders$' ./internal/artreview >>"$log" 2>&1
  echo "ok $file"
}

# Five public art scenes (10:05 spring).
run_art village art-village-1005.png
run_art wide art-wide-1005.png
run_art yard art-yard-1005.png
run_art forest art-forest-1005.png
run_art bank art-bank-1005.png

# 0.1.9-2 special cameras.
run_sdan sdan-glade sdan-glade.png
run_sdan sdan-lake sdan-lake.png
run_sdan sdan-cottage-road sdan-cottage-road.png
run_sdan sdan-edge sdan-edge.png

# Season spot checks (early autumn 2 / late autumn 3 / deep winter 6).
run_art village art-village-early-autumn.png 2
run_art village art-village-late-autumn.png 3
run_art village art-village-deep-winter.png 6

# Time-of-day checks (06:20 / 17:30 / 22:00; 10:05 already above).
run_art village art-village-0620.png 4 06:20
run_art village art-village-1730.png 4 17:30
run_art village art-village-2200.png 4 22:00
run_art forest art-forest-0620.png 4 06:20
run_art forest art-forest-1730.png 4 17:30
run_art forest art-forest-2200.png 4 22:00

rmdir "$out/.tmp" 2>/dev/null || true
echo "all final shots rendered into $out"
