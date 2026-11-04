# TO-DO — YMGL / YMAS / BYM

**Reference plan:** `PLAN.md`
**Future work and priority order:** [`BACKLOG.md`](BACKLOG.md)
**Version:** v0.2 — includes the `.ymas` assembler; phases renumbered relative to v0.1
**Legend:** `P0` blocking · `P1` essential for v0.1 · `P2` desirable · `S/M/L` size
**How to use:** tick items as you complete them; do not renumber IDs (they are a stable reference). This file tracks only the current milestone; anything not being worked on now belongs in `BACKLOG.md`.

## Next 3 steps

- [x] Run **T0.1–T0.8** (repo + build + `ymfm` making sound)
- [x] Confirm the open decisions in section 12 of `PLAN.md` (`.ymas`, stereo, `reg`)
- [x] Close **T1.1–T1.10** (`docs/FORMAT.md` + `docs/NOTES.md` + examples + tag `format-v0.1`)
- [x] Implement **F3** (`ymas`: `.ymas` → `.bym`)
- [x] Implement **F2** (`ymglc`: `.ymgl` → `.ymas`)
- [x] Implement **F3** (`ymas`: `.ymas` → `.bym`)
- [x] Implement **F4** (`libbym`) — loader, VM, timing, loop, zero allocation
- [x] Implement **F5** (`ymfm` bridge + resampling + audio tests)
- [x] Implement **F7** (`bymplay`, `bymdump`, round-trip, scripts and quickstart)

## Decision blockers (before F1)

- [x] `.ymas` with the proposed mnemonics (`ch`, `ins`, `note`, `wait`, `reg`, `end`) + `vol`
- [x] `reg` (raw write) ships in v0.1
- [x] `.include`/macros stay for v0.2
- [x] Stereo: per-channel panning (via register `0xB4`)
- [x] `ymglc` emits commented/readable `.ymas`

---

## F0 — Foundation

**Goal:** versioned repository, organized build and `ymfm` provably emitting audio.

- [x] **T0.1** `git init`, `.gitignore` (`cmake-build-*`, `.idea/`, binaries) — `P0` `S`
- [x] **T0.2** Restructure `CMakeLists.txt`: `bym` lib (STATIC), `bymplay`, `bymdump`, `enable_testing()` — `P0` `M`
- [x] **T0.3** Replace the template `main.cpp` with `tools/bymplay/main.cpp` — `P0` `S`
- [x] **T0.4** Vendor `ymfm` in `third_party/ymfm` (pinned commit + license + CMake target) — `P0` `M`
- [x] **T0.5** Smoke test: `bymplay --tone` generates 1 s of `ymfm` audio to WAV — `P0` `M`
- [x] **T0.6** Define the performance budget and measure the CPU baseline — `P1` `S`
- [x] **T0.7** `scripts/ci.sh` (configure + build + `ctest` + smoke) — `P2` `M`
- [x] **T0.8** Create `docs/` and record the initial ADRs (0001–0003) — `P1` `S`

**Output:** clean `cmake --build`, audible WAV generated, separate targets.

---

## F1 — Specification of the 3 formats

**Goal:** freeze `.ymgl`, `.ymas` and `.bym` before implementing in parallel.

- [x] **T1.1** `docs/FORMAT.md`: `.ymgl` grammar (EBNF + timeline tokens) — `P0` `M`
- [x] **T1.2** `docs/FORMAT.md`: `.ymas` (directives, mnemonics, labels, presets, rules) — `P0` `L`
- [x] **T1.3** `docs/FORMAT.md`: `.bym` layout (36 B header, sections, offsets, endianness, version) — `P0` `M`
- [x] **T1.4** Define time semantics (tick, BPM, resolution, 0-tick note-on/off, `wait`, rest) — `P0` `S`
- [x] **T1.5** Define the 80-note range and the `(block, fnum)` LUT; generate the reference table — `P0` `M`
- [x] **T1.6** Define the preset blob (32 bytes) and the packing of `.ymas` fields → registers — `P0` `M`
- [x] **T1.7** Define limits and validation errors (size, channels, presets, labels, offsets) — `P0` `S`
- [x] **T1.8** Update `AGENTS.md` with the `.ymgl → .ymas → .bym` flow — `P0` `S`
- [x] **T1.9** Write 2 `.ymas` files by hand (`hello`, `raw` with `reg`) and validate the encoding mentally — `P1` `M`
- [x] **T1.10** Cross-review and tag `format-v0.1` — `P1` `S`

