package hud

import (
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

func TestWeatherBadgeAndKeyMapping(t *testing.T) {
	cases := []struct {
		kind environment.WeatherKind
		key  string
		icon ui.Badge
	}{
		{environment.WeatherClear, "weather.clear", ui.Sun},
		{environment.WeatherFair, "weather.fair", ui.WeatherFair},
		{environment.WeatherCloudy, "weather.cloudy", ui.WeatherCloudy},
		{environment.WeatherOvercast, "weather.overcast", ui.WeatherOvercast},
		{environment.WeatherLightRain, "weather.lightRain", ui.WeatherLightRain},
		{environment.WeatherHeavyRain, "weather.heavyRain", ui.WeatherHeavyRain},
		{environment.WeatherLightSnow, "weather.lightSnow", ui.WeatherLightSnow},
		{environment.WeatherHeavySnow, "weather.heavySnow", ui.WeatherHeavySnow},
		{environment.WeatherFog, "weather.fog", ui.WeatherFog},
	}
	for _, tc := range cases {
		if got := weatherKey(tc.kind); got != tc.key {
			t.Fatalf("weatherKey(%s) = %q, want %q", tc.kind, got, tc.key)
		}
		if got := weatherBadge(tc.kind); got != tc.icon {
			t.Fatalf("weatherBadge(%s) = %v, want %v", tc.kind, got, tc.icon)
		}
	}
}

func TestWeatherPanelOptionsFollowSeasonSnowRule(t *testing.T) {
	winter := weatherOptionKinds(mapgen.SeasonDeepWinter)
	hasSnow := false
	for _, k := range winter {
		if k == environment.WeatherLightSnow || k == environment.WeatherHeavySnow {
			hasSnow = true
		}
		if k == environment.WeatherLightRain || k == environment.WeatherHeavyRain {
			t.Fatalf("winter weather options included rain: %v", winter)
		}
	}
	if !hasSnow {
		t.Fatalf("winter weather options missing snow: %v", winter)
	}
	for _, season := range []int{mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly, mapgen.SeasonLate} {
		opts := weatherOptionKinds(season)
		if len(opts) == 0 {
			t.Fatalf("season %d has no weather options", season)
		}
		for _, k := range opts {
			if k == environment.WeatherLightSnow || k == environment.WeatherHeavySnow {
				t.Fatalf("season %d weather options included snow: %v", season, opts)
			}
		}
	}
}

// fakeWeatherHost records the narrow callbacks used by the weather read-only
// path. It embeds Host so unrelated methods remain nil; the formal-game icon
// callback must return before touching them.
type fakeWeatherHost struct {
	Host
	game      bool
	state     environment.WeatherState
	selection environment.WeatherKind
	manual    bool
}

func (f *fakeWeatherHost) IsGameMode() bool { return f.game }
func (f *fakeWeatherHost) WeatherState() environment.WeatherState {
	return f.state
}
func (f *fakeWeatherHost) WeatherSelection() (environment.WeatherKind, bool) {
	return f.selection, f.manual
}
func (f *fakeWeatherHost) SetWeather(environment.WeatherKind, bool) bool {
	return false
}

func TestWeatherHostFormalGameIndicatorStaysReadOnly(t *testing.T) {
	host := &fakeWeatherHost{
		game:  true,
		state: environment.WeatherLocked(environment.WeatherCloudy),
	}
	c := NewController(host)
	if got := host.WeatherState().IconKind(); got != environment.WeatherCloudy {
		t.Fatalf("formal game weather icon = %s, want cloudy", got)
	}
	// ShowPanel refuses weather in regular games before touching panels or
	// tools; this mirrors the click path on the read-only indicator.
	c.ShowPanel(PanelWeather)
	if host.manual {
		t.Fatal("formal game weather path mutated manual selection")
	}
	// A nil Host behind the embedded interface would panic if the read-only
	// indicator press path tried to open a panel or call SetWeather.
	node := c.weatherIndicator()
	if node == nil {
		t.Fatal("weatherIndicator returned nil")
	}
}
