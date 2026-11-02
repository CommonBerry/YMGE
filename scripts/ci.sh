#!/bin/sh
# Local CI: configure, build, test. Keeps the same commands as the future
# GitHub Actions workflow.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
BUILD_TYPE=${BUILD_TYPE:-Release}

cd "$ROOT"

if [ -d compiler ]; then
  (cd compiler && go build ./... && go vet ./... && go test ./...)
fi

cmake -S "$ROOT" -B "$BUILD_DIR" -G Ninja \
      -DCMAKE_BUILD_TYPE="$BUILD_TYPE" \
      -DYMGE_BUILD_TESTS=ON \
      -DYMGE_WARNINGS_AS_ERRORS=ON

cmake --build "$BUILD_DIR" -j

ctest --test-dir "$BUILD_DIR" --output-on-failure

"$BUILD_DIR/bymplay" --tone -o "$BUILD_DIR/ci_tone.wav" --seconds 1
