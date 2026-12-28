// Package generation owns the background map generation worker, preview
// scheduling, cancellation/token handoff and season crossfade transition state.
package generation

import (
	"log"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/render/camera"
)

// Host provides app state/callbacks used by generation.
type Host interface {
	Params() mapgen.Params
	Paint() mapgen.PaintOptions
	SetParams(mapgen.Params)
	SetParam(func(*mapgen.Params))
	Map() *mapgen.Map
	SetMap(*mapgen.Map)
	SetMapDuration(time.Duration)
	BumpMapRev()
	BumpMapTick()
	BumpParamsTick()
	Elapsed() time.Duration
	Render() *render.Renderer
	Cam() *camera.Camera
	TouchSave()
	LogMap(verb, tag string)
	IsGameMode() bool
	SeasonTransitionTime() time.Duration
	BumpTimeTick()
}

// Controller owns all async generation and season-transition state.
type Controller struct {
	GenQueue           chan genJob
	GenDone            chan genResult
	GenTiles           chan genTile
	GenStop            chan struct{}
	GenStopOnce        sync.Once
	GenSeq             atomic.Uint64
	PreviewScheduled   bool
	PreviewDirty       bool
	PreviewAt          time.Duration
	PreviewNextAllowed time.Duration
	Transitioning      bool
	SeasonPending      bool
	TransitionStart    time.Duration
	TransitionWall     time.Time
	TransitionGenTime  time.Duration
	TransitionFrom     int
	TransitionTo       int

	host Host
}

// NewController creates the generation controller bound to its app host.
func NewController(host Host) *Controller { return &Controller{host: host} }

// genJob / genResult carry parameter snapshots to and from the background
// generator goroutine. The worker never touches UI state directly.
type genJob struct {
	token        uint64
	params       mapgen.Params
	paint        mapgen.PaintOptions
	detail       mapgen.Detail
	base         *mapgen.Map // immutable snapshot to reuse layers from when possible
	seasonSwitch bool
}

type genResult struct {
	token        uint64
	detail       mapgen.Detail
	m            *mapgen.Map
	duration     time.Duration
	seasonSwitch bool
}

// genTile wraps one streamed albedo tile with the job token that produced it.
type genTile struct {
	token  uint64
	update mapgen.AlbedoTileUpdate
}

// startGenerationWorker launches the single background generator. Requests are
// coalesced to the latest one; stale results are ignored by token in stepLoop.
func (g *Controller) StartWorker() {
	if g.GenQueue != nil {
		return
	}
	g.GenQueue = make(chan genJob, 1)
	g.GenDone = make(chan genResult, 1)
	g.GenTiles = make(chan genTile, mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid)
	g.GenStop = make(chan struct{})
	queue, done, tiles, stop := g.GenQueue, g.GenDone, g.GenTiles, g.GenStop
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
					return g.GenSeq.Load() != job.token
				}, onTile, job.paint)
				if !ok {
					continue
				}
				res := genResult{token: job.token, detail: job.detail, m: m, duration: time.Since(start), seasonSwitch: job.seasonSwitch}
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

func (g *Controller) StopWorker() {
	if g.GenStop != nil {
		g.GenStopOnce.Do(func() { close(g.GenStop) })
	}
}

// discardAsyncJobs invalidates any queued/in-flight background result and
// clears pending preview/tile state without touching season transition flags.
func (g *Controller) DiscardJobs() {
	g.GenSeq.Add(1)
	g.PreviewScheduled = false
	g.PreviewDirty = false
	g.PreviewNextAllowed = 0
	g.host.Render().DiscardAlbedoStream()
	if g.GenTiles != nil {
		for {
			select {
			case <-g.GenTiles:
				continue
			default:
			}
			break
		}
	}
	if g.GenQueue != nil {
		for {
			select {
			case <-g.GenQueue:
				continue
			default:
			}
			break
		}
	}
	if g.GenDone != nil {
		for {
			select {
			case <-g.GenDone:
				continue
			default:
			}
			break
		}
	}
}

