package metric

import "sync"

// Counters is a thread-safe bag of named integer counters. The engine
// records enqueue, deliver, ack, fail and cancel tallies here so the
// ops page and /v1/stats can report a snapshot without scanning the
// store.
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New builds an empty counter bag.
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add increments name by n. n may be negative for decrements.
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Get returns the current value of name, or zero if unset.
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Snapshot returns a copy of the current counters so callers can render
// or compare without holding the lock.
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Reset zeroes every counter. Used between tests.
func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}
