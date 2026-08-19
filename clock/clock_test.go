package clock_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/webhookd/clock"
)

// TestFormatParseRoundTrip asserts Format and Parse are inverses and that
// the zone is GMT+8.
func TestFormatParseRoundTrip(t *testing.T) {
	t1 := time.Date(2026, 8, 19, 13, 4, 5, 0, clock.Zone())
	s := clock.Format(t1)
	if s != "2026-08-19 13:04:05" {
		t.Fatalf("format = %q", s)
	}
	got, err := clock.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(t1) {
		t.Fatalf("parse = %v want %v", got, t1)
	}
	if got, err := clock.Parse(""); err != nil || !got.IsZero() {
		t.Fatalf("parse empty = %v %v", got, err)
	}
}

// TestZoneOffset asserts GMT+8.
func TestZoneOffset(t *testing.T) {
	z := clock.Zone()
	_, off := time.Now().In(z).Zone()
	if off != 8*3600 {
		t.Fatalf("zone offset = %d want %d", off, 8*3600)
	}
}

// TestStepClock asserts the step clock is monotonic.
func TestStepClock(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	s := clock.NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	if !a.Before(b) {
		t.Fatalf("step not monotonic: %v %v", a, b)
	}
}

// TestFixedClock asserts the fixed clock reports its time in GMT+8.
func TestFixedClock(t *testing.T) {
	t0 := time.Date(2026, 8, 19, 13, 0, 0, 0, time.UTC)
	f := clock.Fixed{T: t0}
	got := f.Now()
	if got.Format(clock.Layout) != "2026-08-19 21:00:00" {
		t.Fatalf("fixed = %v", got)
	}
}

// TestSinceAdd asserts the time helpers.
func TestSinceAdd(t *testing.T) {
	a := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	b := a.Add(3 * time.Second)
	if got := clock.Since(b, a); got != 3*time.Second {
		t.Fatalf("since = %v", got)
	}
	if clock.Since(time.Time{}, a) != 0 {
		t.Fatal("since zero should be 0")
	}
	if got := clock.AddSeconds(a, 60); !got.Equal(a.Add(time.Minute)) {
		t.Fatalf("add = %v", got)
	}
}
