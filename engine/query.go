package engine

import (
	"context"

	"github.com/Bz-Lxt/webhookd/policy"
	"github.com/Bz-Lxt/webhookd/types"
)

// DeliveriesForEndpoint returns the deliveries bound to endpointID. The
// ops page renders this per-endpoint view so an operator can see what is
// queued for a given target.
func (r *Relay) DeliveriesForEndpoint(ctx context.Context, endpointID string) ([]types.Delivery, error) {
	return r.db.ListByEndpoint(ctx, endpointID, 0)
}

// Recent returns the most recently updated deliveries across all
// statuses, capped at limit.
func (r *Relay) Recent(ctx context.Context, limit int) ([]types.Delivery, error) {
	return r.db.Recent(ctx, limit)
}

// PurgeAcked prunes acked deliveries from the store and returns the count
// removed. It is the growth-bounding knob for a long-running process.
func (r *Relay) PurgeAcked(ctx context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return 0, types.ErrClosed
	}
	return r.db.PurgeAcked(ctx)
}

// Total returns the total number of deliveries, across every status.
func (r *Relay) Total(ctx context.Context) (int, error) {
	return r.db.Total(ctx)
}

// budget returns the retry policy derived from the resolved config.
func (r *Relay) budget() policy.Budget {
	return policy.NewBudget(r.maxTries())
}

// RetryPreview returns the backoff schedule the policy would apply for
// the next n attempts. It powers the ops page's retry preview without
// touching the store.
func (r *Relay) RetryPreview(n int) []string {
	wins := r.budget().ScheduleWindow(n)
	out := make([]string, 0, len(wins))
	for _, d := range wins {
		out = append(out, d.String())
	}
	return out
}
