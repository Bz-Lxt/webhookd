package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/webhookd/clock"
	"github.com/Bz-Lxt/webhookd/digest"
)

// seq is a process-local monotonic counter mixed into every id so two
// deliveries emitted in the same Beijing second still get distinct ids.
var seq uint64

// Next returns a fresh, opaque identifier for prefix. The id is the
// hex SHA-256 of (prefix|stamp|seq), so it is deterministic given the
// inputs yet effectively collision-free across a long run. clk may be
// nil, in which case the Beijing clock is used.
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short returns the first n hex characters of id for display only.
func Short(id string, n int) string { return digest.Short(id, n) }

// EndpointID and DeliveryID pin the prefix strings so the WAL and store
// agree on an id's provenance without a magic string leaking around.
const (
	EndpointPrefix = "ep"
	DeliveryPrefix = "dl"
)

// NewEndpointID returns a fresh endpoint id.
func NewEndpointID(clk clock.Clock) string { return Next(EndpointPrefix, clk) }

// NewDeliveryID returns a fresh delivery id.
func NewDeliveryID(clk clock.Clock) string { return Next(DeliveryPrefix, clk) }
