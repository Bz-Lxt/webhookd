package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/config"
	"github.com/Bz-Lxt/webhookd/idgen"
	"github.com/Bz-Lxt/webhookd/textutil"
	"github.com/Bz-Lxt/webhookd/types"
	"github.com/Bz-Lxt/webhookd/wal"
)

// Register records a callback endpoint. If url already exists, the
// secret is rotated in place (the id is preserved) so in-flight
// deliveries stay bound to the endpoint while their stored signature
// becomes unverifiable under the new key. The register intent is
// written to the journal before the store so a crash between the two
// still recovers the endpoint on the next Open.
func (r *Relay) Register(ctx context.Context, url, secret string) (types.Endpoint, error) {
	if err := ctx.Err(); err != nil {
		return types.Endpoint{}, types.ErrCanceled
	}
	url = config.NormalizeURL(url)
	if !config.ValidURL(url) {
		return types.Endpoint{}, types.ErrInvalid
	}
	if !config.ValidSecret(secret) {
		return types.Endpoint{}, types.ErrInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return types.Endpoint{}, types.ErrClosed
	}
	now := clock.Format(r.clock.Now())
	ep := types.Endpoint{
		ID:      idgen.NewEndpointID(r.clock),
		URL:     url,
		Secret:  textutil.Clip(secret, 256),
		Created: now,
		Updated: now,
	}
	// If the url is already known, rotate the secret on the existing id
	// so deliveries emitted before the rotation become unverifiable.
	if existing, err := r.db.EndpointByURL(ctx, url); err == nil {
		ep.ID = existing.ID
		ep.Created = existing.Created
		ep.Updated = now
	}
	body, _ := json.Marshal(ep)
	if err := r.wal.Append(wal.Record{Op: wal.OpRegister, Body: body, Stamp: now}); err != nil {
		return ep, err
	}
	if err := r.db.PutEndpoint(ctx, ep); err != nil {
		return ep, err
	}
	r.metric.Add("registered", 1)
	r.note("register", ep.ID, ep.URL)
	return ep, nil
}

// Endpoints lists every registered endpoint.
func (r *Relay) Endpoints(ctx context.Context) ([]types.Endpoint, error) {
	return r.db.ListEndpoints(ctx)
}

// EndpointSummaries lists endpoints projected to their secret-free form.
func (r *Relay) EndpointSummaries(ctx context.Context) ([]types.EndpointSummary, error) {
	eps, err := r.db.ListEndpoints(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]types.EndpointSummary, 0, len(eps))
	for _, ep := range eps {
		out = append(out, types.Summarize(ep))
	}
	return out, nil
}

// resolveEndpoint finds an endpoint by id, falling back to a url lookup
// so callers can pass either identifier to Emit.
func (r *Relay) resolveEndpoint(ctx context.Context, key string) (types.Endpoint, error) {
	if ep, err := r.db.GetEndpoint(ctx, key); err == nil {
		return ep, nil
	}
	return r.db.EndpointByURL(ctx, config.NormalizeURL(key))
}