// cancelAsyncGeneration invalidates any queued or in-flight background result;
// synchronous actions (seed, season, buttons) call this before regenerating.
func (g *Controller) CancelAsync() {
	g.DiscardJobs()
	if g.SeasonPending {
		g.SeasonPending = false
		g.Transitioning = false
	}
}

// resubmitPendingSeasonGeneration restarts the pending season request with the
// latest params snapshot (e.g. after a player placement during the wait). The
// background worker never reads the live map, so the placed structure is
// picked up by the new job without any concurrent map mutation.
func (g *Controller) ResubmitPendingSeason() bool {
	if !g.SeasonPending || g.GenQueue == nil {
		return false
	}
	g.DiscardJobs()
	g.TransitionTo = g.host.Params().Season
	if g.enqueueSeasonGeneration() == 0 {
		g.SeasonPending = false
		g.Transitioning = false
		return false
	}
	return true
}

// sendGenerationJob replaces any queued request with the latest job.
func (g *Controller) sendGenerationJob(job genJob) {
	select {
	case g.GenQueue <- job:
	default:
		select {
		case <-g.GenQueue:
		default:
		}
		select {
		case g.GenQueue <- job:
		default:
		}
	}
}

// enqueueGeneration bumps the token and posts the latest request, replacing an
// older queued request that has not started yet.
func (g *Controller) enqueueGeneration(detail mapgen.Detail) uint64 {
	if g.GenQueue == nil {
		return 0
	}
	if g.SeasonPending {
		g.SeasonPending = false
		g.Transitioning = false
	}
	token := g.GenSeq.Add(1)
	g.host.Render().DiscardAlbedoStream()
	job := genJob{token: token, params: g.host.Params(), paint: g.host.Paint(), detail: detail, base: g.host.Map()}
	g.sendGenerationJob(job)
	return job.token
}

// enqueueSeasonGeneration requests a full-quality new-season map on the same
// background worker. Albedo tiles stream into the renderer while it runs, and
// the old map keeps rendering until the result is applied under a crossfade.
func (g *Controller) enqueueSeasonGeneration() uint64 {
	if g.GenQueue == nil {
		return 0
	}
	token := g.GenSeq.Add(1)
	g.host.Render().DiscardAlbedoStream()
	// Season changes never reuse base tiles (the season is part of the tile
	// signature), and the live map can be mutated by placements while the
	// worker runs. Pass base=nil so the background job reads only the
	// immutable params snapshot and never touches the live map pointers.
	job := genJob{token: token, params: g.host.Params(), paint: g.host.Paint(), detail: mapgen.DetailFull, base: nil, seasonSwitch: true}
	g.sendGenerationJob(job)
	return job.token
}

// schedulePreview marks parameters dirty during a slider drag. Previews are
// debounced briefly and then throttled (~220ms) so continuous dragging still
// receives live updates without firing a job for every pointer event.
func (g *Controller) SchedulePreview() {
	if g.GenQueue == nil {
		return
	}
	g.PreviewDirty = true
	if !g.PreviewScheduled && g.host.Elapsed() >= g.PreviewNextAllowed {
		g.PreviewScheduled = true
		g.PreviewAt = g.host.Elapsed() + 60*time.Millisecond
	}
}

// commitSliderGeneration runs when a slider is released: drop any pending
// preview and request the full-quality map in the background.
func (g *Controller) CommitSlider() {
	g.PreviewScheduled = false
	g.PreviewDirty = false
	g.PreviewNextAllowed = 0
	if g.GenQueue == nil {
		g.Regenerate()
		return
	}
	g.enqueueGeneration(mapgen.DetailFull)
}

