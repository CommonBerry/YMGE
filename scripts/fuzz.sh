#!/bin/sh
# Continuous fuzzing for the three text/binary front ends plus the C++ loader.
#
# Environment:
#   FUZZTIME   per-target duration for Go fuzzing (default: 10s)
#   BUILD_DIR  CMake build directory (default: <repo>/build)

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
FUZZTIME=${FUZZTIME:-10s}

if [ ! -x "$BUILD_DIR/bym_fuzz_test" ]; then
  "$ROOT/scripts/build.sh"
fi

printf '==> Go fuzz: bym.Decode (%s)\n' "$FUZZTIME"
(cd "$ROOT/compiler" && go test ./internal/bym -run '^$' -fuzz=FuzzDecode -fuzztime="$FUZZTIME")

printf '==> Go fuzz: ymas.Parse/Assemble (%s)\n' "$FUZZTIME"
(cd "$ROOT/compiler" && go test ./internal/ymas -run '^$' -fuzz=FuzzParseAssemble -fuzztime="$FUZZTIME")

printf '==> Go fuzz: ymgl.Compile (%s)\n' "$FUZZTIME"
(cd "$ROOT/compiler" && go test ./internal/ymgl -run '^$' -fuzz=FuzzCompile -fuzztime="$FUZZTIME")

printf '==> C++ deterministic loader fuzz\n'
"$BUILD_DIR/bym_fuzz_test"

printf '\nFuzzing finished.\n'
