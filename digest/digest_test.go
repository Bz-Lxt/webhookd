package digest_test

import (
	"testing"

	"github.com/Bz-Lxt/webhookd/digest"
)

// TestSignVerifyRoundTrip asserts that a freshly signed body verifies.
func TestSignVerifyRoundTrip(t *testing.T) {
	secret := "k"
	body := []byte("payload")
	sig := digest.Sign([]byte(secret), body)
	if sig == "" || !digest.Verify([]byte(secret), body, sig) {
		t.Fatalf("verify failed sig=%q", sig)
	}
}

// TestVerifyRejectsTamper asserts a different secret or body fails.
func TestVerifyRejectsTamper(t *testing.T) {
	sig := digest.SignString("k", "body")
	if digest.VerifyString("other", "body", sig) {
		t.Fatal("different secret must not verify")
	}
	if digest.VerifyString("k", "body2", sig) {
		t.Fatal("tampered body must not verify")
	}
	if digest.VerifyString("k", "body", "not-hex") {
		t.Fatal("malformed sig must not verify")
	}
	if digest.VerifyString("k", "body", "") {
		t.Fatal("empty sig must not verify")
	}
}

// TestSumStable asserts the SHA helper is deterministic.
func TestSumStable(t *testing.T) {
	if digest.SumString("x") != digest.SumString("x") {
		t.Fatal("SumString not stable")
	}
	if digest.SumString("x") == digest.SumString("y") {
		t.Fatal("SumString collided")
	}
}

// TestHexHelpers covers the hex helpers used by id display.
func TestHexHelpers(t *testing.T) {
	b, err := digest.Decode("4142")
	if err != nil || len(b) != 2 || b[0] != 0x41 || b[1] != 0x42 {
		t.Fatalf("decode = %v %v", b, err)
	}
	if _, err := digest.Decode("abc"); err == nil {
		t.Fatal("odd-length decode must fail")
	}
	if !digest.IsHex("4142") || digest.IsHex("xyz") {
		t.Fatal("IsHex wrong")
	}
	if got := digest.Short("abcdef", 3); got != "abc" {
		t.Fatalf("short = %q", got)
	}
}

// TestFoldNormalize covers the id normalisation.
func TestFoldNormalize(t *testing.T) {
	if got := digest.NormalizeID(" ABC\n"); got != "abc" {
		t.Fatalf("normalize = %q want abc", got)
	}
	if got := digest.PadHex("ab", 5); got != "ab000" {
		t.Fatalf("pad = %q", got)
	}
	if got := digest.SplitHex("abcdef", 2); got != "ab-cd-ef" {
		t.Fatalf("split = %q", got)
	}
}
