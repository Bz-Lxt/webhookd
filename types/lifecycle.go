package types

// Status is the lifecycle label persisted with every delivery. The set
// is closed: a delivery is always in exactly one of these states.
const (
	// StatusPending means the delivery is queued but not yet flushed.
	StatusPending = "pending"
	// StatusInbox means the delivery reached the local inbox, awaiting
	// an ack from the receiver.
	StatusInbox = "inbox"
	// StatusAcked means the receiver acknowledged the delivery.
	StatusAcked = "acked"
	// StatusFailed means the retry budget was exhausted.
	StatusFailed = "failed"
)

// AllStatuses lists the lifecycle in the order a delivery can move.
var AllStatuses = []string{StatusPending, StatusInbox, StatusAcked, StatusFailed}

// Terminal reports whether a status is an end state: no further
// transition is expected from an acked or failed delivery.
func Terminal(status string) bool {
	return status == StatusAcked || status == StatusFailed
}

// ValidStatus reports whether s is a known lifecycle label.
func ValidStatus(s string) bool {
	for _, v := range AllStatuses {
		if v == s {
			return true
		}
	}
	return false
}
