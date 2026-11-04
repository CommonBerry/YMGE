#!/bin/sh
# Run the full local test suite: build, Go tests, C++ tests and example checks.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}

"$ROOT/scripts/build.sh"

printf '==> Go tests\n'
(
  cd "$ROOT/compiler"
  go test ./...
)

printf '==> C++ tests\n'
ctest --test-dir "$BUILD_DIR" --output-on-failure

printf '==> Validate examples\n'
for file in "$ROOT"/examples/*.ymgl; do
  "$BUILD_DIR/ymglc" --check "$file"
  printf '  ok %s\n' "$(basename "$file")"
done

for file in "$ROOT"/examples/*.ymas; do
  "$BUILD_DIR/ymas" --check "$file"
  printf '  ok %s\n' "$(basename "$file")"
done

printf '\nAll checks passed.\n'
