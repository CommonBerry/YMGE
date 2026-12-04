# YMGE Studio — Implementation TODO

**Scope:** client/server visual composer for the YM2612 (piano roll, real-time
preview, full `.ymgl → .ymas → .bym → audio` flow, fast export), running in the
browser on `localhost` and in the Tauri desktop shell (D1).
**Master guidelines:** [`../AGENTS.md`](../AGENTS.md) (§3.4 Studio Architecture
and "YMGE Studio Rules").
**Stack (decided):** Vue 3 + TypeScript + Vite + Pinia · Canvas 2D piano roll ·
Go server at `compiler/cmd/studio` · preview WAV first, then WASM/AudioWorklet ·
Tauri 2 desktop shell at `studio/desktop` (D1).
**Legend:** IDs are stable references — tick items, never renumber.

---

## ⛔ Phase gate (mandatory)

**After completing each phase (S0–S4), STOP and ask the user what to do next.
Never start the next phase automatically.** This rule is also recorded in
`AGENTS.md` → "YMGE Studio Rules", item 5.

---

## Repository layout target

```
YMGE/
├── compiler/
│   └── cmd/studio/          Go server: main.go (+ api tests)
├── studio/
│   ├── TODO.md              this file
│   ├── web/                 Vue 3 + TS + Vite + Pinia frontend
│   │   ├── src/components/  PianoRoll, TrackList, InstrumentEditor, ...
│   │   ├── src/stores/      Pinia project store (mirrors .ymgl)
│   │   ├── src/audio/       WAV preview (S1) → WASM worklet client (S3)
│   │   └── src/api/         typed HTTP client for the Go API
│   ├── wasm/                Emscripten build of libbym + ymfm (S3)
│   └── projects/            saved projects: NAME.ymgl + NAME.ui.json
└── scripts/studio.sh        build/run server + web (+ wasm in S3)
```

**Compiler packages reused by the server (module `ymge`, Go 1.22):**
`ymgl.Compile(src) → .ymas` · `ymas.Parse` + `ymas.Assemble` → `*bym.File` ·
`bym.File.Encode() → .bym` · `bym.Disassemble` (debug/round-trip) ·
`presets.Names/Lookup` · `notes.Parse/Name/Lookup`.

---

## S0 — Foundation: Go server + frontend skeleton

**Goal:** one binary serves the Vue app and a working compile/render API on
`localhost`; the full chain `.ymgl → .ymas → .bym → WAV` answers over HTTP.

- [x] **S0.1** Create `compiler/cmd/studio/main.go`: HTTP server (stdlib
  `net/http`, no external router), configurable `-addr` (default
  `127.0.0.1:8080`), `-bymplay` path, `-projects` dir (`studio/projects`).
