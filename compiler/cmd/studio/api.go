package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"ymge/internal/bym"
	"ymge/internal/presets"
	"ymge/internal/version"
	"ymge/internal/ymas"
	"ymge/internal/ymgl"
)

const maxBodySize = 1 << 20 // 1 MiB of .ymgl text is far beyond a real song.

// apiError is one structured compiler diagnostic.
type apiError struct {
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeErrors(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"errors": diagnostics(err)})
}

// diagnostics converts compiler errors into structured line/col diagnostics,
// keeping the original message for anything unrecognized.
func diagnostics(err error) []apiError {
	var glErr *ymgl.Error
	var asErr *ymas.Error
	var preErr *bym.PresetError
	switch {
	case errors.As(err, &glErr):
		return []apiError{{Line: glErr.Pos.Line, Col: glErr.Pos.Col, Code: glErr.Code, Message: glErr.Message}}
	case errors.As(err, &asErr):
		return []apiError{{Line: asErr.Pos.Line, Col: asErr.Pos.Col, Code: asErr.Code, Message: asErr.Message}}
	case errors.As(err, &preErr):
		return []apiError{{Code: "preset", Message: preErr.Error()}}
	default:
		return []apiError{{Code: "error", Message: err.Error()}}
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"errors": []apiError{{Code: "bad_request", Message: "invalid JSON body: " + err.Error()}},
		})
		return false
	}
	return true
}

// compileYmgl runs the full in-process chain .ymgl -> .ymas -> .bym.
func compileYmgl(src []byte) (ymasSrc []byte, bymData []byte, err error) {
	ymasSrc, err = ymgl.Compile(src)
	if err != nil {
		return nil, nil, err
	}
	bymData, err = assembleYmas(ymasSrc)
	if err != nil {
		return nil, nil, err
	}
	return ymasSrc, bymData, nil
}

func assembleYmas(src []byte) ([]byte, error) {
	prog, err := ymas.Parse(src)
	if err != nil {
		return nil, err
	}
	file, err := ymas.Assemble(prog)
	if err != nil {
		return nil, err
	}
	return file.Encode()
}

func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"version":     version.Version,
		"bymplay":     s.cfg.bymplay,
		"render":      s.cfg.bymplay != "",
		"web_built":   !s.cfg.webMissing,
		"projects_dir": s.cfg.projects,
	})
}

type compileRequest struct {
	YMGL string `json:"ymgl"`
}

type compileResponse struct {
	YMAS string `json:"ymas"`
	BYM  string `json:"bym"` // base64
}

