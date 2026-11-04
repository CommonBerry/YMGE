# ADR 0002 — Vendored and pinned `ymfm`

**Status:** accepted
**Date:** 2026-11-02

## Context

The runtime needs a faithful YM2612 emulator. The options were a git submodule,
`FetchContent` from the main branch or a vendored copy.

## Decision

Vendor `ymfm` in `third_party/ymfm`, with commit
`81aec25ccbb98f4873a255f7551ac4dadac59b4a` recorded in
`third_party/ymfm/UPSTREAM.txt`, together with the original `LICENSE` and
`README.md`.

The build compiles `ymfm` as its own `STATIC` target, with `-w` and includes
marked as `SYSTEM`, so third-party warnings do not pollute the project build.

## Consequences

- Reproducible, offline build; no network dependency in CI.
- Updates are explicit: replace the copy and `UPSTREAM.txt` in the same commit,
  running the audio goldens.
- The repository carries third-party code (acceptable size: only `src/`).
- License and attribution preserved in the directory itself.
