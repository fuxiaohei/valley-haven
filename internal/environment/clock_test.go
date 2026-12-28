package environment

import (
	"math"
	"testing"
	"time"

	"valleyhaven/internal/mapgen"
)

func testClockDefaultRates(t *testing.T) {
	var c Clock // zero value uses the default 360 s day
	c.Advance(250 * time.Millisecond)
	if got := c.MinuteOfDay(); got != 1 {
		t.Fatalf("250ms minute = %d, want 1", got)
	}
	if got := c.Microseconds(); got != MicrosecondsPerMinute {
		t.Fatalf("250ms microseconds = %d, want %d", got, MicrosecondsPerMinute)
	}

	c = Clock{}
	c.Advance(15 * time.Second)
	if got := c.MinuteOfDay(); got != 60 {
		t.Fatalf("15s minute = %d, want 60 (1 hour)", got)
	}
	if got := c.Microseconds(); got != 60*MicrosecondsPerMinute {
		t.Fatalf("15s microseconds = %d, want %d", got, 60*MicrosecondsPerMinute)
	}

	c = Clock{}
	c.Advance(360 * time.Second)
	if c.DayIndex() != 1 || c.MinuteOfDay() != 0 || c.Microseconds() != MicrosecondsPerDay {
		t.Fatalf("360s clock = day %d minute %d us %d, want day 1 00:00", c.DayIndex(), c.MinuteOfDay(), c.Microseconds())
	}
}

func testClockConfiguredDayLength(t *testing.T) {
	c := NewClock(300 * time.Second)
	c.Advance(300 * time.Second)
	if c.DayIndex() != 1 || c.MinuteOfDay() != 0 {
		t.Fatalf("300s day clock = day %d minute %d, want day 1 00:00", c.DayIndex(), c.MinuteOfDay())
	}

	def := NewClock(DefaultDayLength)
	def.Advance(300 * time.Second)
	if def.DayIndex() != 0 || def.MinuteOfDay() != 20*60 {
		t.Fatalf("default day after 300s = day %d minute %d, want day 0 20:00", def.DayIndex(), def.MinuteOfDay())
	}
}

func testClockZeroAndNegativeAdvance(t *testing.T) {
	c := NewClock(DefaultDayLength)
	c.Advance(0)
	c.Advance(-time.Second)
	if c.Microseconds() != 0 || c.DayIndex() != 0 || c.MinuteOfDay() != 0 || c.Fraction() != 0 {
		t.Fatalf("zero/negative dt changed clock: day=%d minute=%d us=%d", c.DayIndex(), c.MinuteOfDay(), c.Microseconds())
	}
	c.Advance(time.Second)
	before := c.Microseconds()
	c.Advance(-time.Minute)
	if c.Microseconds() != before {
		t.Fatalf("negative dt moved clock: %d -> %d", before, c.Microseconds())
	}
}

func testClockCrossesMultipleDays(t *testing.T) {
	c := NewClock(DefaultDayLength)
	c.Advance(900 * time.Second) // 2.5 game days at 360 s/day
	if c.DayIndex() != 2 {
		t.Fatalf("day = %d, want 2", c.DayIndex())
	}
	if got := c.MinuteOfDay(); got != 12*60 {
		t.Fatalf("minute = %d, want 720", got)
	}
	if math.Abs(float64(c.Fraction()-0.5)) > 1e-6 {
		t.Fatalf("fraction after 2.5 days = %v, want 0.5", c.Fraction())
	}
}

func testClockFrameSequenceIndependence(t *testing.T) {
	total := 5*time.Second + 123*time.Nanosecond
	one := NewClock(DefaultDayLength)
	one.Advance(total)

	many := NewClock(DefaultDayLength)
	chunk := total / 1000
	extra := total % 1000
	for i := 0; i < 1000; i++ {
		d := chunk
		if i == 999 {
			d += extra
		}
		many.Advance(d)
	}
	if one.Microseconds() != many.Microseconds() {
		t.Fatalf("microseconds diverged by frame chunking: one=%d many=%d", one.Microseconds(), many.Microseconds())
	}
	// Expose the carried sub-microsecond remainder too.
	for i := 0; i < 25; i++ {
		one.Advance(time.Nanosecond)
		many.Advance(time.Nanosecond)
		if one.Microseconds() != many.Microseconds() {
			t.Fatalf("remainder diverged after nanosecond step %d: one=%d many=%d", i, one.Microseconds(), many.Microseconds())
		}
	}
}

