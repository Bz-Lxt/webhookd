package types

// Delivery models one callback to be pushed to a local inbox. A delivery
// moves through the lifecycle pending -> inbox -> acked, or pending ->
// failed once its retry budget is exhausted.
type Delivery struct {
	// ID is the stable identifier returned to callers and carried in the
	// WAL so replay can reconcile a partial write.
	ID string `json:"id"`
	// EndpointID is the endpoint this delivery is bound to; its secret is
	// the HMAC key used to (re)verify the signature.
	EndpointID string `json:"endpoint_id"`
	// Body is the callback payload. The same bytes must surface in the
	// inbox after a flush.
	Body string `json:"body"`
	// Signature is the hex HMAC-SHA256 of Body under the endpoint secret
	// captured at emit time. A rotated secret makes this unverifiable.
	Signature string `json:"signature,omitempty"`
	// Status is the lifecycle label: pending, inbox, acked, failed.
	Status string `json:"status"`
	// Tries counts delivery attempts whose signature check failed.
	Tries int `json:"tries"`
	// Reason records the last failure cause, if any.
	Reason string `json:"reason,omitempty"`
	// Created is the Beijing-time stamp from the emit moment.
	Created string `json:"created"`
	// Updated is the Beijing-time stamp of the last status change.
	Updated string `json:"updated"`
}

// CloneDelivery returns a value copy of d so callers cannot mutate the
// in-memory record through the returned alias.
func CloneDelivery(d Delivery) Delivery { return d }

// Pending returns true while a delivery is still awaiting a flush.
func (d Delivery) Pending() bool { return d.Status == StatusPending }

// Delivered returns true once the delivery has reached the local inbox.
func (d Delivery) Delivered() bool { return d.Status == StatusInbox }

// Acked reports whether the delivery was acknowledged by the receiver.
func (d Delivery) Acked() bool { return d.Status == StatusAcked }

// Dead reports whether the delivery exhausted its retry budget.
func (d Delivery) Dead() bool { return d.Status == StatusFailed }
