package digest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Sign returns the hex-encoded HMAC-SHA256 of body under secret. The
// signature is what a receiver recomputes to prove the payload was not
// tampered with and originated from someone holding the secret.
func Sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// SignString is the string-argument convenience for Sign.
func SignString(secret, body string) string {
	return Sign([]byte(secret), []byte(body))
}

// Verify reports whether sig is the correct HMAC of body under secret.
// It uses hmac.Equal for constant-time comparison so an attacker cannot
// learn the key from response timing. A missing or malformed sig is
// simply false rather than an error: callers treat a failed verification
// as "leave the delivery un-acked".
func Verify(secret, body []byte, sig string) bool {
	want, err := hex.DecodeString(sig)
	if err != nil || len(want) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(mac.Sum(nil), want)
}

// VerifyString is the string-argument convenience for Verify.
func VerifyString(secret, body, sig string) bool {
	return Verify([]byte(secret), []byte(body), sig)
}

// Rotate returns a signature recomputed under a new secret over the same
// body. It lets a caller re-arm a delivery after an intentional key
// rotation without re-emitting it.
func Rotate(newSecret, body []byte, oldSig string) (string, bool) {
	if !Verify([]byte(newSecret), body, oldSig) {
		return "", false
	}
	return Sign(newSecret, body), true
}
