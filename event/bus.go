package event

import "sync"

// Event is an opaque lifecycle notice. The engine publishes one per
// state transition; the ops page renders the recent tail.
type Event struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Note string `json:"note,omitempty"`
}

// Bus is a bounded, in-memory ring of recent events. It is not part of
// the durable state: on restart it starts empty, which is fine because
// the store is the source of truth and the bus is only for live ops.
type Bus struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
	full bool
}

// New builds a ring with capacity cap. A tiny cap is bumped to keep the
// page useful.
func New(cap int) *Bus {
	if cap < 4 {
		cap = 64
	}
	return &Bus{cap: cap, buf: make([]Event, 0, cap)}
}

// Publish appends ev, evicting the oldest entry once full. It never
// blocks: the ring is fixed-size.
func (b *Bus) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.full && len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.full = true
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List returns the events in publish order. Once the ring is full it
// walks from head to preserve chronological order.
func (b *Bus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.full {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[b.head:]...)
	out = append(out, b.buf[:b.head]...)
	return out
}

// Len returns the number of buffered events.
func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.full {
		return b.cap
	}
	return len(b.buf)
}
