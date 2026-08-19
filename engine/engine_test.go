package engine_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Bz-Lxt/webhookd/config"
	"github.com/Bz-Lxt/webhookd/engine"
	"github.com/Bz-Lxt/webhookd/types"
)

func openRelay(t *testing.T) *engine.Relay {
	t.Helper()
	r, err := engine.Open(config.Config{Dir: t.TempDir()})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

// TestEmitFlushInboxBody asserts the headline rule: after Emit then
// Flush, the same body surfaces in the local inbox.
func TestEmitFlushInboxBody(t *testing.T) {
	r := openRelay(t)
	ctx := context.Background()
	ep, err := r.Register(ctx, "https://hook.local/inbox", "s3cr3t")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	want := "hello callback body"
	d, err := r.Emit(ctx, ep.ID, want)
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	if d.Body != want || d.Status != types.StatusPending || d.Signature == "" {
		t.Fatalf("emit result = %+v", d)
	}
	delivered, err := r.Flush(ctx, 1)
	if err != nil || len(delivered) != 1 {
		t.Fatalf("flush = %v %v", delivered, err)
	}
	if delivered[0].ID != d.ID || delivered[0].Body != want {
		t.Fatalf("flush body mismatch: got %+v want body %q", delivered[0], want)
	}
	inbox, err := r.Inbox(ctx)
	if err != nil || len(inbox) != 1 || inbox[0].Body != want {
		t.Fatalf("inbox = %v %v", inbox, err)
	}
}

// TestSignatureFailNoAck rotates the secret after a flush, then asserts
// that AckInbox refuses to ack because the signature no longer verifies.
func TestSignatureFailNoAck(t *testing.T) {
	r := openRelay(t)
	ctx := context.Background()
	ep, err := r.Register(ctx, "https://hook.local/x", "old-secret")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	d, err := r.Emit(ctx, ep.ID, "payload")
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	if _, err := r.Flush(ctx, 1); err != nil {
		t.Fatalf("flush: %v", err)
	}
	// Rotate the endpoint's secret after the delivery was flushed.
	if _, err := r.Register(ctx, "https://hook.local/x", "new-secret"); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	// Ack must now fail signature verification and NOT mark the delivery
	// acked.
	if err := r.AckInbox(ctx, d.ID); !errors.Is(err, types.ErrSignature) {
		t.Fatalf("want ErrSignature, got %v", err)
	}
	got, err := r.Delivery(ctx, d.ID)
	if err != nil {
		t.Fatalf("delivery: %v", err)
	}
	if got.Status == types.StatusAcked {
		t.Fatalf("delivery was acked despite signature failure: %+v", got)
	}
	if got.Status != types.StatusInbox && got.Status != types.StatusFailed {
		t.Fatalf("unexpected status %q", got.Status)
	}
}

// TestAckSuccess verifies the happy ack path: a valid signature lets the
// receiver ack a flushed delivery.
func TestAckSuccess(t *testing.T) {
	r := openRelay(t)
	ctx := context.Background()
	ep, _ := r.Register(ctx, "https://hook.local/ok", "k")
	d, _ := r.Emit(ctx, ep.ID, "body")
	if _, err := r.Flush(ctx, 1); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if err := r.AckInbox(ctx, d.ID); err != nil {
		t.Fatalf("ack: %v", err)
	}
	got, _ := r.Delivery(ctx, d.ID)
	if got.Status != types.StatusAcked {
		t.Fatalf("status = %q want acked", got.Status)
	}
}

// TestCanceledEmitNoRecord asserts that a pre-canceled context leaves no
// half-committed record behind.
func TestCanceledEmitNoRecord(t *testing.T) {
	r := openRelay(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Emit(ctx, "anything", "body"); !errors.Is(err, types.ErrCanceled) {
		t.Fatalf("want ErrCanceled, got %v", err)
	}
	pending, err := r.Pending(context.Background())
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("canceled emit left %d pending records", len(pending))
	}
}

// TestCanceledRegister covers the same rule for the register write path.
func TestCanceledRegister(t *testing.T) {
	r := openRelay(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Register(ctx, "https://hook.local/c", "s"); !errors.Is(err, types.ErrCanceled) {
		t.Fatalf("want ErrCanceled, got %v", err)
	}
	eps, _ := r.Endpoints(context.Background())
	if len(eps) != 0 {
		t.Fatalf("canceled register left %d endpoints", len(eps))
	}
}

// TestRecoveryReplay asserts the WAL replay rule: after removing the
// SQLite file (simulating a crash where the journal outlived the store),
// re-Open replays the journal so the emitted delivery is visible again.
func TestRecoveryReplay(t *testing.T) {
	dir := t.TempDir()
	r, err := engine.Open(config.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ep, err := r.Register(ctx, "https://hook.local/r", "s")
	if err != nil {
		t.Fatal(err)
	}
	d, err := r.Emit(ctx, ep.ID, "recover-me")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Flush(ctx, 1); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	// Simulate a crash where the durable SQLite was lost but the
	// fsynced journal survived.
	if err := os.Remove(filepath.Join(dir, "hook.sqlite")); err != nil {
		t.Fatal(err)
	}
	r2, err := engine.Open(config.Config{Dir: dir})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer r2.Close()
	eps, err := r2.Endpoints(ctx)
	if err != nil || len(eps) != 1 || eps[0].URL != ep.URL {
		t.Fatalf("replay endpoints = %v %v", eps, err)
	}
	got, err := r2.Delivery(ctx, d.ID)
	if err != nil {
		t.Fatalf("replay delivery: %v", err)
	}
	if got.Body != "recover-me" || got.Status != types.StatusPending {
		t.Fatalf("replay state = %+v", got)
	}
}

// TestReopenPersists checks the non-crash path: a normal close + reopen
// sees the flushed-to-inbox delivery via SQLite.
func TestReopenPersists(t *testing.T) {
	dir := t.TempDir()
	r, err := engine.Open(config.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ep, _ := r.Register(ctx, "https://hook.local/p", "s")
	d, _ := r.Emit(ctx, ep.ID, "persist")
	_, _ = r.Flush(ctx, 1)
	_ = r.Close()

	r2, err := engine.Open(config.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	got, err := r2.Delivery(ctx, d.ID)
	if err != nil || got.Status != types.StatusInbox || got.Body != "persist" {
		t.Fatalf("reopen = %+v %v", got, err)
	}
}

// TestFailuresExhausted verifies a delivery fails after its retry budget
// is spent on signature mismatches.
func TestFailuresExhausted(t *testing.T) {
	r := openRelay(t)
	ctx := context.Background()
	ep, _ := r.Register(ctx, "https://hook.local/f", "first")
	d, _ := r.Emit(ctx, ep.ID, "will-fail")
	// Rotate so the very first flush signature check fails, then keep
	// flushing until the budget is spent.
	_, _ = r.Register(ctx, "https://hook.local/f", "second")
	for i := 0; i < 8; i++ {
		_, _ = r.Flush(ctx, 4)
	}
	fails, err := r.Failures(ctx)
	if err != nil {
		t.Fatalf("failures: %v", err)
	}
	var found bool
	for _, f := range fails {
		if f.ID == d.ID {
			if f.Status != types.StatusFailed {
				t.Fatalf("status = %q want failed", f.Status)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("delivery %q not in failures: %+v", d.ID, fails)
	}
}

// TestConcurrencyNoRace hammers the relay from many goroutines so a
// -race run catches any unsynchronised access.
func TestConcurrencyNoRace(t *testing.T) {
	r := openRelay(t)
	ctx := context.Background()
	ep, _ := r.Register(ctx, "https://hook.local/c", "s")
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = r.Emit(ctx, ep.ID, "body")
			_, _ = r.Flush(ctx, 4)
			_, _ = r.Inbox(ctx)
			_, _ = r.Failures(ctx)
			_ = r.Stats()
			_ = r.Events()
		}(i)
	}
	wg.Wait()
}
