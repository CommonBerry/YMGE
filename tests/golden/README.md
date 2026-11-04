# Golden files

This directory pins the end-to-end behaviour of the toolchain and the runtime.

- `*.bym` are produced by the real `ymglc`/`ymas` chain from
  `examples/*.ymgl`. `compiler/internal/ymgl/golden_test.go` (`TestGoldenChain`)
  recompiles each example and requires a byte-identical result.
- `pcm.txt` stores the FNV-1a hash of the first 3 s of stereo PCM rendered at
  48 kHz by `tests/cpp/golden_audio_test.cpp` (`bym_golden_test`).

Regenerate both sides after an intentional format/audio change:

```sh
./scripts/update-goldens.sh
```

Review the diff before committing. The Go and C++ tests fail on any drift.

## Licensing

`the-xenons-ruins.bym` is derived from The Xenon's Ruins and is covered by
[`LICENSE-THE-XENONS-RUINS.md`](../../LICENSE-THE-XENONS-RUINS.md) (Source
Available, YMGE-only), not by the MIT license that covers the rest of the
project.
