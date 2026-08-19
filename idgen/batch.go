package idgen

import "sync/atomic"

// Many generates n distinct ids for prefix. It is used by tests and by
// the ops page fixture; n <= 0 returns nil.
func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

// ManyDeliveries returns n fresh delivery ids.
func ManyDeliveries(n int) []string { return Many(DeliveryPrefix, n) }

// ManyEndpoints returns n fresh endpoint ids.
func ManyEndpoints(n int) []string { return Many(EndpointPrefix, n) }

// Reset zeroes the process-local counter. Tests call it to make ids
// reproducible when paired with a fixed clock.
func Reset() { atomic.StoreUint64(&seq, 0) }

// Peek returns the current counter without advancing it, for diagnostics.
func Peek() uint64 { return atomic.LoadUint64(&seq) }
