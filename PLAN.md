# Development Plan — YMGL / YMAS / BYM Ecosystem

**Project:** YMGE (ecosystem monorepo)
**Master document:** `AGENTS.md`
**Status:** v0.2 draft — includes `.ymas` as an intermediate format
**Last updated:** 2026-11-02

---

## 1. Vision

Let game developers **without a music theory background** create retro
soundtracks for the **YM2612** (Sega Genesis / Mega Drive) from plain text
(`.ymgl`), with an intermediate technical layer of readable assembly (`.ymas`)
and a tiny bytecode (`.bym`) executed in real time by `libbym` + `ymfm`.

```
 .ymgl (high level) ──► ymglc ──► .ymas (assembly) ──► ymas ──► .bym ──► assets
                                    ▲                              │
                                    └──── bymdump (round-trip) ────┘
                                                                   ▼
                                              libbym (C++20) + ymfm (7.67 MHz)
                                                                   │
                                                                   ▼
                                              stereo int16 PCM (callback)
```

Three layers, each with a clear job:

| Layer | Format | Audience | Purpose |
|---|---|---|---|
| High level | `.ymgl` | game dev without music theory | timelines, styles, loop |
| Technical | `.ymas` | advanced dev / debugging | readable, editable assembly |
| Execution | `.bym` | runtime | compact, validatable bytecode |

**`.ymas` is the real technical language of the project**: `ymglc` is nothing
more than a `.ymas` generator. Anyone who needs full control can ignore `.ymgl`
and write `.ymas` directly. The only contract with the runtime remains `.bym` —
versioned, validatable and endianness-independent.

---

## 2. Baseline (current state)

| Area | State | Gap |
|---|---|---|
| Build | `CMakeLists.txt` with the `bym` lib, `bymplay`, `bymbench` and `ctest`; `bymdump` in the Go module | missing `install`/packaging (F9) |
| Code | template `main.cpp` removed | no parser, no assembler, no runtime |
| Emulator | `ymfm` vendored and making sound (F0) | missing the full bridge in `libbym` (F5) |
| Specification | only conceptual in `AGENTS.md` | finalize `.ymgl`, `.ymas` and `.bym` (F1) |
| Tests / CI | `ctest` + `scripts/ci.sh` (WAV smoke) | full pyramid in F2–F8 |
| Git | repository initialized, no commits | identity and first commit |

Conclusion: **F0 complete** — clean build with warnings-as-errors, `ymfm`
emitting 440 Hz to WAV (verified by autocorrelation) and a CPU baseline recorded
in `docs/AUDIO.md` (~0.54 % of one core per channel at 53 267 Hz).

---

## 3. Target architecture

### 3.1 Components

| Component | Language | Deliverable | Where it runs |
|---|---|---|---|
| `ymglc` | Go (≥1.22) | `.ymgl` → `.ymas` frontend | dev machine / build (offline) |
| `ymas` | Go (≥1.22) | `.ymas` → `.bym` assembler | dev machine / build (offline) |
| `libbym` | C++20 | static lib + headers | game engine (runtime) |
| `bymplay` | C++20 | playback/WAV CLI | dev/QA |
| `bymdump` | Go | `.bym` → `.ymas` disassembler | dev/QA |
| `ymfm` | C++ (vendored) | YM2612 emulator | embedded in `libbym` |

### 3.2 Boundaries

- **Build tools (`ymglc`/`ymas`):** may allocate, use the stdlib and fail with
  rich messages (line/column). They know nothing about the game engine.
- **Runtime:** small API, no exceptions crossing the boundary, **zero
  allocation, zero locks, zero I/O** on the rendering path.
- **Text formats (`.ymgl`, `.ymas`):** UTF-8, deterministic, no platform
  dependency. `.ymas` is self-contained (explicit presets).
- **Binary format (`.bym`):** explicit little-endian, validated absolute
  offsets, magic + version, no ABI/compiler dependency.

### 3.3 Proposed public API (`include/bym/engine.hpp`)

