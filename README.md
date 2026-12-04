# YMGE — YMGL / YMAS / BYM audio ecosystem

Write Sega Genesis / Mega Drive music as plain text, compile it to a tiny
bytecode, and play it in your game through an emulated **YM2612** (via
[`ymfm`](https://github.com/aaronsgiles/ymfm)) at the original 7 670 453 Hz
clock.

```
 .ymgl (high level) ──► ymglc ──► .ymas (assembly) ──► ymas ──► .bym (bytecode)
                                                                    │
                                                                    ▼
                                              libbym (C++20) + ymfm ──► PCM int16 stereo
```

Three formats, each with a single clear job:

| Format | Audience | Purpose |
|---|---|---|
| `.ymgl` | game developers with no music theory | timelines, `style` presets, loops |
| `.ymas` | advanced users / debugging | readable, editable FM assembly |
| `.bym` | the runtime | compact, validated, endian-independent bytecode |

The `.ymas` layer is a **first-class language**: `ymglc` is just a `.ymgl` →
`.ymas` generator, and `ymas` is the only implementation of the `.bym` encoder.
You can skip `.ymgl` entirely and write `.ymas` by hand.

---

## Quick start

### Requirements

- CMake ≥ 3.20 and a C++20 compiler (GCC/Clang)
- Go ≥ 1.22 (for the `ymglc`, `ymas` and `bymdump` tools)
- ALSA development headers for live playback (optional; `--wav` works without)
- Ninja (optional, but recommended)

### 1. Build

```sh
./scripts/build.sh
```

This builds both toolchains into `build/`:

```
build/libbym.a      static runtime library
build/ymglc         .ymgl -> .ymas (and optional .bym)
build/ymas          .ymas -> .bym
build/bymdump       .bym -> readable .ymas
build/bymbench      render .bym to a WAV file / benchmark it
build/bymplay       live playback, WAV render and --tone smoke test
```

Override the directories with `BUILD_DIR` and `BUILD_TYPE` if needed. The
step-by-step walkthrough is in [`docs/QUICKSTART.md`](docs/QUICKSTART.md).

### 1b. Build an SDK package

```sh
./scripts/package.sh
# dist/ymge-0.1.0-linux-x86_64.tar.gz
```

The archive is relocatable and contains:

```
bin/            ymglc, ymas, bymdump, bymplay, bymbench
lib/            libbym.a, libymfm.a
include/bym/    public headers
examples/       official .ymgl/.ymas songs
docs/           FORMAT, NOTES, AUDIO, QUICKSTART, VERSIONING, RELEASE, ROADMAP
README.md, CHANGELOG.md, VERSION, LICENSE, LICENSE-THE-XENONS-RUINS.md,
LICENSE-ymfm.txt
```

`libbym` is static and links `ymfm` privately, so consumers link both archives
in this order:

```sh
c++ -std=c++20 -I/path/to/include game.cpp \
    -L/path/to/lib -lbym -lymfm -o game
```

The script packages the current platform (run it on Linux, macOS and Windows
to produce each archive). The Go tools can also be cross-compiled separately
with `GOOS`/`GOARCH`; the C++ runtime must be built natively or with a matching
cross toolchain. See [`docs/RELEASE.md`](docs/RELEASE.md) for the platform
matrix.

### 2. Compile a song

```sh
# High level -> assembly -> bytecode
./build/ymglc examples/demo.ymgl -o /tmp/demo.ymas
./build/ymas  /tmp/demo.ymas   -o /tmp/demo.bym

# Or do both steps in one call (ymglc still emits .ymas internally)
./build/ymglc --bym examples/demo.ymgl -o /tmp/demo.bym
```

The generated `.ymas` is intentionally readable — inspect it, tweak it, and
reassemble:

```sh
./build/ymglc examples/demo.ymgl --dump        # print the .ymas to stdout
./build/ymas  /tmp/demo.ymas --check           # validate only
./build/ymas  /tmp/demo.ymas --dump            # bytecode summary
```

### 3. Render and listen

```sh
# Live playback through the default ALSA device (Ctrl+C stops)
./build/bymplay /tmp/demo.bym

# Offline render: one pass from entry to end
./build/bymplay --wav /tmp/demo.wav /tmp/demo.bym

# Looping excerpt
./build/bymplay --wav /tmp/demo-loop.wav --seconds 30 --loop /tmp/demo.bym
```

`--wav` writes a stereo 16-bit WAV at 48 kHz by default (`--rate` changes it).
Files with the loop flag still render a single pass unless `--seconds` is
given. Use `bymbench` when the render cost is what matters:

```sh
./build/bymbench --seconds 10 --wav /tmp/demo.wav /tmp/demo.bym
```

```
best: 19.877 ms/run, 100.6x realtime, 0.99% of one core
peak sample: 12041
wav: /tmp/demo.wav
```

A larger, six-channel example (Neon Drive, 16 bars):

```sh
./build/ymglc --bym examples/neon-drive.ymgl -o /tmp/neon.bym
./build/bymplay --wav /tmp/neon.wav /tmp/neon.bym
./build/bymbench --seconds 30 --wav /tmp/neon.wav /tmp/neon.bym
```

The full original main theme, [The Xenon's Ruins](examples/the-xenons-ruins.ymgl),
is a 52-bar piece in D major at 138 BPM: intro, theme, variation, development,
a warm bridge, climactic return and outro, looping back to the theme. Its
composition notes, FM instrument table and channel allocation are in
[`docs/THE-XENONS-RUINS.md`](docs/THE-XENONS-RUINS.md).

### Official examples

| File | What it demonstrates |
|---|---|
| `clean.ymgl` | smallest complete song (one channel) |
| `demo.ymgl` | bass, lead and drums with `style` presets |
| `neon-drive.ymgl` | six channels, 16 bars, per-channel pan |
| `preset-showcase.ymgl` | every built-in FM style in isolation |
| `the-xenons-ruins.ymgl` | full 52-bar main theme with loop |
| `hello.ymas` | hand-written `.ymas`, no `ymglc` |
| `raw.ymas` | `reg` escape hatch for raw YM2612 registers |
| `six.ymas` | six simultaneous FM channels (worst-case CPU) |

Every example is compiled and validated by `scripts/test.sh`, and its `.bym`
bytes plus rendered PCM hash are pinned in `tests/golden/`.

---

## YMGE Studio — visual composer

**YMGE Studio** is the browser and desktop visual composer for the YM2612. It adds a
six-channel piano roll, FM instrument editor, project management and audio
preview on top of the same compiler and runtime used by the command-line
tools. It runs locally and requires no audio device on the server.

The `.ymgl` document remains the **single source of truth**. Studio uses the
existing Go compiler packages in-process and never reimplements the `.bym`
encoder, so a project exported from Studio compiles identically with `ymglc`
and `ymas`:

```
visual editing → .ymgl → .ymas → .bym → WASM/libbym preview
                                      └─→ WAV export via bymplay
```

### Run Studio

In addition to the C++/Go requirements above, install **Node.js ≥ 20** (Go and
Node can also be provided by `mise`). Then run:

```sh
./scripts/studio.sh
```

Open **http://127.0.0.1:8080**. The script builds `bymplay` when needed,
compiles the optional Emscripten preview engine when `emsdk` is available,
builds the Vue frontend and starts the local Go server. To build without
starting it:

```sh
./scripts/studio.sh --no-run
```

### Run the Tauri desktop app

The desktop shell requires Rust/Cargo and the
[Tauri system prerequisites](https://v2.tauri.app/start/prerequisites/). On
Debian/Ubuntu, the native packages include `libgtk-3-dev`,
`libwebkit2gtk-4.1-dev`, `libayatana-appindicator3-dev` and `librsvg2-dev`.
Then run:

```sh
./scripts/desktop.sh          # build sidecars, launch the desktop app
./scripts/desktop.sh --build  # produce native installers/bundles
```

Tauri starts the Go server on an available loopback port, waits for its health
check and opens the same embedded Studio frontend used by the browser. Both
`studio` and `bymplay` ship as sidecars. Desktop projects live in the OS
application-data directory, and closing the window terminates the server.
Browser and desktop builds share the same compiler, UI and preview engine.

### Compose and preview

- Draw, move, resize and delete notes in the **C0–D#9** piano roll. Each of the
  six FM channels is monophonic, matching the hardware.
- Edit individual tracks or inspect the chronological **Song — all tracks**
  overview, including repeated sections and the loop point.
- Navigate an expanding timeline with scrollbars, page/octave buttons,
  fit-to-song and horizontal zoom from **0.25 to 32 px/tick**. The zoom toolbar
  provides **−/+**, a live readout and **1:1** reset.
- Click or drag the ruler to position the persistent playhead. `Space`
  plays/pauses and Stop returns to zero; playback requires at least one note.
- Use pencil or marquee selection, group moves, clipboard shortcuts, mute/solo
  and an ordered `run:`/`loop:` play-block editor.
- Edit all YM2612 FM parameters with numeric scrubbers, envelope and algorithm
  views, and audition instruments without changing the song.
- Create, open, import and autosave projects. Exports of **`.ymgl`, `.ymas`,
  `.bym` and `.wav`** always use the current buffer, even before saving.

Real-time preview uses `libbym + ymfm` compiled to WebAssembly and driven by an
AudioWorklet. If the worklet is unavailable or unresponsive, Studio falls back
to server-rendered WAV after two seconds. WAV export remains available in
both modes. Projects are stored in `studio/projects/` as `NAME.ymgl` plus a
`NAME.ui.json` UI-state sidecar.

The desktop workspace supports **1024×640 and above**, with independently
collapsible Channels and Inspector panels. The interface follows the Osmium
specification in [`docs/DESIGN.md`](docs/DESIGN.md). Full controls, development
workflow, API and test instructions are in
[`studio/README.md`](studio/README.md).

---

## Writing `.ymgl`

```yaml
// demo.ymgl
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
  ch6 { instrument: kick, notes: "C2 . . . C2 . . . | C2 . . . C2 . . ." }
}

play {
  run: main
  loop: drums
}
```

**Timeline tokens** — each token is one tick:

| Token | Meaning |
|---|---|
| `C4`, `F#3`, `Bb5` | note-on (0 ticks) |
| `-` | hold the previous note |
| `.` | rest / silence |
| `\|` | bar separator (ignored) |

`note` and `rest` cost **0 ticks**; the timeline's `-` and `.` advance time.
`ymglc` merges all channel timelines tick by tick and compresses empty ticks
into compact `wait` instructions.

**Built-in styles** (`compiler/internal/presets`):

`heavy_bass`, `bright_lead`, `pad`, `pluck`, `organ`, `kick`, `snare`, `hihat`, `metal`

A `style` is expanded into an explicit `.preset` block in the `.ymas`, so the
assembly and the `.bym` remain self-contained. Channels are numbered `1`–`6`.
An instrument can also declare `algo`, `fb`, optional `pan`/`ams`/`pms`, and
the four complete `opN` blocks directly in `.ymgl`; see `docs/FORMAT.md` for
the exact syntax and ranges.

**Play block**: `run: <track>` plays a track once and may be repeated.
`loop: <track>` may appear at most once and must be the last statement: it sets
the loop point to the start of that track, and `end` jumps back there instead of
stopping (`.loop_point` is that label). If there is no `loop:` but
`metadata.loop` is `true`, the loop returns to the beginning of the file;
otherwise playback finishes at `0xFF`.

---

## Writing `.ymas` directly

```ymas
; hello.ymas — minimal hand-written program
.format 1
.bpm 120
.ticks_per_beat 4
.loop off
.channels 1

.preset lead {
  algo 0
  fb 0
  pan 3
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op4 { dt 0, mul 1, tl   0, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
}

.entry start
start:
  ch 1
  ins lead
  note A4
  wait 4
  rest
  wait 4
  note A4
  wait 4
  end
```

**Directives**

| Directive | Required | Meaning |
|---|---|---|
| `.format 1` | yes | format version, must come first |
| `.bpm N` | yes | tempo (1–65535) |
| `.ticks_per_beat N` | yes | resolution (1–255) |
| `.loop on\|off` | no | enable looping (default `off`) |
| `.loop_point LABEL` | if loop | target of `end` (default `.entry`) |
| `.entry LABEL` | no | playback start (default: first instruction) |
| `.channels N` | no | validate channels used (default: highest `ch`) |
| `.preset NAME { … }` | no | FM preset, IDs assigned in declaration order |
| `.db b1, b2, …` | no | raw bytes (planned, P2) |

**Mnemonics**

| Mnemonic | Bytecode | Advances time? |
|---|---|---|
| `ch 1..6` | `0x01`–`0x06` | no |
| `ins NAME` (or ID) | `0x07` + preset ID | no |
| `vol 0..127` | `0x08` + attenuation | no |
| `note C#4` | `0x10`–`0x5F` | **no** (0 ticks) |
| `rest` | `0x00` | **no** (0 ticks) |
| `wait 1..126` | `0x81`–`0xFE` | N ticks |
| `reg 0xNNN, 0xVV` | `0x0A` + LE16 register + value | no |
| `end` | `0xFF` | — |

Because `note`/`rest` cost zero ticks, you control timing explicitly with
`wait`. Polyphony comes from switching channels before the shared `wait`:

```ymas
  ch 1
  ins bass
  note C2
  ch 2
  ins lead
  note E4
  wait 4        ; both notes started on the same tick
```

A note-on on a channel that is already keyed on performs a key-off first, so
legato/retriggered notes restart the YM2612 envelope correctly.

Preset fields and ranges: `algo 0–7`, `fb 0–7`, `pan 0–3`, `ams 0–3`,
`pms 0–7`, `dt 0–7`, `mul 0–15`, `tl 0–127`, `ar 0–31`, `d1r 0–31`,
`d2r 0–31`, `sl 0–15`, `rr 0–15`, `ssg 0–15`.

Full grammar and byte-level layout: [`docs/FORMAT.md`](docs/FORMAT.md).
Note table with `(block, fnum)` values: [`docs/NOTES.md`](docs/NOTES.md).

---

## Using `libbym` in a game

The runtime is one static library plus three public headers. The `.bym` buffer
must stay alive and immutable for the lifetime of the engine.

```cpp
#include <cstdio>
#include <memory>
#include <vector>

#include "bym/engine.hpp"

std::vector<std::uint8_t> load_file (const char *path); // your asset loader

int main ()
{
  const std::vector<std::uint8_t> data = load_file ("music.bym");

  auto engine = bym::Engine::create (data.data (), data.size (), 48000);
  if (!engine)
    return 1;

  constexpr std::uint32_t kFrames = 512;
  std::int16_t buffer[2 * kFrames];

  while (!engine->finished ())
    {
      engine->render (buffer, kFrames); // realtime-safe: no alloc/lock/IO
      // submit buffer to your audio backend...
    }
}
```

API (`include/bym/engine.hpp`):

| Method | Notes |
|---|---|
| `Engine::create(data, size, sample_rate)` | allocates; returns `nullptr` on invalid `.bym` |
| `render(int16_t*, frames)` | interleaved stereo, hot path, never allocates |
| `reset()` | restart playback |
| `set_loop(bool)` | override the loop flag at runtime |
| `finished()` | true once the stream ended without a loop |

`bym::load(data, size, view)` (in `bym/format.hpp`) validates an image without
allocating or throwing, and lets you inspect the header before creating an
engine.

Audio is rendered by the emulated chip at its native ~53 267 Hz and resampled
internally to 44 100 / 48 000 Hz, so the game receives PCM at its own rate.
Panning is per channel via register `0xB4`.

---

## Tools reference

| Tool | Usage |
|---|---|
| `ymglc [flags] FILE.ymgl` | `-o PATH`, `--bym`, `--check`, `--dump`, `--version` |
| `ymas [flags] FILE.ymas` | `-o PATH`, `--check`, `--dump`, `--version` |
| `bymbench [opts] FILE.bym` | `--rate N`, `--seconds N`, `--repeat N`, `--wav FILE`, `--loop` |
| `bymplay [opts] FILE.bym` | live ALSA playback; `--wav FILE`, `--rate N`, `--seconds N`, `--tail N`, `--repeat N`, `--loop`, `--no-loop` |
| `bymplay --tone` | `-o FILE`, `--seconds N` — raw ymfm smoke test |
| `bymdump [flags] FILE.bym` | `-o PATH`, `--check` — `.bym` → readable `.ymas` |

Output paths default from the input extension, and `-` means stdout, e.g.:

```sh
./build/ymas examples/hello.ymas -o - | xxd | head
```

---

## Testing

```sh
# Build + all tests + validation of every example
./scripts/test.sh

# Individual suites
ctest --test-dir build --output-on-failure
(cd compiler && go test ./...)

# Studio frontend and API
(cd studio/web && npm run typecheck && npm test)
(cd compiler && go test ./cmd/studio/)

# Warnings-as-errors build, race detector and ASan/UBSan
./scripts/ci.sh

# Focused quality passes
./scripts/fuzz.sh          # Go fuzz + C++ loader fuzz
./scripts/sanitize.sh      # AddressSanitizer + UBSan
./scripts/update-goldens.sh  # regenerate tests/golden after a format change
```

Test coverage includes the loader/validator, VM register traces, tick timing,
loop behavior, note LUTs, audio rate/continuity across 44.1/48/53.267 kHz and
buffers from 64 to 4096 frames, a 30 s loop with no drift, zero allocation on
`render` (including 20 s of continuous loop), allocation instrumentation, a
`.bym` fuzz corpus, and the byte-identical `.bym → .ymas → .bym` round-trip
through `bymdump`. `tests/golden` pins both the `.bym` bytes and the rendered
PCM hash for every example.

---

## Performance

Target: **≤ 5 % of one core per instance at 48 kHz**. Measured on x86_64
(Release, GCC):

| Scenario | CPU (one core) | Real-time factor |
|---|---|---|
| 1 FM channel @ 48 kHz | 0.69 % | 145.9× |
| 3 FM channels @ 48 kHz | 0.75 % | 132.9× |
| 6 FM channels @ 48 kHz | 1.03 % | 97.3× |
| 6 FM channels @ 44.1 kHz | 1.03 % | 97.2× |

State memory is fixed (~20 KiB per engine instance, plus the `.bym` file).
The F8 full-song benchmark (The Xenon's Ruins, 6 channels, 60 s per run)
measures 1.42–1.44 % of one core, i.e. ~69–71× real time at 44.1, 48 and
53.267 kHz. Details: [`docs/AUDIO.md`](docs/AUDIO.md).

---

## Repository layout

```
YMGE/
├── AGENTS.md / PLAN.md / TODO.md    project guidance and roadmap
├── BACKLOG.md                       future work, improvements and priority order
├── CHANGELOG.md / LICENSE           release notes and MIT license
├── LICENSE-THE-XENONS-RUINS.md      Source Available exception for the song
├── include/bym/                     public API (format, engine, notes)
├── src/                             loader, VM, engine, ymfm bridge
├── third_party/ymfm/                vendored emulator (pinned)
├── compiler/                        Go module: CLI tools and Studio server
│   ├── cmd/{ymglc,ymas,bymdump,studio}
│   └── internal/{ymgl,ymas,bym,notes,presets}
├── studio/
│   ├── web/                         Vue 3 + TypeScript piano roll and FM UI
│   ├── desktop/                     Tauri 2 shell and sidecar packaging
│   ├── wasm/                        Emscripten libbym/ymfm AudioWorklet engine
│   ├── projects/                    local .ymgl projects and UI sidecars
│   └── README.md / TODO.md          Studio guide and phased development plan
├── tools/{bymplay,bymbench}
├── examples/                        .ymgl and hand-written .ymas
├── tests/{cpp,golden,go}
├── docs/                            FORMAT, NOTES, AUDIO, QUICKSTART, ADRs
└── scripts/                         build.sh, test.sh, render.sh, fuzz.sh,
                                     sanitize.sh, package.sh, update-goldens.sh,
                                     ci.sh
```

---

## Status

- ✅ `.ymgl` → `.ymas` frontend, `.ymas` → `.bym` assembler
- ✅ `libbym`: loader, VM, sample-accurate clock, loop, zero-alloc `render`
- ✅ YM2612 emulation via `ymfm` with internal resampling and per-channel pan
- ✅ 9 built-in FM styles, retrigger handling, performance within budget
- ✅ `bymdump` and byte-identical `.bym → .ymas → .bym` round-trip
- ✅ live playback and offline WAV rendering in `bymplay`
- ✅ **v0.1.0**: goldens, fuzz, ASan/UBSan, SDK packaging and release docs
- ✅ **YMGE Studio (S0–S5)**: visual composition, FM editing, project storage,
  WASM/WAV preview and `.ymgl`/`.ymas`/`.bym`/`.wav` export
- ✅ **Tauri desktop shell (D1)**: native window, dynamic-port Go/bymplay
  sidecars, per-user projects and native bundle configuration

See [`CHANGELOG.md`](CHANGELOG.md) for the release notes,
[`docs/VERSIONING.md`](docs/VERSIONING.md) for the version policy,
[`docs/RELEASE.md`](docs/RELEASE.md) for the checklist and
[`docs/ROADMAP.md`](docs/ROADMAP.md) for the release scope. The prioritized
backlog of future work is in [`BACKLOG.md`](BACKLOG.md), the current milestone
in [`TODO.md`](TODO.md) and the architecture in [`PLAN.md`](PLAN.md).

---

## License

YMGE is released under the [MIT License](LICENSE). The exception is **The
Xenon's Ruins** composition and its derived materials, which are **Source
Available** under
[`LICENSE-THE-XENONS-RUINS.md`](LICENSE-THE-XENONS-RUINS.md): they may only be
used as part of the YMGE project and may not be reused in other projects or
forks. The vendored `ymfm` emulator keeps its own BSD-3-Clause license in
`third_party/ymfm/`. Studio's self-hosted Inter and JetBrains Mono fonts use
the SIL Open Font License; their notices ship under
`studio/web/public/licenses/`.
