package environment

import (
	"fmt"
	"math"
	"math/bits"
	"time"
)

const (
	// MicrosecondsPerDay is one full 24-hour day in accumulated game time.
	MicrosecondsPerDay int64 = 86_400_000_000
	// MicrosecondsPerMinute is one game minute in accumulated game time.
	MicrosecondsPerMinute int64 = 60_000_000
	// MinutesPerDay is the number of integer clock minutes in a game day.
	MinutesPerDay = 24 * 60
	// DefaultDayLength is the single authoritative 1x real day length.
	DefaultDayLength = 360 * time.Second
	// DayLengthSeconds is the same default expressed in seconds for tests
	// and calibration callers; derive it instead of duplicating 360.
	DayLengthSeconds = float64(DefaultDayLength) / float64(time.Second)
)

// Clock accumulates world game time from day 0 midnight in integer
// microseconds. It is a pure value type; the zero value uses the default 360 s
// day length. Fraction is only converted to float32 at the render boundary.
type Clock struct {
	us  int64
	rem int64
	num int64
	den int64
}

// NewClock returns a clock whose 1x rate advances a full game day in
// dayLength of real time. A non-positive duration uses DefaultDayLength.
func NewClock(dayLength time.Duration) Clock {
	num, den := clockRate(dayLength)
	return Clock{num: num, den: den}
}

func (c Clock) rate() (int64, int64) {
	if c.num > 0 && c.den > 0 {
		return c.num, c.den
	}
	return clockRate(DefaultDayLength)
}

func gcd64(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

// clockRate derives the integer ratio of game microseconds per real
// nanosecond from a configured real day length: MicrosecondsPerDay / (day
// length in nanoseconds). For the default 360 s day this reduces to 6/25 us
// per ns (240 game seconds per real second).
func clockRate(dayLength time.Duration) (int64, int64) {
	if dayLength <= 0 {
		dayLength = DefaultDayLength
	}
	ns := int64(dayLength)
	g := gcd64(MicrosecondsPerDay, ns)
	return MicrosecondsPerDay / g, ns / g
}

// Advance converts a real elapsed duration at the configured 1x rate and adds
// it to the accumulated game time. Whole seconds and the nanosecond tail are
// multiplied by the integer ratio with a sub-microsecond remainder carried to
// the next call, so splitting the same duration into arbitrary frame sizes
// produces the same accumulated clock. Zero and negative durations are ignored.
func (c *Clock) Advance(dt time.Duration) {
	if dt <= 0 {
		return
	}
	num, den := c.rate()
	// The product of a full time.Duration and the reduced numerator stays
	// inside 128 bits; splitting the exact integer ratio keeps the remainder
	// below one microsecond without float rounding.
	hi, lo := bits.Mul64(uint64(dt), uint64(num))
	lo, carry := bits.Add64(lo, uint64(c.rem), 0)
	hi += carry
	if hi >= uint64(den) {
		c.us = math.MaxInt64
		c.rem = 0
		return
	}
	q, r := bits.Div64(hi, lo, uint64(den))
	if q > uint64(math.MaxInt64) || int64(q) > math.MaxInt64-c.us {
		c.us = math.MaxInt64
		c.rem = 0
		return
	}
	c.us += int64(q)
	c.rem = int64(r)
}

// Microseconds returns the accumulated game time since day 0 midnight.
func (c Clock) Microseconds() int64 { return c.us }

// SetMicroseconds restores an accumulated game time snapshot. Negative values
// clamp to day 0 midnight.
func (c *Clock) SetMicroseconds(us int64) {
	if us < 0 {
		us = 0
	}
	c.us = us
	c.rem = 0
}

// DayIndex returns the whole game day since day 0.
func (c Clock) DayIndex() int64 {
	return c.us / MicrosecondsPerDay
}

// MinuteOfDay returns the floored integer minute of the current game day
// (0..1439). 23:59:59 is still minute 1439.
func (c Clock) MinuteOfDay() int {
	return int((c.us % MicrosecondsPerDay) / MicrosecondsPerMinute)
}

// dayFraction converts accumulated game microseconds to a time-of-day
// fraction using one exact double-precision division before the float32 render
// boundary. The result is always in [0, 1), including the last microsecond.
func dayFraction(us int64) float32 {
	us %= MicrosecondsPerDay
	if us < 0 {
		us += MicrosecondsPerDay
	}
	f := float32(float64(us) / float64(MicrosecondsPerDay))
	if f >= 1 {
		f = math.Nextafter32(1, 0)
	}
	if f < 0 {
		f = 0
	}
	return f
}

// DayFraction converts an accumulated world time in game microseconds to the
// same [0,1) time-of-day fraction used by Clock.Fraction, SolarAt, the HUD and
// the shaders. Negative values wrap into the previous day.
func DayFraction(us int64) float32 { return dayFraction(us) }

// Fraction returns the current time of day as a 0..1 float for lighting and
// rendering boundaries. It shares dayFraction with SolarAt and ParseTimeOfDay
// so exact minute values agree across clock, HUD, sun trajectory and shaders.
func (c Clock) Fraction() float32 {
	return dayFraction(c.us)
}

// SetMinute jumps to an integer minute of the current game day while keeping
// the day index. Out-of-range minutes clamp to 0..1439.
func (c *Clock) SetMinute(minute int) {
	if minute < 0 {
		minute = 0
	}
	if minute >= MinutesPerDay {
		minute = MinutesPerDay - 1
	}
	day := c.DayIndex()
	base := day * MicrosecondsPerDay
	offset := int64(minute) * MicrosecondsPerMinute
	if base > math.MaxInt64-offset {
		c.us = math.MaxInt64
	} else {
		c.us = base + offset
	}
	c.rem = 0
}

// ClockString formats the current floored minute as HH:MM.
func (c Clock) ClockString() string {
	return FormatMinute(c.MinuteOfDay())
}

// String implements fmt.Stringer for logs.
func (c Clock) String() string { return c.ClockString() }

// FormatMinute renders an integer minute of day as a 24-hour HH:MM clock.
func FormatMinute(minute int) string {
	minute %= MinutesPerDay
	if minute < 0 {
		minute += MinutesPerDay
	}
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}
