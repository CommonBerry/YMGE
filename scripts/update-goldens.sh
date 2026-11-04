#!/bin/sh
# Regenerate the end-to-end goldens in tests/golden (TODO T8.1).
#
# The .bym files are produced by the real ymglc/ymas chain; the PCM hashes in
# tests/golden/pcm.txt are produced by the runtime through bym_golden_test.
#
# Only run this after an intentional format, compiler or audio change, and
# review the resulting diff.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
GOLDEN_DIR="$ROOT/tests/golden"

"$ROOT/scripts/build.sh"

mkdir -p "$GOLDEN_DIR"
rm -f "$GOLDEN_DIR"/*.bym

printf '==> Compiling examples into %s\n' "$GOLDEN_DIR"
for file in "$ROOT"/examples/*.ymgl; do
  name=$(basename "$file" .ymgl)
  "$BUILD_DIR/ymglc" --bym "$file" -o "$GOLDEN_DIR/$name.bym"
  printf '  %s.bym\n' "$name"
done

printf '==> Rendering PCM hashes\n'
"$BUILD_DIR/bym_golden_test" --update "$GOLDEN_DIR"

printf '\nGoldens updated. Review with:\n  git diff -- tests/golden\n'
