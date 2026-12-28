package animation

import (
	"fmt"
	"math"
)

// ClipID identifies a character or livestock animation clip (idle, walk,
// carry-walk, chop, ...).
type ClipID string

// ClipDuration is one entry of an automatic preview clip sequence.
type ClipDuration struct {
	ID       ClipID
	Duration float32
}

// PartID identifies a part in an actor skeleton / building asset.
type PartID string

// Keyframe is one authored local transform at a time inside a clip. Times are
// in seconds, relative to the clip's local time range [0, Duration].
type Keyframe struct {
	Time      float32
	Transform Transform
}

// Track animates one part over a clip. Keys must be sorted by strictly
// increasing Time and stay within [0, Clip.Duration].
type Track struct {
	Part PartID
	Keys []Keyframe
}

// Clip is a deterministic keyframe animation. Loop=true wraps time by
// Duration; Loop=false clamps at the final frame and reports finished once
// local time reaches Duration. RootSpeed records the forward root-motion speed
// in metres per second for movement clips (0 means in place).
type Clip struct {
	ID        ClipID
	Duration  float32
	Loop      bool
	RootSpeed float32
	Tracks    []Track
}

// Pose maps every animated part to its sampled local transform at a time.
// Parts omitted from a clip are left to the caller's default pose.
type Pose map[PartID]Transform

// For returns the sampled transform for part, or IdentityTransform when the
// part is not present in this pose.
func (p Pose) For(part PartID) Transform {
	if t, ok := p[part]; ok {
		return t
	}
	return IdentityTransform()
}

// Validate checks structural invariants: non-empty ID and tracks, positive
// finite duration, finite transforms, and strictly increasing key times
// inside [0, Duration].
func (c Clip) Validate() error {
	if c.ID == "" {
		return fmt.Errorf("animation: clip has empty ID")
	}
	if !isFinite32(c.Duration) || c.Duration <= 0 {
		return fmt.Errorf("animation: clip %q has invalid duration %v", c.ID, c.Duration)
	}
	if !isFinite32(c.RootSpeed) || c.RootSpeed < 0 {
		return fmt.Errorf("animation: clip %q has invalid root speed %v", c.ID, c.RootSpeed)
	}
	if len(c.Tracks) == 0 {
		return fmt.Errorf("animation: clip %q has no tracks", c.ID)
	}
	seen := make(map[PartID]bool, len(c.Tracks))
	for ti, track := range c.Tracks {
		if track.Part == "" {
			return fmt.Errorf("animation: clip %q track %d has empty part", c.ID, ti)
		}
		if seen[track.Part] {
			return fmt.Errorf("animation: clip %q has duplicate track for part %q", c.ID, track.Part)
		}
		seen[track.Part] = true
		if len(track.Keys) == 0 {
			return fmt.Errorf("animation: clip %q track %q has no keys", c.ID, track.Part)
		}
		prev := float32(math.Inf(-1))
		for ki, key := range track.Keys {
			if !isFinite32(key.Time) || key.Time < 0 || key.Time > c.Duration {
				return fmt.Errorf("animation: clip %q track %q key %d time %v outside [0,%v]", c.ID, track.Part, ki, key.Time, c.Duration)
			}
			if key.Time <= prev {
				return fmt.Errorf("animation: clip %q track %q key %d time %v not strictly increasing", c.ID, track.Part, ki, key.Time)
			}
			if !key.Transform.IsFinite() {
				return fmt.Errorf("animation: clip %q track %q key %d has non-finite transform", c.ID, track.Part, ki)
			}
			prev = key.Time
		}
	}
	return nil
}

// AutoClipAt maps an animation clock to one clip in a sequence, playing each
// entry for its duration and wrapping over the total duration. Non-finite
// times resolve to the start of the first valid clip; empty/invalid sequences
// return ("", 0).
func AutoClipAt(entries []ClipDuration, seconds float32) (ClipID, float32) {
	valid := make([]ClipDuration, 0, len(entries))
	total := float32(0)
	for _, e := range entries {
		if e.ID == "" || !isFinite32(e.Duration) || e.Duration <= 0 {
			continue
		}
		valid = append(valid, e)
		total += e.Duration
	}
	if len(valid) == 0 || !isFinite32(total) || total <= 0 {
		return "", 0
	}
	t := math.Mod(float64(seconds), float64(total))
	if math.IsNaN(t) || math.IsInf(t, 0) {
		t = 0
	}
	if t < 0 {
		t += float64(total)
	}
	acc := 0.0
	for i, e := range valid {
		next := acc + float64(e.Duration)
		if t < next || i == len(valid)-1 {
			return e.ID, float32(t - acc)
		}
		acc = next
	}
	return valid[len(valid)-1].ID, 0
}

// ResolveTime maps an arbitrary elapsed time (seconds) to local clip time and
// reports whether a non-looping clip has reached its end. Non-finite inputs
// are treated deterministically: NaN as 0; +Inf on a once clip clamps to the
// end; infinite loop times wrap to 0.
func (c Clip) ResolveTime(seconds float32) (local float32, finished bool) {
	if !isFinite32(c.Duration) || c.Duration <= 0 {
		return 0, true
	}
	if float32IsNaN(seconds) {
		seconds = 0
	}
	if float32IsInf(seconds) {
		if !c.Loop && math.IsInf(float64(seconds), 1) {
			return c.Duration, true
		}
		return 0, false
	}
	if c.Loop {
		// Use float64 floor for stable negative-time wrapping.
		d := float64(c.Duration)
		s := float64(seconds)
		local64 := s - math.Floor(s/d)*d
		if local64 >= d {
			local64 = 0
		}
		if local64 < 0 {
			local64 += d
		}
		return float32(local64), false
	}
	if seconds <= 0 {
		return 0, false
	}
	if seconds >= c.Duration {
		return c.Duration, true
	}
	return seconds, false
}

// Sample evaluates the clip at elapsed seconds. A looping clip wraps time by
// Duration; a non-looping clip clamps to its first/last frame. For invalid
// clips (Duration <= 0 or no tracks) Sample returns an empty pose.
func (c Clip) Sample(seconds float32) Pose {
	pose := make(Pose, len(c.Tracks))
	if !isFinite32(c.Duration) || c.Duration <= 0 {
		return pose
	}
	local, _ := c.ResolveTime(seconds)
	for _, track := range c.Tracks {
		if len(track.Keys) == 0 {
			continue
		}
		pose[track.Part] = sampleKeys(track.Keys, local)
	}
	return pose
}

func sampleKeys(keys []Keyframe, local float32) Transform {
	if len(keys) == 0 {
		return IdentityTransform()
	}
	if local <= keys[0].Time {
		return normalizeTransform(keys[0].Transform)
	}
	last := keys[len(keys)-1]
	if local >= last.Time {
		return normalizeTransform(last.Transform)
	}
	// Binary search for the segment containing local.
	lo, hi := 0, len(keys)-1
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if keys[mid].Time <= local {
			lo = mid
		} else {
			hi = mid
		}
	}
	a, b := keys[lo], keys[hi]
	span := b.Time - a.Time
	if span <= 0 {
		return normalizeTransform(a.Transform)
	}
	u := (local - a.Time) / span
	return InterpolateTransform(a.Transform, b.Transform, u)
}

func normalizeTransform(t Transform) Transform {
	t.Scale = t.EffectiveScale()
	return t
}
