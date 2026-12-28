package app

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func testWorldClockTitlePauseAndAnimation(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "1")
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(900, 640))
	if !a.onTitleScreen() {
		t.Fatal("default launch should show the title screen")
	}
	clockTitle := a.clock.Microseconds()
	animTitle := a.animationTime
	app.Advance(400 * time.Millisecond)
	if a.clock.Microseconds() != clockTitle {
		t.Fatalf("title backdrop advanced world clock: %d -> %d", clockTitle, a.clock.Microseconds())
	}
	if a.animationTime <= animTitle {
		t.Fatal("title backdrop animation should still advance while playback is live")
	}

	app.Press("id:title-sandbox")
	app.Advance(32 * time.Millisecond)
	if a.onTitleScreen() || !a.isTimePlaying() {
		t.Fatalf("sandbox start = title:%v playing:%v, want active playing session", a.onTitleScreen(), a.isTimePlaying())
	}
	clockActive := a.clock.Microseconds()
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() <= clockActive {
		t.Fatalf("active session clock did not advance: %d -> %d", clockActive, a.clock.Microseconds())
	}

	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if a.isTimePlaying() {
		t.Fatal("time toggle did not pause")
	}
	clockPaused, animPaused := a.clock.Microseconds(), a.animationTime
	app.Advance(400 * time.Millisecond)
	if a.clock.Microseconds() != clockPaused {
		t.Fatalf("paused world clock advanced: %d -> %d", clockPaused, a.clock.Microseconds())
	}
	if a.animationTime != animPaused {
		t.Fatalf("paused animation time advanced: %s -> %s", animPaused, a.animationTime)
	}

	// A jump only changes the lighting minute; it must not fast-forward water/wind.
	a.clock.SetMinute(12 * 60)
	a.refreshTimeTick()
	if a.clock.MinuteOfDay() != 12*60 {
		t.Fatalf("jump minute = %d, want 720", a.clock.MinuteOfDay())
	}
	if a.animationTime != animPaused {
		t.Fatalf("clock jump changed animation time: %s -> %s", animPaused, a.animationTime)
	}

	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if !a.isTimePlaying() {
		t.Fatal("time toggle did not resume")
	}
	clockResumed, animResumed := a.clock.Microseconds(), a.animationTime
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() <= clockResumed || a.animationTime <= animResumed {
		t.Fatalf("resume did not advance time: clock %d->%d anim %s->%s",
			clockResumed, a.clock.Microseconds(), animResumed, a.animationTime)
	}
}

func testWorldClockWaitsThroughLoadingAndCancel(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "1")
	app, a := startValleyWithArgs(t, []string{"--sandbox"}, nsgotest.Size(900, 640))
	app.Advance(250 * time.Millisecond)
	activeClock := a.clock.Microseconds()
	if activeClock <= 0 {
		t.Fatal("active sandbox clock did not start accumulating")
	}

	a.returnToTitle()
	app.Advance(16 * time.Millisecond)
	titleClock := a.clock.Microseconds()
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() != titleClock {
		t.Fatalf("title screen advanced suspended session clock: %d -> %d", titleClock, a.clock.Microseconds())
	}

	// Start a real background loading wait over the title backdrop, then cancel.
	p := a.baseParams
	p.Season = mapgen.SeasonSummer
	a.startNewGameLoading(p, a.worldName)
	if !a.loadingActive {
		t.Fatal("loading did not become active")
	}
	loadingClock := a.clock.Microseconds()
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() != loadingClock {
		t.Fatalf("loading wait advanced world clock: %d -> %d", loadingClock, a.clock.Microseconds())
	}
	a.cancelLoading()
	if a.loadingActive {
		t.Fatal("loading cancel did not clear loadingActive")
	}
	app.Advance(300 * time.Millisecond)
	if a.clock.Microseconds() != loadingClock {
		t.Fatalf("cancelled loading advanced world clock: %d -> %d", loadingClock, a.clock.Microseconds())
	}
	if a.clock.MinuteOfDay() != 10*60+5 {
		t.Fatalf("cancelled loading changed clock minute to %d", a.clock.MinuteOfDay())
	}
}