// pumpGeneration applies finished background maps on the main loop and runs
// the debounced/throttled preview scheduler while a slider is being dragged.
func (g *Controller) Pump() {
	if g.GenTiles != nil {
	tiles:
		for {
			select {
			case tile := <-g.GenTiles:
				if tile.token == g.GenSeq.Load() {
					g.host.Render().SubmitAlbedoTile(tile.token, tile.update)
				}
			default:
				break tiles
			}
		}
	}
	if g.GenDone != nil {
	drain:
		for {
			select {
			case res := <-g.GenDone:
				if res.m == nil || res.token != g.GenSeq.Load() {
					continue
				}
				if res.m.PaletteHash != g.host.Paint().Palette.Hash() {
					// A theme switch superseded this job; never install old
					// paint over the newly selected theme.
					continue
				}
				if res.seasonSwitch {
					if !g.SeasonPending {
						continue
					}
					if res.m.Params != g.host.Params() {
						// Params changed while the background job ran (for
						// example a placement during the pending wait). Resubmit
						// the latest snapshot instead of dropping the request and
						// leaving params/map out of sync.
						if g.ResubmitPendingSeason() {
							continue
						}
						g.SeasonPending = false
						g.Transitioning = false
						continue
					}
					g.applySeasonSwitchMap(res)
					continue
				}
				// A full result for stale params (the slider moved while it
				// was generating) is dropped; previews are fine to show as a
				// transient update while dragging.
				if res.detail == mapgen.DetailFull && res.m.Params != g.host.Params() {
					continue
				}
				g.applyGeneratedMap(res)
			default:
				break drain
			}
		}
	}
	if g.PreviewScheduled && g.host.Elapsed() >= g.PreviewAt {
		g.PreviewScheduled = false
		g.PreviewDirty = false
		g.enqueueGeneration(mapgen.DetailPreview)
		g.PreviewNextAllowed = g.host.Elapsed() + 220*time.Millisecond
	} else if g.PreviewDirty && !g.PreviewScheduled && g.host.Elapsed() >= g.PreviewNextAllowed {
		g.PreviewScheduled = true
		g.PreviewAt = g.host.Elapsed() + 40*time.Millisecond
	}
}

func (g *Controller) applyGeneratedMap(res genResult) {
	m := res.m
	g.host.SetMap(m)
	g.host.Cam().SetWorld(m.Params.Layout().Half)
	g.host.SetMapDuration(res.duration)
	// Keep g.host.Params() as the source of truth for the slider/controls; a
	// transient preview may have been generated for slightly older params.
	g.host.Render().CommitAlbedoStream(res.token)
	g.host.BumpMapRev()
	g.host.BumpMapTick()
	if res.detail == mapgen.DetailFull {
		g.host.BumpParamsTick()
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
		g.host.TouchSave()
	}
}

// applySeasonSwitchMap installs the background-generated season map and starts
// the visual crossfade from the still-live old map. The transition clock starts
// now so the full 750ms blend is smooth (the pending wait never shows a partial
// blend of the old scene).
func (g *Controller) applySeasonSwitchMap(res genResult) {
	m := res.m
	g.host.SetMap(m)
	g.host.Cam().SetWorld(m.Params.Layout().Half)
	g.host.SetParams(m.Params)
	g.host.SetMapDuration(res.duration)
	g.host.Render().CommitAlbedoStream(res.token)
	g.host.Render().BeginTransition()
	g.host.BumpMapRev()
	g.host.BumpMapTick()
	g.host.BumpTimeTick()
	g.SeasonPending = false
	g.Transitioning = true
	g.TransitionStart = g.host.Elapsed()
	g.TransitionGenTime = res.duration
	g.TransitionTo = m.Params.Season
	g.host.TouchSave()
}

// regenerate rebuilds the map for the current params synchronously. Buttons,
// seed edits and season switches use this path; sliders use the background
// preview/full worker in commitSliderGeneration instead.
func (g *Controller) Regenerate() {
	g.CancelAsync()
	g.Transitioning = false
	g.host.Render().CancelTransition()
	start := time.Now()
	m := mapgen.Generate(g.host.Params(), g.host.Paint())
	g.host.SetMap(m)
	g.host.SetParams(m.Params)
	g.host.BumpMapRev()
	g.host.SetMapDuration(time.Since(start))
	g.host.BumpMapTick()
	g.host.LogMap("map regenerated", "")
	g.host.TouchSave()
}