- [x] **S0.2** `POST /api/compile`: body = `.ymgl` text → in-process
  `ymgl.Compile` → `ymas.Parse`/`Assemble` → `bym.Encode`; respond
  `{ ymas, bym_base64 }` or `{ errors: [{line, col, msg}] }` (map the
  compiler's existing error types; no shell-out).
- [x] **S0.3** `POST /api/render`: body = `.ymgl` text (or `bym_base64`) →
  compile → write temp `.bym` → shell-out `bymbench --wav` (or `bymplay
  --wav`) → respond `audio/wav`; delete temp files. No ALSA dependency.
- [x] **S0.4** `GET /api/presets`: 9 style names via `presets.Names()` plus
  the expanded FM patch of each style and the parameter ranges from
  `docs/FORMAT.md` (for the S2 editor).
- [x] **S0.5** Project CRUD: `GET/POST /api/projects`,
  `GET/PUT/DELETE /api/projects/{name}`; storage = `NAME.ymgl` +
  `NAME.ui.json` sidecar in `studio/projects`; path-traversal-safe names.
- [x] **S0.6** `GET /api/export/{name}?fmt=ymgl|ymas|bym|wav`: compile from
  the saved `.ymgl` and stream the file with the right content type.
- [x] **S0.7** Serve the frontend `studio/web/dist` via `embed.FS` (fallback
  to a dev message when not built); `GET /api/health`.
- [x] **S0.8** Scaffold `studio/web` (Vite + Vue 3 + TS + Pinia): DAW layout
  (transport top, tracks left, roll center, inspector right), typed API
  client, dark theme base CSS.
- [x] **S0.9** `scripts/studio.sh`: build C++ tools if missing, build server,
  build frontend, run. Document in `studio/README.md`.
- [x] **S0.10** Tests: Go `httptest` table tests for compile (valid +
  line/col errors), render (WAV magic `RIFF`), CRUD round-trip, traversal
  rejection; `go test ./...` stays green; existing `scripts/test.sh`
  untouched and green.

**Done when:** `studio.sh` starts the server; a curl/HTTP client compiles
`examples/demo.ymgl` through the API and downloads a playable WAV; the Vue
skeleton loads at `http://localhost:8080`.

⛔ **STOP — ask the user before starting S1.**

---

## S1 — Piano roll + 6 channels + WAV preview + export (MVP part 1)

**Goal:** compose a multi-channel song from scratch, hear it, export it —
without touching the terminal.

- [x] **S1.1** Pinia `project` store mirroring `.ymgl` 1:1: `metadata`
  (title/bpm/ticks_per_beat/loop), `instruments`, `tracks`, `play`; notes as
  `(pitch, start_tick, duration_ticks)`; undo/redo command stack; dirty flag
  + debounced autosave through the CRUD API.
- [x] **S1.2** `.ymgl` serializer/deserializer in TS: events ↔ timeline
  strings (`C4 - - .`, `|` bars), `run:`/`loop:` play block, `style`
  instruments; round-trip tests against the golden examples (serialize →
  `/api/compile` → byte-identical `.bym`).
- [x] **S1.3** `PianoRoll.vue` (Canvas 2D): piano keys gutter, tick grid with
  snap (1/1–1/16 beat), draw/move/resize notes, right-click delete, velocity-
  free (YM2612 uses `vol` per channel), bar lines, horizontal/vertical zoom
  and scroll, DPR-aware rendering, 60 fps pan/draw on a full song.
- [x] **S1.4** Monophonic rule per channel: creating/moving/resizing a note
  clamps or rejects overlaps inside the same channel (visual hint on clash).
- [x] **S1.5** `TrackList.vue`: 6 channels, per-channel instrument dropdown
  (9 styles + custom presets), mute/solo (client-side: excluded channels at
  serialize time for preview only), channel color coding on the roll, pan
  badge from the instrument preset. **Format finding:** `.ymgl` has no
  per-channel `vol`/`pan` fields — pan comes from the instrument preset
  (editable in S2); per-channel volume would require a format extension
  (candidate for the v0.2 backlog, not done here).
- [x] **S1.6** Play-block editor: ordered `run:` track list + optional final
  `loop:`; loop-point marker rendered on the ruler.
- [x] **S1.7** Transport + WAV preview: play/stop → `/api/compile` +
  `/api/render` → Web Audio playback; playback cursor synced on the roll;
  compile errors surfaced in a panel with line/col (click → highlight).
- [x] **S1.8** Export menu: one-click download `ymgl | ymas | bym | wav`
  (uses `/api/export`, also for unsaved buffer via stateless compile+render).
- [x] **S1.9** Project open/save/rename/new dialogs wired to the CRUD API.
- [x] **S1.10** Tests: Vitest for serializer round-trips and monophonic
  clamping; e2e smoke (Playwright or manual checklist): recreate
  `examples/clean.ymgl` visually and export a byte-identical `.bym`.

**Done when:** a user recreates `examples/demo.ymgl` (or a new 6-channel
song) entirely in the browser, previews it as WAV and exports all four
formats; `.bym` matches CLI output byte for byte.

⛔ **STOP — ask the user before starting S2.**

---

## S2 — Full FM instrument editor (MVP part 2)

**Goal:** complete sound design in the browser, matching every `.ymas`
preset field.

- [x] **S2.1** `InstrumentEditor.vue`: `algo` selector with static SVG
  diagrams of the 8 algorithms, `fb`, `pan`, `ams`, `pms` controls.
- [x] **S2.2** 4× `OperatorPanel.vue`: sliders + numeric inputs for
  `dt, mul, tl, ar, d1r, d2r, sl, rr, ssg` with exact ranges from
  `docs/FORMAT.md`; carrier/modulator emphasis per selected algorithm.
- [x] **S2.3** `EnvelopeCanvas.vue`: per-operator ADSR drawing
  (AR → D1R → D2R/SL → RR) updating live with the sliders.
- [x] **S2.4** Preset audition: **client-side** minimal one-note project
  (`src/model/audition.ts`) rendered through the existing stateless
  `/api/render` — no dedicated endpoint needed. "Test (A4)" button in the
  editor (no WASM needed); silent-carrier patches are rejected with the
  compiler's structured `E_PRESET` error.
- [x] **S2.5** "Start from style": expand any built-in style via
  `/api/presets` into an editable custom preset; save presets inside the
  project `.ymgl` (explicit FM blocks, per `docs/FORMAT.md`).
- [x] **S2.6** Read-only "generated `.ymas`" tab with syntax highlight,
  updated after each compile (learn/debug the technical layer).
- [x] **S2.7** Tests: preset field validation boundaries, `.ymgl` explicit
  preset round-trip through `/api/compile`, audition endpoint returns WAV.

**Done when:** every built-in style can be duplicated, edited across all FM
parameters, auditioned in isolation and used in a song; exported `.ymas`
contains the explicit preset blocks and assembles with the CLI.

⛔ **STOP — ask the user before starting S3.**

---

## S3 — Real-time preview (WASM + AudioWorklet)

**Goal:** instant play/pause/seek and live recompile during playback, with
audio identical to `bymplay`.

- [x] **S3.1** POC first: compile `libbym` + `ymfm` with Emscripten
  (`studio/wasm/`, CMake toolchain or direct `em++`); validate C++20 support
  and render `examples/demo.bym` to PCM in Node or a test page. **If the POC
  fails, stop and report options before building the rest.**
- [x] **S3.2** Worklet processor: ring-buffer-free design (engine renders
  directly into the output buffers), fixed pre-allocated buffers, 48 kHz
  native `AudioContext` rate, zero allocation per process call.
- [x] **S3.3** TS wrapper: `/api/compile` → `.bym` bytes → `postMessage` to
  the worklet; transport messages (load/play/pause/stop/seek/set_loop).
- [x] **S3.4** Transport upgrade: play/pause/stop, ruler click seek, looping,
  sample-accurate cursor on the roll. **Live validation of the worklet
  transport is pending a real browser** (the embedded OpenCode Chromium
  hangs on any `AudioWorklet.addModule`, even a `data:` URL — environment
  limitation, not an engine issue; the WAV fallback engages automatically).
- [x] **S3.5** Hot-swap: debounced recompile during editing; double-buffered
  engine swap without stopping playback (chip-accurate seek preserves the
  tick position). Same live-validation caveat as S3.4 (needs a real browser).
- [x] **S3.6** Keep WAV rendering for export and as a fallback preview path
  (flag in the UI); verify parity WASM vs `bymplay` on a golden PCM hash.
- [x] **S3.7** `scripts/studio.sh` extended to build the WASM artifact;
  document Emscripten requirement in `studio/README.md`.

**Done when:** editing notes while a loop plays is audible without pressing
stop; seek is instant; rendered PCM matches the native engine on the golden
example.

⛔ **STOP — ask the user before starting S4.**

---

## S4 — Polish and hand-off

- [x] **S4.1** Inline compile-error markers in the roll/track context and
  non-blocking toast notifications.
- [x] **S4.2** DAW shortcuts: space (play/pause), Ctrl/Cmd+Z / Shift+Z
  (undo/redo), Ctrl/Cmd+S (save), Delete, Ctrl/Cmd+D (duplicate),
  Ctrl/Cmd+C/V (copy/paste regions).
- [x] **S4.3** Multi-select, marquee selection, copy/paste and duplicate of
  note regions across channels.
- [x] **S4.4** Project templates (empty, demo-like 3ch, full 6ch) and example
  import from `examples/`.
- [x] **S4.9** Import arbitrary `.ymgl` files from disk: file-picker /
  drag-and-drop on the roll → client-side `parseYmgl` into the current
  document (no server round-trip needed), with an optional "save into
  projects" step. Parse errors surface with line/col. CLI parity must hold:
  an imported file re-exports to a byte-identical `.bym`. (Small, isolated
  feature — may be pulled forward on user request.)
- [x] **S4.5** Performance pass: large-song roll rendering (virtualization /
  offscreen canvas if needed), compile debounce tuning.
- [x] **S4.6** Docs: `studio/README.md` (run, architecture, API table),
  `docs/QUICKSTART.md` cross-link, screenshots; `CHANGELOG.md` entry.
- [x] **S4.7** Full regression: `scripts/test.sh`, `scripts/ci.sh`, Go tests,
  Vitest, golden parity untouched.
- [x] **S4.8** Re-evaluate Tauri (Go server as sidecar + static frontend) —
  write findings in `docs/adr/` before any desktop work.

**Done when:** Studio is demo-able end to end with docs and all suites
green; desktop evaluation is recorded as an ADR, not started.

⛔ **STOP — final review with the user.**

---

## S5 — Professional interface refinement (complete)

**Goal:** raise the Studio UI from functional to fundamentally professional,
using `../docs/DESIGN.md` as the normative visual contract.

- [x] **S5.1** Strict Osmium palette, 4px spatial grid, square geometry,
  20/24px controls, 28px headers, 16px monochrome SVG icons, structural
  borders and continuous keyboard focus states.
- [x] **S5.2** Responsive desktop workspace with collapsible side panels;
  below 1024×640 the editor is replaced by a single unsupported-viewport
  notice. Verified at 800×600, 1024×640 and 1280×720. Explicit grid columns
  keep the piano visible and expanding when either side panel is collapsed.
- [x] **S5.3** Refined piano roll with pixel-aligned primitives, full-range
  keyboard, visible horizontal/vertical scrollbars, page/octave buttons and
  fit-to-song; wheel-over-ruler and Shift+wheel pan horizontally. The virtual
  timeline appends two bars whenever its right edge is approached, allowing
  playhead placement and note editing beyond the initial four bars. Zoom is
  clamped to 0.25–32 px/tick and 4–24 px/lane, including Fit and saved UI state.
- [x] **S5.4** Numeric Scrubbers for FM operators, global FM parameters, BPM
  and ticks/beat: vertical drag, modifier fine-adjust, double-click direct
  entry and keyboard control.
- [x] **S5.5** Persistent draggable playhead before/during/after playback;
  Play honors the selected position in WASM and WAV, Pause resumes without
  re-rendering unchanged WAV audio, and document loads stop the old preview.
  Play requires at least one note in any track and stops if all are removed.
- [x] **S5.6** FM visual refresh: dotted-grid 1px envelopes, 20×20 operator
  nodes with orthogonal routes, semantic carrier/modulator colors and
  accessible dialogs/toasts. Reduced-motion support and shortcut isolation
  while a control has keyboard focus.
- [x] **S5.7** Regression: Go, C++ and Vitest suites, forced golden `.bym`
  parity, browser interaction checks and viewport boundary checks.

**Done when:** the approved design brief and both requested transport
improvements are usable end to end, with all suites green.

⛔ **STOP — final review with the user.**

---

## D1 — Tauri desktop shell (complete)

**Goal:** package the existing Studio as a native desktop app without forking
its UI, compiler, formats or preview engine.

- [x] **D1.1** Tauri 2 shell in `studio/desktop`, with a 1440×900 main window
  and a 1024×640 minimum content area.
- [x] **D1.2** Go server as a sidecar on a dynamic loopback port; HTTP health
  check gates window creation and the process is killed when the app exits.
- [x] **D1.3** `bymplay` as a second sidecar for WAV preview/export. Build
  preparation reuses `scripts/studio.sh` and applies Rust target-triple names.
- [x] **D1.4** Projects in the OS app-data directory; official examples bundled
  as read-only resources. The webview loads the sidecar-served frontend, so no
  second API origin, CORS exception or TypeScript encoder is introduced.
- [x] **D1.5** `scripts/desktop.sh` development and native-bundle commands,
  application icon, release documentation and ADR update.

⛔ **STOP — desktop integration review with the user.**

---

## Out of scope (for these phases)

Multi-user/collaboration, cloud storage, `.ymas`
free-text editing inside Studio, `.include`/macros, portamento/vibrato/
arpeggio, channel 6 DAC/PCM samples (all tracked in `../BACKLOG.md`).
