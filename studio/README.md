# YMGE Studio

Browser-based visual composer for the YM2612, on top of the existing
`.ymgl → .ymas → .bym → libbym` pipeline. Runs on `localhost`; the `.ymgl`
file stays the source of truth and compiles identically with the CLI tools.

**Status:** S5 and the Tauri desktop shell (D1) complete — professional interface implementing
[`docs/DESIGN.md`](../docs/DESIGN.md), responsive desktop workspace with
collapsible panels, numeric scrubbers throughout the FM editor, complete
song overview, easy horizontal navigation and a draggable persistent
playhead. The real-time WASM preview remains bit-identical to `bymplay` for
all 6 golden examples; unresponsive AudioWorklet steps fall back to WAV after
2 seconds. The Tauri desktop shell reuses this same frontend and sidecar API
([ADR 0004](../docs/adr/0004-desktop-evaluation.md)). See [`TODO.md`](TODO.md)
for the completed phased plan.

**Environment note:** the embedded OpenCode Chromium hangs on *any*
`AudioWorklet.addModule` (even a `data:` URL), so the WAV fallback engages
there after 2 seconds. Validate the real-time Worklet transport in a regular
Chrome/Firefox by pressing Play; the WASM/native PCM parity proof is
`studio/wasm/poc.mjs`.

**WASM build:** `studio/wasm/build.sh` (requires emsdk at `~/tools/emsdk`,
override with `$EMSDK`) compiles `libbym` + `ymfm` into a single-file UMD
`engine.js`, then prepends it to the processor to produce a self-contained
`preview-worklet.js` (AudioWorklet supports neither ES-module imports nor
`importScripts`). `scripts/studio.sh` runs it automatically when emsdk is
present; `studio/wasm/poc.mjs [name]` checks the PCM hash against
`tests/golden`.

**Editing:** click empty grid to draw, drag note body to move, drag its right
edge to resize, right-click to delete. Mouse wheel scrolls, Shift+wheel (or
wheel over the ruler) pans horizontally, Ctrl+wheel zooms time and Alt+wheel
zooms the keyboard. The bottom scrollbar and its page buttons provide direct
horizontal navigation. The timeline is **virtually unbounded**: approaching
the right edge appends two more bars of grid, without shrinking when you
scroll back, and both the playhead and new notes can be placed there. The
vertical scrollbar and octave buttons cover the complete **C0–D#9** range
(112 notes). **Fit** shows the whole arrangement and keyboard at once.
Horizontal zoom is clamped to **0.25–32 px/tick** and keyboard lanes to
**4–24 px**, including Fit and restored UI state. Snap and channel selectors
sit above the roll.
The **select tool** (or Shift in pencil mode) provides marquee
multi-selection across channels and group moves; `Ctrl+A/C/D/V`, `Delete`
and `Esc` work on the selection. `Space` toggles play/pause when focus is not
on another control. **Click or drag the ruler** to move the persistent
playhead before play, while paused or during playback. Play starts/resumes
from that position in both WASM and WAV; Stop returns to zero. Playback is
disabled until at least one note exists in any track; deleting every note
also stops the current preview. Mute/solo affect preview only; pan comes from
the instrument preset (`.ymgl` has no per-channel `vol`/`pan` fields).

**Projects:** `New` offers empty/demo/six-channel templates plus every
official example; `Open` lists saved projects; `Import` (or dropping a
`.ymgl` onto the roll) imports any `.ymgl` file from disk, parsed
client-side with line/col errors. Multi-track files open in the read-only
**Song — all tracks** overview, which draws every section in `play` order
(including repeated runs and the loop point). Double-click a section, or pick
one track in the selector, to edit it; the source remains track-based and
round-trips unchanged. Loading/importing a document stops the previous
preview and resets the playhead. `Save` persists to `studio/projects/`
(`.ymgl` + UI sidecar) and autosave follows edits. Export
(`ymgl/ymas/bym/wav`) always uses the current buffer — no save required.

**Feedback:** non-blocking toasts (bottom right) report saves, imports and
errors; compiler diagnostics highlight the offending channels with a red
border and warning icon in the channel list, with details in the inspector.

**Interface:** the Osmium design system uses the strict quantized palette,
4px spatial grid, square geometry, 20/24px controls and 16px monochrome SVG
icons. **Inter Variable** and **JetBrains Mono Variable** are self-hosted WOFF2
fonts, so browser and Tauri/WebKitGTK builds use identical UI and Canvas
metrics without depending on installed system fonts. The workspace is
responsive on desktop; below **1024×640**, only a
desktop-viewport-required notice is shown. Channels and Inspector can be
collapsed independently from the status bar; the piano keeps its own grid
column and expands into the released space. FM and tempo values use
**Numeric Scrubbers**:
drag vertically (1 step per 2px), hold a modifier for fine adjustment (1 step
per 8px), double-click for direct entry, or use arrow/Page/Home/End keys.

