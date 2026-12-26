package session

import (
	"encoding/json"
	"math"
	"testing"

	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/environment"
)

func TestModeParseAndString(t *testing.T) {
	if Sandbox.String() != "sandbox" || Game.String() != "game" {
		t.Fatalf("mode strings = %q/%q", Sandbox.String(), Game.String())
	}
	if ParseMode("game") != Game || ParseMode(" GAME ") != Game {
		t.Fatal("game mode parse failed")
	}
	if ParseMode("") != Sandbox || ParseMode("unknown") != Sandbox {
		t.Fatal("unknown mode should fall back to sandbox")
	}
}

func TestHeaderWorldNameFallbackAndRoundTrip(t *testing.T) {
	if got := HeaderWorldName(Header{Seed: 427}); got.Key != "autumnleaf" {
		t.Fatalf("fallback header name = %+v, want autumnleaf", got)
	}
	if got := HeaderWorldName(Header{NameCustom: "  云间小筑 "}); got.Custom != "云间小筑" {
		t.Fatalf("custom header name = %+v", got)
	}
	if got := HeaderWorldName(Header{NameKey: "morningmist"}); got != (worldname.Name{Key: "morningmist"}) {
		t.Fatalf("preset header name = %+v", got)
	}
	tod := float32(0.25)
	us := int64(21_600_000_000)
	raw, err := json.Marshal(SaveGame{Mode: "game", NameCustom: "云间小筑", TimeOfDay: &tod, WorldTimeUS: &us, TimePlaying: true, Camera: &Camera{Dist: 60}})
	if err != nil {
		t.Fatal(err)
	}
	var round SaveGame
	if err := json.Unmarshal(raw, &round); err != nil {
		t.Fatal(err)
	}
	if round.Mode != "game" || round.NameCustom != "云间小筑" || round.Camera == nil || round.Camera.Dist != 60 {
		t.Fatalf("save round trip = %+v", round)
	}
	if round.TimeOfDay == nil || *round.TimeOfDay != tod {
		t.Fatalf("save TimeOfDay round trip = %v, want %v", round.TimeOfDay, tod)
	}
	if round.WorldTimeUS == nil || *round.WorldTimeUS != us {
		t.Fatalf("save WorldTimeUS round trip = %v, want %d", round.WorldTimeUS, us)
	}
}

func TestSaveGameTimeFieldsDistinguishMissingAndExplicitZero(t *testing.T) {
	rawMissing, err := json.Marshal(SaveGame{Mode: "sandbox"})
	if err != nil {
		t.Fatal(err)
	}
	var missingFields map[string]json.RawMessage
	if err := json.Unmarshal(rawMissing, &missingFields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"timeOfDay", "worldTimeUS"} {
		if _, ok := missingFields[key]; ok {
			t.Fatalf("nil %s should be omitted from JSON: %s", key, rawMissing)
		}
	}

	zeroUS := int64(0)
	zeroTOD := float32(0)
	rawZero, err := json.Marshal(SaveGame{TimeOfDay: &zeroTOD, WorldTimeUS: &zeroUS, TimePlaying: true})
	if err != nil {
		t.Fatal(err)
	}
	var zeroFields map[string]json.RawMessage
	if err := json.Unmarshal(rawZero, &zeroFields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"timeOfDay", "worldTimeUS"} {
		if _, ok := zeroFields[key]; !ok {
			t.Fatalf("explicit zero %s missing from JSON: %s", key, rawZero)
		}
	}
	var decodedZero SaveGame
	if err := json.Unmarshal(rawZero, &decodedZero); err != nil {
		t.Fatal(err)
	}
	if decodedZero.TimeOfDay == nil || *decodedZero.TimeOfDay != 0 ||
		decodedZero.WorldTimeUS == nil || *decodedZero.WorldTimeUS != 0 {
		t.Fatalf("explicit zero decode = tod:%v us:%v, want non-nil zero pointers", decodedZero.TimeOfDay, decodedZero.WorldTimeUS)
	}
	if !decodedZero.TimePlaying {
		t.Fatal("TimePlaying should round-trip")
	}
}

