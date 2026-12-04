# Changelog

All notable changes to YMGE are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html) for the toolchain
and `libbym`. Format versions (`.ymas` and `.bym`) are versioned independently;
see [`docs/VERSIONING.md`](docs/VERSIONING.md).

## [Unreleased]

### Added

- **Tauri desktop shell** for YMGE Studio: Go server and `bymplay` sidecars,
  dynamic loopback port with health check, per-user project storage, bundled
  read-only examples, native application bundles and automatic server cleanup.
- **YMGE Studio** (`studio/`, `compiler/cmd/studio`): a client/server visual
  composer for the browser on localhost, covering the whole
  `.ymgl → .ymas → .bym → audio` flow:
  - Go server with an in-process compiler, structured line/col diagnostics,
    project storage (`.ymgl` + UI sidecar), stateless compile/render/export
    and read-only official examples.
  - Canvas 2D piano roll: draw/move/resize/delete with monophonic clamping,
    6 channels with ghost notes, tracks, play-block editor, undo/redo,
    autosave, marquee multi-selection, copy/paste/duplicate and DAW
    shortcuts (space, Ctrl+S/Z/Y/A/C/D/V, Delete, Esc).
  - Full FM instrument editor: 8 algorithm diagrams with live
    carrier/modulator badges, 4 operator panels with hardware ranges and
    per-operator ADSR envelopes, style-to-custom expansion and isolated
    preset audition.
  - Real-time preview: `libbym` + `ymfm` compiled with Emscripten
    (bit-identical to `bymplay` for all golden examples), AudioWorklet
    transport with seek, loop and hot-swap during playback; automatic
    whole-song WAV fallback (rendered via `bymplay`).
  - Import of arbitrary `.ymgl` files (file picker or drag-and-drop),
    project templates and official-example import, non-blocking toasts and
    per-channel compile-error markers.
  - S5 professional interface implementing `docs/DESIGN.md`: strict Osmium
    palette and geometry, responsive desktop workspace (1024×640 minimum,
    with a small-screen notice), collapsible panels, monochrome SVG icons and
    Numeric Scrubbers with drag/fine/direct-entry/keyboard editing.
  - Persistent draggable playhead before, during and after playback; Play
    honors the chosen position in both WASM and WAV, unchanged WAV previews
    resume without re-rendering, and loading a document stops the old audio.
    Visible horizontal scrollbar, page buttons and wheel-over-ruler panning.
    Virtually unbounded timeline that appends two bars when its right edge is
    approached, allowing playhead placement and note editing at any reached
    tick, including empty projects.
- **Note range documented as C0–D#9 (112 notes)** in `docs/NOTES.md` and
  `docs/FORMAT.md`, matching the existing Go/C++ tables (`0x10`–`0x7F`),
  including the saturation note above G#8. `city-escape` gained its missing
  golden file.

### Fixed

- Studio typography is deterministic across browser and Tauri/WebKitGTK:
  self-hosted Inter Variable and JetBrains Mono Variable replace unavailable
  system-font assumptions, including explicit Canvas font loading. Buttons use
  non-native, flat rendering without inset bottom shadows or active-state
  vertical padding, preventing clipped text and dark lines on accent controls.
  Selects use a CSS chevron and 24px height for complete text in WebKitGTK.
- Play is disabled until any track contains a note (including the Space
  shortcut), and deleting every note stops the active preview.
- Horizontal/vertical zoom and restored UI state are clamped to human-scale
  limits (1–32 px/tick and 4–24 px/lane), preventing unusable extremes.
- Collapsing Channels or Inspector no longer collapses the piano roll:
  explicit grid columns keep it visible and expanding into the freed space.
- Studio piano roll exposes the complete **C0–D#9** keyboard with a visible
  vertical scrollbar, octave navigation, vertical zoom and fit-to-song; tiny
  notes remain visible at overview zoom levels.
- Multi-track `.ymgl` imports open in a chronological **Song — all tracks**
  overview instead of displaying only the first track. The overview follows
  `play` order (including repeated runs) without changing the source document
  or its compiled `.bym`; per-track editing remains available.
- Timeline parsing now matches Go whitespace/bar handling, including escaped
  newlines and `|` separators without surrounding spaces.

### Changed

