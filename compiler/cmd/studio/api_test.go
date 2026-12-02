package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testYMGL = `metadata {
  title: "Test"
  bpm: 120
  ticks_per_beat: 4
  loop: false
}

instruments {
  lead: { style: "bright_lead" }
}

track main {
  ch1 { instrument: lead, notes: "A4 - - - A4 - - -" }
}

play {
  run: main
}
`

func newTestServer(t *testing.T) (*server, *http.ServeMux) {
	t.Helper()
	srv := &server{
		cfg: config{
			projects:   t.TempDir(),
			webMissing: true,
		},
	}
	srv.store = projectStore{dir: srv.cfg.projects}
	mux := http.NewServeMux()
	srv.routes(mux)
	return srv, mux
}

func doJSON(t *testing.T, mux *http.ServeMux, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decodeErrors(t *testing.T, rec *httptest.ResponseRecorder) []apiError {
	t.Helper()
	var payload struct {
		Errors []apiError `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode errors: %v: %s", err, rec.Body.String())
	}
	if len(payload.Errors) == 0 {
		t.Fatalf("expected errors, got none: %s", rec.Body.String())
	}
	return payload.Errors
}

func TestHealth(t *testing.T) {
	_, mux := newTestServer(t)
	rec := doJSON(t, mux, "GET", "/api/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var payload map[string]any
	json.Unmarshal(rec.Body.Bytes(), &payload)
	if payload["ok"] != true || payload["version"] == "" {
		t.Fatalf("unexpected health payload: %v", payload)
	}
}

func TestCompileOK(t *testing.T) {
	_, mux := newTestServer(t)
	rec := doJSON(t, mux, "POST", "/api/compile", map[string]string{"ymgl": testYMGL})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var payload compileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.Contains(payload.YMAS, ".format 1") || !strings.Contains(payload.YMAS, ".preset") {
		t.Fatalf("unexpected ymas output:\n%s", payload.YMAS)
	}
	data, err := base64.StdEncoding.DecodeString(payload.BYM)
	if err != nil {
		t.Fatalf("bym base64: %v", err)
	}
	if len(data) < 36 || string(data[:4]) != "BYM1" {
		t.Fatalf("invalid bym image: %d bytes", len(data))
	}
}

func TestCompileMatchesCLIChain(t *testing.T) {
	// The API must produce exactly the same bytes as the ymglc+ymas CLIs.
	_, mux := newTestServer(t)
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "demo.ymgl"))
	if err != nil {
		t.Skipf("examples/demo.ymgl not available: %v", err)
	}
	rec := doJSON(t, mux, "POST", "/api/compile", map[string]string{"ymgl": string(src)})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var payload compileResponse
	json.Unmarshal(rec.Body.Bytes(), &payload)
	got, _ := base64.StdEncoding.DecodeString(payload.BYM)
	want, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "golden", "demo.bym"))
	if err != nil {
		t.Skipf("golden demo.bym not available: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("compiled demo.bym differs from golden (%d vs %d bytes)", len(got), len(want))
	}
}

func TestCompileErrorHasPosition(t *testing.T) {
	_, mux := newTestServer(t)
	rec := doJSON(t, mux, "POST", "/api/compile", map[string]string{"ymgl": "metadata {\n  bpm: nope\n}\n"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	errs := decodeErrors(t, rec)
	if errs[0].Line == 0 || errs[0].Code == "" || errs[0].Message == "" {
		t.Fatalf("expected positioned diagnostic, got %+v", errs[0])
	}
}

func TestCompileBadJSON(t *testing.T) {
	_, mux := newTestServer(t)
	req := httptest.NewRequest("POST", "/api/compile", strings.NewReader("not json"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestPresets(t *testing.T) {
	_, mux := newTestServer(t)
	rec := doJSON(t, mux, "GET", "/api/presets", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var payload struct {
		Styles []struct {
			Name   string     `json:"name"`
			Preset presetJSON `json:"preset"`
		} `json:"styles"`
		Ranges map[string]int `json:"ranges"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(payload.Styles) != 9 {
		t.Fatalf("expected 9 styles, got %d", len(payload.Styles))
	}
	if payload.Ranges["algo"] != 7 || payload.Ranges["tl"] != 127 {
		t.Fatalf("unexpected ranges: %v", payload.Ranges)
	}
	for _, style := range payload.Styles {
		if len(style.Preset.Ops) != 4 || style.Name == "" {
			t.Fatalf("incomplete style: %+v", style)
		}
	}
}

// fakeBymplay writes a shell script that mimics `bymbench --wav OUT IN` by
// emitting a minimal RIFF header, so the render plumbing is tested without
// the C++ toolchain.
func fakeBymplay(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "bymbench")
	script := `#!/bin/sh
out=""
while [ $# -gt 0 ]; do
  case "$1" in
    --wav) out="$2"; shift 2 ;;
    *) shift ;;
  esac
done
[ -n "$out" ] || exit 1
printf 'RIFF0000WAVEfmt ' > "$out"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake bymbench: %v", err)
	}
	return path
}

func TestRenderWithFakeBymbench(t *testing.T) {
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = fakeBymplay(t)
	rec := doJSON(t, mux, "POST", "/api/render", map[string]string{"ymgl": testYMGL})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "audio/wav" {
		t.Fatalf("content type = %q", got)
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("RIFF")) {
		t.Fatalf("not a WAV: %q", rec.Body.Bytes())
	}
}

func TestRenderAcceptsBYM(t *testing.T) {
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = fakeBymplay(t)
	compiled := doJSON(t, mux, "POST", "/api/compile", map[string]string{"ymgl": testYMGL})
	var payload compileResponse
	json.Unmarshal(compiled.Body.Bytes(), &payload)

	rec := doJSON(t, mux, "POST", "/api/render", map[string]string{"bym": payload.BYM})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRenderValidation(t *testing.T) {
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = fakeBymplay(t)

	rec := doJSON(t, mux, "POST", "/api/render", map[string]string{})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty body status = %d", rec.Code)
	}
	rec = doJSON(t, mux, "POST", "/api/render", map[string]string{"ymgl": testYMGL, "bym": "AAAA"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("both fields status = %d", rec.Code)
	}
}

func TestRenderWithoutBymbench(t *testing.T) {
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = ""
	rec := doJSON(t, mux, "POST", "/api/render", map[string]string{"ymgl": testYMGL})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRenderRealBymplay(t *testing.T) {
	path := filepath.Join("..", "..", "..", "build", "bymplay")
	if _, err := os.Stat(path); err != nil {
		t.Skip("build/bymplay not built; skipping real render test")
	}
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = path
	rec := doJSON(t, mux, "POST", "/api/render", map[string]string{"ymgl": testYMGL})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.Bytes()
	if len(body) < 44 || !bytes.HasPrefix(body, []byte("RIFF")) || string(body[8:12]) != "WAVE" {
		t.Fatalf("invalid real WAV: %d bytes", len(body))
	}
	fmt.Printf("real bymplay render: %d bytes WAV\n", len(body))
}

// The render must cover the WHOLE song, not a 1-second excerpt (the S1 bug
// caused by bymbench's default --seconds=1). clean.ymgl runs 64 ticks at
// 140 BPM with 4 ticks/beat: 16 beats = ~6.86 s = 329143 frames at 48 kHz.
func TestRenderRealBymplayFullSong(t *testing.T) {
	path := filepath.Join("..", "..", "..", "build", "bymplay")
	if _, err := os.Stat(path); err != nil {
		t.Skip("build/bymplay not built; skipping real render test")
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "clean.ymgl"))
	if err != nil {
		t.Skipf("examples/clean.ymgl not available: %v", err)
	}
	srv, mux := newTestServer(t)
	srv.cfg.bymplay = path
	rec := doJSON(t, mux, "POST", "/api/render", map[string]string{"ymgl": string(src)})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.Bytes()
	// stereo 16-bit: 4 bytes per frame; require at least 6 seconds.
	const minBytes = 6 * 48000 * 4
	if len(body) < minBytes {
		t.Fatalf("WAV truncated: %d bytes (%.2fs), want >= %d (6s)",
			len(body), float64(len(body)-44)/4/48000, minBytes)
	}
	fmt.Printf("full-song render: %d bytes (%.2fs)\n", len(body), float64(len(body)-44)/4/48000)
}

func TestWebDevFallback(t *testing.T) {
	_, mux := newTestServer(t)
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "frontend is not built") {
		t.Fatalf("unexpected fallback: %d %s", rec.Code, rec.Body.String())
	}
}
