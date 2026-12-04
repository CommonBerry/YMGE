# YMGL & BYM Audio Ecosystem — Agent System Prompt & Guidelines

This document is the **master guideline and context** for AI agents (LLMs) that
assist with development of the **YMGL/BYM** audio ecosystem. It defines the
scope of each component, the file formats, and the strict coding standards that
must be followed autonomously.

---

## 🚀 1. System Overview

The goal of this project is to let game developers **without a music theory
background** create retro soundtracks for the **YM2612** chip (Sega Genesis /
Mega Drive) using a friendly programming syntax.

The ecosystem is divided into three formats and four tools, plus the runtime
library and the visual composition studio:

1. **`.ymgl` (Yamaha Music Generation Language):** A text-based scripting
   language (YAML/JSON style plus timelines) for humans to write music.
2. **`.ymas` (YM Assembly):** A readable, editable intermediate technical
   language that directly describes channels, presets, notes and waits. It is
   the real technical contract of the project.
3. **`ymglc` (Frontend):** CLI that reads `.ymgl` and generates `.ymas`. It
   never emits `.bym` bytes.
4. **`ymas` (Assembler):** CLI that reads `.ymas` and generates the tiny,
   static `.bym` binary.
5. **`libbym` (Runtime Engine):** A native **C++20** library that runs inside
   the game engine, decodes `.bym` in real time, and drives the **ymfm (MAME)**
   emulator to render stereo 16-bit PCM audio.
6. **YMGE Studio (Client/Server Web App):** A browser-based visual composer
   (piano roll) with a Go server that compiles in-process and a real-time
   preview. It covers the whole flow: visual editing → `.ymgl` → `.ymas` →
   `.bym` → audio preview → export. It is a **new consumer** of the existing
   pipeline, never a replacement for the CLI tools or the formats.

The flow is `.ymgl → .ymas → .bym → libbym`. Anyone who needs full control can
write `.ymas` directly, without going through `.ymgl`. The contract with the
runtime is always `.bym`. YMGE Studio sits on top of this exact same flow:
the `.ymgl` file remains the single source of truth for a Studio project, and
every Studio project must round-trip through the existing CLI tools unchanged.

---

## 🛠️ 2. Components and Technologies

Your work as an agent must strictly respect the technologies chosen for each
scope:

* **Compiler (`ymglc`):** May be developed in Go for performance and ease of
  maintenance.
* **Core / Runtime (`libbym`):** Must be **pure C++** (C++20).
    * **Forbidden:** Dynamic memory allocation (`std::vector::resize`, `new`,
      `malloc`) inside the critical audio rendering loop.
    * **Embedded Emulator:** `ymfm` (from the MAME team), configured with the
      original YM2612 chip clock (**7.67 MHz** / `7670453` Hz).
* **YMGE Studio Server (`compiler/cmd/studio`):** **Go** (same module as the
  compiler, so it can import `compiler/internal/*`). Compilation runs
  **in-process** (`.ymgl → .ymas → .bym` in memory); shell-out is only allowed
  for WAV rendering via `bymplay`. It serves the static frontend build and a
  JSON API on `localhost` only.
* **YMGE Studio Web (`studio/web`):** **Vue 3 + TypeScript + Vite + Pinia**.
  The piano roll is rendered with **Canvas 2D** (imperative rendering inside a
  Vue component). No server-side rendering, no external backend services.
* **YMGE Studio WASM (`studio/wasm`):** `libbym` + `ymfm` compiled with
  **Emscripten**, driven by an **AudioWorklet** at the `AudioContext` native
  rate (48 kHz). The zero-allocation rules of `render()` apply unchanged.
* **Target platform:** browser on `localhost` and **Tauri 2 desktop** (D1).
  The desktop shell in `studio/desktop` spawns the same Go server and `bymplay`
  as sidecars; it must not introduce another compiler, API or preview path.

---

## 📄 3. Format Specification (Global Contracts)

### 3.1. `.ymgl` File Syntax

The compiler parser must accept the following high-level text structure:

