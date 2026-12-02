package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestProjectCRUD(t *testing.T) {
	_, mux := newTestServer(t)

	// Create.
	rec := doJSON(t, mux, "POST", "/api/projects", map[string]any{
		"name": "song", "ymgl": testYMGL, "ui": map[string]any{"zoom": 2},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
	}

	// Duplicate create conflicts.
	rec = doJSON(t, mux, "POST", "/api/projects", map[string]any{"name": "song", "ymgl": testYMGL})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d", rec.Code)
	}

	// Get returns both files.
	rec = doJSON(t, mux, "GET", "/api/projects/song", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}
	var proj project
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if proj.YMGL != testYMGL || !strings.Contains(string(proj.UI), `"zoom":2`) {
		t.Fatalf("unexpected project: %+v", proj)
	}

	// List contains the project.
	rec = doJSON(t, mux, "GET", "/api/projects", nil)
	var list struct {
		Projects []projectSummary `json:"projects"`
	}
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Projects) != 1 || list.Projects[0].Name != "song" {
		t.Fatalf("unexpected list: %+v", list)
	}

	// Update.
	rec = doJSON(t, mux, "PUT", "/api/projects/song", map[string]any{
		"ymgl": "metadata {}\n", "ui": map[string]any{"zoom": 4},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("put status = %d: %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, mux, "GET", "/api/projects/song", nil)
	json.Unmarshal(rec.Body.Bytes(), &proj)
	if proj.YMGL != "metadata {}\n" {
		t.Fatalf("put did not persist: %+v", proj)
	}

	// Put on a missing project is a 404 (create goes through POST).
	rec = doJSON(t, mux, "PUT", "/api/projects/ghost", map[string]any{"ymgl": testYMGL})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("put missing status = %d", rec.Code)
	}

	// Delete, then get is a 404.
	rec = doJSON(t, mux, "DELETE", "/api/projects/song", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", rec.Code)
	}
	rec = doJSON(t, mux, "GET", "/api/projects/song", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted status = %d", rec.Code)
	}
	rec = doJSON(t, mux, "DELETE", "/api/projects/song", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete deleted status = %d", rec.Code)
	}
}

func TestProjectNameValidation(t *testing.T) {
	_, mux := newTestServer(t)
	bad := []string{"..", "../etc", "a/b", "a\\b", ".hidden", "", "with space", strings.Repeat("x", 65)}
	for _, name := range bad {
		rec := doJSON(t, mux, "POST", "/api/projects", map[string]any{"name": name, "ymgl": testYMGL})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("name %q: status = %d, want 400", name, rec.Code)
		}
	}
	good := []string{"demo", "my-song_01", "Song.v2"}
	for _, name := range good {
		rec := doJSON(t, mux, "POST", "/api/projects", map[string]any{"name": name, "ymgl": testYMGL})
		if rec.Code != http.StatusCreated {
			t.Errorf("name %q: status = %d, want 201: %s", name, rec.Code, rec.Body.String())
		}
	}
}

func TestExportFormats(t *testing.T) {
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = fakeBymplay(t)
	doJSON(t, mux, "POST", "/api/projects", map[string]any{"name": "song", "ymgl": testYMGL})

	cases := []struct {
		format      string
		contentType string
		marker      string
		prefix      bool
	}{
		{"ymgl", "text/plain", "metadata {", false},
		{"ymas", "text/plain", ".format 1", false}, // leading "; generated" comments
		{"bym", "application/octet-stream", "BYM1", true},
		{"wav", "audio/wav", "RIFF", true},
	}
	for _, tc := range cases {
		rec := doJSON(t, mux, "GET", "/api/export/song?fmt="+tc.format, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("fmt=%s: status = %d: %s", tc.format, rec.Code, rec.Body.String())
			continue
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, tc.contentType) {
			t.Errorf("fmt=%s: content type = %q", tc.format, ct)
		}
		body := rec.Body.String()
		if tc.prefix && !strings.HasPrefix(body, tc.marker) {
			t.Errorf("fmt=%s: body does not start with %q", tc.format, tc.marker)
		}
		if !tc.prefix && !strings.Contains(body, tc.marker) {
			t.Errorf("fmt=%s: body does not contain %q", tc.format, tc.marker)
		}
		if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "song."+tc.format) {
			t.Errorf("fmt=%s: disposition = %q", tc.format, cd)
		}
	}

	rec := doJSON(t, mux, "GET", "/api/export/song?fmt=exe", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad fmt status = %d", rec.Code)
	}
	rec = doJSON(t, mux, "GET", "/api/export/ghost?fmt=ymgl", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing project status = %d", rec.Code)
	}
}

func TestExportBrokenProject(t *testing.T) {
	_, mux := newTestServer(t)
	doJSON(t, mux, "POST", "/api/projects", map[string]any{"name": "broken", "ymgl": "not a song"})
	rec := doJSON(t, mux, "GET", "/api/export/broken?fmt=bym", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", rec.Code)
	}
	decodeErrors(t, rec)
}
