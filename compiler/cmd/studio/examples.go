package main

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Official read-only examples shipped in the repository (used by the "New
// from example" menu). Names are validated like project names, and only
// regular .ymgl files inside the configured directory are served.

func (s *server) handleExampleList(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(s.cfg.examples)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	names := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".ymgl") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".ymgl")
		if validProjectName(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	writeJSON(w, http.StatusOK, map[string]any{"examples": names})
}

func (s *server) handleExampleGet(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !validProjectName(name) {
		writeStoreError(w, errInvalidName)
		return
	}
	data, err := os.ReadFile(filepath.Join(s.cfg.examples, name+".ymgl"))
	if os.IsNotExist(err) {
		writeStoreError(w, errProjectNotFound)
		return
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(data)
}