- **Rebuilt all nine built-in FM styles** from documented YM2612 patch
  archetypes (Yamaha algorithm suggestions, DefleMask tutorials, Streets of
  Rage deconstructions). Every preset was redesigned:
  - `heavy_bass`: Algo 5 with two independent stacks, harmonic pop + detuned
    chorus body (was Algo 4 with uniform MULs).
  - `bright_lead`: Algo 0 cascade with descending MUL ratios (4→2→1→1),
    bright attack mellowing to sustain (was non-musical 2,1,3,1 ratios).
  - `pad`: Algo 3 with detuned carriers (DT −1/+2) for natural chorus,
    AMS 2 for tremolo (was Algo 4 with minimal detune).
  - `pluck`: Algo 5 with ratio 3:1 for plucked-string harmonics (was Algo 0).
  - `organ`: Algo 7 with Hammond drawbar harmonics 1,2,3,4 and balanced TLs.
  - `kick`: Algo 4 with pitch-sweep click (MUL 5 modulator) + sub-octave boom
    (MUL 0 carrier) — was Algo 7 parallel sines with MUL 8–14 (sounded like
    a high-pitched tone, not a drum).
  - `snare`: Algo 4 with FB 7 noise modulator + tonal body (was Algo 7 with
    MUL 11–15).
  - `hihat`: Algo 4 with FB 7 noise, fast decay, metallic shimmer (was
    Algo 7 with MUL 14–15).
  - `metal`: Algo 4 with inharmonic bell ratios 5:1 and 3:2 (was Algo 7).
- Updated The Xenon's Ruins explicit presets (`warm_lead`, `arp_left/right`,
  `pad_left/right`) to match the new catalogue algorithms and envelope
  philosophy.
- Regenerated all golden `.bym` files and PCM hashes.

## [0.1.0] — 2026-11-04

First public release of the YMGL / YMAS / BYM ecosystem.

### Added

- `.ymgl` frontend (`ymglc`): metadata, instrument styles, multi-channel
  timelines, tracks and `run`/`loop` flow control.
- `.ymas` assembler (`ymas`): explicit FM presets, labels, `ch`, `ins`, `vol`,
  `note`, `rest`, `wait`, `reg` and `end`.
- `libbym` (C++20): strict loader, sample-accurate VM, loop support and a
  zero-allocation `render()` backed by `ymfm` at the YM2612's 7 670 453 Hz
  clock, resampled to the game's rate.
- `bymdump`: `.bym` disassembler with a byte-identical
  `.bym → .ymas → .bym` round-trip.
- `bymplay`: live ALSA playback and offline stereo WAV rendering.
- `bymbench`: CPU/real-time benchmark with optional WAV output.
- Nine built-in FM styles, per-channel panning, deterministic chip restarts
  and stereo int16 output.
- End-to-end goldens: `.ymgl → .ymas → .bym` bytes and rendered PCM hashes.
- Fuzz targets for the `.ymgl`/`.ymas` front ends and the `.bym` loader.
- ASan/UBSan build option, `scripts/sanitize.sh` and a local `scripts/ci.sh`
  with `-race`, warnings-as-errors and sanitizers.
- Relocatable SDK packaging via `scripts/package.sh` (binaries, static
  libraries, headers, examples and docs).
- Documentation: `README`, `QUICKSTART`, `FORMAT`, `NOTES`, `AUDIO`,
  `VERSIONING`, `RELEASE` and `ROADMAP`.

### Changed

- Multi-byte header fields are explicitly little-endian on every host.
- The loader rejects unknown `.bym` versions (0, 2 and 255 are covered by
  tests) and malformed offsets/opcodes with a machine-readable error.

### Fixed

- Compiler/runtime drift is caught by the new goldens.
- Long loops no longer risk drift or hidden allocations; 30 s of loop renders
  identically in 64- and 4096-frame blocks, and 20 s of loop allocates zero
  times.

### Performance

- The Xenon's Ruins (6 channels, 60 s per run) runs at 1.42–1.44 % of one core
  (~69–71× real time) at 44.1, 48 and 53.267 kHz. See
  [`docs/AUDIO.md`](docs/AUDIO.md) §10.

### Known limitations

- Channel 6 DAC/PCM samples, `.include`/macros, portamento/vibrato and a C ABI
  are planned for v0.2 (see [`docs/ROADMAP.md`](docs/ROADMAP.md)).

### Licensing

- The YMGE toolchain, runtime and documentation are MIT-licensed.
- The Xenon's Ruins composition and its derived files are Source Available
  under `LICENSE-THE-XENONS-RUINS.md`; they may only be used as part of YMGE
  and may not be reused in other projects or forks.