* **`metadata {}`**: Global settings (BPM/tempo, title).
* **`instruments {}`**: Channel aliases based on predefined style strings
  (e.g. `bass: { style: "heavy_bass" }`).
* **`track <name> {}`**: Channel grouping. Inside each channel, notes and rests
  are declared as strings that simulate a *timeline* (e.g.
  `"C3 - - - G3 . . ."`).
* **`play {}`**: Flow-control block using one-shot (`run:`) or infinite
  (`loop:`) execution commands.

### 3.2. `.ymas` File Syntax

`.ymas` is the first-class technical language. Structure:

* **Header directives:** `.format 1`, `.bpm`, `.ticks_per_beat`, `.loop`,
  `.loop_point`, `.entry`, `.channels`.
* **`.preset NAME { ... }`**: Explicit FM preset (`algo`, `fb`, `pan`, `ams`,
  `pms`, `op1`–`op4` with `dt`, `mul`, `tl`, `ar`, `d1r`, `d2r`, `sl`, `rr`,
  `ssg`).
* **Labels:** `name:` on its own line.
* **Mnemonics:** `ch`, `ins`, `vol`, `note`, `rest`, `wait`, `reg`, `end`.
* **Timing:** `note` and `rest` cost 0 ticks; all advancement is explicit
  through `wait N` (1–126 ticks per instruction).

`ymglc` expands `style` into an explicit `.preset` and merges the timelines by
tick. `.ymas` is self-contained: the assembler does not consult a style catalog.

### 3.3. `.bym` Binary Structure (Bytecode)

The generated file must be as small as possible and read sequentially as a
stream. Header of 36 bytes, little-endian, magic `"BYM1"`, version `1`. Base
instructions:

* `0x01` to `0x06`: Select/switch the active YM2612 channel.
* `0x07` + id: apply a preset; `0x08` + attenuation: volume.
* `0x0A` + LE16 register + value: raw write (escape hatch).
* `0x10` to `0x7F`: Musical note IDs mapped to the YM2612 frequency blocks
  (F-Numbers).
* `0x00`: Rest / silence command.
* `0x81` to `0xFE`: Dynamic time control (`0x80 + X` = wait X ticks before the
  next instruction). Avoids dumping zero bytes for long notes.
* `0xFF`: End-of-file marker / return instruction for the loop point.

The three complete contracts are in `docs/FORMAT.md`; the note table is in
`docs/NOTES.md`.

### 3.4. YMGE Studio Architecture (Client/Server)

```
studio/
├── web/                  Vue 3 + TS + Vite + Pinia frontend
├── wasm/                 Emscripten build of libbym + ymfm (AudioWorklet)
└── projects/             saved projects: NAME.ymgl + NAME.ui.json (UI state)
compiler/
└── cmd/studio/           Go server (imports compiler/internal/* in-process)
```

* **Data model:** the frontend `Project` store mirrors `.ymgl` 1:1
  (`metadata`, `instruments`, `tracks`, `play`). Notes are edited as
  `(pitch, start_tick, duration_ticks)` events and serialized into `.ymgl`
  timeline strings (`C4 - - .`). The `.ymgl` file is the source of truth; the
  `*.ui.json` sidecar holds only UI state (zoom, scroll, selection).
* **Hardware-shaped UI:** 6 FM channels, each **monophonic** (no overlapping
  notes inside a channel — the editor must clamp overlaps), timing quantized
  to `ticks_per_beat`, `play { run:/loop: }` edited as an ordered track list
  with a loop-point marker.
* **API (stateless compile/render):** `POST /api/compile` (`.ymgl` text →
  `{ ymas, bym, errors[]{line,col,msg} }`), `POST /api/render` (→ WAV),
  `GET /api/presets` (9 built-in styles + FM parameter ranges from
  `docs/FORMAT.md`), CRUD `/api/projects`, `GET /api/export` (ymgl/ymas/bym/
  wav). Compile/render receive text, not project ids, so unsaved edits still
  preview.
