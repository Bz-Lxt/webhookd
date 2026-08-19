package clock

import (
	"sync"
	"time"
)

// Offset is the GMT+8 offset used for Beijing time.
const Offset = 8 * time.Hour

// Clock abstracts the current time so callers can inject deterministic
// clocks in tests. Business code never calls time.Now().UTC directly; it
// goes through a Clock so that every recorded stamp is Beijing local.
type Clock interface {
	Now() time.Time
}

// Beijing reports the current wall clock in the GMT+8 zone, truncated to
// whole seconds so persisted stamps are stable and comparable.
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed returns a clock that always reports the same instant. Useful for
// tests that need reproducible timestamps.
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T.In(Zone()) }

// Step advances a virtual clock by a fixed duration on every call. The
// sequence is monotonic and safe for concurrent use.
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep builds a stepping clock starting at start, advancing by step on
// each Now call. A non-positive step defaults to one second.
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start.In(Zone()), step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Advance moves the stepping clock forward by an explicit jump without
// consuming a step. It lets tests nudge the clock past a retry deadline.
func (s *Step) Advance(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d > 0 {
		s.next = s.next.Add(d)
	}
}

// NowUTC reports the real current time in UTC. It exists only for the
// package-internal monotonic baseline and must not be used as business
// time; persisted stamps come from a Clock in GMT+8.
func NowUTC() time.Time { return time.Now().UTC() }
