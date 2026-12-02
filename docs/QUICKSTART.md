# QUICKSTART — from text to audio

This guide shows the complete **write → compile → assemble → listen → debug**
cycle on a clean machine, through both authoring paths:

```
.ymgl ──ymglc──► .ymas ──ymas──► .bym ──libbym/bymplay──► speaker or WAV
```

> Prefer composing visually? **YMGE Studio** is a browser-based piano-roll
> composer with an FM instrument editor and a real-time preview, built on
> the exact same pipeline: run `scripts/studio.sh` and open
> http://127.0.0.1:8080. See [`studio/README.md`](../studio/README.md).                     ▲
                     └──────── bymdump ──────── .bym
```

The contract with the runtime is always `.bym`. Anyone who wants full control
writes `.ymas` directly and skips `ymglc`.

---

## 1. Requirements

- CMake ≥ 3.20 and a C++20 compiler (GCC or Clang)
- Go ≥ 1.22 (for `ymglc`, `ymas` and `bymdump`)
- ALSA (`libasound2-dev`) for live playback; without it, use `--wav`

Optional: Ninja (`-G Ninja`) for faster builds.

---

## 2. Build in one command

```sh
./scripts/build.sh
```

The script builds the Go tools and the C++ runtime into the `build/` directory:

```
build/ymglc     .ymgl -> .ymas (and .bym with --bym)
build/ymas      .ymas -> .bym
build/bymdump   .bym  -> readable .ymas
build/bymplay   plays .bym live or generates WAV
build/bymbench  measures CPU and generates WAV
build/libbym.a  runtime to embed in the game
```

Useful variables: `BUILD_DIR` (default `build/`) and `BUILD_TYPE` (default
`Release`).

### SDK package

To distribute the runtime and tools without the source code:

```sh
./scripts/package.sh
# dist/ymge-0.1.0-linux-x86_64.tar.gz
```

The archive is relocatable and contains `bin/`, `lib/libbym.a`,
`lib/libymfm.a`, `include/bym/`, `examples/`, `docs/`, `README.md`,
`CHANGELOG.md`, `VERSION`, `LICENSE`, `LICENSE-THE-XENONS-RUINS.md` and
`LICENSE-ymfm.txt`. An external project builds with:

```sh
c++ -std=c++20 -I/package/include game.cpp \
    -L/package/lib -lbym -lymfm -o game
```

The script packages the current platform (run it on Linux, macOS and Windows to
generate each archive). The Go binaries can also be cross-compiled separately
with `GOOS`/`GOARCH`; the C++ runtime must be built natively. The platform
matrix and the full checklist are in [`RELEASE.md`](RELEASE.md).

---

## 3. Path A — music in `.ymgl`

Create `my-song.ymgl`:

```yaml
metadata {
  title: "My Song"
  bpm: 140
  ticks_per_beat: 4
  loop: true
}

instruments {
  bass: { style: "heavy_bass" }
  lead: { style: "bright_lead" }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - - G1 - - - | A#1 - - - C2 - - -" }
  ch2 { instrument: lead, notes: "C4 . E4 . G4 - - - | F4 . A4 . C5 - - -" }
}

play {
  loop: main
}
```

Validate, compile and listen:

```sh
./build/ymglc --check my-song.ymgl
./build/ymglc --bym my-song.ymgl -o my-song.bym

# Live (Ctrl+C to stop; files with a loop play forever)
./build/bymplay my-song.bym

# Or render to WAV
./build/bymplay --wav my-song.wav my-song.bym
```

`--wav` without `--seconds` renders **one pass** from start to end, even if the
file has the loop flag. To render a looping excerpt:

```sh
./build/bymplay --wav excerpt.wav --seconds 30 --loop my-song.bym
```

To inspect the generated `.ymas`:

```sh
./build/ymglc my-song.ymgl --dump | less
```

### Render script

```sh
./scripts/render.sh my-song.ymgl
# generates sandbox/out/my-song.bym and sandbox/out/my-song.wav

./scripts/render.sh --seconds 60 --loop -o /tmp/excerpt.wav my-song.ymgl
```

---

## 4. Path B — music in `.ymas`

`.ymas` is self-contained: explicit presets, labels and waits in ticks. Create
`my-song.ymas`:

```ymas
.format 1
.bpm 140
.ticks_per_beat 4
.loop off
.channels 1

.preset lead {
  algo 0
  fb 4
  pan 3
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
  op4 { dt 0, mul 1, tl 0,   ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
}

.entry start
start:
  ch 1
  ins lead
  note C4
  wait 4
  rest
  wait 2
  note E4
  wait 4
  rest
  wait 2
  note G4
  wait 8
  rest
  end
```

Validate, assemble and play:

```sh
./build/ymas --check my-song.ymas
./build/ymas my-song.ymas -o my-song.bym
./build/bymplay my-song.bym
```

Remember the time semantics: `note` and `rest` cost **0 ticks**; all advancement
is explicit with `wait N` (1–126). The complete contract is in
[`FORMAT.md`](FORMAT.md).

---

## 5. Debugging with `bymdump` and round-trip

`bymdump` reconstructs a readable `.ymas` from the bytecode. It is the most
direct way to see what the compiler actually emitted:

```sh
./build/bymdump my-song.bym | less

# Save and reassemble
./build/bymdump my-song.bym -o /tmp/back.ymas
./build/ymas /tmp/back.ymas -o /tmp/back.bym
cmp my-song.bym /tmp/back.bym && echo "identical round-trip"
```

The `.bym → .ymas → .bym` round-trip is byte-identical for every example in the
repository and is covered by an automated test (`go test ./...`).

`bymdump` also accepts `--check` to validate the header and the stream without
generating text.

---

## 6. Tests and local CI

```sh
./scripts/test.sh       # build + go test + ctest + validate examples
./scripts/ci.sh         # build with -Werror, -race and ASan/UBSan
./scripts/fuzz.sh       # fuzz the .ymgl/.ymas parsers and the .bym loader
./scripts/sanitize.sh   # standalone AddressSanitizer + UBSan
./scripts/package.sh    # generate the SDK package in dist/

# Individual shortcuts
ctest --test-dir build --output-on-failure
(cd compiler && go test ./...)
./build/bymplay --tone -o /tmp/tone.wav --seconds 1
```

The `tests/golden` goldens cover the whole chain: Go compares the
`.ymgl → .ymas → .bym` bytes and `bym_golden_test` compares the FNV-1a hash of
the rendered PCM. After an intentional format or audio change, regenerate them
with `./scripts/update-goldens.sh` and review the diff.

---

## 7. Common problems

| Symptom | Cause / solution |
|---|---|
| `bymplay` says it was built without ALSA | install `libasound2-dev` and rebuild; or use `--wav` |
| `--loop with --wav requires --seconds N` | offline loop needs an explicit duration |
| WAV of a file with a loop ends early | default behavior: one pass; use `--seconds … --loop` |
| `note` is silent | check `ch` and `ins` before the note and the `tl` of the carrier operators |
| `E_PRESET` while assembling | all carrier operators have `TL 127` (total silence) |
| `E_ENTRY` / `E_LOOP_POINT` | the offsets must point to the start of an instruction |

---

## 8. Next steps

- [`FORMAT.md`](FORMAT.md): specification of `.ymgl`, `.ymas` and `.bym`
- [`NOTES.md`](NOTES.md): note table and F-Numbers
- [`AUDIO.md`](AUDIO.md): emulator, resampling and CPU budget
- [`../examples/`](../examples): complete songs and a hand-written `.ymas`
