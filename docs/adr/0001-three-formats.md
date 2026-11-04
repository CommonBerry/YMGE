# ADR 0001 — Three-format pipeline

**Status:** accepted
**Date:** 2026-11-02

## Context

The project must serve two audiences: game developers without a music theory
background (who want to write simple timelines) and advanced developers (who
want technical control over the YM2612). A single input format would force one
of the two to work at the wrong level of abstraction.

## Decision

Adopt three layered formats:

```
.ymgl (high level) ──► ymglc ──► .ymas (assembly) ──► ymas ──► .bym (bytecode)
```

- `.ymgl` is the friendly language, with `metadata`, `instruments`, `track` and
  `play`.
- `.ymas` is the real technical language of the project: readable, editable
  text, directives, mnemonics, labels and explicit presets. It is a first-class
  input and also an output (`bymdump`).
- `.bym` is the only contract with the runtime.

`ymglc` **does not emit bytes**: it emits `.ymas`. `ymas` is the only
implementation of the encoding. `ymglc --bym` is just a convenience that calls
the assembler in-process.

## Consequences

- An advanced dev can ignore `.ymgl` and write `.ymas` directly.
- The `.bym → .ymas → .bym` round-trip is possible and becomes a mandatory test.
- There are two parsers to maintain, but both share the encoding package and the
  note table, avoiding divergence.
- `.ymas` is self-contained: no external catalog is needed at runtime.
