#!/bin/sh
# Build and launch the Tauri desktop Studio, or produce native bundles.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
MODE=dev
if [ "${1:-}" = "--build" ]; then
  MODE=build
elif [ $# -ne 0 ]; then
  printf 'usage: %s [--build]\n' "$0" >&2
  exit 2
fi

if ! command -v npm >/dev/null 2>&1 && command -v mise >/dev/null 2>&1; then
  eval "$(mise env -s bash)"
fi
if [ ! -d "$ROOT/studio/desktop/node_modules" ]; then
  npm --prefix "$ROOT/studio/desktop" install --no-audit --no-fund
fi
exec npm --prefix "$ROOT/studio/desktop" run "$MODE"
