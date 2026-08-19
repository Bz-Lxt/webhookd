package engine

import (
	"context"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/types"
)

// maxTries returns the configured retry cap.
func (r *Relay) maxTries() int {
	if r.cfg.MaxRetries <= 0 {
		return 3
	}
	return r.cfg.MaxRetries
}

// Flush delivers up to n pending callbacks into the local inbox. Each
// delivery's signature is re-verified against its endpoint's current
// secret: a match moves the delivery to the inbox (delivered), a
// mismatch increments the retry count and, once exhausted, marks the
// delivery failed. The returned slice contains only the deliveries that
// reached the inbox, so a caller can assert the same body surfaced.
//
// n <= 0 means "flush all pending". The operation honours ctx: a
// pre-canceled context returns ErrCanceled before any write.
func (r *Relay) Flush(ctx context.Context, n int) ([]types.Delivery, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, types.ErrClosed
	}
	pending, err := r.db.ListPending(ctx, n)
	if err != nil {
		return nil, err
	}
	out := make([]types.Delivery, 0, len(pending))
	now := clock.Format(r.clock.Now())
	for _, d := range pending {
		// ctx cancellation between iterations is observable: stop early
		// so a long flush can be aborted without leaving a partial
		// transition half-written in the next step.
		if err := ctx.Err(); err != nil {
			return out, types.ErrCanceled
		}
		ep, err := r.db.GetEndpoint(ctx, d.EndpointID)
		if err != nil {
			// endpoint vanished (deleted) since emit: fail the delivery
			// rather than wedging it in pending forever.
			d.Status = types.StatusFailed
			d.Reason = "endpoint missing"
			d.Updated = now
			_ = r.db.PutDelivery(ctx, d)
			r.quota.Release()
			r.metric.Add("failed", 1)
			r.note("fail", d.ID, "endpoint missing")
			continue
		}
		if verify(ep.Secret, d.Body, d.Signature) {
			d.Status = types.StatusInbox
			d.Updated = now
			if err := r.db.PutDelivery(ctx, d); err != nil {
				return out, err
			}
			r.quota.Release()
			r.metric.Add("delivered", 1)
			r.note("deliver", d.ID, ep.URL)
			out = append(out, d)
			continue
		}
		// Signature mismatch (typically a secret rotation since emit):
		// the delivery is not trusted, so it does not reach the inbox.
		d.Tries++
		d.Reason = "signature mismatch"
		d.Updated = now
		if d.Tries >= r.maxTries() {
			d.Status = types.StatusFailed
			r.quota.Release()
			r.metric.Add("failed", 1)
			r.note("fail", d.ID, "signature mismatch")
		} else {
			r.note("retry", d.ID, "signature mismatch")
		}
		if err := r.db.PutDelivery(ctx, d); err != nil {
			return out, err
		}
	}
	return out, nil
}
