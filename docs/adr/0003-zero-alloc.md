# ADR 0003 — Real-time audio with zero allocation

**Status:** accepted
**Date:** 2026-11-02

## Context

`libbym` runs inside the game engine's audio callback, a thread with a hard
deadline. Allocation, locks or I/O on that path cause glitches and, on platforms
with GC or a slow allocator, unpredictable stalls.

## Decision

- All allocation, `std::string` parsing and I/O happen in `Engine::create()` and
  while loading the `.bym`.
- `render(int16_t*, uint32_t)` does not allocate, lock, throw exceptions or do
  I/O.
- Internal buffers are fixed-size `std::array`s, defined at compile time.
  Internal chunking uses a fixed size (e.g. 512 frames).
- VM state is made of POD structs; no pointers to external mutable data.
- No exception crosses the public boundary; errors are returned by
  code/struct.

## Consequences

- The loader may be slower and more verbose, because it validates everything
  before releasing the engine to audio.
- The maximum size of a song and of a buffer is limited by header constants;
  documented in `FORMAT.md`.
- An instrumented-allocator test (F4) proves the absence of allocation in
  `render`, and the F8 benchmark records the per-sample cost.
