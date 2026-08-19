package types

import "errors"

// Sentinel errors returned by the engine. Callers can use errors.Is to
// branch on a cause without parsing a message string. Each maps to a
// distinct HTTP status in the httpapi package.
var (
	// ErrNotFound is returned when a delivery or endpoint id does not
	// resolve in the store.
	ErrNotFound = errors.New("not found")
	// ErrInvalid is returned when caller input fails validation.
	ErrInvalid = errors.New("invalid")
	// ErrConflict is returned when a state transition is illegal for the
	// delivery's current lifecycle, e.g. acking a delivery that is not in
	// the inbox.
	ErrConflict = errors.New("conflict")
	// ErrCanceled is returned when the caller's context was already
	// canceled before a write touched the store. It is distinct from any
	// transport-level timeout so callers can tell "we wrote nothing"
	// apart from "we wrote then timed out".
	ErrCanceled = errors.New("canceled")
	// ErrSignature is returned when a signature verification fails. The
	// delivery is left un-acked in such cases, as the receiver cannot
	// trust the payload.
	ErrSignature = errors.New("signature")
	// ErrQuota is returned when the pending queue is at capacity.
	ErrQuota = errors.New("quota")
	// ErrClosed is returned when an operation is attempted after Close.
	ErrClosed = errors.New("closed")
)

// IsRetryable reports whether an error corresponds to a transient
// condition a caller might retry (quota, cancel). Signature and conflict
// errors are not retryable: they need human intervention.
func IsRetryable(err error) bool {
	switch err {
	case ErrQuota, ErrCanceled:
		return true
	}
	return false
}
