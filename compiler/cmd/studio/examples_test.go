package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestExamplesEndpoints(t *testing.T) {
	srv, mux := newTestServer(t)
	srv.cfg.examples = "../../../examples"

	rec := doJSON(t, mux, "GET", "/api/examples", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, name := range []string{"clean", "demo", "neon-drive"} {
		if !strings.Contains(body, name) {
			t.Errorf("example list missing %q: %s", name, body)
		}
	}

	rec = doJSON(t, mux, "GET", "/api/examples/clean", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "complex_symphony") {
		t.Fatalf("get clean: %d %s", rec.Code, rec.Body.String()[:80])
	}

	rec = doJSON(t, mux, "GET", "/api/examples/ghost", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing example status = %d", rec.Code)
	}

	rec = doJSON(t, mux, "GET", "/api/examples/..%2Fetc", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("traversal status = %d", rec.Code)
	}
}
