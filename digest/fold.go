package digest

import "strings"

// NormalizeID lower-cases and trims an identifier, then strips any byte
// that is not a hex digit. It is the canonical form for ids before they
// are compared or persisted, so " ABC\n" and "abc" match.
func NormalizeID(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex right-pads s with zeros to length n, or returns s untouched if
// it is already at least n long. Used to left-align short ids for
// lexicographic comparison.
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}

// TruncateHex returns the first n hex characters of s, or s if it is
// shorter. Unlike Short it also pads when asked, but here it stays a
// pure truncation so stored ids are never lengthened by accident.
func TruncateHex(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// SplitHex breaks a long hex string into n-byte groups separated by a
// dash, purely for display. It never touches the stored form.
func SplitHex(s string, group int) string {
	s = strings.TrimSpace(s)
	if group <= 0 || len(s) <= group {
		return s
	}
	out := make([]byte, 0, len(s)+len(s)/group)
	for i := 0; i < len(s); i += group {
		if i > 0 {
			out = append(out, '-')
		}
		end := i + group
		if end > len(s) {
			end = len(s)
		}
		out = append(out, s[i:end]...)
	}
	return string(out)
}
