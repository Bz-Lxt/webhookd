package quota

import "sync"

// Counter is a bounded pending-delivery counter. It is not a full
// semaphore: Acquire never blocks, it only reports whether a slot was
// available. The engine releases a slot whenever a delivery leaves the
// pending state (flushed, acked, or failed).
type Counter struct {
	mu    sync.Mutex
	limit int
	used  int
}

// New builds a counter capped at limit. A non-positive limit defaults to
// a generous queue so a misconfigured process still admits work.
func New(limit int) *Counter {
	if limit <= 0 {
		limit = 4096
	}
	return &Counter{limit: limit}
}

// Acquire reserves one slot if available, returning whether it succeeded.
func (c *Counter) Acquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= c.limit {
		return false
	}
	c.used++
	return true
}

// Release frees one slot, never dropping below zero.
func (c *Counter) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used > 0 {
		c.used--
	}
}

// Used returns the current occupancy.
func (c *Counter) Used() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}

// Limit returns the configured cap.
func (c *Counter) Limit() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit
}

// Available returns how many slots remain.
func (c *Counter) Available() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit - c.used
}

// SetLimit adjusts the cap. Shrinking below the current occupancy does
// not evict pending work; it only blocks further Acquire until room is
// freed by Release.
func (c *Counter) SetLimit(limit int) {
	if limit <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.limit = limit
}
