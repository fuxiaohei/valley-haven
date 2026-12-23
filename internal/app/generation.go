package app

import (
	"log"
	"time"

	"valleyhaven/internal/mapgen"
)

// genJob / genResult carry parameter snapshots to and from the background
// generator goroutine. The worker never touches UI state directly.
type genJob struct {
	token  uint64
	params mapgen.Params
	detail mapgen.Detail
	base   *mapgen.Map // immutable snapshot to reuse layers from when possible
}

type genResult struct {
	token    uint64
	detail   mapgen.Detail
	m        *mapgen.Map
	duration time.Duration
}

// genTile wraps one streamed albedo tile with the job token that produced it.
type genTile struct {
	token  uint64
	update mapgen.AlbedoTileUpdate
}

// startGenerationWorker launches the single background generator. Requests are
// coalesced to the latest one; stale results are ignored by token in stepLoop.
func (a *valleyApp) startGenerationWorker() {
	if a.genQueue != nil {
		return
	}
	a.genQueue = make(chan genJob, 1)
	a.genDone = make(chan genResult, 1)
	a.genTiles = make(chan genTile, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid)
	a.genStop = make(chan struct{})
	queue, done, tiles, stop := a.genQueue, a.genDone, a.genTiles, a.genStop
	go func() {
		for {
			select {
			case <-stop:
				return
			case job := <-queue:
				start := time.Now()
				onTile := func(u mapgen.AlbedoTileUpdate) {
					select {
					case tiles <- genTile{token: job.token, update: u}:
					case <-stop:
					}
				}
				m, ok := mapgen.GenerateFromBaseStream(job.base, job.params, job.detail, func() bool {
					return a.genSeq.Load() != job.token
				}, onTile)
				if !ok {
					continue
				}
				res := genResult{token: job.token, detail: job.detail, m: m, duration: time.Since(start)}
				// Keep only the newest finished result if the UI has not
				// consumed the previous one yet.
				select {
				case done <- res:
				default:
					select {
					case <-done:
					default:
					}
					select {
					case done <- res:
					default:
					}
				}
			}
		}
	}()
}

func (a *valleyApp) stopGenerationWorker() {
	if a.genStop != nil {
		a.genStopOnce.Do(func() { close(a.genStop) })
	}
}

// cancelAsyncGeneration invalidates any queued or in-flight background result;
// synchronous actions (seed, season, buttons) call this before regenerating.
func (a *valleyApp) cancelAsyncGeneration() {
	a.genSeq.Add(1)
	a.previewScheduled = false
	a.previewDirty = false
	a.previewNextAllowed = 0
	a.render.DiscardAlbedoStream()
	if a.genTiles != nil {
		for {
			select {
			case <-a.genTiles:
				continue
			default:
			}
			break
		}
	}
	if a.genQueue != nil {
		for {
			select {
			case <-a.genQueue:
				continue
			default:
			}
			break
		}
	}
	if a.genDone != nil {
		for {
			select {
			case <-a.genDone:
				continue
			default:
			}
			break
		}
	}
}

// enqueueGeneration bumps the token and posts the latest request, replacing an
// older queued request that has not started yet.
func (a *valleyApp) enqueueGeneration(detail mapgen.Detail) uint64 {
	if a.genQueue == nil {
		return 0
	}
	token := a.genSeq.Add(1)
	a.render.DiscardAlbedoStream()
	job := genJob{token: token, params: a.params, detail: detail, base: a.mapData}
	select {
	case a.genQueue <- job:
	default:
		select {
		case <-a.genQueue:
		default:
		}
		select {
		case a.genQueue <- job:
		default:
		}
	}
	return job.token
}

// schedulePreview marks parameters dirty during a slider drag. Previews are
// debounced briefly and then throttled (~220ms) so continuous dragging still
// receives live updates without firing a job for every pointer event.
func (a *valleyApp) schedulePreview() {
	if a.genQueue == nil {
		return
	}
	a.previewDirty = true
	if !a.previewScheduled && a.elapsed >= a.previewNextAllowed {
		a.previewScheduled = true
		a.previewAt = a.elapsed + 60*time.Millisecond
	}
}

