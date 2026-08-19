package types

// Endpoint is a registered callback target. The URL is a human label
// (the system never opens a public socket); the secret is the HMAC key
// used to sign and verify deliveries.
type Endpoint struct {
	// ID is the stable identifier returned by Register. The same URL
	// keeps its ID across secret rotations so in-flight deliveries stay
	// bound to the right endpoint.
	ID string `json:"id"`
	// URL is the caller-supplied label, normalised and unique per store.
	URL string `json:"url"`
	// Secret is the HMAC key. Rotating it invalidates deliveries signed
	// under a previous secret, which is the mechanism a receiver can
	// observe when verifying.
	Secret string `json:"-"`
	// Created is the Beijing-time stamp of first registration.
	Created string `json:"created"`
	// Updated is the Beijing-time stamp of the last secret rotation.
	Updated string `json:"updated"`
}

// CloneEndpoint returns a value copy of e.
func CloneEndpoint(e Endpoint) Endpoint { return e }

// EndpointSummary is the projection exposed by listing endpoints: it
// deliberately omits the secret so it never crosses a JSON boundary.
type EndpointSummary struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// Summarize projects an endpoint into its safe summary form.
func Summarize(e Endpoint) EndpointSummary {
	return EndpointSummary{ID: e.ID, URL: e.URL, Created: e.Created, Updated: e.Updated}
}
