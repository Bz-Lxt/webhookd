package policy

import (
	"time"

	"github.com/Bz-Lxt/webhookd/clock"
)

// Decision is the retry verdict for a delivery whose last attempt failed.
type Decision struct {
	// Retry is true when the delivery still has budget left; false when
	// it should be marked failed.
	Retry bool
	// Backoff is the suggested wait before the next attempt. It is zero
	// when Retry is false.
	Backoff time.Duration
	// Reason is a short, human-readable cause carried into the delivery
	// row for the ops page.
	Reason string
}

// Budget is the configured retry policy shared by the flush and ack
// paths so the decision is consistent no matter where a signature
// verification fails.
type Budget struct {
	// MaxTries is the absolute cap on attempts before a delivery is
	// failed.
	MaxTries int
	// Base is the initial backoff; subsequent attempts multiply it.
	Base time.Duration
	// Max caps the backoff so an exponential sequence does not grow
	// unbounded.
	Max time.Duration
}

// NewBudget builds a budget with sensible defaults; callers override
// fields after construction.
func NewBudget(maxTries int) Budget {
	if maxTries <= 0 {
		maxTries = 3
	}
	return Budget{MaxTries: maxTries, Base: time.Second, Max: 30 * time.Second}
}

// Decide returns the retry decision for a delivery that has already had
// tries failed attempts. The backoff is exponential and capped.
func (b Budget) Decide(tries int, cause string) Decision {
	if tries+1 >= b.MaxTries {
		return Decision{Retry: false, Reason: cause}
	}
	return Decision{Retry: true, Backoff: b.backoff(tries), Reason: cause}
}

// backoff returns Base * 2^tries, clamped to Max.
func (b Budget) backoff(tries int) time.Duration {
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

// DeferUntil returns the Beijing-time stamp when the next attempt may
// proceed, given a backoff from created. It is used to schedule a
// deferred re-flush.
func DeferUntil(created string, backoff time.Duration, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	t, err := clock.Parse(created)
	if err != nil || t.IsZero() {
		return clock.Format(clk.Now())
	}
	return clock.Format(t.Add(backoff))
}

// ShouldPurge reports whether an acked delivery older than age should be
// pruned from the store to bound growth.
func ShouldPurge(status, updated string, now time.Time, age time.Duration) bool {
	if status != "acked" || age <= 0 {
		return false
	}
	t, err := clock.Parse(updated)
	if err != nil || t.IsZero() {
		return false
	}
	return now.Sub(t) >= age
}
