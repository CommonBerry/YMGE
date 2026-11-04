#!/bin/sh
# Build and test with AddressSanitizer + UndefinedBehaviorSanitizer (T8.3).
#
# Environment:
#   BUILD_DIR   output directory (default: <repo>/build-sanitize)

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build-sanitize"}

cmake -S "$ROOT" -B "$BUILD_DIR" -G Ninja \
      -DCMAKE_BUILD_TYPE=Debug \
      -DYMGE_BUILD_TESTS=ON \
      -DYMGE_ENABLE_SANITIZERS=ON

cmake --build "$BUILD_DIR" -j

ASAN_OPTIONS=detect_leaks=1:abort_on_error=1 \
UBSAN_OPTIONS=print_stacktrace=1:halt_on_error=1 \
  ctest --test-dir "$BUILD_DIR" --output-on-failure

printf '\nSanitizer build is clean.\n'
