package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bz-Lxt/webhookd/engine"
	"github.com/Bz-Lxt/webhookd/web"
)

// Server is the HTTP front-end. It wraps a *engine.Relay and exposes the
// callback-delivery API plus the embedded ops page.
type Server struct {
	relay *engine.Relay
	addr  string
	http  *http.Server
	// index is the embedded ops page bytes, read once at construction so
	// a request never re-reads the embed.FS.
	index []byte
}

// New builds a Server bound to addr. The ops page is served from the
// embedded web assets, so no runtime working directory is required.
func New(r *engine.Relay, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	idx, _ := web.Index()
	s := &Server{relay: r, addr: addr, index: idx}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/endpoints", s.handleEndpoints)
	mux.HandleFunc("/v1/emit", s.handleEmit)
	mux.HandleFunc("/v1/flush", s.handleFlush)
	mux.HandleFunc("/v1/inbox", s.handleInbox)
	mux.HandleFunc("/v1/inbox/", s.handleAck)
	mux.HandleFunc("/v1/failures", s.handleFailures)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	return s
}

// ListenAndServe runs the HTTP server.
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Handler returns the underlying mux for tests that drive the routes
// through httptest without binding a socket.
func (s *Server) Handler() http.Handler { return s.http.Handler }

// writeJSON encodes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// errBody is the JSON error envelope.
type errBody struct {
	Error string `json:"error"`
}