func testClockMinuteTickFormattingAndRefresh(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	app, a := startValley(t, nsgotest.Size(1000, 700))
	if got := app.Find("id:time-clock").Text; got != "10:05" {
		t.Fatalf("initial HUD clock = %q, want 10:05", got)
	}

	// 23:59:59 floored to 23:59 and the same minute drives the HUD text.
	a.clock.SetMicroseconds((23*60+59)*environment.MicrosecondsPerMinute + 59_000_000)
	a.refreshTimeTick()
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:time-clock").Text; got != "23:59" {
		t.Fatalf("HUD clock at 23:59:59 = %q, want 23:59", got)
	}

	// A paused jump refreshes the HUD proactively even though no minute tick runs.
	tick := a.timeTick.GetUntracked()
	a.clock.SetMinute(0)
	a.refreshTimeTick()
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:time-clock").Text; got != "00:00" {
		t.Fatalf("HUD clock after paused jump = %q, want 00:00", got)
	}
	if got := a.timeTick.GetUntracked(); got != tick+1 {
		t.Fatalf("paused jump timeTick = %d, want %d", got, tick+1)
	}

	app.Press("id:toggle-time-play")
	app.Advance(16 * time.Millisecond)
	if !a.isTimePlaying() {
		t.Fatal("time toggle did not start playback")
	}
	a.clock.SetMicroseconds(0)
	a.refreshTimeTick()
	baseTick := a.timeTick.GetUntracked()
	app.Advance(300 * time.Millisecond) // 72 game seconds -> minute 1
	if got := a.clock.MinuteOfDay(); got != 1 {
		t.Fatalf("minute after 300ms = %d, want 1", got)
	}
	if got := a.timeTick.GetUntracked(); got != baseTick+1 {
		t.Fatalf("timeTick after first minute = %d, want %d", got, baseTick+1)
	}
	if got := app.Find("id:time-clock").Text; got != "00:01" {
		t.Fatalf("HUD clock after first minute = %q, want 00:01", got)
	}
	app.Advance(100 * time.Millisecond) // total 96 game seconds -> still minute 1
	if got := a.clock.MinuteOfDay(); got != 1 || a.timeTick.GetUntracked() != baseTick+1 {
		t.Fatalf("minute/tick changed inside one minute: minute=%d tick=%d", got, a.timeTick.GetUntracked())
	}
	app.Advance(150 * time.Millisecond) // total 132 game seconds -> minute 2
	if got := a.clock.MinuteOfDay(); got != 2 || a.timeTick.GetUntracked() != baseTick+2 {
		t.Fatalf("minute 2 tick = minute %d tick %d, want 2 and %d", got, a.timeTick.GetUntracked(), baseTick+2)
	}
}

func testPausedSeasonSwitchRefreshesClockTick(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	app, a := startValley(t, nsgotest.Size(900, 640))
	if a.isTimePlaying() {
		t.Fatal("expected paused sandbox start")
	}
	target := mapgen.SeasonSummer
	if a.params.Season == target {
		target = mapgen.SeasonSpring
	}
	tick := a.timeTick.GetUntracked()
	a.Gen.SwitchSeason(target)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if a.mapData != nil && a.mapData.Params.Season == target {
			break
		}
		app.Advance(16 * time.Millisecond)
	}
	if a.mapData == nil || a.mapData.Params.Season != target {
		t.Fatal("background season switch did not install the new map")
	}
	if a.timeTick.GetUntracked() <= tick {
		t.Fatalf("season switch while paused did not refresh timeTick (still %d)", a.timeTick.GetUntracked())
	}
}

func TestClockEnvParsesDefaultsAndWholeMinutes(t *testing.T) {
	cases := []struct {
		name        string
		timeEnv     string
		playEnv     string
		wantMinute  int
		wantClock   string
		wantPlaying bool
		wantDefault bool
	}{
		{name: "default paused", timeEnv: "", playEnv: "0", wantMinute: 10*60 + 5, wantPlaying: false, wantDefault: true},
		{name: "fraction midday", timeEnv: "0.5", playEnv: "0", wantMinute: 12 * 60, wantPlaying: false},
		{name: "whole minute", timeEnv: "06:20", playEnv: "", wantMinute: 6*60 + 20, wantClock: "06:20", wantPlaying: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("VALLEYHAVEN_TIME", tc.timeEnv)
			t.Setenv("VALLEYHAVEN_TIME_PLAY", tc.playEnv)
			a := newValleyApp(Config{testInitialMap: cachedTestMap})
			if got := a.clock.MinuteOfDay(); got != tc.wantMinute {
				t.Fatalf("minute = %d, want %d", got, tc.wantMinute)
			}
			if tc.wantClock != "" {
				if got := a.clock.ClockString(); got != tc.wantClock {
					t.Fatalf("clock = %q, want %q", got, tc.wantClock)
				}
			}
			if tc.wantDefault {
				if a.baseTimeOfDay != environment.DefaultTimeOfDay {
					t.Fatalf("base time = %v, want %v", a.baseTimeOfDay, environment.DefaultTimeOfDay)
				}
			}
			if tc.timeEnv == "0.5" {
				if math.Abs(float64(a.clock.Fraction()-0.5)) > 1e-6 {
					t.Fatalf("env fraction = %v, want 0.5", a.clock.Fraction())
				}
			}
			if got := a.isTimePlaying(); got != tc.wantPlaying {
				t.Fatalf("playing = %v, want %v", got, tc.wantPlaying)
			}
		})
	}
}

func TestWorldClockFlows(t *testing.T) {
	t.Run("WorldClockTitlePauseAndAnimation", testWorldClockTitlePauseAndAnimation)
	t.Run("WorldClockWaitsThroughLoadingAndCancel", testWorldClockWaitsThroughLoadingAndCancel)
	t.Run("ClockMinuteTickFormattingAndRefresh", testClockMinuteTickFormattingAndRefresh)
	t.Run("PausedSeasonSwitchRefreshesClockTick", testPausedSeasonSwitchRefreshesClockTick)
}