func (s *server) handleCompile(w http.ResponseWriter, r *http.Request) {
	var req compileRequest
	if !readJSON(w, r, &req) {
		return
	}
	ymasSrc, bymData, err := compileYmgl([]byte(req.YMGL))
	if err != nil {
		writeErrors(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, compileResponse{
		YMAS: string(ymasSrc),
		BYM:  base64.StdEncoding.EncodeToString(bymData),
	})
}

type renderRequest struct {
	YMGL string `json:"ymgl"`
	BYM  string `json:"bym"` // base64, alternative to YMGL
}

func (s *server) handleRender(w http.ResponseWriter, r *http.Request) {
	var req renderRequest
	if !readJSON(w, r, &req) {
		return
	}
	bymData, status, err := s.requestBYM(req.YMGL, req.BYM)
	if err != nil {
		writeErrors(w, status, err)
		return
	}
	wav, err := s.renderWAV(r.Context(), bymData)
	if err != nil {
		writeErrors(w, http.StatusServiceUnavailable, err)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Content-Disposition", `inline; filename="preview.wav"`)
	w.Write(wav)
}

// requestBYM resolves a compile/render request body into .bym bytes.
func (s *server) requestBYM(ymglSrc, bymB64 string) ([]byte, int, error) {
	switch {
	case ymglSrc != "" && bymB64 != "":
		return nil, http.StatusBadRequest, fmt.Errorf("send either ymgl or bym, not both")
	case ymglSrc != "":
		_, data, err := compileYmgl([]byte(ymglSrc))
		return data, http.StatusUnprocessableEntity, err
	case bymB64 != "":
		data, err := base64.StdEncoding.DecodeString(bymB64)
		if err != nil {
			return nil, http.StatusBadRequest, fmt.Errorf("invalid base64 bym: %w", err)
		}
		return data, 0, nil
	default:
		return nil, http.StatusBadRequest, fmt.Errorf("missing ymgl or bym in request body")
	}
}

// renderWAV shells out to bymplay for a single offline pass of the WHOLE
// song (no --seconds: it renders until engine.finished()). bymbench is not
// suitable here: its --wav output is capped at --seconds (default 1).
// This is the only external process the server runs; no audio hardware is
// involved (--wav never opens a device).
func (s *server) renderWAV(parent context.Context, bymData []byte) ([]byte, error) {
	if s.cfg.bymplay == "" {
		return nil, fmt.Errorf("bymplay not found: build it with scripts/build.sh or pass -bymplay")
	}
	ctx, cancel := context.WithTimeout(parent, 120*time.Second)
	defer cancel()

	dir, err := os.MkdirTemp("", "ymge-studio-render-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	bymPath := filepath.Join(dir, "song.bym")
	wavPath := filepath.Join(dir, "song.wav")
	if err := os.WriteFile(bymPath, bymData, 0o600); err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, s.cfg.bymplay, "--wav", wavPath, bymPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("bymplay: %v: %s", err, output)
	}
	return os.ReadFile(wavPath)
}

type operatorJSON struct {
	DT  uint8 `json:"dt"`
	MUL uint8 `json:"mul"`
	TL  uint8 `json:"tl"`
	AR  uint8 `json:"ar"`
	D1R uint8 `json:"d1r"`
	D2R uint8 `json:"d2r"`
	SL  uint8 `json:"sl"`
	RR  uint8 `json:"rr"`
	SSG uint8 `json:"ssg"`
}

type presetJSON struct {
	Algo uint8          `json:"algo"`
	FB   uint8          `json:"fb"`
	Pan  uint8          `json:"pan"`
	AMS  uint8          `json:"ams"`
	PMS  uint8          `json:"pms"`
	Ops  [4]operatorJSON `json:"ops"`
}

func toPresetJSON(p bym.Preset) presetJSON {
	out := presetJSON{Algo: p.Algo, FB: p.FB, Pan: p.Pan, AMS: p.AMS, PMS: p.PMS}
	for i, op := range p.Ops {
		out.Ops[i] = operatorJSON{
			DT: op.DT, MUL: op.MUL, TL: op.TL, AR: op.AR,
			D1R: op.D1R, D2R: op.D2R, SL: op.SL, RR: op.RR, SSG: op.SSG,
		}
	}
	return out
}

func (s *server) handlePresets(w http.ResponseWriter, r *http.Request) {
	styles := make([]map[string]any, 0)
	for _, name := range presets.Names() {
		style, _ := presets.Lookup(name)
		styles = append(styles, map[string]any{
			"name":   style.Name,
			"preset": toPresetJSON(style.Preset),
		})
	}
	// Inclusive maxima from docs/FORMAT.md; minima are always 0.
	writeJSON(w, http.StatusOK, map[string]any{
		"styles": styles,
		"ranges": map[string]int{
			"algo": 7, "fb": 7, "pan": 3, "ams": 3, "pms": 7,
			"dt": 7, "mul": 15, "tl": 127, "ar": 31, "d1r": 31,
			"d2r": 31, "sl": 15, "rr": 15, "ssg": 15,
			"vol": 127, "bpm": 65535, "ticks_per_beat": 255,
		},
	})
}

func (s *server) handleExport(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	format := r.URL.Query().Get("fmt")
	if format == "" {
		format = "ymgl"
	}
	proj, err := s.store.load(name)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	switch format {
	case "ymgl":
		serveDownload(w, name+".ymgl", "text/plain; charset=utf-8", []byte(proj.YMGL))
	case "ymas", "bym", "wav":
		ymasSrc, bymData, err := compileYmgl([]byte(proj.YMGL))
		if err != nil {
			writeErrors(w, http.StatusUnprocessableEntity, err)
			return
		}
		switch format {
		case "ymas":
			serveDownload(w, name+".ymas", "text/plain; charset=utf-8", ymasSrc)
		case "bym":
			serveDownload(w, name+".bym", "application/octet-stream", bymData)
		case "wav":
			wav, err := s.renderWAV(r.Context(), bymData)
			if err != nil {
				writeErrors(w, http.StatusServiceUnavailable, err)
				return
			}
			serveDownload(w, name+".wav", "audio/wav", wav)
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"errors": []apiError{{Code: "bad_request", Message: "fmt must be one of ymgl, ymas, bym, wav"}},
		})
	}
}

func serveDownload(w http.ResponseWriter, filename, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Write(data)
}
