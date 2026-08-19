package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum returns the hex SHA-256 digest of body. It backs idgen, which
// needs a stable, collision-resistant identifier from arbitrary input.
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString is the string-argument convenience for Sum.
func SumString(s string) string { return Sum([]byte(s)) }

// CRC32 computes an IEEE-style CRC32 without importing hash/crc32. It is
// a cheap, deterministic 32-bit fold used for sharding buckets and is
// not security-relevant.
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}

// Mix64 folds several byte slices into a single 64-bit value via SHA-256.
// Callers use it to derive a stable ordinal from compound input where a
// 32-bit fold would collide too easily.
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// Fingerprint returns a short, human-shareable hash of body: the first n
// hex characters of Sum. n is clamped to a sane range.
func Fingerprint(body []byte, n int) string {
	s := Sum(body)
	if n <= 0 {
		return s
	}
	if n > len(s) {
		n = len(s)
	}
	return s[:n]
}
