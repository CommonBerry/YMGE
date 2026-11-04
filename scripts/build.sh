#!/bin/sh
# Configure and build the Go compiler tools and the C++ runtime/tools.
#
# Environment:
#   BUILD_DIR   output directory (default: <repo>/build)
#   BUILD_TYPE  CMake build type (default: Release)

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
BUILD_TYPE=${BUILD_TYPE:-Release}

if ! command -v go >/dev/null 2>&1; then
  printf 'build.sh: go not found in PATH\n' >&2
  exit 1
fi

mkdir -p "$BUILD_DIR"

printf '==> Go tools -> %s\n' "$BUILD_DIR"
(
  cd "$ROOT/compiler"
  go build -o "$BUILD_DIR/ymglc" ./cmd/ymglc
  go build -o "$BUILD_DIR/ymas" ./cmd/ymas
  go build -o "$BUILD_DIR/bymdump" ./cmd/bymdump
)

printf '==> C++ runtime and tools\n'
cmake -S "$ROOT" -B "$BUILD_DIR" \
      -DCMAKE_BUILD_TYPE="$BUILD_TYPE" \
      -DYMGE_BUILD_TESTS=ON
cmake --build "$BUILD_DIR" -j

printf '\nBinaries in %s:\n' "$BUILD_DIR"
printf '  ymglc ymas bymdump bymplay bymbench\n'
