package textutil

import "strings"

// Clip trims surrounding whitespace and caps the length at n. A
// non-positive n leaves the string as-is after trimming, so callers can
// pass zero to disable clipping without a branch.
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty reports whether s has any non-whitespace content.
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// SplitCSV splits a comma-separated list, trimming each element and
// dropping empties.
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV joins items with commas after trimming each one and dropping
// empties, so "a, ,b" round-trips to "a,b".
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}

// HeadLine returns the first line of s, trimmed. It keeps a delivery
// preview readable when the body is multi-line.
func HeadLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// Mask returns s with all bytes after the first n replaced by '*'. It is
// used by the ops page to show a secret fingerprint without leaking it.
func Mask(s string, n int) string {
	if n < 0 {
		n = 0
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + strings.Repeat("*", len(s)-n)
}