// commitSliderGeneration runs when a slider is released: drop any pending
// preview and request the full-quality map in the background.
func (a *valleyApp) commitSliderGeneration() {
	a.previewScheduled = false
	a.previewDirty = false
	a.previewNextAllowed = 0
	if a.genQueue == nil {
		a.regenerate()
		return
	}
	a.enqueueGeneration(mapgen.DetailFull)
}

// pumpGeneration applies finished background maps on the main loop and runs
// the debounced/throttled preview scheduler while a slider is being dragged.
func (a *valleyApp) pumpGeneration() {
	if a.genTiles != nil {
	tiles:
		for {
			select {
			case tile := <-a.genTiles:
				if tile.token == a.genSeq.Load() {
					a.render.SubmitAlbedoTile(tile.token, tile.update)
				}
			default:
				break tiles
			}
		}
	}
	if a.genDone != nil {
	drain:
		for {
			select {
			case res := <-a.genDone:
				if res.m == nil || res.token != a.genSeq.Load() {
					continue
				}
				// A full result for stale params (the slider moved while it
				// was generating) is dropped; previews are fine to show as a
				// transient update while dragging.
				if res.detail == mapgen.DetailFull && res.m.Params != a.params {
					continue
				}
				a.applyGeneratedMap(res)
			default:
				break drain
			}
		}
	}
	if a.previewScheduled && a.elapsed >= a.previewAt {
		a.previewScheduled = false
		a.previewDirty = false
		a.enqueueGeneration(mapgen.DetailPreview)
		a.previewNextAllowed = a.elapsed + 220*time.Millisecond
	} else if a.previewDirty && !a.previewScheduled && a.elapsed >= a.previewNextAllowed {
		a.previewScheduled = true
		a.previewAt = a.elapsed + 40*time.Millisecond
	}
}

func (a *valleyApp) applyGeneratedMap(res genResult) {
	m := res.m
	a.mapData = m
	a.mapDuration = res.duration
	// Keep a.params as the source of truth for the slider/controls; a
	// transient preview may have been generated for slightly older params.
	a.render.CommitAlbedoStream(res.token)
	a.mapRev++
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if res.detail == mapgen.DetailFull && a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	verb, tag := "map regenerated", "async"
	if res.detail == mapgen.DetailPreview {
		verb, tag = "map preview", "preview"
	}
	s := m.Stats
	p := m.Params
	log.Printf("%s: seed=%d season=%s trees=%d rocks=%d fields=%d water=%.0f%% peak=%.0fm generate=%s albedo=%d reused=%d/%d (%s)",
		verb, p.Seed, seasonName(p.Season), s.Trees, s.Rocks, s.Fields,
		s.WaterFraction*100, s.PeakHeight, res.duration.Round(time.Millisecond),
		m.AlbedoResolution(), m.AlbedoReusedTiles, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid, tag)
	if res.detail == mapgen.DetailFull {
		a.touchSave()
	}
}

// regenerate rebuilds the map for the current params synchronously. Buttons,
// seed edits and season switches use this path; sliders use the background
// preview/full worker in commitSliderGeneration instead.
func (a *valleyApp) regenerate() {
	a.cancelAsyncGeneration()
	a.transitioning = false
	a.render.CancelTransition()
	start := time.Now()
	m := mapgen.Generate(a.params)
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = time.Since(start)
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.logMap("map regenerated", "")
	a.touchSave()
}

// switchSeason regenerates with a new season and crossfades from the old map
// instead of cutting to the new palette. The log line reports both the
// synchronous generation cost and the full visual transition duration.
func (a *valleyApp) switchSeason(value int) {
	if a.mode == modeGame || a.params.Season == value {
		return
	}
	a.cancelAsyncGeneration()
	from := a.params.Season
	a.setParam(func(p *mapgen.Params) { p.Season = value })
	if a.transitioning {
		a.finishSeasonTransition("interrupted")
	}
	a.render.BeginTransition()
	wallStart := time.Now()
	start := time.Now()
	m := mapgen.Generate(a.params)
	genTime := time.Since(start)
	a.mapData = m
	a.params = m.Params
	a.mapRev++
	a.mapDuration = genTime
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.transitioning = true
	a.transitionStart = a.elapsed
	a.transitionWall = wallStart
	a.transitionGenTime = genTime
	a.transitionFrom = from
	a.transitionTo = a.params.Season
	a.touchSave()
}