func testClockCarriesSubMicrosecondRemainder(t *testing.T) {
	c := NewClock(DefaultDayLength)
	// 1 ns = 6/25 us at the default rate. Four 1ns advances stay below one
	// microsecond, the fifth crosses it, and 25 ns total six microseconds.
	for i := 0; i < 4; i++ {
		c.Advance(time.Nanosecond)
	}
	if c.Microseconds() != 0 {
		t.Fatalf("4ns accumulated %d us, want 0 (remainder must be carried)", c.Microseconds())
	}
	c.Advance(time.Nanosecond)
	if c.Microseconds() != 1 {
		t.Fatalf("5ns accumulated %d us, want 1", c.Microseconds())
	}
	c = NewClock(DefaultDayLength)
	for i := 0; i < 25; i++ {
		c.Advance(time.Nanosecond)
	}
	if c.Microseconds() != 6 {
		t.Fatalf("25ns accumulated %d us, want 6", c.Microseconds())
	}
}

func testClockMidnightBoundary(t *testing.T) {
	c := NewClock(DefaultDayLength)
	c.SetMicroseconds(MicrosecondsPerDay - 1) // 23:59:59.999999
	if c.DayIndex() != 0 || c.MinuteOfDay() != 23*60+59 {
		t.Fatalf("before midnight = day %d minute %d, want day 0 1439", c.DayIndex(), c.MinuteOfDay())
	}
	if got := c.ClockString(); got != "23:59" {
		t.Fatalf("last microsecond clock = %q, want 23:59", got)
	}
	c.Advance(5 * time.Nanosecond) // 1.2 us crosses midnight
	if c.DayIndex() != 1 || c.MinuteOfDay() != 0 || c.ClockString() != "00:00" {
		t.Fatalf("after midnight = day %d minute %d %q, want day 1 00:00", c.DayIndex(), c.MinuteOfDay(), c.ClockString())
	}
}

func testClockSetMinutePreservesDay(t *testing.T) {
	c := NewClock(DefaultDayLength)
	c.Advance(3*DefaultDayLength + 4*time.Second) // 3 game days + 16 game minutes
	if c.DayIndex() != 3 {
		t.Fatalf("day before jump = %d, want 3", c.DayIndex())
	}
	c.SetMinute(12 * 60)
	if c.DayIndex() != 3 || c.MinuteOfDay() != 12*60 {
		t.Fatalf("after jump = day %d minute %d, want day 3 12:00", c.DayIndex(), c.MinuteOfDay())
	}
	if math.Abs(float64(c.Fraction()-0.5)) > 1e-6 {
		t.Fatalf("fraction after noon jump = %v, want 0.5", c.Fraction())
	}
	c.SetMinute(-10)
	if c.DayIndex() != 3 || c.MinuteOfDay() != 0 {
		t.Fatalf("negative jump clamp = day %d minute %d, want day 3 00:00", c.DayIndex(), c.MinuteOfDay())
	}
	c.SetMinute(10000)
	if c.DayIndex() != 3 || c.MinuteOfDay() != 23*60+59 {
		t.Fatalf("high jump clamp = day %d minute %d, want day 3 23:59", c.DayIndex(), c.MinuteOfDay())
	}
}

func testClockLongAdvanceDoesNotOverflow(t *testing.T) {
	c := NewClock(DefaultDayLength)
	c.Advance(time.Duration(math.MaxInt64))
	if c.DayIndex() <= 0 || c.Microseconds() <= 0 {
		t.Fatalf("max duration advance = day %d us %d", c.DayIndex(), c.Microseconds())
	}
	for i := 0; i < 5; i++ {
		c.Advance(time.Duration(math.MaxInt64))
	}
	if c.Microseconds() != math.MaxInt64 {
		t.Fatalf("overflowing advances should saturate, got %d", c.Microseconds())
	}
}

