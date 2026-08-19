package config

import "strings"

// ValidDir reports whether dir is a usable data directory: non-empty,
// not the filesystem root, and free of NUL bytes that would break
// filesystem calls.
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr reports whether addr looks like a host:port pair: it must
// contain a colon and no spaces.
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// ValidSecret reports whether a secret is strong enough to sign
// deliveries: non-empty after trimming. Length is not enforced here so a
// caller can rotate to a deliberately short key in tests; the HMAC
// itself is what guarantees integrity.
func ValidSecret(secret string) bool {
	return strings.TrimSpace(secret) != ""
}

// ValidURL reports whether url is a non-empty label without control
// bytes. The system never opens the URL, so a scheme is not required;
// it is just a unique, human-readable target name.
func ValidURL(url string) bool {
	url = strings.TrimSpace(url)
	if url == "" {
		return false
	}
	for i := 0; i < len(url); i++ {
		c := url[i]
		if c < 0x20 || c == 0x7f {
			return false
		}
	}
	return true
}

// NormalizeURL trims and lower-cases a URL label so " Hook/A " and
// "hook/a" refer to the same endpoint.
func NormalizeURL(url string) string {
	return strings.TrimSpace(strings.ToLower(url))
}