```cpp
namespace bym {

// Loading/validation: may allocate. The file buffer must stay
// alive and immutable for the entire lifetime of the Engine.
struct LoadResult { bool ok; const char* error; };

LoadResult load(const uint8_t* data, size_t size) noexcept;

class Engine {
public:
    // Setup: allocation allowed here (and only here).
    static std::unique_ptr<Engine> create(const uint8_t* bym_data,
                                          size_t bym_size,
                                          uint32_t sample_rate);

    // Hot path: realtime-safe.
    void render(int16_t* interleaved_stereo, uint32_t frames) noexcept;
    void reset() noexcept;
    void set_loop(bool enabled) noexcept;
    bool finished() const noexcept;
};

} // namespace bym
```

Optional (v0.2, but designed from the start): a stable **C ABI** facade for
non-C++ engines (Unity, Godot, C#).

### 3.4 Compilation pipeline

```
.ymgl ──► [lexer → parser → AST → sema] ──► event IR ──► [emit] ──► .ymas
                                                                     │
.ymas ──► [lexer → parser] ──► AST ──► [2 passes] ──► [encode] ──► .bym ┘
```

| Stage | Tool | Responsibility |
|---|---|---|
| Frontend | `ymglc` | friendly grammar, timelines, `style` → explicit preset, merge by tick, loop labels |
| Assembler | `ymas` | directives, mnemonics, labels, presets, encoding and `.bym` header |
| Convenience | `ymglc --bym` | runs the assembler in-process (no temporary file) |

`ymglc` **never emits bytes directly**: it emits `.ymas`. The `ymglc --bym` path
is just a convenience that calls the same assembler. This guarantees a single
encoding implementation and enables the `.bym ↔ .ymas` round-trip.

---

## 4. Architecture decisions (proposed)

| ID | Decision | Rationale | Rejected alternative |
|---|---|---|---|
| D1 | Monorepo with two toolchains (`compiler/` Go + root C++/CMake) | contracts evolve together; single CI | two repositories |
| D2 | `ymglc` **and** `ymas` in Go | fast parser/CLI iteration, single binary, table-driven tests | C++ (single toolchain) |
| D3 | `libbym` in pure C++20 | requirement from `AGENTS.md` and engine integration | C |
| D4 | `ymfm` vendored with a pinned commit | offline/reproducible build | `FetchContent` from master |
| D5 | Bytecode executed **in streaming** on the audio thread | satisfies "read sequentially", minimal memory | pre-decode everything into events |
| D6 | Time resolution = fixed **tick** (`bpm` + `ticks_per_beat`); waits compress silence | simple and deterministic model | samples per event |
| D7 | `.bym` **little-endian**, fixed-width fields, absolute offsets | x86_64/ARM portability and easy validation | native serialization |
| D8 | FM presets travel **inside the `.bym`**; `style` is expanded to an explicit preset in `.ymas` | data-driven runtime; self-contained `.ymas` | `style` resolved at runtime |
| D9 | A single global stream with an "active channel" opcode (0x01–0x06) | follows `AGENTS.md`; simple to decode | N parallel streams |
| D10 | `libbym` generates at the chip's native rate and **resamples internally** (fixed-point) | delivers 44.1/48 kHz to the game without requiring engine resampling | require the native rate |
| D11 | No `new`/`malloc`/`vector::resize`/lock/throw after `create()` | real-time audio golden rule | allocate per chunk |
| D12 | Note = 8-bit ID (0x10–0x5F) + `constexpr` `(block, fnum)` LUT in the runtime | direct register writes, zero calculation on the hot path | compute frequency in real time |
| D13 | `.ymas` is a **first-class format** (input and output), not an internal dump | advanced dev writes by hand; debugging; round-trip with `bymdump` | internal binary IR |
| D14 | Two CLIs (`ymglc`, `ymas`) + `ymglc --bym` convenience | composition, testability and good UX | one monolithic binary |
| D15 | Self-contained `.ymas`: presets always explicit (no external catalog) | readable, editable, reproducible outside the repo | `style=` in assembly |
| D16 | `0x0A` (raw register write) as an escape hatch | technical power without abandoning the bytecode | high-level operations only |

---

## 5. Format contracts (v0.1 draft — to be finalized in F1)

### 5.1 `.ymgl` — high-level language

```ebnf
file        = { block } ;
block       = metadata | instruments | track | play ;
metadata    = "metadata" "{" { meta_attr } "}" ;
instruments = "instruments" "{" { preset_def } "}" ;
track       = "track" IDENT "{" { channel_def } "}" ;
channel_def = "ch" DIGIT "{" "instrument" ":" IDENT "," "notes" ":" STRING "}" ;
play        = "play" "{" { play_stmt } "}" ;
play_stmt   = ("run" | "loop") ":" IDENT ;
```

Timeline tokens: `C#4` (note), `-` (sustain/tie), `.` (rest), `|` (bar line,
ignored).

```yaml
metadata {
  title: "Demo"
  bpm: 140
  ticks_per_beat: 4
  loop: true
}

instruments {
  bass: { style: "heavy_bass" }
  lead: { style: "bright_lead" }
  kick: { style: "kick" }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - - G1 - - - | A#1 - - - C2 - - -" }
  ch2 { instrument: lead, notes: "C4 . E4 . G4 - - - | F4 . A4 . C5 - - -" }
}

track drums {
  ch6 { instrument: kick, notes: "C2 . . . C2 . . ." }
}

play {
  run: main
  loop: drums
}
```

`ymglc` translates this file into `.ymas`, expanding each `style` into an
explicit `.preset` block, merging the timelines by tick and creating labels for
the loop.

### 5.2 `.ymas` — YM Assembly (intermediate format)

Plain text, line by line, readable and editable. It is the output of `ymglc`,
the input of `ymas` and a first-class input language.

**Lexical rules**

- One instruction or directive per line; `.preset`/`opN` blocks may span
  multiple lines.
- Comments: `;` or `#` to the end of the line.
- Labels and preset names are case-sensitive; mnemonics and directives are
  case-insensitive.
- Directives start with `.`; labels occupy their own line in the `name:` format.
- Numbers in decimal or hexadecimal (`0x7F`).
- Notes in the `C#4`, `Db4` etc. format (case-insensitive).
- Commas are optional separators.

**Directives**

| Directive | Required | Semantics |
|---|---|---|
| `.format 1` | yes | format version; must be the first directive |
| `.bpm N` | yes | tempo (1–65535) |
| `.ticks_per_beat N` | yes | resolution (1–255) |
| `.loop on\|off` | no | enables the loop (default `off`) |
| `.loop_point LABEL` | if loop | target of `end`; default = `.entry` |
| `.entry LABEL` | no | start of execution; default = first instruction |
| `.channels N` | no | validates the channels used (default derived from the highest `ch`) |
| `.preset NAME { ... }` | no | defines an FM preset; IDs in declaration order |
| `.db b1, b2, ...` | no | raw bytes (escape hatch; P2) |

**Mnemonics**

| Mnemonic | Bytecode | Consumes time? |
|---|---|---|
| `ch 1..6` | `0x01`–`0x06` | no |
| `ins NAME` (or ID) | `0x07` + preset ID | no |
| `vol 0..127` | `0x08` + attenuation | no |
| `note C#4` | `0x10`–`0x5F` (note ID) | **no** (0 ticks) |
| `rest` | `0x00` | **no** (0 ticks) |
| `wait 1..126` | `0x81`–`0xFE` | N ticks |
| `reg 0xNNN, 0xVV` | `0x0A` + LE16 register + value | no |
| `end` | `0xFF` | — |

**Preset block**

```
.preset bass {
  algo 4
  fb 6
  pan 3
  ams 0
  pms 0
  op1 { dt 0, mul 3, tl 20, ar 31, d1r 10, d2r 4, sl 2, rr 8, ssg 0 }
  op2 { dt 0, mul 1, tl 28, ar 31, d1r 12, d2r 6, sl 3, rr 9, ssg 0 }
  op3 { dt 0, mul 2, tl 16, ar 31, d1r 9,  d2r 3, sl 2, rr 7, ssg 0 }
  op4 { dt 0, mul 1, tl 10, ar 31, d1r 8,  d2r 2, sl 1, rr 6, ssg 0 }
}
```

Ranges: `algo 0–7`, `fb 0–7`, `pan 0–3`, `ams 0–3`, `pms 0–7`,
`dt 0–7`, `mul 0–15`, `tl 0–127`, `ar 0–31`, `d1r 0–31`, `d2r 0–31`,
`sl 0–15`, `rr 0–15`, `ssg 0–15`.

**Complete example**

```ymas
; demo.ymas — generated by ymglc or written by hand
.format 1
.bpm 140
.ticks_per_beat 4
.loop on
.loop_point drums
.channels 6

.preset bass {
  algo 4
  fb 6
  pan 3
  ams 0
  pms 0
  op1 { dt 0, mul 3, tl 20, ar 31, d1r 10, d2r 4, sl 2, rr 8, ssg 0 }
  op2 { dt 0, mul 1, tl 28, ar 31, d1r 12, d2r 6, sl 3, rr 9, ssg 0 }
  op3 { dt 0, mul 2, tl 16, ar 31, d1r 9,  d2r 3, sl 2, rr 7, ssg 0 }
  op4 { dt 0, mul 1, tl 10, ar 31, d1r 8,  d2r 2, sl 1, rr 6, ssg 0 }
}

.entry start

start:
  ch 1
  ins bass
  note C2
  wait 3
  note G1
  wait 3
  ; ... rest of the track

drums:
  ch 6
  ins bass
  note C2
  wait 3
  note C2
  wait 3
  reg 0x022, 0x08   ; escape hatch: enables the LFO directly on the chip
  end
```

**Assembler rules**

- Two passes: the first computes label sizes/offsets; the second emits.
- Preset IDs are assigned in declaration order (0–63).
- `ins` accepts a name or a numeric ID.
- `.loop on` without `.loop_point` uses `.entry` as the target.
- `note`/`rest` cost **0 ticks**; `wait N` adds N ticks. This allows events
  from multiple channels on the same tick (polyphony).
- Out-of-range note, missing preset, undefined label, invalid operand or
  unknown directive = error with line/column.
- The file is deterministic: same input → same bytes.

### 5.3 `.bym` layout

36-byte header:

| Offset | Size | Field |
|---|---|---|
| 0 | 4 | magic `"BYM1"` |
| 4 | 1 | format version (`1`) |
| 5 | 1 | flags (bit 0 = loop) |
| 6 | 1 | `channel_count` (1–6) |
| 7 | 1 | `ticks_per_beat` |
| 8 | 2 | `bpm` (LE) |
| 10 | 1 | `preset_count` |
| 11 | 1 | reserved (0) |
| 12 | 4 | `loop_offset` (absolute; 0 = no loop) |
| 16 | 4 | `entry_offset` (absolute) |
| 20 | 4 | `code_offset` |
| 24 | 4 | `code_size` |
| 28 | 4 | `preset_offset` |
| 32 | 4 | `file_size` |

Sections: header (36 bytes), preset table at `preset_offset = 36`
(`preset_count × 32` bytes) and the code stream at
`code_offset = 36 + 32 × preset_count`. No padding.

| Opcode | Semantics | Consumes time? |
|---|---|---|
| `0x01`–`0x06` | selects channel 1–6 | no |
| `0x07` + byte | selects/applies instrument (preset ID) | no |
| `0x08` + byte | volume/attenuation (carrier TL) | no |
| `0x09` | reserved | — |
| `0x0A` + LE16 register + value | direct write to the YM2612 (escape hatch) | no |
| `0x0B`–`0x0F` | reserved | — |
| `0x10`–`0x5F` | note-on (80 IDs, C0–G6) | no (0 ticks) |
| `0x00` | note-off / rest | no (0 ticks) |
| `0x80` | reserved | — |
| `0x81`–`0xFE` | waits `N = byte - 0x80` ticks (1–126) | N |
| `0xFF` | end; if the loop flag is set, jumps to `loop_offset` | — |

### 5.4 Time semantics

- `tick = 60 / (bpm × ticks_per_beat)` seconds.
- `note`/`rest` cost **0 ticks**; only `wait N` advances the clock.
- The `.ymgl` frontend **merges the channel timelines by tick**, emitting the
  events of all channels for a tick and compressing empty ticks into a single
  `wait`.
- A loop does not restart the clock: it only repositions the PC, avoiding drift.
- `.ymas` is explicit: the author controls each `wait`; there is no implicit
  duration.

### 5.5 Notes

- 80 IDs, **C0–G6** (index 0 at `0x10`), documented in `docs/NOTES.md`.
- Canonical `(block, fnum)` LUT choosing the **largest `fnum ≤ 2047`** (best
  resolution), generated by an integer formula for `clock = 7670453` Hz.
  A4 = block 4, fnum 1082.
- Out-of-range note = compilation/assembly error with line/column.

### 5.6 FM presets

32-byte blob with **raw register images**, in order:

| Bytes | Register(s) | Content |
|---|---|---|
| 0–3 | `0x30/34/38/3C` | DT/MUL of operators 1–4 |
| 4–7 | `0x40/44/48/4C` | TL |
| 8–11 | `0x50/54/58/5C` | AR |
| 12–15 | `0x60/64/68/6C` | D1R |
| 16–19 | `0x70/74/78/7C` | D2R |
| 20–23 | `0x80/84/88/8C` | SL/RR |
| 24–27 | `0x90/94/98/9C` | SSG-EG |
| 28 | `0xB0` | FB/ALG |
| 29 | `0xB4` | PAN/AMS/PMS |
| 30–31 | — | reserved |

- The runtime applies the blob by adding the channel offset (`0x00` for ch1–3,
  `0x100` for ch4–6).
- `ymglc` deduplicates identical presets and expands `style` → explicit
  `.preset` block.
- The style catalog lives in the Go compiler; `.ymas` and `.bym` do not depend
  on it.

---

## 6. Phases and milestones

| Phase | Focus | Deliverable | Effort | Depends on |
|---|---|---|---|---|
| **F0** | Foundation | build + `ymfm` emitting sound | 1–2 d | — |
| **F1** | Specification | `docs/FORMAT.md` for the 3 formats | 3–4 d | F0 |
| **F2** | `.ymgl` frontend | `ymglc`: `.ymgl` → `.ymas` | 5–7 d | F1 |
| **F3** | `.ymas` assembler | `ymas`: `.ymas` → `.bym` | 4–6 d | F1 |
| **F4** | Runtime | `libbym` (loader + VM + timing) | 6–9 d | F1, F3 |
| **F5** | Audio | `ymfm` bridge + resampling | 3–5 d | F0, F4 |
| **F6** | Instruments | catalog + `style` expansion | 3–5 d | F2 |
| **F7** | Tools | `bymplay`, `bymdump`, round-trip | 3–4 d | F3, F4 |
| **F8** | QA | fuzzing, sanitizers, benchmarks | 3–5 d | F2–F7 |
| **F9** | Release | SDK/documentation v0.1 | 2–4 d | F8 |

**Total:** ~30–46 development days.
Full time with partial parallelism: ~7–10 weeks. Part time: ~15–22 weeks.

### Exit criteria per phase

- **F0:** `cmake --build` produces `bymplay`; a test generates 1 s of audible
  `ymfm` audio to WAV; clean compiler warnings.
- **F1:** `FORMAT.md` with `.ymgl`, `.ymas`, `.bym`, endianness, limits and
  examples; a hand-written `.ymas` assembles; tag `format-v0.1`.
- **F2:** `ymglc demo.ymgl -o demo.ymas` works; deterministic output; errors
  with line/column; the generated `.ymas` assembles without adjustments.
- **F3:** `ymas demo.ymas -o demo.bym` works with labels, presets and `reg`;
  byte-for-byte goldens; `bymdump` + `ymas` reproduce the original `.bym`.
- **F4:** loads `.bym`, executes, loops and rejects malformed files; no
  allocation in `render` (proven by a test).
- **F5:** continuous audio at 44.1/48 kHz, no clicks, correct rate, measured
  CPU.
- **F6:** ≥ 8 useful presets (bass, lead, pad, kick, snare, hat…), `style`
  expanded in `.ymas` and sound regression by hash.
- **F7:** `bymplay --wav` renders; `bymdump` generates readable `.ymas`;
  byte-identical `.bym → .ymas → .bym` round-trip.
- **F8:** fuzzing without crashes, clean ASan/UBSan, recorded benchmarks.
- **F9:** package + docs + tag `v0.1`.

### Critical path

```
F0 ─► F1 ─┬─► F2 (ymglc) ──────────────┐
          └─► F3 (ymas) ─► F4 (libbym) ─┴─► F5 (audio) ─► F8 ─► F9
                                   │
                                   └─► F7 (tools/round-trip)

F6 (presets) ─► F2
```

F2 and F3 are independent after F1 (both share the encoding package and the
note table). F7 can start as soon as the assembler and the loader exist.

---

## 7. Testing strategy

1. **Go unit tests — frontend:** `.ymgl` lexer/parser/sema, timelines, merge by
   tick.
2. **Go unit tests — assembler:** directives, mnemonics, labels, presets,
   operands.
3. **`.ymgl` → `.ymas` goldens:** textual diff (determinism and readability).
4. **`.ymas` → `.bym` goldens:** byte-for-byte comparison.
5. **Round-trip:** `.bym → .ymas` (bymdump) `→ .bym` byte-identical.
6. **Equivalence:** compiled `.ymgl` vs. equivalent hand-written `.ymas`.
7. **`.bym` → PCM goldens:** hash of the first N samples (integer resampler).
8. **C++ unit tests:** loader, limits, offsets, unknown opcodes, loop, timing.
9. **Fuzzing:** `.ymgl` parser, `.ymas` parser and `.bym` loader.
10. **Real-time safety:** instrumented allocator/valgrind in `render`; no
    lock/syscall/throw allowed.
11. **Sanitizers:** ASan + UBSan in CI.
12. **Endianness:** emission/reading test with explicit little-endian fields.
13. **Benchmark:** 60 s of audio at 44.1/48 kHz, measure % CPU and peak memory.

---

## 8. Performance and real time

- Fixed chip clock: **7 670 453 Hz**.
- YM2612 native rate: ~53 267 Hz (clock/144) → resample to the target rate.
- Target render budget: **≤ 5 % of one core** per instance at 48 kHz (measure,
  adjust).
- Forbidden in `render`: `new`, `malloc`, `std::vector::resize`, `std::string`,
  `mutex`, `iostream`, exceptions, file I/O.
- Internal buffers pre-allocated in `create()`; fixed internal chunking (e.g.
  512 frames).
- VM state in POD structs; no pointers to external mutable data.

---

## 9. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| `ymfm` timing precision (registers mid-chunk) | clicks/detuning | segment `generate()` at tick boundaries; timing tests |
| Resampling 53 267 → 48 000 | aliasing/noise | integer resampler (linear/polyphase) + spectral test |
| Accidental allocation on the hot path | in-game glitch | instrumented allocator + review + benchmark |
| Drift on long loops | music "falls behind" | absolute 32.32 clock; never reset on loop |
| Compiler↔runtime divergence | wrong audio | versioned `.bym` + goldens + strict validator |
| Two input languages (`.ymgl`/`.ymas`) | maintenance cost | single shared encoding; mandatory round-trip; goldens |
| Ambiguous grammar (timeline in a string) | confusing errors | dedicated lexer + column-aware messages |
| Stereo | `ymfm` already provides 2 outputs; panning via `0xB4` | finalize in `FORMAT.md` (F1) |
| Scope creep (DAC, PCM, portamento) | delay | v0.1 is FM only; explicit backlog |

---

## 10. Proposed directory structure

```
YMGE/
├── AGENTS.md
├── PLAN.md
├── TODO.md
├── CMakeLists.txt
├── cmake/
├── include/bym/            # public API (engine.hpp, format.hpp, notes.hpp)
├── src/                    # loader, vm, engine, ymfm_backend, resampler, presets
├── third_party/ymfm/       # vendored, pinned commit + license
├── tools/
│   ├── bymplay/            # ALSA / WAV playback
│   └── bymbench/           # benchmark / WAV
├── compiler/               # Go module
│   ├── go.mod
│   ├── cmd/ymglc/          # .ymgl → .ymas
│   ├── cmd/ymas/           # .ymas → .bym
│   ├── cmd/bymdump/        # .bym → .ymas
│   └── internal/
│       ├── ymgl/           # lexer, parser, ast, sema, emit
│       ├── ymas/           # lexer, parser, ast, assembler
│       ├── bym/            # header, encoding (single source)
│       ├── notes/          # name ↔ ID
│       └── presets/        # style catalog
├── examples/               # official .ymgl and .ymas
├── tests/{golden,go,cpp}
└── docs/{FORMAT.md,QUICKSTART.md,AUDIO.md,adr/}
```

The current `main.cpp` will be replaced by `tools/bymplay/main.cpp` in F0.

---

## 11. Suggested schedule (9 weeks)

| Week | Focus |
|---|---|
| 1 | F0 + start of F1 |
| 2 | F1 frozen + `.ymgl` parser (F2) + `ymfm` wrapper (F5) |
| 3 | `.ymas` emitter (F2) + `.ymas` lexer/parser (F3) |
| 4 | encoding/labels (F3) + loader/VM (F4) |
| 5 | timing/loop (F4) + audio bridge (F5) |
| 6 | presets/catalog (F6) + `ymglc`→`ymas` integration |
| 7 | `bymplay`, `bymdump`, round-trip (F7) + QUICKSTART |
| 8 | fuzzing, sanitizers, benchmarks (F8) |
| 9 | documentation, packaging, v0.1 release (F9) |

---

## 12. Open decisions (confirm before F1)

1. **Compiler in Go** (recommended) or C++ for a single toolchain?
2. ~~**Stereo:** per-channel panning in the wrapper or duplicated mono in
   v0.1?~~ **Resolved in F0:** `ymfm` exposes 2 outputs and panning is done by
   register `0xB4`; per-channel panning is the default.
3. **Resampling** internally (recommended) or require the chip's native rate?
4. **Presets in the `.bym`** (recommended) or a table embedded in the runtime?
5. Does the **C0–G6 note range** (80 IDs) match musical expectations?
6. ~~**`ymfm`:** git submodule or vendored copy?~~ **Resolved in F0:** vendored
   copy with a pinned commit (ADR 0002).
7. **Repo:** create it on GitHub/GitLab already in F0 (CI) or keep it local for
   now?
8. **`.ymas` syntax:** do the proposed mnemonics (`ch`, `ins`, `note`, `wait`,
   `reg`, `end`) work? Prefer something more "register-centric"?
9. **`reg` (raw write) in v0.1** (recommended) or only in v0.2?
10. **`.include` and macros in `.ymas`** stay for v0.2 (recommended)?
11. Should **`ymglc` emit commented/readable `.ymas`** (recommended) or a
    minimal one?

---

## 13. v0.1 definition of done

Following `QUICKSTART.md`, a user can:

1. Write a `.ymgl` with metadata, instruments, two tracks and a loop.
2. Run `ymglc song.ymgl -o song.ymas` and inspect/edit the generated assembly.
3. Run `ymas song.ymas -o song.bym` (or `ymglc song.ymgl --bym song.bym`).
4. Write a technical track directly in `.ymas`, without going through `.ymgl`.
5. Run `bymplay song.bym --wav song.wav` (or play live) and hear the music.
6. Integrate `libbym` into the engine by calling `create()` + `render()` in the
   callback, with stable, loopable audio and no allocations on the hot path.
7. Consult `FORMAT.md` to understand every line of `.ymas` and every byte of
   `.bym`.
