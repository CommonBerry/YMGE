# Changelog

All notable changes to YMGE are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html) for the toolchain
and `libbym`. Format versions (`.ymas` and `.bym`) are versioned independently;
see [`docs/VERSIONING.md`](docs/VERSIONING.md).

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