**Output:** frozen `FORMAT.md`; no implementation depends on assumptions.

---

## F2 — `ymglc` frontend (`.ymgl` → `.ymas`)

**Goal:** the friendly language becomes readable, deterministic assembly with good errors.

- [x] **T2.1** `compiler/go.mod`, `cmd/ymglc`, flags `-o`, `--bym`, `--check`, `--dump` — `P0` `S`
- [x] **T2.2** `.ymgl` lexer: tokens, strings, numbers, notes, comments, line/column — `P0` `M`
- [x] **T2.3** AST + parser for `metadata`, `instruments`, `track <name>`, `play` — `P0` `L`
- [x] **T2.4** Semantic validation: references, channels 1–6, instruments, BPM, timelines — `P0` `M`
- [x] **T2.5** Expand timelines into per-channel events (note/rest/sustain/bar) — `P0` `M`
- [x] **T2.6** Merge channels/tracks by tick + compress into waits — `P0` `L`
- [x] **T2.7** Resolve `style` → explicit preset (`.preset` block with raw values) — `P0` `M`
- [x] **T2.8** `.ymas` emitter: directives, labels, `ch/ins/note/rest/wait/end`, comments — `P0` `L`
- [x] **T2.9** `--bym` convenience: call the assembler in-process (depends on T3.10) — `P1` `M`
- [x] **T2.10** Errors with line/column and distinct exit codes — `P1` `S`
- [x] **T2.11** Table-driven unit tests (lexer/parser/sema/emit) — `P0` `L`
- [x] **T2.12** `.ymgl` → `.ymas` goldens (textual diff) — `P0` `M`
- [x] **T2.13** Ensure determinism (map ordering, no timestamps) — `P1` `S`
- [x] **T2.14** Ensure every emitted `.ymas` assembles without manual edits — `P0` `M`

**Output:** `ymglc examples/demo.ymgl -o demo.ymas` works; goldens green.

---

## F3 — `ymas` assembler (`.ymas` → `.bym`)

**Goal:** technical assembly becomes valid bytecode, with labels, presets and round-trip.

- [x] **T3.1** `cmd/ymas`, flags `-o`, `--dump`, `--check`, `--version` — `P0` `S`
- [x] **T3.2** `.ymas` lexer: comments, strings, dec/hex numbers, labels, notes — `P0` `M`
- [x] **T3.3** Parser for directives, mnemonics and `.preset`/`opN` blocks — `P0` `L`
- [x] **T3.4** Packing of preset fields → 32-byte blob — `P0` `M`
- [x] **T3.5** Two passes: compute label and stream offsets — `P0` `L`
- [x] **T3.6** Opcode encoding + LE header + preset table + offsets — `P0` `L`
- [x] **T3.7** Validate `.entry`, `.loop_point`, `.channels`, note/preset/wait — `P0` `M`
- [x] **T3.8** Implement `reg` (`0x0A` escape hatch) — `P1` `S`
- [x] **T3.9** Errors with line/column and distinct exit codes — `P1` `S`
- [x] **T3.10** Internal `bym` package as the **single source** of encoding (used by `ymas` and `ymglc --bym`) — `P0` `M`
- [x] **T3.11** Table-driven unit tests (lexer/parser/assembler) — `P0` `L`
- [x] **T3.12** `.ymas` → `.bym` byte-for-byte goldens — `P0` `M`
- [x] **T3.13** Determinism and clear rejection of invalid input — `P0` `S`
- [x] **T3.14** Test `ins` by name and by ID; duplicate presets — `P1` `S`
- [ ] **T3.15** Implement `.db` (raw bytes) as an escape hatch — `P2` `S`

**Output:** `ymas demo.ymas -o demo.bym` works; goldens and round-trip green.

---

## F4 — `libbym` runtime

