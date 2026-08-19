package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Bz-Lxt/webhookd/config"
	"github.com/Bz-Lxt/webhookd/engine"
	"github.com/Bz-Lxt/webhookd/httpapi"
)

func newServer(t *testing.T) (*httpapi.Server, *engine.Relay) {
	t.Helper()
	r, err := engine.Open(config.Config{Dir: t.TempDir()})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return httpapi.New(r, ":0"), r
}

func do(s *httpapi.Server, method, target string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, body)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	return rr
}

// TestHealth asserts the health probe returns 200.
func TestHealth(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/health", nil)
	if rr.Code != 200 {
		t.Fatalf("health = %d body=%s", rr.Code, rr.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "ok" {
		t.Fatalf("status = %q", got["status"])
	}
}

// TestIndex asserts the ops page is served at "/" with HTML content.
func TestIndex(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/", nil)
	if rr.Code != 200 {
		t.Fatalf("index = %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content-type = %q", ct)
	}
	if !strings.Contains(rr.Body.String(), "webhookd") {
		t.Fatalf("index body = %q", rr.Body.String())
	}
}

// TestRegisterEmitFlush covers the HTTP happy path end to end.
func TestRegisterEmitFlush(t *testing.T) {
	s, _ := newServer(t)
	reg := bytes.NewBufferString(`{"url":"https://hook.local/api","secret":"k"}`)
	rr := do(s, http.MethodPost, "/v1/endpoints", reg)
	if rr.Code != 201 {
		t.Fatalf("register = %d %s", rr.Code, rr.Body.String())
	}
	var ep struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &ep); err != nil {
		t.Fatal(err)
	}
	emit := bytes.NewBufferString(`{"endpoint":"` + ep.ID + `","body":"payload"}`)
	rr = do(s, http.MethodPost, "/v1/emit", emit)
	if rr.Code != 201 {
		t.Fatalf("emit = %d %s", rr.Code, rr.Body.String())
	}
	var d struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	rr = do(s, http.MethodPost, "/v1/flush?n=1", nil)
	if rr.Code != 200 {
		t.Fatalf("flush = %d %s", rr.Code, rr.Body.String())
	}
	rr = do(s, http.MethodGet, "/v1/inbox", nil)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "payload") {
		t.Fatalf("inbox = %d %s", rr.Code, rr.Body.String())
	}
	rr = do(s, http.MethodPost, "/v1/inbox/"+d.ID+"/ack", nil)
	if rr.Code != 200 {
		t.Fatalf("ack = %d %s", rr.Code, rr.Body.String())
	}
}

// TestEmitInvalid covers the validation surface over HTTP.
func TestEmitInvalid(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodPost, "/v1/emit", bytes.NewBufferString(`{"endpoint":"","body":""}`))
	if rr.Code != 400 && rr.Code != 404 && rr.Code != 409 {
		t.Fatalf("emit invalid = %d %s", rr.Code, rr.Body.String())
	}
}

// TestStats verifies the stats route renders counters.
func TestStats(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/v1/stats", nil)
	if rr.Code != 200 {
		t.Fatalf("stats = %d %s", rr.Code, rr.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["counters"]; !ok {
		t.Fatalf("stats missing counters: %v", got)
	}
}
