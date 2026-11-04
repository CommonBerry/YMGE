#!/bin/sh
# Local CI: configure, build, test. Keeps the same commands as the future
# GitHub Actions workflow.
#
# Environment:
#   BUILD_DIR          main build directory (default: <repo>/build)
#   BUILD_TYPE         CMake build type (default: Release)
#   CI_SKIP_SANITIZE   set to 1 to skip the ASan/UBSan pass
#   CI_SKIP_RACE       set to 1 to skip `go test -race`

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
BUILD_TYPE=${BUILD_TYPE:-Release}

cd "$ROOT"

if [ -d compiler ]; then
  (cd compiler && go build ./... && go vet ./...)

  if [ "${CI_SKIP_RACE:-0}" = "1" ]; then
    (cd compiler && go test ./...)
  else
    (cd compiler && go test -race ./...)
  fi
fi

cmake -S "$ROOT" -B "$BUILD_DIR" -G Ninja \
      -DCMAKE_BUILD_TYPE="$BUILD_TYPE" \
      -DYMGE_BUILD_TESTS=ON \
      -DYMGE_WARNINGS_AS_ERRORS=ON

cmake --build "$BUILD_DIR" -j

ctest --test-dir "$BUILD_DIR" --output-on-failure

"$BUILD_DIR/bymplay" --tone -o "$BUILD_DIR/ci_tone.wav" --seconds 1

if [ "${CI_SKIP_SANITIZE:-0}" != "1" ]; then
  BUILD_DIR="$ROOT/build-sanitize" "$ROOT/scripts/sanitize.sh"
fi
