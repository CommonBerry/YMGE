# BACKLOG — future work, improvements and priority order

**Status:** living document — v0.2 planning
**Last reviewed:** 2026-11-04
**Companions:** [`PLAN.md`](PLAN.md) (architecture), [`TODO.md`](TODO.md)
(current milestone checklist), [`docs/ROADMAP.md`](docs/ROADMAP.md) (release
scope).

This file answers three questions:

1. **What must improve** — defects, adoption blockers and hygiene that should
   not wait for a feature release.
2. **What should improve** — the planned v0.2 / v0.3 work, grouped by area.
3. **What could improve** — opportunistic ideas that are worth recording but
   are not committed.

The single execution queue in [section 3](#3-execution-order-single-queue) is
the authoritative order. The detailed tracks below explain each item.

---

## 1. Where v0.1.0 stands

Shipped and verified:

- `.ymgl → .ymas → .bym → libbym` works end to end, with byte-identical
  `.bym → .ymas → .bym` round-trip.
- `libbym` renders stereo `int16` with zero allocation, no locks and no I/O on
  the hot path; CPU is ~1.4 % of one core for six channels at 48 kHz.
- Goldens, fuzzing, ASan/UBSan, rate matrix, long-run loop and endianness tests
  are green.
- SDK packaging, versioning, changelog and docs are in place.
- Repository is public at <https://github.com/Tanjun-Studio/YMGE>.

Honest gaps (the reason for the P0 track):

| Gap | Consequence |
|---|---|
| `Engine::create` returns `nullptr` with no reason | engine code cannot show a useful error to players or tools |
| No public transport API (duration/seek/position) | games cannot seek, show progress or time a track |
| No C ABI | Godot, Unity, Rust, C and C# cannot bind without writing C++ glue |
| No `find_package(bym)` / `bym.pc` | consumers must hand-write the `-lbym -lymfm` link line |
| Live playback is ALSA-only | macOS and Windows users get WAV-only `bymplay` |
| CI is a local script only | no protection on pull requests; Windows/MSVC untested |
| No `CONTRIBUTING`/`SECURITY`/issue templates | weak signal for a public repository |
| API reference is header comments only | integration requires reading `src/` |

---

## 2. Priority model

**Priority**

| Tag | Meaning | Rule |
|---|---|---|
| **P0** | Must improve | Correctness, security, adoption blocker or public-repo hygiene. Do before new v0.2 features. |
| **P1** | Should improve | Committed v0.2 / v0.3 scope. Ordered, but can slip one release. |
| **P2** | Could improve | Valuable but opportunistic; only after P0/P1 are healthy. |
| **P3** | Research | Explicitly uncommitted; may never ship. |

**Effort** — `XS` ≤ 2 h · `S` ≤ 1 day · `M` 2–4 days · `L` 1–2 weeks ·
`XL` > 2 weeks.

**Impact** — `low` · `medium` · `high` · `critical`.

**Rules for this file**

- IDs are **stable**: never renumber; retire an item by marking it `done` or
  `dropped`.
- `TODO.md` holds **only the current milestone**. Everything not being worked
  on now lives here.
- An item moves from here to `TODO.md` only with an owner and a target
  milestone.
- Every release review updates the table in
  [section 3](#3-execution-order-single-queue) and the date at the top.

---

## 3. Execution order (single queue)

This is the recommended order, not a contract. The "Why now" column explains
the sequencing.

| # | ID | Item | Why now | Milestone |
|---|---|---|---|---|
| 1 | B-03 | GitHub Actions CI matrix | Protects every later change; today nothing runs on PRs | P0 |
| 2 | B-01 | Engine error reporting | Silent `nullptr` is the first integration paper cut | P0 |
| 3 | B-04 | CMake package + `pkg-config` | Two-line integration is the adoption gate | P0 |
| 4 | B-06 | Public repo hygiene | Cheap credibility for a now-public project | P0 |
| 5 | B-02 | `render()` and threading contract | Prevents undefined behavior in host engines | P0 |
| 6 | B-05 | macOS/Windows live audio | Makes `bymplay` usable outside Linux | P0 |
| 7 | B-09 | Release automation + artifact checks | Removes manual release drift | P0 |
| 8 | B-08 | API reference | Turns headers into a consumable SDK | P0 |
| 9 | B-07 | Backlog/TODO hygiene and stale markers | Stops planning documents from lying | P0 |
| 10 | B-10 | C ABI facade | Unlocks every non-C++ engine binding | v0.2 |
| 11 | B-11 | Transport API (duration/seek/position) | Required by real games and by the bindings | v0.2 |
| 12 | B-15 | `.include` and macros | Largest authoring pain for long songs | v0.2 |
| 13 | B-20 | Portamento, vibrato, arpeggio, detune | Biggest musical-quality jump | v0.2 |
| 14 | B-23 | Channel 6 DAC/PCM | Real drums; closes the "retro but thin" gap | v0.2 |
| 15 | B-16 | Labels/sections in `.ymgl` + movements | Structure for full soundtracks | v0.2 |
| 16 | B-17 | Diagnostics with suggestions + `--json` | Editor integration and learning curve | v0.2 |
| 17 | B-26 | `call`/`ret` in `.bym` | File size on repetitive songs | v0.2 |
| 18 | B-13 | Godot 4 GDExtension sample | Proves the C ABI with a real engine | v0.2 |
| 19 | B-29 | `bymplay` seek/range/mute/solo | Daily QA workflow | v0.2 |
| 20 | B-34 | Coverage + static analysis gates | Keeps quality from eroding | v0.2 |
| 21 | B-12 | Mixer controls (master/mute/fade) | Game-side ducking and pause | v0.3 |
| 22 | B-18 | Tempo automation and time signature | Musical range; likely format v2 | v0.3 |
| 23 | B-19 | Per-track transpose/volume/humanization | Faster arranging, less repetition | v0.3 |
| 24 | B-24 | Patch import (`.tfi`/`.vgi`/`.dmp`) | Reuse the huge FM patch ecosystem | v0.3 |
| 25 | B-30 | `bymbench` per-channel profiling + gate | Prevents performance regressions | v0.3 |
| 26 | B-31 | `bymfmt` formatter | Keeps hand-written `.ymas` clean | v0.3 |
| 27 | B-32 | Editor support (tree-sitter/LSP) | Lowers the entry barrier | v0.3 |
| 28 | B-39 | Package managers (vcpkg/Conan/Homebrew) | Frictionless installation | v0.3 |
| 29 | B-36 | Cross-architecture CI (ARM64, 32-bit) | Console and mobile targets | v0.3 |
| 30 | B-42 | Web editor (WASM) | Zero-install try-before-install | P2 |

---

## 4. Must improve (P0)

### B-03 — GitHub Actions CI matrix

**Problem:** `scripts/ci.sh` is local-only; there is no `.github/` directory.
Nothing blocks a pull request that breaks Linux, and Windows/MSVC has never
been built.

**Action**

- Add `.github/workflows/ci.yml` with a matrix: Ubuntu (GCC + Clang),
  macOS (Apple Clang), Windows (MSVC).
- Linux job: Release + Debug, `-DYMGE_WARNINGS_AS_ERRORS=ON`, `ctest`,
  ASan/UBSan job, `go test -race`, `go vet`, `gofmt -l`.
- Cache Go modules and CMake build trees.
- Add a `format` job (`gofmt`, `clang-format --dry-run` once a `.clang-format`
  exists).
- Add status badges to `README.md`.

**Done when:** every PR runs the matrix and a red check blocks merge.

**Refs:** `scripts/ci.sh`, `CMakeLists.txt`.

---

### B-01 — Engine error reporting

**Problem:** `Engine::create` returns `nullptr` for a null buffer, bad magic,
bad version, bad offset, bad opcode, zero sample rate, etc. Callers cannot tell
"file corrupt" from "unsupported version" without calling `bym::load` first.

**Action**

- Add an overload:
  `static std::unique_ptr<Engine> create(const std::uint8_t*, std::size_t, std::uint32_t, LoadResult &out)`.
- Keep the existing overload as a thin wrapper for compatibility.
- Add `LoadError::sample_rate` for an out-of-range rate (see B-02).
- Expose the decoded `Header` read-only from a validated engine.
- Test every `LoadError` path through the new overload.

**Done when:** a host can report a precise, localized error without including
`format.hpp` internals.

**Refs:** `include/bym/engine.hpp`, `src/engine.cpp`, `src/format.cpp`.

---

### B-04 — CMake package export and `pkg-config`

**Problem:** `libbym` links `ymfm` privately, so consumers must know the magic
link line `-lbym -lymfm` and the order. There is no `find_package(bym)` and no
`bym.pc`.

**Action**

- Export `bym::bym` with `install(EXPORT ...)` and a generated
  `bymConfig.cmake` / `bymConfigVersion.cmake`.
- Decide whether `ymfm` is `PRIVATE` with an interface link or shipped as a
  separate exported target; document the choice.
- Generate `bym.pc` (`Name`, `Description`, `Version`, `Libs`, `Cflags`).
- Add an integration test project under `tests/consumer/` that builds against
  the installed SDK using only `find_package(bym CONFIG REQUIRED)`.
- Update `README.md`, `docs/QUICKSTART.md` and `docs/RELEASE.md`.

**Done when:** a fresh CMake project links `libbym` with two lines, and
`pkg-config --libs --cflags bym` works from the SDK archive.

**Refs:** `CMakeLists.txt`, `scripts/package.sh`.

---

### B-06 — Public repository hygiene

**Problem:** the repository is public but has no contribution, security or
triage scaffolding.

**Action**

- `CONTRIBUTING.md`: build, test, commit style, how to propose a format change.
- `SECURITY.md`: supported versions and a private disclosure channel.
- `CODE_OF_CONDUCT.md`.
- `.github/ISSUE_TEMPLATE/{bug,feature,format-change}.yml` and
  `PULL_REQUEST_TEMPLATE.md`.
- `README.md` badges (CI, version, license).
- Repository metadata: description, topics (`sega-genesis`, `ym2612`, `fm`,
  `audio`, `game-development`), social preview.

**Done when:** a stranger can open a useful issue without reading the source.

---

### B-02 — `render()` and threading contract

**Problem:** the header says "must not allocate, lock or perform I/O" but does
not define behavior for `nullptr` buffers, `frames == 0`, concurrent `render`,
or extreme sample rates. `Engine::create` only rejects `sample_rate == 0`;
1 Hz and 10 MHz are accepted and produce nonsense or pathological resampler
state.

**Action**

- Document the contract precisely in `include/bym/engine.hpp`: single
  producer thread, `render` is not reentrant, `set_loop`/`reset` must not race
  with `render`.
- Add `assert` (debug) plus safe no-op for `buffer == nullptr || frames == 0`.
- Validate `sample_rate` against a documented range (proposed 8 000–192 000)
  and return `LoadError::sample_rate`.
- Add tests: zero frames, null buffer, min/max rate, `set_loop` between
  renders, repeated `reset` sample equality.
- Consider `static_assert` or a compile-time `BYM_DEBUG` flag for the checks.

**Done when:** the contract is testable and the undefined cases are gone.

**Refs:** `include/bym/engine.hpp`, `src/engine.cpp`, `src/chip.cpp`.

---

### B-05 — Live audio on macOS and Windows

**Problem:** `bymplay` uses ALSA when available and otherwise falls back to
WAV-only. macOS and Windows users cannot preview a song without writing a file.

**Action**

- Choose one portable backend (miniaudio is the smallest vendored option) or
  implement CoreAudio + WASAPI behind a small `AudioOutput` interface.
- Keep `--wav` and `--tone` backend-independent.
- Add a `--device` listing flag and a graceful error when no device exists.
- CI: compile the backend on all three platforms (playback smoke can stay
  Linux-only).

**Done when:** `bymplay song.bym` produces sound on Linux, macOS and Windows.

**Refs:** `tools/bymplay/main.cpp`, `CMakeLists.txt`.

---

### B-09 — Release automation and artifact verification

**Problem:** `scripts/package.sh` is manual and platform-specific. Releases
have no checksums, no automated GitHub Release, and no verification that the
vendored `ymfm` matches the pinned revision.

**Action**

- Add a `release` workflow triggered by a `v*` tag: build the SDK on the three
  platforms, generate `.tar.gz`/`.zip`, write `SHA256SUMS`.
- Publish artifacts to GitHub Releases and attach the changelog section.
- Add `scripts/verify-vendor.sh`: check `third_party/ymfm` revision/patches
  against the pinned record and that its license is present.
- Document the rollback procedure in `docs/RELEASE.md`.

**Done when:** tagging `vX.Y.Z` produces verifiable artifacts with no manual
upload.

**Refs:** `scripts/package.sh`, `docs/RELEASE.md`, `third_party/ymfm`.

---

### B-08 — API reference

**Problem:** the public API is documented only by header comments. There is no
single page describing lifetimes, buffer ownership, threading, error handling
and sample formats.

**Action**

- Add `docs/API.md` covering `bym::load`, `FileView`, `Header`, `Engine`,
  `render`, `reset`, `set_loop`, `finished`, plus a minimal C++ example.
- Generate Doxygen (or `doxygen`-compatible comments) and publish it with the
  docs site (B-40).
- Cross-link from `README.md` and `docs/QUICKSTART.md`.

**Done when:** an integrator can implement a game audio callback using only
`docs/API.md`.

---

### B-07 — Backlog/TODO hygiene and stale markers

**Problem:** `TODO.md` still lists open v0.1 items (`.db`, C ABI, auditory
validation) that are really v0.2 backlog, and some source comments still say
"TODO T8.1"/"TODO T9.2" after those tasks shipped.

**Action**

- Move T3.15 (`.db` → B-51), T4.14 (C ABI → B-10) and T5.8 (auditory
  validation → fold into the release listening checklist in
  `docs/RELEASE.md`) out of `TODO.md`.
- Remove stale `TODO` markers in `tests/cpp/golden_audio_test.cpp` and
  `scripts/package.sh`.

**Done when:** no planning document contradicts another and no shipped task is
still marked as a pending `TODO`.

---

## 5. Should improve (P1)

### 5.1 Runtime and engine integration

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-10 | C ABI facade (`bym_engine_create`, `bym_engine_render`, `bym_engine_destroy`, `bym_load_result`) | Unlocks Godot, Unity, Rust, C, C# and FFI without C++ glue | M | critical |
| B-11 | Transport API: `duration_seconds()`, `position_seconds()`, `seek_seconds()`, `loop_count()` | Games need progress, menus and previews; bindings need it too | M | high |
| B-12 | Mixer controls: `set_master_volume`, `set_channel_mute`, `set_channel_solo`, fade helpers | Pause menus, ducking, cutscenes | S | high |
| B-13 | Godot 4 GDExtension sample wrapping the C ABI (`AudioStream`/`AudioStreamPlayback`, `int16` → `float32`) | Proves the integration story on a real engine | M | high |
| B-14 | Unity C# sample using `DllImport` over the C ABI | Covers the other major engine | M | medium |

**Notes**

- `seek` can be implemented by silently re-running the VM to the target sample
  (cheap, deterministic) and resetting the chip; keyframes are a later
  optimization.
- Keep every new entry point allocation-free after creation and `noexcept`
  where the ABI allows it.
- The C ABI must never leak C++ exceptions or `std::` types across the
  boundary.

### 5.2 Authoring language

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-15 | `.include` and `%define`/`%macro` in `.ymas` | Long songs currently duplicate presets and patterns | M | high |
| B-16 | Labels/sections in `.ymgl`; multiple movements; runtime track switching | Full soundtracks instead of one linear loop | M | high |
| B-17 | Diagnostics with fix suggestions and `--json` output | Editor integration and faster learning | S | high |
| B-18 | Tempo automation and time-signature changes | Musical range; likely requires `.bym` format v2 | L | high |
| B-19 | Per-track transpose, volume and humanization (swing, timing/velocity jitter) | Faster arranging, less copy-paste, less mechanical feel | M | high |

**Constraints:** `.ymgl` stays declarative and beginner-friendly. Control flow
beyond `run`/`loop` belongs in `.ymas`, not in `.ymgl`.

### 5.3 Musical expressiveness

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-20 | Portamento, vibrato, arpeggio, detune | Leads and pads stop sounding static | L | critical |
| B-21 | Explicit `block`/`fnum` notes | Microtonality, pitch bends, sound effects | S | medium |
| B-22 | Full LFO setup (`0x22`, AMS/PMS depth, per-preset LFO) | Tremolo and vibrato without hand-written `reg` | M | high |

**Done when:** at least one official example uses portamento and vibrato, and
the PCM goldens cover the new instructions.

### 5.4 Timbre and samples

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-23 | Channel 6 DAC mode + PCM sample playback | Real kick/snare/hat; the current FM drums are a compromise | L | high |
| B-24 | Patch import: `.tfi`, `.vgi`, `.dmp` → `.preset` | Reuse the large existing FM patch ecosystem | M | high |
| B-25 | Versioned preset bank with an audition tool (`bympreset`) | Consistent sound across releases; faster patch selection | S | medium |

**Constraints:** PCM data must stay small and must not add allocation to
`render()`. Prefer a compact, documented encoding and a hard size limit.

### 5.5 Bytecode

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-26 | `call`/`ret` opcodes | Reuse repeated sections; target ≥ 20 % smaller files | M | medium |
| B-27 | Optional compression flag in the header | Smaller downloads for large soundtracks | M | medium |
| B-28 | Variable-tick / tempo events in the stream | Required by B-18 | M | high |

**Constraint:** any new opcode or layout requires a format version bump and a
compatibility matrix update in `docs/VERSIONING.md`. Existing v1 files must
keep loading.

### 5.6 Tooling and developer experience

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-29 | `bymplay --seek/--from/--to`, mute/solo, progress display | Daily debugging workflow | M | high |
| B-30 | `bymbench` per-channel profiling and a CI regression gate | Catch performance regressions before release | S | high |
| B-31 | `bymfmt` formatter for `.ymgl`/`.ymas` | Hand-written assembly stays readable | S | medium |
| B-32 | Tree-sitter grammar + VS Code extension / minimal LSP | Syntax highlighting, diagnostics, completion | M | high |
| B-33 | `bymdump --stats` (size per section, instruction histogram) | Optimize songs and the encoder | XS | low |

### 5.7 Quality and performance

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-34 | Coverage gates (Go + C++) and static analysis (`clang-tidy`, `staticcheck`/`golangci-lint`) | Prevents silent quality erosion | S | high |
| B-35 | Continuous fuzzing in CI with a persisted corpus | The current fuzz run is short and ephemeral | S | high |
| B-36 | Cross-architecture CI: ARM64, 32-bit, big-endian read via QEMU | Consoles, mobile and endianness confidence | M | high |
| B-37 | Engine lifecycle integration tests (reset/loop/seek/mute sequences) | Catches state-machine bugs the unit tests miss | S | medium |
| B-38 | Benchmark budget gate (fail above a documented threshold) | Keeps the real-time promise honest | S | high |

**Targets to keep:** `render()` zero-allocation, ≤ 5 % of one core per
instance at 48 kHz, no drift after one hour, clean ASan/UBSan.

### 5.8 Distribution and ecosystem

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-39 | Package managers: vcpkg, Conan, Homebrew, `.deb`/`.rpm` | Removes manual SDK wiring | M | medium |
| B-40 | GitHub Pages documentation site (FORMAT, API, examples, Web editor) | Discoverability and a single source of truth | S | medium |
| B-41 | Reproducible builds and signed artifacts | Supply-chain confidence | M | medium |

---

## 6. Could improve (P2)

| ID | Item | Why | Effort | Impact |
|---|---|---|---|---|
| B-42 | Web editor for `.ymgl`/`.ymas` with WASM preview | Zero-install try-before-install; great demo | XL | high |
| B-43 | Streaming / partial `.bym` loading | Today the whole file must stay resident; embedded targets may care | L | medium |
| B-44 | MIDI import (`.mid` → `.ymgl`) | Lets composers sketch in a DAW | L | medium |
| B-45 | `float32` and mono output helpers | Some engines prefer float buffers | S | medium |
| B-46 | Emscripten build of `libbym` | Browser games and the web editor | M | medium |
| B-47 | `bymdiff` (compare two `.bym` at the instruction level) | Debugging encoder changes | S | low |
| B-48 | Adaptive/procedural music API (layers, stingers, transitions) | Game audio beyond linear loops | L | medium |
| B-49 | Alternative tuning systems and pitch tables | Microtonal and non-Western music | M | low |
| B-50 | Localization of the CLI (`--lang`) | Wider reach; docs stay English | M | low |
| B-51 | `.db` raw-bytes escape hatch in `.ymas` | Completes the low-level story alongside `reg` | XS | low |

---

## 7. Research (P3) — not committed

| ID | Idea | Question to answer |
|---|---|---|
| B-52 | Hardware validation against real YM2612 recordings | How close is `ymfm` for our presets and registers? Is a per-preset correction table worth it? |
| B-53 | Continuous OSS-Fuzz integration | Does the corpus and harness quality justify the maintenance? |
| B-54 | Multi-chip soundtracks (YM2612 + companion chip) | Is there demand strong enough to break the single-chip focus? |
| B-55 | Deterministic cross-platform PCM goldens on ARM vs x86 | Are integer paths already bit-identical, or do compiler flags matter? |
| B-56 | Runtime DSP effects (reverb, chorus) | Should effects live in `libbym`, the game, or not at all? |

---

## 8. Explicit non-goals

These are recorded so they are not re-litigated every release:

- Replacing `ymfm` with a home-grown emulator.
- Supporting chips other than the YM2612 in `libbym` (companion chips are
  research only, B-54).
- A heavy native GUI; the product stays text + CLI + SDK.
- A full DAW or piano-roll editor.
- Network access, telemetry or online services inside the runtime.
- Breaking the `.bym` v1 contract for existing files.
- Reusing **The Xenon's Ruins** composition or derived materials outside this
  project (see `LICENSE-THE-XENONS-RUINS.md`).

---

## 9. Open decisions

| ID | Decision | Options | Needed before |
|---|---|---|---|
| D-01 | Format v2 scope | (a) tempo + `call/ret` + compression in one bump; (b) tempo first, size later | B-18/B-26/B-27/B-28 |
| D-02 | C ABI ownership | (a) opaque handle + caller-owned buffer; (b) allocator callbacks | B-10 |
| D-03 | Godot status | (a) sample only; (b) first-class maintained binding | B-13 |
| D-04 | Buffer model | (a) whole-file resident; (b) streaming/partial load | B-43 |
| D-05 | `.ymgl` control flow | (a) stay declarative; (b) add sections/conditions | B-16 |
| D-06 | Portable audio backend | (a) miniaudio; (b) native CoreAudio + WASAPI | B-05 |
| D-07 | Preset bank policy | (a) append-only; (b) versioned bank with migration | B-25 |

---

## 10. Review cadence and health metrics

**Cadence**

- Weekly: triage new issues into P0/P1/P2 and update the queue.
- Every release: re-score the queue, close done items, refresh the snapshot in
  [section 1](#1-where-v010-stands).
- Every format change: update `docs/FORMAT.md`, `docs/VERSIONING.md` and the
  compatibility matrix in the same commit.

**Health metrics**

| Metric | Current (v0.1.0) | Target |
|---|---|---|
| Time from clone to first sound | ~5 min (build + demo) | ≤ 3 min |
| Lines to integrate `libbym` in CMake | ~3 (manual link) | 2 (`find_package` + target) |
| CI platforms | 1 (local Linux) | 3 (Linux, macOS, Windows) |
| Runtime CPU, 6 channels @ 48 kHz | ~1.4 % of one core | ≤ 5 % |
| `render()` allocations | 0 | 0 |
| Test coverage (Go) | not measured | ≥ 80 % |
| Test coverage (C++ core) | not measured | ≥ 80 % |
| Fuzz time per CI run | ~seconds | ≥ 60 s + persisted corpus |
| Release artifacts with checksums | no | yes |
| Open P0 items | 9 | 0 |

---

*Keep this file honest: an item that has been "almost done" for three releases
is either promoted, re-scoped or dropped.*
