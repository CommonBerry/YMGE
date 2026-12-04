# Release checklist

Use this guide to publish a YMGE version. It assumes a clean tree and a
configured Git identity.

## 1. Prerequisites

- [ ] `compiler/internal/version/VERSION` contains the target version (`X.Y.Z`).
- [ ] `CHANGELOG.md` has the `[X.Y.Z]` section with date and changes.
- [ ] `docs/VERSIONING.md` was reviewed if the format changed.
- [x] `LICENSE` (MIT), `LICENSE-THE-XENONS-RUINS.md` (Source Available) and
      `third_party/ymfm/LICENSE` (BSD-3-Clause) exist and are referenced in the
      README.
- [ ] `git status` is clean.

## 2. Quality

```sh
# Go + CTest + examples
./scripts/test.sh

# Warnings-as-errors, go test -race and ASan/UBSan
./scripts/ci.sh

# Short fuzz (increase FUZZTIME for a long sweep)
FUZZTIME=30s ./scripts/fuzz.sh
```

- [ ] `go vet` and `gofmt -l .` clean.
- [ ] CTest 100% (10 tests in v0.1.0).
- [ ] Sanitizers without errors or leaks.
- [ ] Fuzzing without crashes and without new findings.
- [ ] Goldens unchanged (or diff reviewed and intentional).

## 3. Compatibility and audio

```sh
# Byte-identical round-trip
(cd compiler && go test ./... -run 'RoundTrip|Golden')

# Rate and buffer matrix, 30 s loop and zero-alloc
ctest --test-dir build -R 'bym_audio|bym_alloc|bym_golden' --output-on-failure

# Final benchmark (record in docs/AUDIO.md if it changes)
./build/bymbench --rate 48000 --seconds 60 --repeat 5 \
  tests/golden/the-xenons-ruins.bym
```

- [ ] `.bym → .ymas → .bym` byte-identical for every example.
- [ ] The loader rejects invalid versions, offsets and opcodes.
- [ ] 30 s loop without drift; 20 s loop with zero allocations.
- [ ] CPU ≤ 5 % of one core per instance at 48 kHz.

## 4. SDK package

```sh
./scripts/package.sh
```

- [ ] `dist/ymge-X.Y.Z-<os>-<arch>.tar.gz` created.
- [ ] The package contains `bin/`, `lib/libbym.a`, `lib/libymfm.a`,
      `include/bym/`, `examples/`, `docs/`, `README.md`, `CHANGELOG.md`,
      `VERSION`, `LICENSE`, `LICENSE-THE-XENONS-RUINS.md` and
      `LICENSE-ymfm.txt`.
- [ ] `bin/ymglc --version`, `bin/ymas --version` and `bin/bymdump --version`
      print `X.Y.Z`.
- [ ] An external program compiles and links using only the package:

```sh
STAGE=dist/ymge-X.Y.Z-<os>-<arch>
cat > /tmp/sdk_smoke.cpp <<'EOF'
#include <cstdint>
#include <cstdio>
#include "bym/engine.hpp"
#include "bym/version.hpp"

int main ()
{
  std::printf ("libbym %s\n", bym::version ());
  return 0;
}
EOF
c++ -std=c++20 -I"$STAGE/include" /tmp/sdk_smoke.cpp \
    -L"$STAGE/lib" -lbym -lymfm -o /tmp/sdk_smoke
/tmp/sdk_smoke
```

- [ ] The smoke test prints the correct version.
- [ ] `bymplay --wav` from the package generates a valid WAV from an example.

## 4b. Desktop package (Tauri)

Install the [Tauri prerequisites](https://v2.tauri.app/start/prerequisites/),
including Rust/Cargo and the platform webview development packages. On
Debian/Ubuntu:

```sh
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev \
  libayatana-appindicator3-dev librsvg2-dev
./scripts/desktop.sh --build
```

The preparation step invokes `scripts/studio.sh --no-run`, then copies
`build/studio` and `build/bymplay` to target-triple-suffixed Tauri sidecars.
Bundles are written under `studio/desktop/src-tauri/target/release/bundle/`.
Projects are stored in the OS application-data directory, not in the bundle.

- [ ] Launch the app without a separately running Studio server.
- [ ] Compile, preview and export the current buffer; verify WAV rendering.
- [ ] Save/reopen a project in the per-user data directory.
- [ ] Open all bundled official examples.
- [ ] Close the app and verify that no `studio` sidecar remains running.
- [ ] Run `cargo fmt --check` and `cargo check` in `studio/desktop/src-tauri`.

## 5. Platform matrix

The C++ runtime is native; run the checklist on each platform (or use a matching
cross toolchain). The Go binaries can be cross-compiled with `GOOS`/`GOARCH`.

| Platform | Architecture | How to generate |
|---|---|---|
| Linux | x86_64, arm64 | `./scripts/package.sh` |
| macOS | arm64, x86_64 | `./scripts/package.sh` |
| Windows | x86_64 | `./scripts/package.sh` in MSYS2/MinGW |

- [ ] Linux x86_64
- [ ] Linux arm64 (if hardware/CI is available)
- [ ] macOS arm64 (if hardware/CI is available)
- [ ] Windows x86_64 (if hardware/CI is available)

## 6. Tag and publication

```sh
git add -A
git commit -m "release: vX.Y.Z"
git tag -a vX.Y.Z -m "YMGE vX.Y.Z"
git show vX.Y.Z --stat
```

- [ ] Release commit created.
- [ ] Annotated tag `vX.Y.Z` points to that commit.
- [ ] `dist/*.tar.gz` attached to the release (if there is a remote).
- [ ] `git push origin master --tags` (when there is a remote).
- [ ] Announcement with a link to `QUICKSTART` and `CHANGELOG`.