**Goal:** load, validate and execute `.bym` with correct timing and zero allocation in render.

- [x] **T4.1** Public headers `include/bym/{format,engine,notes}.hpp` — `P0` `S`
- [x] **T4.2** Loader/validator: magic, version, bounds, offsets, `file_size`, opcodes — `P0` `M`
- [x] **T4.3** VM: PC, active channel, active preset, volume, rest, wait, loop, EOF — `P0` `L`
- [x] **T4.4** 32.32 clock: ticks → samples without drift, loop without resetting time — `P0` `M`
- [x] **T4.5** `constexpr` LUT note → `(block, fnum)` + key-on/key-off — `P0` `M`
- [x] **T4.6** Preset application with channel offset (`0x00`/`0x100`) — `P0` `M`
- [x] **T4.7** Volume/attenuation on the carrier operators (per-algorithm mask) — `P0` `M`
- [x] **T4.8** Support for opcode `0x0A` (raw register write) — `P1` `S`
- [x] **T4.9** `Engine`: `create/reset/render/set_loop/finished`, pre-allocated buffers — `P0` `L`
- [x] **T4.10** Tests: register trace, timing, loop, malformed files — `P0` `L`
- [x] **T4.11** Zero-allocation test in `render` (instrumented allocator/valgrind) — `P0` `M`
- [x] **T4.12** Loader fuzzing (truncated/random) without crashes — `P1` `M`
- [x] **T4.13** Render benchmark (frames/s, % CPU) — `P1` `S`
- [ ] **T4.14** C ABI facade (`bym_*`) — `P2` `M`

**Output:** `.bym` plays from start to end and in a loop; realtime-safe render proven.

---

## F5 — `ymfm` integration and audio

**Goal:** continuous stereo int16 PCM at the target rate, with registers at the right instant.

- [x] **T5.1** `Chip` wrapper (`ym2612`, clock `7670453`) + `ymfm_interface` — `P0` `M`
- [x] **T5.2** Register writes segmented at tick boundaries — `P0` `M`
- [x] **T5.3** Conversion of the chip output to stereo `int16` (headroom/clipping) — `P0` `M`
- [x] **T5.4** Decide and implement stereo/panning (duplicated mono or per-channel pan) — `P1` `M`
- [x] **T5.5** Fixed-point resampler 53 267 Hz → 44 100/48 000 Hz — `P0` `M`
- [x] **T5.6** Rate/quality tests (no audible aliasing) and continuity (no clicks) — `P1` `M`
- [x] **T5.7** Measure CPU per 1 s of audio at 48 kHz — `P1` `S`
- [ ] **T5.8** Auditory validation ("hello beep" + first real `.ymgl`) — `P1` `S`

**Output:** stable, in-tune audio; CPU budget within target.

---

## F6 — Instruments and presets

**Goal:** an FM catalog usable by people who do not understand synthesis.

- [x] **T6.1** Initial catalog (bass, lead, pad, organ, kick, snare, hat, metal) — `P0` `L`
- [x] **T6.2** Patch validator (register ranges, operators, algorithm) — `P1` `M`
- [x] **T6.3** `ymglc`: `style` → explicit `.preset` block, dedupe — `P0` `M`
- [x] **T6.4** Explicit presets in `.ymgl` (`algo`, `fb`, `ops`) — `P2` `M`
- [x] **T6.5** Sound regression by sample hash — `P1` `S`
- [x] **T6.6** Test the presets in the example songs — `P1` `M`

**Output:** ≥ 8 approved presets; `style` working end to end.

---

## F7 — Tools and workflow

**Goal:** a fast write → compile → assemble → listen → debug cycle.

- [x] **T7.1** `bymplay`: play `.bym` (ALSA/miniaudio) — `P1` `M`
- [x] **T7.2** `bymplay --wav`: offline render (rate, duration, loop repeats) — `P0` `M`
- [x] **T7.3** `bymdump`: `.bym` → readable `.ymas` disassembler — `P1` `L`
- [x] **T7.4** Byte-identical `.bym → .ymas → .bym` round-trip test — `P0` `M`
- [x] **T7.5** `ymglc --check` (validate only) and `--dump` (AST/events) — `P2` `S`
- [x] **T7.6** Scripts/tasks (`scripts/build.sh`, `test.sh`, `render.sh`) — `P1` `S`
- [x] **T7.7** `docs/QUICKSTART.md` with both paths (`.ymgl` and `.ymas`) — `P1` `M`

