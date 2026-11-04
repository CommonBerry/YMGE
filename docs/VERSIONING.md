# Versioning

YMGE has **three independent versions**. Confusing them is the main source of
incompatibility, so each one has its own rule.

| Version | Where it appears | Current value | Source of truth |
|---|---|---|---|
| Release (tools + `libbym`) | `ymglc --version`, `ymas --version`, `bym::version()` | `0.1.0` | `compiler/internal/version/VERSION` |
| `.ymas` format | `.format N` directive | `1` | `docs/FORMAT.md` |
| `.bym` format | header byte 4 + magic | `1` / `BYM1` | `include/bym/format.hpp`, `compiler/internal/bym` |

The file `compiler/internal/version/VERSION` is read by CMake (for `libbym`) and
embedded by Go (`//go:embed`), so the two halves of the toolchain never diverge.
To ship a version, edit **only** this file and update `CHANGELOG.md`.

---

## 1. Release version (SemVer)

`MAJOR.MINOR.PATCH`, per [SemVer 2.0.0](https://semver.org/):

- **PATCH** — bug fix without a format change or observable behavior change.
  Audio fixes that intentionally change the PCM also bump PATCH, with the
  goldens regenerated.
- **MINOR** — new, compatible functionality: new presets/styles, new mnemonics
  that old files do not use, tool improvements.
- **MAJOR** — breaking C++ API, change of execution semantics or incompatible
  format change.

While the version is `0.x`, the API is still considered unstable: a MINOR may
contain API changes, but it **never** changes the format without bumping the
corresponding format version.

---

## 2. `.ymas` format

- The first directive is `.format N`; `ymas` rejects versions it does not know.
- Compatible additions (for example, a new optional mnemonic) **do not** change
  `N`: old files keep assembling and new files fail on old assemblers with a
  clear error.
- A change to existing syntax, time semantics or operands requires `N+1`. The
  assembler keeps the previous version path when the change is large enough to
  justify dual support.

## 3. `.bym` format

- Magic `BYM1`, `version = 1`, 36-byte little-endian header.
- `libbym` 0.1.x accepts **only** `version 1` and rejects 0, 2, 255 and any
  other value with `LoadError::version`.
- Adding a preset or style does not change the format: presets are data.
- A new opcode, layout, offset or semantics change requires `version 2` **and**
  a new magic (`BYM2`). The old loader remains available for already-published
  games; the new loader may accept both versions during the transition.
- Multibyte fields are always little-endian, regardless of the host.

## 4. Compatibility matrix

| Release | `.ymas` | `.bym` | `libbym` reads |
|---|---|---|---|
| `0.1.x` | `1` | `1` (`BYM1`) | `1` |
| `0.2.x` (planned) | `1` | `1` (`BYM1`) | `1` |
| `1.0.0` (future) | `1` | `1` (`BYM1`) | `1` |

A `0.2` release that introduces a new opcode must bump the format to `BYM2`;
the table above only holds while the format does not change.

---

## 5. How to prepare a release

1. Edit `compiler/internal/version/VERSION`.
2. Update `CHANGELOG.md` with the date and the list of changes.
3. Run the checklist in [`RELEASE.md`](RELEASE.md).
4. Generate the package with `scripts/package.sh`.
5. Create the annotated tag `vX.Y.Z` on the release commit.
