package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/store"
	"github.com/Bz-Lxt/webhookd/types"
)

// TestDeliveryLifecycle exercises the store CRUD for a delivery through
// every lifecycle status, asserting reads and writes are consistent.
func TestDeliveryLifecycle(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "hook.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()
	d := types.Delivery{
		ID: "d1", EndpointID: "ep1", Body: "b",
		Signature: "s", Status: types.StatusPending,
		Created: "2026-08-19 10:00:00", Updated: "2026-08-19 10:00:00",
	}
	if err := db.PutDelivery(ctx, d); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, err := db.GetDelivery(ctx, "d1")
	if err != nil || got.Body != "b" || got.Status != types.StatusPending {
		t.Fatalf("get = %+v %v", got, err)
	}
	pending, err := db.ListPending(ctx, 0)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending = %v %v", pending, err)
	}
	d.Status = types.StatusInbox
	if err := db.PutDelivery(ctx, d); err != nil {
		t.Fatalf("put2: %v", err)
	}
	inbox, err := db.ListInbox(ctx)
	if err != nil || len(inbox) != 1 {
		t.Fatalf("inbox = %v %v", inbox, err)
	}
	d.Status = types.StatusFailed
	if err := db.PutDelivery(ctx, d); err != nil {
		t.Fatalf("put3: %v", err)
	}
	fails, err := db.ListFailures(ctx)
	if err != nil || len(fails) != 1 {
		t.Fatalf("failures = %v %v", fails, err)
	}
	counts, err := db.CountByStatus(ctx)
	if err != nil || counts[types.StatusFailed] != 1 {
		t.Fatalf("counts = %v %v", counts, err)
	}
}

// TestEndpointUpsert asserts a re-put updates the secret in place.
func TestEndpointUpsert(t *testing.T) {
	dir := t.TempDir()
	db, _ := store.Open(filepath.Join(dir, "hook.sqlite"), clock.Beijing{})
	defer db.Close()
	ctx := context.Background()
	ep := types.Endpoint{ID: "e1", URL: "u1", Secret: "a", Created: "t", Updated: "t"}
	if err := db.PutEndpoint(ctx, ep); err != nil {
		t.Fatalf("put: %v", err)
	}
	ep.Secret = "b"
	if err := db.PutEndpoint(ctx, ep); err != nil {
		t.Fatalf("put2: %v", err)
	}
	got, err := db.GetEndpoint(ctx, "e1")
	if err != nil || got.Secret != "b" {
		t.Fatalf("get = %+v %v", got, err)
	}
	byURL, err := db.EndpointByURL(ctx, "u1")
	if err != nil || byURL.ID != "e1" {
		t.Fatalf("by url = %+v %v", byURL, err)
	}
}

// TestNotFound asserts missing rows map to the sentinel error.
func TestNotFound(t *testing.T) {
	dir := t.TempDir()
	db, _ := store.Open(filepath.Join(dir, "hook.sqlite"), clock.Beijing{})
	defer db.Close()
	ctx := context.Background()
	if _, err := db.GetDelivery(ctx, "nope"); err != types.ErrNotFound {
		t.Fatalf("delivery err = %v want ErrNotFound", err)
	}
	if _, err := db.GetEndpoint(ctx, "nope"); err != types.ErrNotFound {
		t.Fatalf("endpoint err = %v want ErrNotFound", err)
	}
}
