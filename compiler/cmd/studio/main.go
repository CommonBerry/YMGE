// Command studio serves the YMGE Studio web app and its JSON API on
// localhost. Compilation runs in-process through the shared compiler
// packages; only WAV rendering shells out to bymplay.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"ymge/internal/version"
)

// The frontend build is copied here by scripts/studio.sh. Only .keep is
// committed; without a real build the server answers with a dev message.
//
//go:embed all:web/dist
var webFS embed.FS

type config struct {
	addr       string
	bymplay   string
	projects   string
	examples   string
	web        http.FileSystem
	webMissing bool
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address (localhost only)")
	bymplay := flag.String("bymplay", "", "path to bymplay (default: PATH, then ./build/bymplay)")
	projects := flag.String("projects", "studio/projects", "directory for saved projects")
	examples := flag.String("examples", "examples", "directory with the official .ymgl examples (read-only)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("studio %s\n", version.Version)
		return
	}
	if !isLoopback(*addr) {
		log.Fatalf("studio: -addr must be a loopback address, got %q", *addr)
	}

	cfg := config{
		addr:     *addr,
		projects: *projects,
		examples: *examples,
		bymplay:  findBymplay(*bymplay),
	}

	dist, err := fs.Sub(webFS, "web/dist")
	if err != nil {
		log.Fatalf("studio: embedded web fs: %v", err)
	}
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		cfg.webMissing = true
	}
	cfg.web = http.FS(dist)

	if err := os.MkdirAll(cfg.projects, 0o755); err != nil {
		log.Fatalf("studio: projects dir: %v", err)
	}

	srv := &server{cfg: cfg, store: projectStore{dir: cfg.projects}}
	mux := http.NewServeMux()
	srv.routes(mux)

	log.Printf("YMGE Studio %s", version.Version)
	log.Printf("listening on http://%s", cfg.addr)
	log.Printf("projects: %s", cfg.projects)
	if cfg.bymplay == "" {
		log.Printf("WARNING: bymplay not found; /api/render and WAV export are disabled")
	} else {
		log.Printf("bymplay: %s", cfg.bymplay)
	}
	if cfg.webMissing {
		log.Printf("frontend not built; run scripts/studio.sh (serving dev message)")
	}
	log.Fatal(http.ListenAndServe(cfg.addr, mux))
}

type server struct {
	cfg   config
	store projectStore
}

func (s *server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/compile", s.handleCompile)
	mux.HandleFunc("POST /api/render", s.handleRender)
	mux.HandleFunc("GET /api/presets", s.handlePresets)

	mux.HandleFunc("GET /api/projects", s.handleProjectList)
	mux.HandleFunc("POST /api/projects", s.handleProjectCreate)
	mux.HandleFunc("GET /api/projects/{name}", s.handleProjectGet)
	mux.HandleFunc("PUT /api/projects/{name}", s.handleProjectPut)
	mux.HandleFunc("DELETE /api/projects/{name}", s.handleProjectDelete)

	mux.HandleFunc("GET /api/export/{name}", s.handleExport)

	mux.HandleFunc("GET /api/examples", s.handleExampleList)
	mux.HandleFunc("GET /api/examples/{name}", s.handleExampleGet)

	// SPA fallback: anything outside /api gets the frontend (or a dev
	// message when the frontend was not built).
	mux.HandleFunc("GET /", s.handleWeb)
}

func (s *server) handleWeb(w http.ResponseWriter, r *http.Request) {
	if s.cfg.webMissing {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>YMGE Studio</title>
<body style="font-family:sans-serif;background:#14161a;color:#dde">
<h1>YMGE Studio</h1>
<p>The frontend is not built. Run <code>scripts/studio.sh</code>, or start the
Vite dev server in <code>studio/web</code> (<code>npm run dev</code>), which
proxies <code>/api</code> to this server.</p>
<p>The JSON API is available under <code>/api</code> (see
<code>GET /api/health</code>).</p>`)
		return
	}
	// Unknown paths fall back to index.html so client-side routing works.
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}
	if f, err := s.cfg.web.Open(path); err == nil {
		f.Close()
		http.StripPrefix("/", http.FileServer(s.cfg.web)).ServeHTTP(w, r)
		return
	}
	r.URL.Path = "/"
	http.StripPrefix("/", http.FileServer(s.cfg.web)).ServeHTTP(w, r)
}

func isLoopback(addr string) bool {
	host := addr
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		host = addr[:i]
	}
	host = strings.Trim(host, "[]")
	return host == "127.0.0.1" || host == "localhost" || host == "::1" || host == ""
}

func findBymplay(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	if path, err := exec.LookPath("bymplay"); err == nil {
		return path
	}
	candidate := filepath.Join("build", "bymplay")
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}