**Output:** complete workflow documented and reproducible on a clean machine.

---

## F8 — QA, robustness and performance

**Goal:** confidence that the runtime can run inside a game.

- [x] **T8.1** End-to-end goldens `.ymgl → .ymas → .bym → PCM hash` — `P0` `M`
- [x] **T8.2** Continuous fuzzing (`.ymgl` parser, `.ymas` parser, `.bym` loader) — `P1` `M`
- [x] **T8.3** ASan/UBSan in CI + warning sweep — `P0` `M`
- [x] **T8.4** Endianness test (emission/reading with explicit LE fields) — `P1` `S`
- [x] **T8.5** Clear rejection of `.bym` from a future/older version — `P1` `S`
- [x] **T8.6** Rate matrix (44 100/48 000/native) and buffers (64–4096) — `P1` `M`
- [x] **T8.7** Long-duration/infinite-loop test (no drift, no leak) — `P1` `M`
- [x] **T8.8** Final benchmark and budget recorded in `docs/AUDIO.md` — `P1` `S`

**Output:** zero crashes under fuzzing, clean sanitizers, recorded performance numbers.

---

## F9 — v0.1 release / SDK

- [x] **T9.1** Semantic versioning of the format, `.ymas` and the lib — `P1` `S`
- [x] **T9.2** Packaging: `ymglc`/`ymas` (Linux/macOS/Windows), static `libbym` + headers — `P1` `M`
- [x] **T9.3** README + QUICKSTART + FORMAT + AUDIO — `P0` `M`
- [x] **T9.4** Official examples (minimum 3, including a manual `.ymas`) — `P1` `M`
- [x] **T9.5** Release checklist, changelog and tag `v0.1.0` — `P1` `S`
- [x] **T9.6** v0.2 roadmap — `P2` `S`

**Output:** an external dev can use the SDK by following the documentation alone.

---

## Post-v0.1 backlog

- [ ] `.include` and macros in `.ymas`
- [ ] Note with explicit `block`/`fnum` (microtonal/detune)
- [ ] Portamento, vibrato, arpeggio and detune
- [ ] LFO / AMS / PMS per instrument
- [ ] Channel 6 in DAC mode + PCM samples
- [ ] `call/ret` in the bytecode (reuse sections, smaller files)
- [ ] Optional `.bym` compression
- [ ] Music with multiple movements / runtime track switching
- [ ] C ABI facade and bindings (Godot/Unity)
- [ ] Web editor for `.ymgl`/`.ymas` with preview
- [ ] Patch import tool (`.tfi`, `.vgi`, `.dmp`)

---

## v0.1 acceptance criteria

- [x] `ymglc` compiles the examples without warnings, with deterministic output
- [x] Every `.ymas` emitted by `ymglc` assembles without manual edits
- [x] A hand-written `.ymas` (with `reg`) assembles and plays
- [x] `bymdump` + `ymas` reproduce the `.bym` byte for byte
- [x] `libbym` renders 60 s of audio without allocation, locking or clicks
- [x] Infinite loop without perceptible drift
- [x] CPU ≤ 5 % of one core per instance at 48 kHz (measured)
- [x] Loader rejects 100 % of the fuzz corpus cases
- [x] Clean ASan/UBSan and green CI
- [x] Documentation enables end-to-end use without contacting the authors

---

## Active risks (track weekly)

- [x] Validate `ymfm` segmentation by tick (click risk) — owner: F5
- [x] Validate resampling 53 267 → 48 000 (aliasing risk) — owner: F5
- [x] Confirm zero-alloc in render in a Release build — owner: F4
- [x] Avoid compiler↔runtime drift via goldens — owner: F2/F3/F8
- [x] Avoid divergence between `ymglc` and `ymas` (single encoding) — owner: F3
- [x] Finalize stereo/panning decisions before F6 — owner: F1