## Run

```sh
scripts/studio.sh            # builds C++ tools (if needed), frontend, server
                             # and opens http://127.0.0.1:8080
scripts/studio.sh --no-run   # build only
```

Requirements: Go ≥ 1.22, Node ≥ 20 (both work via `mise`), CMake/C++20 for
`bymplay` (WAV rendering only — no audio hardware needed).

## Tauri desktop

```sh
scripts/desktop.sh          # native development build and launch
scripts/desktop.sh --build  # native production bundles
```

Requires Rust/Cargo and the platform packages from the
[Tauri prerequisites](https://v2.tauri.app/start/prerequisites/). The desktop
shell spawns the Go server on an available loopback port and opens the same
embedded frontend after `/api/health` succeeds. `studio` and `bymplay` are
bundled as sidecars; examples are read-only resources. Projects are stored in
`app_data/projects` for the current OS user, separately from browser projects.
Closing the app kills its server. See
[`docs/adr/0004-desktop-evaluation.md`](../docs/adr/0004-desktop-evaluation.md).

## Dev workflow (hot reload)

```sh
build/studio                          # API on :8080
cd studio/web && npm run dev          # Vite on :5173, proxies /api to :8080
```

Open http://localhost:5173 while editing the frontend. The production build
is embedded into the Go binary (`compiler/cmd/studio/web/dist`, copied by
`scripts/studio.sh`); only a `.keep` placeholder is committed.

## Layout

```
compiler/cmd/studio/     Go server (net/http, no external deps)
  main.go                flags, routes, embedded frontend, SPA fallback
  api.go                 compile/render/presets/export handlers
  projects.go            .ymgl + .ui.json storage (atomic writes)
  *_test.go              httptest suites (fake + real bymplay)
studio/desktop/          Tauri 2 shell, sidecar build and native bundles
  src-tauri/src/main.rs  sidecar lifecycle, dynamic port and main window
  scripts/prepare.mjs    canonical Studio build + target-triple binaries
studio/web/              Vue 3 + TS + Vite + Pinia
  src/api/client.ts      typed API client (stateless compile/render)
  src/stores/project.ts  project document + UI state
  src/components/        TransportBar, TrackList, PianoRoll, InspectorPanel
studio/projects/         saved projects (git-ignored)
```

## API

All compile/render endpoints are **stateless** (they take text, not ids), so
unsaved edits preview and export. Errors are always
`{"errors": [{line, col, code, message}]}` with 1-based positions from the
shared compiler.

| Endpoint | Body / query | Response |
|---|---|---|
| `GET /api/health` | — | `{ok, version, render, web_built, ...}` |
| `POST /api/compile` | `{ymgl}` | `{ymas, bym}` (base64) or 422 diagnostics |
| `POST /api/render` | `{ymgl}` **or** `{bym}` | `audio/wav` (one offline pass via `bymplay`) |
| `GET /api/presets` | — | 9 expanded styles + FM parameter ranges |
| `GET /api/projects` | — | `{projects: [{name, updated_at, size}]}` |
| `POST /api/projects` | `{name, ymgl, ui}` | 201 (409 if the name exists) |
| `GET /api/projects/{name}` | — | `{name, ymgl, ui}` |
| `PUT /api/projects/{name}` | `{ymgl, ui}` | 200 (404 if missing) |
| `DELETE /api/projects/{name}` | — | 204 |
| `GET /api/export/{name}?fmt=` | `ymgl\|ymas\|bym\|wav` | file download |
| `GET /api/examples` | — | official example names (read-only) |
| `GET /api/examples/{name}` | — | the example `.ymgl` text |

Project names: `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`, no `..`, no separators.
Each project is stored as `NAME.ymgl` + `NAME.ui.json` in `studio/projects`.

## Tests

```sh
cd compiler && go test ./cmd/studio/    # API + storage (real bymplay test
                                        # auto-skips if build/bymplay is absent)
cd studio/web && npm run typecheck
cd studio/web && npm test               # model units + e2e parity (e2e skips
                                        # when the server is offline)
cd studio/web && npm run test:e2e       # same, but REQUIRES the server on :8080
cd studio/desktop/src-tauri && cargo fmt --check && cargo check
```

The e2e suite parses every `examples/*.ymgl`, re-serializes it through the
Studio model and asserts that `/api/compile` returns `.bym` bytes identical
to `tests/golden`. The UI flow (open → export) was also verified end to end:
the downloaded `clean.bym` matches the golden byte for byte.