* **Audio preview strategy (phased):** MVP renders WAV on the server
  (`bymplay`) and plays it in the browser. Later phases move preview to
  WASM + AudioWorklet for true real-time play/pause/seek and hot-swap of the
  compiled `.bym` during playback. WAV rendering stays for export.
* **Preset audition:** the server can synthesize a minimal `.ymas` (one
  preset + one note + wait) and render a short WAV, so the FM instrument
  editor can audition presets in isolation without WASM.

---

## 🤖 4. Instructions and Rules for the Agent

When given tasks to generate, refactor or fix code in this project, you **must**
obey the following commandments:

### ⚠️ Performance Golden Rules (Real-Time Audio)

1. **Zero Garbage Collection / Zero Alloc:** The `render(std::int16_t* buffer,
   std::uint32_t frames)` method is called thousands of times per second on the
   game's priority audio thread. Never use dynamic `std::vector` or complex
   string-searching loops inside this scope. Use pre-allocated fixed-size
   vectors (`std::array`) as class members.
2. **Look-Up Table (LUT) Abstraction:** The YM2612 requires two registers to
   define a note (`F-Number` and `Block/Octave`). The compiler must translate
   strings such as `"C3"` into raw numeric constants, or the runtime must use
   static `constexpr` tables indexed by note ID to write the registers
   immediately.

### 💻 Code Injection Standard

* **Clear Names:** Keep names faithful to the original YM2612 registers when
  interacting with FM operators (e.g. `Key On/Off`, `Feedback`, `Algorithm`,
  `Detune`, `Total Level`).
* **Modern, Clean C++:** Prefer passing parameters by constant reference
  (`const &`) and manage scopes with `std::unique_ptr` only during audio system
  initialization.

### 🧪 Testing Guidelines

* Whenever you change the compiler, make sure the generated binary output keeps
  byte consistency (*endianness check*) so a game running on different
  architectures (x86_64, ARM, etc.) reads `.bym` the same way.

### 🌐 YMGE Studio Rules

1. **Do not fork the formats:** Studio must generate `.ymgl`/`.ymas` through
   the existing compiler packages and must never reimplement the `.bym`
   encoder in TypeScript or in a second Go package. Any format limitation
   found by Studio is fixed in the shared compiler, not worked around.
2. **Server placement:** the Studio server lives inside `compiler/` (e.g.
   `compiler/cmd/studio`) because Go `internal/` packages are only importable
   from within that tree.
3. **No audio hardware dependencies:** the Studio flow must not require ALSA
   or any audio device on the server; preview is WAV (MVP) and later WASM in
   the browser.
4. **CLI parity:** every Studio project must compile identically with
   `ymglc`/`ymas` on the command line. Golden tests remain authoritative.
5. **Phase gate (mandatory):** Studio development follows the phases in
   `studio/TODO.md`. **After finishing each phase, STOP and ask the user what
   to do next. Never start the next phase automatically.**

---

## 🎯 5. Immediate Next Development Steps

If the user requests autonomous progress, prioritize the task tree below:

1. ~~Finalize `docs/FORMAT.md` (F1)~~ — done.
2. ~~Implement `ymglc` and `ymas` with a single encoding source~~ — done.
3. ~~Design the C++ bridge between `.bym` and `ymfm`'s `m_chip->write()`~~ — done.
4. ~~Guarantee `.bym ↔ .ymas` round-trip and zero allocation in `render()`~~ —
   done (F7).
5. ~~Advance **F8** (QA, robustness and performance): sanitizers, continuous
   fuzzing, endianness, rate matrix and final benchmark~~ — done.
6. ~~Ship **v0.1.0** (F9): semantic versioning, SDK packaging, documentation and
   licenses~~ — done.
7. **Current priority — YMGE Studio:** implement the client/server visual
   composer following `studio/TODO.md` (phases S0–S4). **Stop at the end of
   each phase and ask the user before continuing.**
8. Advance **v0.2** (paused while Studio is the priority): C ABI and engine
   bindings (Godot/Unity), `.include`/macros, portamento/vibrato/arpeggio and
   channel 6 DAC/PCM samples.

## 6. Code Design

Use the GNU project code formatting style.
