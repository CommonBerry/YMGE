package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// projectStore keeps each project as a pair of files: NAME.ymgl (the source
// of truth, compatible with the CLI tools) and NAME.ui.json (opaque UI state
// owned by the frontend).
type projectStore struct {
	dir string
}

type project struct {
	Name string          `json:"name"`
	YMGL string          `json:"ymgl"`
	UI   json.RawMessage `json:"ui,omitempty"`
}

type projectSummary struct {
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"updated_at"`
	Size      int64     `json:"size"`
}

var (
	errProjectNotFound = errors.New("project not found")
	errProjectExists   = errors.New("project already exists")
	errInvalidName     = errors.New("invalid project name")
)

var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func validProjectName(name string) bool {
	// The regexp blocks separators; the explicit ".." check rejects names
	// like ".." that would otherwise be valid path components.
	return namePattern.MatchString(name) && name != ".." && !regexp.MustCompile(`\.\.`).MatchString(name)
}

func (s projectStore) paths(name string) (ymglPath, uiPath string, err error) {
	if !validProjectName(name) {
		return "", "", errInvalidName
	}
	return filepath.Join(s.dir, name+".ymgl"), filepath.Join(s.dir, name+".ui.json"), nil
}

func (s projectStore) list() ([]projectSummary, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	out := make([]projectSummary, 0)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".ymgl" {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		name := entry.Name()[:len(entry.Name())-len(".ymgl")]
		if !validProjectName(name) {
			continue
		}
		out = append(out, projectSummary{Name: name, UpdatedAt: info.ModTime().UTC(), Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s projectStore) load(name string) (project, error) {
	ymglPath, uiPath, err := s.paths(name)
	if err != nil {
		return project{}, err
	}
	src, err := os.ReadFile(ymglPath)
	if errors.Is(err, os.ErrNotExist) {
		return project{}, errProjectNotFound
	}
	if err != nil {
		return project{}, err
	}
	proj := project{Name: name, YMGL: string(src)}
	if ui, err := os.ReadFile(uiPath); err == nil && json.Valid(ui) {
		proj.UI = ui
	}
	return proj, nil
}

// save writes the project atomically-ish (write temp + rename). createOnly
// rejects overwriting an existing project.
func (s projectStore) save(proj project, createOnly bool) error {
	ymglPath, uiPath, err := s.paths(proj.Name)
	if err != nil {
		return err
	}
	if createOnly {
		if _, err := os.Stat(ymglPath); err == nil {
			return errProjectExists
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	if err := writeFileAtomic(ymglPath, []byte(proj.YMGL)); err != nil {
		return err
	}
	ui := proj.UI
	if len(ui) == 0 {
		ui = json.RawMessage(`{}`)
	}
	if !json.Valid(ui) {
		return fmt.Errorf("invalid ui JSON")
	}
	return writeFileAtomic(uiPath, ui)
}

func (s projectStore) delete(name string) error {
	ymglPath, uiPath, err := s.paths(name)
	if err != nil {
		return err
	}
	if err := os.Remove(ymglPath); errors.Is(err, os.ErrNotExist) {
		return errProjectNotFound
	} else if err != nil {
		return err
	}
	if err := os.Remove(uiPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".studio-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errProjectNotFound):
		writeErrors(w, http.StatusNotFound, err)
	case errors.Is(err, errProjectExists):
		writeErrors(w, http.StatusConflict, err)
	case errors.Is(err, errInvalidName):
		writeErrors(w, http.StatusBadRequest, err)
	default:
		writeErrors(w, http.StatusInternalServerError, err)
	}
}

func (s *server) handleProjectList(w http.ResponseWriter, r *http.Request) {
	projects, err := s.store.list()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

type projectRequest struct {
	Name string          `json:"name"`
	YMGL string          `json:"ymgl"`
	UI   json.RawMessage `json:"ui"`
}

func (s *server) handleProjectCreate(w http.ResponseWriter, r *http.Request) {
	var req projectRequest
	if !readJSON(w, r, &req) {
		return
	}
	proj := project{Name: req.Name, YMGL: req.YMGL, UI: req.UI}
	if err := s.store.save(proj, true); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, proj)
}

func (s *server) handleProjectGet(w http.ResponseWriter, r *http.Request) {
	proj, err := s.store.load(r.PathValue("name"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, proj)
}

func (s *server) handleProjectPut(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var req projectRequest
	if !readJSON(w, r, &req) {
		return
	}
	if _, err := s.store.load(name); err != nil {
		writeStoreError(w, err)
		return
	}
	proj := project{Name: name, YMGL: req.YMGL, UI: req.UI}
	if err := s.store.save(proj, false); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, proj)
}

func (s *server) handleProjectDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.store.delete(r.PathValue("name")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