// switchSeason changes the season and crossfades from the old map to the new
// palette. With the interactive worker available the map generates in the
// background while the old valley keeps rendering; the result is installed by
// pumpGeneration and starts the crossfade, so the main thread never blocks on
// the ~170ms generation. The synchronous fallback remains for headless cases
// where no worker was started.
func (g *Controller) SwitchSeason(value int) {
	if g.host.IsGameMode() || g.host.Params().Season == value {
		return
	}
	if g.GenQueue == nil {
		g.SwitchSeasonSync(value)
		return
	}
	fromVisible := g.host.Params().Season
	if g.host.Map() != nil {
		fromVisible = g.host.Map().Params.Season
	}
	if g.Transitioning {
		g.FinishTransition("interrupted")
	}
	g.CancelAsync()
	wallStart := time.Now()
	g.host.SetParam(func(p *mapgen.Params) { p.Season = value })
	if fromVisible == value && g.host.Map() != nil && g.host.Map().Params.Season == value {
		// Switching back to the season already on screen while a request was
		// pending: cancel it and keep the live map without regenerating.
		g.host.SetParams(g.host.Map().Params)
		g.host.TouchSave()
		return
	}
	token := g.enqueueSeasonGeneration()
	if token == 0 {
		g.SwitchSeasonSync(value)
		return
	}
	g.Transitioning = true
	g.SeasonPending = true
	g.TransitionStart = g.host.Elapsed()
	g.TransitionWall = wallStart
	g.TransitionGenTime = 0
	g.TransitionFrom = fromVisible
	g.TransitionTo = value
	g.host.TouchSave()
}

func (g *Controller) SwitchSeasonSync(value int) {
	g.CancelAsync()
	from := g.host.Params().Season
	g.host.SetParam(func(p *mapgen.Params) { p.Season = value })
	if g.Transitioning {
		g.FinishTransition("interrupted")
	}
	g.host.Render().BeginTransition()
	wallStart := time.Now()
	start := time.Now()
	m := mapgen.Generate(g.host.Params(), g.host.Paint())
	genTime := time.Since(start)
	g.host.SetMap(m)
	g.host.SetParams(m.Params)
	g.host.BumpMapRev()
	g.host.SetMapDuration(genTime)
	g.host.BumpMapTick()
	g.host.BumpTimeTick()
	g.Transitioning = true
	g.SeasonPending = false
	g.TransitionStart = g.host.Elapsed()
	g.TransitionWall = wallStart
	g.TransitionGenTime = genTime
	g.TransitionFrom = from
	g.TransitionTo = g.host.Params().Season
	g.host.TouchSave()
}

func (g *Controller) AdvanceTransition() {
	if !g.Transitioning || g.SeasonPending {
		return
	}
	if g.host.Elapsed()-g.TransitionStart >= g.host.SeasonTransitionTime() {
		g.FinishTransition("")
	}
}

func (g *Controller) FinishTransition(suffix string) {
	if !g.Transitioning {
		return
	}
	transition := g.host.Elapsed() - g.TransitionStart
	total := time.Since(g.TransitionWall)
	g.Transitioning = false
	g.SeasonPending = false
	g.host.BumpTimeTick()
	tag := ""
	if suffix != "" {
		tag = " (" + suffix + ")"
	}
	log.Printf("season switch %s -> %s: generate=%s transition=%s total=%s%s",
		seasonName(g.TransitionFrom), seasonName(g.TransitionTo),
		g.TransitionGenTime.Round(time.Millisecond), transition.Round(time.Millisecond), total.Round(time.Millisecond), tag)
}

func (g *Controller) SeasonFade() float32 {
	if !g.Transitioning || g.SeasonPending {
		return 1
	}
	t := float32((g.host.Elapsed() - g.TransitionStart).Seconds() / g.host.SeasonTransitionTime().Seconds())
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func seasonName(season int) string {
	switch season {
	case mapgen.SeasonSpring:
		return "spring"
	case mapgen.SeasonSummer:
		return "summer"
	case mapgen.SeasonEarly:
		return "early-autumn"
	case mapgen.SeasonLate:
		return "late-autumn"
	case mapgen.SeasonEarlyWinter:
		return "early-winter"
	case mapgen.SeasonDeepWinter:
		return "deep-winter"
	default:
		return strconv.Itoa(season)
	}
}
