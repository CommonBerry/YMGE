# ADR 0004 — Desktop packaging evaluation for YMGE Studio

**Status:** accepted and implemented (D1)
**Date:** 2026-12-02 (implementation: 2026-12-03)

## Context

YMGE Studio is a client/server web app: a Go server (in-process compiler,
WAV rendering via `bymplay`, project storage) plus a Vue 3 static frontend
with an Emscripten-built `libbym`+`ymfm` preview engine. It currently runs on
`localhost` in the browser. Users will eventually want a desktop app
(offline, double-click, no terminal). The evaluation must not fork the
architecture: the `.ymgl` file, the Go compiler and the WASM engine remain
the only sources of truth.

## Options considered

### A. Tauri + Go sidecar (recommended when the time comes)

The existing Go server becomes a **sidecar** binary spawned by Tauri; the
existing static frontend is bundled as Tauri assets. The frontend talks to
`127.0.0.1:<random port>` exactly as it does today.

- Pros: near-zero frontend changes; keeps the in-process Go compiler and the
  `bymplay` render path; small bundles; Rust shell is light on RAM; the
  `studio.sh` build already produces every artifact (server binary, `dist/`
  with the embedded WASM engine).
- Cons: three toolchains in the build (Rust, Go, Node/Emscripten); per-OS
  sidecar packaging and code-signing; must manage sidecar lifecycle (port
  allocation, shutdown) and per-user `projects/` paths.

### B. Wails (Go-native desktop shell)

Wails embeds a Go backend and a web frontend in one binary, with direct
Go ↔ JS bindings instead of HTTP.

- Pros: single Go binary (no sidecar), no Rust toolchain; the existing
  handlers map naturally to bound methods.
- Cons: requires rewriting the HTTP/JSON layer into Wails bindings (the API
  surface is small, but it is still a second interface to maintain);
  `bymplay` still ships as an external tool or must become a Go library
  (it is C++); smaller ecosystem than Tauri.

### C. PWA / keep browser-only

Ship the app as an installable PWA (service worker + manifest); the Go
server keeps running on localhost.

- Pros: zero new native code; offline-capable frontend (WASM included);
  updates are trivial.
- Cons: still needs the local server process, so it does not remove the
  terminal requirement; OS integration is limited (no native file
  associations, weaker menu/keyboard integration).

### D. Electron

- Cons for this project: large runtime, high RAM, and the Go server would
  still be a sidecar. No advantage over Tauri here.

## Decision

Prefer **Tauri + Go sidecar (A)** when desktop packaging is scheduled, with
**PWA (C)** as the zero-cost intermediate step for users who only want an
icon. Wails (B) stays as a fallback if maintaining two thin shells ever
becomes cheaper than the sidecar.

## Implementation notes (D1)

Tauri spawns `studio` and supplies `bymplay` as a second sidecar. The server
listens on a dynamically allocated loopback port; a real `/api/health` request
must succeed before the main window is created. The sidecar is terminated on
application exit. Projects use the platform app-data directory and examples
are bundled as read-only resources.

One detail was refined during implementation: the webview loads the frontend
**from the Go sidecar's loopback origin**, rather than from `tauri://localhost`.
The production frontend is still bundled (inside the Go executable), but this
keeps API requests, WASM/worklet loading and downloads on exactly the same
origin as the browser build. No CORS exception, frontend API switch or second
compilation path is needed.

The remaining AudioWorklet caveat is unchanged: transport validation in a
regular browser/WebKitGTK runtime is still required; WAV fallback is shared.
The Rust+Go+Node build and native prerequisites are documented in
`docs/RELEASE.md`.
