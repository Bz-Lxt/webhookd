package engine

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/digest"
	"github.com/Bz-Lxt/webhookd/idgen"
	"github.com/Bz-Lxt/webhookd/textutil"
	"github.com/Bz-Lxt/webhookd/types"
	"github.com/Bz-Lxt/webhookd/wal"
)

// Emit enqueues a single delivery to endpoint. The body is signed with
// the endpoint's current secret so that, after a flush, the same body
// surfaces in the local inbox verifiably. A pre-canceled context returns
// ErrCanceled before any write touches the journal or store, so no
// half-committed record is left behind.
func (r *Relay) Emit(ctx context.Context, endpoint, body string) (types.Delivery, error) {
	if err := ctx.Err(); err != nil {
		return types.Delivery{}, types.ErrCanceled
	}
	body = textutil.Clip(body, 1<<16)
	if strings.TrimSpace(endpoint) == "" {
		return types.Delivery{}, types.ErrInvalid
	}
	if strings.TrimSpace(body) == "" {
		return types.Delivery{}, types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return types.Delivery{}, types.ErrClosed
	}
	ep, err := r.resolveEndpoint(ctx, endpoint)
	if err != nil {
		return types.Delivery{}, err
	}
	if !r.quota.Acquire() {
		return types.Delivery{}, types.ErrQuota
	}
	now := clock.Format(r.clock.Now())
	d := types.Delivery{
		ID:         idgen.NewDeliveryID(r.clock),
		EndpointID: ep.ID,
		Body:       body,
		Signature:  digest.SignString(ep.Secret, body),
		Status:     types.StatusPending,
		Created:    now,
		Updated:    now,
	}
	// Journal first: if the process is killed between here and the store
	// write, the next Open replays the emit and makes the delivery
	// visible. The signature is durable because it was computed before
	// the journal append.
	recBody, _ := json.Marshal(d)
	if err := r.wal.Append(wal.Record{Op: wal.OpEmit, Body: recBody, Stamp: now}); err != nil {
		r.quota.Release()
		return d, err
	}
	if err := r.db.PutDelivery(ctx, d); err != nil {
		r.quota.Release()
		return d, err
	}
	r.metric.Add("emitted", 1)
	r.note("emit", d.ID, ep.URL)
	return d, nil
}

// Pending returns deliveries still awaiting a flush.
func (r *Relay) Pending(ctx context.Context) ([]types.Delivery, error) {
	return r.db.ListPending(ctx, 0)
}

// Inbox returns deliveries that have been flushed into the local inbox
// and are awaiting an ack.
func (r *Relay) Inbox(ctx context.Context) ([]types.Delivery, error) {
	return r.db.ListInbox(ctx)
}

// Delivery fetches a single delivery by id.
func (r *Relay) Delivery(ctx context.Context, id string) (types.Delivery, error) {
	return r.db.GetDelivery(ctx, id)
}

// emitForReplay applies a delivery from the journal during replay. It is
// exported on the package only for tests that want to drive replay
// semantics without a process restart.
func (r *Relay) emitForReplay(ctx context.Context, d types.Delivery) error {
	if _, err := r.db.GetDelivery(ctx, d.ID); err == nil {
		return nil
	}
	return r.db.PutDelivery(ctx, d)
}

// QuotaUsed returns the number of pending deliveries counted against the
// queue cap.
func (r *Relay) QuotaUsed() int { return r.quota.Used() }

// QuotaLimit returns the configured cap.
func (r *Relay) QuotaLimit() int { return r.quota.Limit() }

// rearmSignature recomputes a delivery's signature under the endpoint's
// current secret. It returns true only if the recomputed signature
// equals the stored one, i.e. the secret has not been rotated since emit.
func (r *Relay) rearmSignature(ctx context.Context, d types.Delivery) (types.Delivery, bool, error) {
	ep, err := r.db.GetEndpoint(ctx, d.EndpointID)
	if err != nil {
		return d, false, err
	}
	return d, digest.VerifyString(ep.Secret, d.Body, d.Signature), nil
}

