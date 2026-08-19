package event

// FilterKind returns the subset of evs whose Kind equals kind.
func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// CountKind tallies how many events of each Kind exist in evs.
func CountKind(evs []Event) map[string]int {
	out := map[string]int{}
	for _, ev := range evs {
		out[ev.Kind]++
	}
	return out
}

// Latest returns the most recently published event of the given kind,
// or false if none exists. Because List is chronological, Latest scans
// from the end.
func Latest(evs []Event, kind string) (Event, bool) {
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Kind == kind {
			return evs[i], true
		}
	}
	return Event{}, false
}
