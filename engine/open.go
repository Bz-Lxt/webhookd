package engine

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/config"
	"github.com/Bz-Lxt/webhookd/event"
	"github.com/Bz-Lxt/webhookd/metric"
	"github.com/Bz-Lxt/webhookd/quota"
	"github.com/Bz-Lxt/webhookd/store"
	"github.com/Bz-Lxt/webhookd/types"
	"github.com/Bz-Lxt/webhookd/wal"
)

// Relay is the domain engine. It owns the durable store, the journal
// and the in-memory counters, and serialises mutating operations behind
// a single mutex so concurrent callers cannot race the store.
type Relay struct {
	mu     sync.Mutex
	cfg    config.Config
	db     *store.DB
	wal    *wal.Journal
	clock  clock.Clock
	quota  *quota.Counter
	metric *metric.Counters
	events *event.Bus
	closed bool
}

// Open creates a Relay rooted at cfg.Dir. It opens hook.sqlite and
// journal.wal, then replays the journal so any record that was
// fsync-authored but not yet materialised into SQLite is made visible.
// A caller that Opens the same directory twice recovers the last
// successful commit deterministically.
func Open(cfg config.Config) (*Relay, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(filepath.Join(cfg.Dir, "hook.sqlite"), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(filepath.Join(cfg.Dir, "journal.wal"))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	r := &Relay{
		cfg:    cfg,
		db:     db,
		wal:    j,
		clock:  clk,
		quota:  quota.New(cfg.MaxPending),
		metric: metric.New(),
		events: event.New(256),
	}
	if err := r.replay(); err != nil {
		_ = r.Close()
		return nil, err
	}
	return r, nil
}

// Close flushes the journal and closes the store. It is safe to call
// after a partial open. Calling Close twice is a no-op.
func (r *Relay) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	var errs []error
	if r.wal != nil {
		if err := r.wal.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.db != nil {
		if err := r.db.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// SetClock replaces the relay clock. It is intended for tests that need
// to drive time deterministically; calling it after Open is safe because
// only the engine writes stamps.
func (r *Relay) SetClock(clk clock.Clock) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if clk == nil {
		clk = clock.Beijing{}
	}
	r.clock = clk
}

// Clock returns the active clock.
func (r *Relay) Clock() clock.Clock {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.clock
}

// Config returns the resolved configuration.
func (r *Relay) Config() config.Config { return r.cfg }

// Stats returns a snapshot of the live counters.
func (r *Relay) Stats() map[string]int64 { return r.metric.Snapshot() }

// Events returns the recent event log in publish order.
func (r *Relay) Events() []event.Event { return r.events.List() }

// replay reconciles the journal into the store. Every register and emit
// record whose target row is missing is re-applied; rows that already
// exist are skipped so replay is idempotent. This is what makes the last
// successful commit visible after a crash.
func (r *Relay) replay() error {
	recs, err := wal.ReplayFile(r.wal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		switch rec.Op {
		case wal.OpRegister:
			var ep types.Endpoint
			if err := json.Unmarshal(rec.Body, &ep); err != nil {
				return err
			}
			if _, err := r.db.GetEndpoint(ctx, ep.ID); err == nil {
				continue
			}
			if err := r.db.PutEndpoint(ctx, ep); err != nil && !errors.Is(err, types.ErrConflict) {
				return err
			}
		case wal.OpEmit:
			var d types.Delivery
			if err := json.Unmarshal(rec.Body, &d); err != nil {
				return err
			}
			if _, err := r.db.GetDelivery(ctx, d.ID); err == nil {
				continue
			}
			if err := r.db.PutDelivery(ctx, d); err != nil {
				return err
			}
		}
	}
	return nil
}

// note is an internal helper that publishes an event without holding
// the relay mutex (the event bus has its own lock).
func (r *Relay) note(kind, id, note string) {
	r.events.Publish(event.Event{Kind: kind, ID: id, Note: note})
}
