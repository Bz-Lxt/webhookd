package clock

import "time"

// Layout is the canonical Beijing-time stamp format persisted to SQLite
// and the WAL. Keeping one layout means replay and query comparisons are
// byte-equal rather than location-sensitive.
const Layout = "2006-01-02 15:04:05"

// Format renders t as a Beijing-time string. A zero time formats as the
// empty string so absent stamps stay absent across a restart.
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format(Layout)
}

// Parse is the inverse of Format. An empty string parses as the zero
// time, matching how Format represents absence.
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation(Layout, s, Zone())
}

// Since returns now - t, or zero when either side is zero. Callers use it
// to measure how long a delivery has been sitting in a box without
// tripping on the zero-time sentinel.
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds returns t advanced by sec seconds. A zero sec is a no-op so
// callers can pass through retry delays without branching.
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Zone returns the GMT+8 location shared by every formatter and parser.
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// Before reports whether a is strictly before b, treating a zero time as
// "infinitely old" so an uninitialised stamp sorts first.
func Before(a, b time.Time) bool {
	if a.IsZero() {
		return !b.IsZero()
	}
	if b.IsZero() {
		return false
	}
	return a.Before(b)
}
