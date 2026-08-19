package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/webhookd/types"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// registerReq is the body of POST /v1/endpoints.
type registerReq struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

// emitReq is the body of POST /v1/emit.
type emitReq struct {
	Endpoint string `json:"endpoint"`
	Body     string `json:"body"`
}

func (s *Server) handleEndpoints(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		eps, err := s.relay.EndpointSummaries(r.Context())
		if err != nil {
			writeJSON(w, 500, errBody{Error: err.Error()})
			return
		}
		writeJSON(w, 200, eps)
	case http.MethodPost:
		var req registerReq
		if err := decodeBody(r.Body, &req); err != nil {
			writeJSON(w, 400, errBody{Error: err.Error()})
			return
		}
		ep, err := s.relay.Register(r.Context(), req.URL, req.Secret)
		if err != nil {
			writeJSON(w, statusOf(err), errBody{Error: err.Error()})
			return
		}
		writeJSON(w, 201, types.Summarize(ep))
	default:
		writeJSON(w, 405, errBody{Error: "method not allowed"})
	}
}

func (s *Server) handleEmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, errBody{Error: "method not allowed"})
		return
	}
	var req emitReq
	if err := decodeBody(r.Body, &req); err != nil {
		writeJSON(w, 400, errBody{Error: err.Error()})
		return
	}
	d, err := s.relay.Emit(r.Context(), req.Endpoint, req.Body)
	if err != nil {
		writeJSON(w, statusOf(err), errBody{Error: err.Error()})
		return
	}
	writeJSON(w, 201, d)
}

func (s *Server) handleFlush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, errBody{Error: "method not allowed"})
		return
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	delivered, err := s.relay.Flush(r.Context(), n)
	if err != nil {
		writeJSON(w, statusOf(err), errBody{Error: err.Error()})
		return
	}
	writeJSON(w, 200, delivered)
}

func (s *Server) handleInbox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, errBody{Error: "method not allowed"})
		return
	}
	got, err := s.relay.Inbox(r.Context())
	if err != nil {
		writeJSON(w, 500, errBody{Error: err.Error()})
		return
	}
	writeJSON(w, 200, got)
}

// handleAck handles POST /v1/inbox/{id}/ack.
func (s *Server) handleAck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, errBody{Error: "method not allowed"})
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/inbox/")
	id = strings.TrimSuffix(id, "/ack")
	if err := s.relay.AckInbox(r.Context(), id); err != nil {
		writeJSON(w, statusOf(err), errBody{Error: err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"id": id, "status": "acked"})
}

func (s *Server) handleFailures(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, errBody{Error: "method not allowed"})
		return
	}
	got, err := s.relay.Failures(r.Context())
	if err != nil {
		writeJSON(w, 500, errBody{Error: err.Error()})
		return
	}
	writeJSON(w, 200, got)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	counts, err := s.relay.CountByStatus(r.Context())
	if err != nil {
		writeJSON(w, 500, errBody{Error: err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{
		"counters": s.relay.Stats(),
		"by_status": counts,
		"quota":     map[string]int{"used": s.relay.QuotaUsed(), "limit": s.relay.QuotaLimit()},
	})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if len(s.index) == 0 {
		_, _ = w.Write([]byte(fallbackHTML))
		return
	}
	_, _ = w.Write(s.index)
}

// statusOf maps a domain error to an HTTP status code. Unknown errors
// are 500 so the surface never leaks an unstructured 4xx.
func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrConflict, types.ErrQuota, types.ErrSignature:
		return 409
	case types.ErrCanceled:
		return 499
	case types.ErrClosed:
		return 503
	default:
		return 500
	}
}

// decodeBody reads a JSON body into v. An empty body is treated as an
// empty object so a missing field surfaces as a validation error
// rather than a JSON syntax error.
func decodeBody(body io.ReadCloser, v any) error {
	defer body.Close()
	dec := json.NewDecoder(body)
	if err := dec.Decode(v); err != nil && err != io.EOF {
		return err
	}
	return nil
}
