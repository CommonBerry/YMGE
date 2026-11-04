# Roadmap v0.2

v0.1.0 closes the `.ymgl → .ymas → .bym → libbym` cycle with tools, goldens,
fuzzing, sanitizers and an SDK. v0.2 expands **musical expressiveness**, **file
size** and **engine integration**, without breaking the existing `.bym` v1
contract.

Priorities: **P0** blocks v0.2 · **P1** desirable · **P2** if there is time.

The full prioritized queue, including must-fix debt and items beyond v0.2, is
in [`BACKLOG.md`](../BACKLOG.md).

---

## 1. Authoring language (P0)

| Item | Description | Impact |
|---|---|---|
| `.include` | include reusable `.ymas` snippets | organization of large songs |
| Macros | `%define`/`%macro` with parameters | less repetition of presets and patterns |
| Labels in `.ymgl` | name sections and reuse them in `run`/`loop` | clearer musical flow |
| Diagnostics | line/column and fix suggestions in errors | learning curve |

**Output:** a large `.ymas` can be split into files and reused without
copy-paste; errors point to the exact token.

## 2. Musical expressiveness (P0)

| Item | Description |
|---|---|
| Portamento | frequency slide between notes |
| Vibrato | per-instrument pitch LFO |
| Arpeggio | fast note switching within a tick |
| Detune | per-operator and per-channel detuning |
| Explicit `block`/`fnum` | microtonality and frequency effects |
| LFO / AMS / PMS | vibrato/tremolo depth in the preset |

**Output:** leads and pads with articulation; at least one official example
using portamento and vibrato.

## 3. Timbre and samples (P1)

- Channel 6 in DAC mode with PCM samples (real kick/snare/hat).
- Import of `.tfi`, `.vgi` and `.dmp` patches into `.preset`.
- Versioned preset bank tested by PCM hash.

**Output:** sampled drums on channel 6 and a documented patch converter.

## 4. Bytecode and runtime (P1)

- `call`/`ret` in `.bym` to reuse sections (smaller files).
- Optional `.bym` compression (backward-compatible: header flag).
- Runtime track/movement switching without recreating the `Engine`.
- C ABI facade (`bym_engine_create`, `bym_engine_render`, …).
- Godot 4 and Unity bindings (via the C ABI).

**Output:** stable C ABI, a Godot integration example and a `.bym` at least 20 %
smaller in songs with repetition.

## 5. Tools (P1/P2)

- Web editor for `.ymgl`/`.ymas` with browser preview (WASM).
- `bymplay --seek`, `--from`, `--to` and channel visualization.
- `bymbench` with per-channel/register profiling.
- Public CI (GitHub Actions) for Linux, macOS and Windows.

**Output:** a working online editor and green CI on all three platforms.

## 6. SDK and distribution (P1)

- `pkg-config` (`bym.pc`) and `find_package(bym)` in the package.
- `.deb`/`.rpm`/Homebrew packages (P2).
- Independent format versioning documented and tested.

**Output:** an external project consumes `libbym` with two lines of CMake or
`pkg-config`.

---

## v0.2 non-goals

- Replacing `ymfm` with a home-grown emulator.
- Supporting chips other than the YM2612 (YM2151, YM3812, …).
- Real-time audio streaming of external samples.
- A heavy native GUI; the focus remains text + CLI + a small SDK.

## v0.2 exit criteria

- [ ] `.include` and macros work and are documented in `FORMAT.md`.
- [ ] Portamento, vibrato and arpeggio with an official example.
- [ ] Channel 6 DAC with at least one sample and an audio test.
- [ ] C ABI with an integration example.
- [ ] `.bym` format v1 keeps loading v0.1.0 files.
- [ ] CI on all three platforms and an SDK package published.
