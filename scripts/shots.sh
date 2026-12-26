#!/usr/bin/env bash
# Render Valleyhaven screenshots into a git-ignored directory.
#
# Usage:
#   scripts/shots.sh [name ...]
#
# With no arguments renders every known shot. Set VALLEYHAVEN_SHOT_DIR to
# change the output directory (default: .shots) and VALLEYHAVEN_SEED to
# change the seed (default: 427). PNGs are converted to WebP when cwebp is
# available. Nothing here writes to docs/screenshots/; update that curated set
# by hand only when an intentional visual or UI change should be published.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

out="${VALLEYHAVEN_SHOT_DIR:-.shots}"
seed="${VALLEYHAVEN_SEED:-427}"
mkdir -p "$out"
out=$(cd "$out" && pwd)

render() {
  local name="$1"
  shift
  local png="$out/$name.png"
  env VALLEYHAVEN_SEED="$seed" VALLEYHAVEN_SHOT="$png" "$@" \
    go tool nsgo test -target macos -run TestValleyRenders ./internal/artreview >/dev/null
  if command -v cwebp >/dev/null 2>&1; then
    cwebp -quiet -q 86 "$png" -o "$out/$name.webp"
    rm -f "$png"
  fi
  echo "rendered $out/$name.$([[ -f "$out/$name.webp" ]] && echo webp || echo png)"
}

art_render() {
  local name="$1"
  local scene
  case "$name" in
    art-village) scene=village ;;
    art-wide)    scene=wide ;;
    art-yard)    scene=yard ;;
    art-forest)  scene=forest ;;
    art-bank)    scene=bank ;;
    *)
      echo "unknown art shot: $name" >&2
      exit 2 ;;
  esac
  local png="$out/$name.png"
  local log="$out/.$name.log"
  if ! env VALLEYHAVEN_ART="$scene" VALLEYHAVEN_SHOT="$png" \
    go tool nsgo test -target macos -v -run TestArtRenders ./internal/artreview >"$log" 2>&1; then
    cat "$log" >&2
    exit 1
  fi
  grep -m1 -E "art shot:" "$log" || cat "$log"
  rm -f "$log"
  echo "rendered $png"
}

shot() {
  local name="$1"
  case "$name" in
    art-village|art-wide|art-yard|art-forest|art-bank)
      art_render "$name" ;;
    art)
      for s in art-village art-wide art-yard art-forest art-bank; do
        art_render "$s"
      done ;;
    title)
      render valley-title env VALLEYHAVEN_TITLE=1 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    valley)
      render valley env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    overview)
      render valley-overview env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="0,0,318,-0.62,1.22" ;;
    autumn)
      render valley-autumn env VALLEYHAVEN_SEASON=3 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    noon)
      render valley-noon env VALLEYHAVEN_SEASON=3 VALLEYHAVEN_TIME=12:00 VALLEYHAVEN_TIME_PLAY=0 ;;
    sunset)
      render valley-sunset env VALLEYHAVEN_SEASON=3 VALLEYHAVEN_TIME=17:30 VALLEYHAVEN_TIME_PLAY=0 ;;
    night)
      render valley-night env VALLEYHAVEN_SEASON=3 VALLEYHAVEN_TIME=22:00 VALLEYHAVEN_TIME_PLAY=0 ;;
    early-winter)
      render valley-early-winter env VALLEYHAVEN_SEASON=5 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    deep-winter)
      render valley-deep-winter env VALLEYHAVEN_SEASON=6 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    frozen-lake)
      render valley-frozen-lake env VALLEYHAVEN_SEASON=6 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="-4,-14,70,-0.62,1.05" ;;
    forest)
      render valley-forest env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="-48,22,44,-0.62,0.86" ;;
    lake)
      render valley-lake env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="-4,-14,78,-0.62,1.12" ;;
    spring)
      render valley-spring env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="82,-20,27,-0.62,0.70" ;;
    spring-valley)
      render valley-spring-valley env VALLEYHAVEN_SEASON=4 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    summer)
      render valley-summer env VALLEYHAVEN_SEASON=1 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    dawn)
      render valley-dawn env VALLEYHAVEN_SEASON=4 VALLEYHAVEN_TIME=06:20 VALLEYHAVEN_TIME_PLAY=0 ;;
    pass)
      render valley-pass env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="-102,-39,42,-0.62,0.78" ;;
    ridges)
      render valley-ridges env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_CAM="0,0,270,-0.62,1.12" ;;
    terrain)
      render valley-terrain env VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 VALLEYHAVEN_PANEL=terrain ;;
    cottage)
      render valley-cottage env VALLEYHAVEN_DEMO_SITES=1 VALLEYHAVEN_DEMO_CAM=building VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    farm)
      render valley-farm env VALLEYHAVEN_DEMO_SITES=1 VALLEYHAVEN_DEMO_CAM=farm VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    sites)
      render valley-sites env VALLEYHAVEN_DEMO_SITES=1 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    road)
      render valley-road env VALLEYHAVEN_DEMO_SITES=1 VALLEYHAVEN_DEMO_ROAD=1 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    build-preview)
      render valley-build-preview env VALLEYHAVEN_DEMO_HOVER=1 VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    farm-preview)
      render valley-farm-preview env VALLEYHAVEN_DEMO_HOVER=farm VALLEYHAVEN_TIME=10:05 VALLEYHAVEN_TIME_PLAY=0 ;;
    all)
      for s in title valley overview autumn noon sunset night early-winter deep-winter frozen-lake forest lake spring spring-valley summer dawn pass ridges terrain cottage farm sites road build-preview farm-preview; do
        shot "$s"
      done ;;
    *)
      echo "unknown screenshot: $name" >&2
      exit 2 ;;
  esac
}

if [ "$#" -eq 0 ]; then
  set -- all
fi
for name in "$@"; do
  shot "$name"
done