func testClockFormattingAndDayMinute(t *testing.T) {
	for minute, want := range map[int]string{0: "00:00", 359: "05:59", 720: "12:00", 1439: "23:59"} {
		if got := FormatMinute(minute); got != want {
			t.Fatalf("FormatMinute(%d) = %q, want %q", minute, got, want)
		}
	}
	c := NewClock(DefaultDayLength)
	c.SetMicroseconds((23*60+59)*MicrosecondsPerMinute + 59_000_000) // 23:59:59
	if got := c.ClockString(); got != "23:59" {
		t.Fatalf("23:59:59 clock = %q, want 23:59", got)
	}
	for minute, want := range map[int]bool{
		0: false, 359: false, 360: true, 720: true, 1079: true, 1080: false, 1439: false,
	} {
		if got := IsDayTimeMinute(minute, mapgen.SeasonSpring); got != want {
			t.Fatalf("IsDayTimeMinute(%d) = %v, want %v", minute, got, want)
		}
	}
}

func testClockFractionPrecisionRangeAndOverflowSafeSetMinute(t *testing.T) {
	c := NewClock(DefaultDayLength)
	c.SetMicroseconds(MicrosecondsPerDay - 1) // last microsecond of day 0
	f := c.Fraction()
	if f < 0 || f >= 1 {
		t.Fatalf("last-microsecond Fraction() = %v, want [0,1)", f)
	}
	// Exact minute fractions now match ParseTimeOfDay's HH:MM conversion.
	c.SetMinute(6*60 + 30)
	clockFrac := c.Fraction()
	parseFrac, err := ParseTimeOfDay("06:30")
	if err != nil {
		t.Fatal(err)
	}
	if clockFrac != parseFrac {
		t.Fatalf("clock fraction at 06:30 = %.9v, ParseTimeOfDay = %.9v", clockFrac, parseFrac)
	}

	// Extreme saved time must not wrap negative when SetMinute adds an offset.
	c.SetMicroseconds(math.MaxInt64)
	c.SetMinute(23*60 + 59)
	if c.Microseconds() < 0 || c.DayIndex() < 0 {
		t.Fatalf("SetMinute overflowed MaxInt64: us=%d day=%d", c.Microseconds(), c.DayIndex())
	}
	if got := c.MinuteOfDay(); got < 0 || got >= MinutesPerDay {
		t.Fatalf("MinuteOfDay after extreme SetMinute = %d", got)
	}
	if f := c.Fraction(); f < 0 || f >= 1 || math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
		t.Fatalf("Fraction after extreme SetMinute = %v", f)
	}
	if c.Microseconds() != math.MaxInt64 {
		t.Fatalf("SetMinute near max = %d, want saturation at MaxInt64", c.Microseconds())
	}
}

func testClockFractionMatchesMinuteFractions(t *testing.T) {
	for m := 0; m < MinutesPerDay; m++ {
		c := NewClock(DefaultDayLength)
		c.SetMinute(m)
		want := float32(m) / 1440
		if got := c.Fraction(); got != want {
			t.Fatalf("minute %d clock fraction = %.9v, want %.9v", m, got, want)
		}
	}
}

func TestClockStepping(t *testing.T) {
	t.Run("ClockDefaultRates", testClockDefaultRates)
	t.Run("ClockConfiguredDayLength", testClockConfiguredDayLength)
	t.Run("ClockZeroAndNegativeAdvance", testClockZeroAndNegativeAdvance)
	t.Run("ClockCrossesMultipleDays", testClockCrossesMultipleDays)
	t.Run("ClockFrameSequenceIndependence", testClockFrameSequenceIndependence)
	t.Run("ClockLongAdvanceDoesNotOverflow", testClockLongAdvanceDoesNotOverflow)
}

func TestClockBoundariesAndPrecision(t *testing.T) {
	t.Run("ClockCarriesSubMicrosecondRemainder", testClockCarriesSubMicrosecondRemainder)
	t.Run("ClockMidnightBoundary", testClockMidnightBoundary)
	t.Run("ClockSetMinutePreservesDay", testClockSetMinutePreservesDay)
	t.Run("ClockFractionPrecisionRangeAndOverflowSafeSetMinute", testClockFractionPrecisionRangeAndOverflowSafeSetMinute)
}

func TestClockFormattingAndFractions(t *testing.T) {
	t.Run("ClockFormattingAndDayMinute", testClockFormattingAndDayMinute)
	t.Run("ClockFractionMatchesMinuteFractions", testClockFractionMatchesMinuteFractions)
}
