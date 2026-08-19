package policy

import (
	"time"

	"github.com/Bz-Lxt/webhookd/clock"
)

// backoffAt returns the exponential backoff for an attempt index,
// clamped to [Base, Max]. It is split out so tests can exercise the
// sequence directly.
func (b Budget) backoffAt(tries int) time.Duration {
	if tries < 0 {
		tries = 0
	}
	d := b.Base
	for i := 0; i < tries && d < b.Max; i++ {
		d *= 2
	}
	if d > b.Max {
		d = b.Max
	}
	if d < b.Base {
		d = b.Base
	}
	return d
}

// NextAttempt stamps the moment a retried delivery may be flushed again,
// given the backoff computed from the current try count.
func (b Budget) NextAttempt(now time.Time, tries int) time.Time {
	return now.Add(b.backoffAt(tries))
}

// MaxAttempts returns the configured cap.
func (b Budget) MaxAttempts() int { return b.MaxTries }

// Exceeded reports whether tries has reached the cap, i.e. the delivery
// has no budget left and should be failed.
func (b Budget) Exceeded(tries int) bool {
	return tries >= b.MaxTries
}

// Remaining returns how many more attempts a delivery with tries failed
// tries may make, clamped at zero.
func (b Budget) Remaining(tries int) int {
	r := b.MaxTries - tries
	if r < 0 {
		return 0
	}
	return r
}

// ReasonFor maps a short failure cause to a stable string that the store
// keeps. Centralising it keeps the ops page vocabulary consistent.
func ReasonFor(cause string) string {
	switch cause {
	case "":
		return "signature mismatch"
	case "endpoint missing":
		return "endpoint missing"
	default:
		return cause
	}
}

// ScheduleWindow returns a slice of backoffs for the next n attempts,
// useful for the ops page to preview when retries would land.
func (b Budget) ScheduleWindow(n int) []time.Duration {
	if n <= 0 {
		return nil
	}
	out := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, b.backoffAt(i))
	}
	return out
}

// FormatStamp renders a Beijing-time stamp for a deferred attempt.
func FormatStamp(t time.Time) string {
	return clock.Format(t)
}