func TestResolveWorldTimeUSJSONSamples(t *testing.T) {
	const minUS = environment.MicrosecondsPerMinute
	cases := []struct {
		name     string
		raw      string
		fallback float32
		want     int64
	}{
		{"accumulated explicit zero wins over legacy", `{"worldTimeUS":0,"timeOfDay":0.5}`, 0.42, 0},
		{"accumulated positive wins", `{"worldTimeUS":123456789,"timeOfDay":0.5}`, 0.42, 123456789},
		{"negative accumulated falls to legacy", `{"worldTimeUS":-1,"timeOfDay":0.5}`, 0.42, 720 * minUS},
		{"negative accumulated without legacy uses initial", `{"worldTimeUS":-1}`, 0.42, 605 * minUS},
		{"legacy explicit zero is kept", `{"timeOfDay":0}`, 0.42, 0},
		{"missing both uses initial", `{}`, 0.42, 605 * minUS},
		{"legacy old save fraction", `{"mode":"game","timeOfDay":0.25,"timePlaying":true}`, 0.42, 360 * minUS},
		{"legacy old 06:20 does not drift to 06:19", `{"timeOfDay":0.2638889}`, 0.42, 380 * minUS},
		{"legacy near midnight clamps to 23:59", `{"timeOfDay":0.99999}`, 0.42, 1439 * minUS},
		{"legacy negative ignored", `{"timeOfDay":-0.1}`, 0.42, 605 * minUS},
		{"legacy one ignored", `{"timeOfDay":1}`, 0.42, 605 * minUS},
		{"legacy above one ignored", `{"timeOfDay":1.5}`, 0.42, 605 * minUS},
		{"invalid both uses initial", `{"worldTimeUS":-5,"timeOfDay":2}`, 0.42, 605 * minUS},
		{"max accumulated accepted without wrap", `{"worldTimeUS":9223372036854775807}`, 0.42, math.MaxInt64},
		{"absent timePlaying defaults false", `{"timeOfDay":0.25}`, 0.42, 360 * minUS},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var saved SaveGame
			if err := json.Unmarshal([]byte(tc.raw), &saved); err != nil {
				t.Fatalf("unmarshal %s: %v", tc.raw, err)
			}
			if got := ResolveWorldTimeUS(saved, tc.fallback); got != tc.want {
				t.Fatalf("ResolveWorldTimeUS(%s, %v) = %d, want %d", tc.raw, tc.fallback, got, tc.want)
			}
		})
	}
}

func TestResolveWorldTimeUSNonFiniteValuesDoNotWrap(t *testing.T) {
	const minUS = environment.MicrosecondsPerMinute
	wantInitial := int64(605) * minUS // DefaultTimeOfDay 0.42 rounds to 10:05
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	huge := float32(math.MaxFloat32)

	for _, tod := range []float32{nan, posInf, negInf, huge, -huge} {
		saved := SaveGame{TimeOfDay: &tod}
		if got := ResolveWorldTimeUS(saved, 0.42); got != wantInitial {
			t.Fatalf("legacy non-finite/out-of-range %v = %d, want initial %d", tod, got, wantInitial)
		}
	}
	for _, fallback := range []float32{nan, posInf, negInf, huge, -1, 1.5} {
		saved := SaveGame{}
		if got := ResolveWorldTimeUS(saved, fallback); got != wantInitial {
			t.Fatalf("invalid fallback %v = %d, want default initial %d", fallback, got, wantInitial)
		}
	}
	neg := int64(-42)
	bad := float32(math.NaN())
	if got := ResolveWorldTimeUS(SaveGame{WorldTimeUS: &neg, TimeOfDay: &bad}, 0.5); got != 720*minUS {
		t.Fatalf("negative accumulated + invalid legacy = %d, want fallback %d", got, 720*minUS)
	}
	// Legacy 0.99999 is valid and clamps to 23:59 instead of wrapping to day 1.
	nearMidnight := float32(0.99999)
	if got := ResolveWorldTimeUS(SaveGame{TimeOfDay: &nearMidnight}, 0.42); got != 1439*minUS {
		t.Fatalf("near-midnight legacy = %d, want %d", got, 1439*minUS)
	}
	if got := ResolveWorldTimeUS(SaveGame{TimeOfDay: &nearMidnight}, 0.42) / environment.MicrosecondsPerDay; got != 0 {
		t.Fatalf("near-midnight legacy wrapped to day %d", got)
	}
}
