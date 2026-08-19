package policy_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/webhookd/policy"
)

// TestDecideExhausted asserts a delivery that has spent its budget is not
// retried.
func TestDecideExhausted(t *testing.T) {
	b := policy.NewBudget(3)
	d := b.Decide(2, "signature mismatch")
	if d.Retry {
		t.Fatalf("should not retry when budget exhausted")
	}
}

// TestDecideRetry asserts a delivery with budget left is retried with a
// positive backoff.
func TestDecideRetry(t *testing.T) {
	b := policy.NewBudget(3)
	d := b.Decide(0, "signature mismatch")
	if !d.Retry || d.Backoff <= 0 {
		t.Fatalf("should retry with backoff, got %+v", d)
	}
}

// TestBackoffSequence asserts backoff grows and is clamped to Max.
func TestBackoffSequence(t *testing.T) {
	b := policy.Budget{MaxTries: 6, Base: time.Second, Max: 4 * time.Second}
	wins := b.ScheduleWindow(6)
	if len(wins) != 6 {
		t.Fatalf("window = %d", len(wins))
	}
	for i := 1; i < len(wins); i++ {
		if wins[i] < wins[i-1] {
			t.Fatalf("backoff not monotonic at %d", i)
		}
	}
	if wins[5] > b.Max {
		t.Fatalf("backoff exceeded cap: %v", wins[5])
	}
}

// TestExceededAndRemaining covers the budget arithmetic.
func TestExceededAndRemaining(t *testing.T) {
	b := policy.NewBudget(3)
	if !b.Exceeded(3) {
		t.Fatal("3 tries should exceed")
	}
	if b.Exceeded(2) {
		t.Fatal("2 tries should not exceed")
	}
	if got := b.Remaining(1); got != 2 {
		t.Fatalf("remaining = %d want 2", got)
	}
	if got := b.Remaining(5); got != 0 {
		t.Fatalf("remaining clamped = %d want 0", got)
	}
}
