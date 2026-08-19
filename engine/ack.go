package engine

import (
	"context"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/digest"
	"github.com/Bz-Lxt/webhookd/types"
)

// AckInbox acknowledges a delivery that has reached the local inbox. The
// delivery's signature is re-verified: only a verified delivery is
// acked. A failed verification leaves the delivery un-acked (still in
// the inbox, or failed once retries are exhausted), which is the
// observable rule "signature verification failure must not Ack".
func (r *Relay) AckInbox(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return types.ErrClosed
	}
	d, err := r.db.GetDelivery(ctx, id)
	if err != nil {
		return err
	}
	if d.Status != types.StatusInbox {
		return types.ErrConflict
	}
	now := clock.Format(r.clock.Now())
	if !verifySecret(ctx, r, d) {
		// Signature no longer matches the endpoint's current secret
		// (e.g. rotated after the flush). The delivery is NOT acked.
		d.Tries++
		d.Reason = "signature mismatch"
		d.Updated = now
		if d.Tries >= r.maxTries() {
			d.Status = types.StatusFailed
			r.metric.Add("failed", 1)
			r.note("fail", d.ID, "signature mismatch on ack")
		}
		_ = r.db.PutDelivery(ctx, d)
		return types.ErrSignature
	}
	d.Status = types.StatusAcked
	d.Updated = now
	if err := r.db.PutDelivery(ctx, d); err != nil {
		return err
	}
	r.metric.Add("acked", 1)
	r.note("ack", d.ID, "")
	return nil
}

// Failures lists deliveries that exhausted their retry budget.
func (r *Relay) Failures(ctx context.Context) ([]types.Delivery, error) {
	return r.db.ListFailures(ctx)
}

// CountByStatus returns the population of each lifecycle status. The ops
// page and /v1/stats render it directly.
func (r *Relay) CountByStatus(ctx context.Context) (map[string]int, error) {
	return r.db.CountByStatus(ctx)
}

// verify is a thin alias so flush.go stays free of a digest import line
// at the top; ack.go carries the digest import instead.
func verify(secret, body, sig string) bool {
	return digest.VerifyString(secret, body, sig)
}

// verifySecret re-checks a delivery's signature against its endpoint's
// current secret.
func verifySecret(ctx context.Context, r *Relay, d types.Delivery) bool {
	ep, err := r.db.GetEndpoint(ctx, d.EndpointID)
	if err != nil {
		return false
	}
	return verify(ep.Secret, d.Body, d.Signature)
}
