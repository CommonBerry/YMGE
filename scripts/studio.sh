#!/bin/sh
# Build and run YMGE Studio: C++ tools (bymbench), Vue frontend, Go server.
#
# Usage:
#   scripts/studio.sh [--no-run] [--skip-web] [--skip-cpp]
#
# Environment:
#   ADDR        listen address (default: 127.0.0.1:8080)
#   BUILD_DIR   C++/Go output directory (default: <repo>/build)
#
# Dev workflow: run this once with --no-run, then use two terminals:
#   build/studio                                   # API on :8080
#   cd studio/web && npm run dev                   # Vite on :5173 (proxies /api)

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
ADDR=${ADDR:-127.0.0.1:8080}

RUN=1
WEB=1
CPP=1
for arg in "$@"; do
  case "$arg" in
    --no-run) RUN=0 ;;
    --skip-web) WEB=0 ;;
    --skip-cpp) CPP=0 ;;
    *) printf 'studio.sh: unknown option %s\n' "$arg" >&2; exit 1 ;;
  esac
done

# Go and Node may be provided by mise instead of the system PATH.
if ! command -v go >/dev/null 2>&1 && command -v mise >/dev/null 2>&1; then
  # bash-flavoured exports are also valid POSIX sh syntax here.
  eval "$(mise env -s bash)"
fi

mkdir -p "$BUILD_DIR"

if [ "$CPP" = 1 ] && [ ! -x "$BUILD_DIR/bymplay" ]; then
  printf '==> C++ tools (bymplay missing, full build)\n'
  "$ROOT/scripts/build.sh"
fi

# WASM preview engine (S3): built when emsdk is present, skipped otherwise
# (the UI then falls back to the whole-song WAV preview).
if [ "$WEB" = 1 ]; then
  if [ -f "$HOME/tools/emsdk/emsdk_env.sh" ] || [ -n "${EMSDK:-}" ]; then
    "$ROOT/studio/wasm/build.sh"
  else
    printf '==> emsdk not found: skipping WASM build (WAV preview only)\n'
  fi
fi

if [ "$WEB" = 1 ]; then
  printf '==> Frontend (studio/web)\n'
  (
    cd "$ROOT/studio/web"
    if [ ! -d node_modules ]; then
      npm install --no-audit --no-fund
    fi
    npm run build
  )
  EMBED_DIR="$ROOT/compiler/cmd/studio/web/dist"
  rm -rf "$EMBED_DIR"
  mkdir -p "$EMBED_DIR"
  cp -r "$ROOT/studio/web/dist/." "$EMBED_DIR/"
  touch "$EMBED_DIR/.keep"
fi

printf '==> Go server -> %s/studio\n' "$BUILD_DIR"
(
  cd "$ROOT/compiler"
  go build -o "$BUILD_DIR/studio" ./cmd/studio
)

printf '\nStudio server: %s/studio\n' "$BUILD_DIR/studio"
if [ "$RUN" = 1 ]; then
  printf 'Opening http://%s (Ctrl+C stops)\n' "$ADDR"
  exec "$BUILD_DIR/studio" -addr "$ADDR" -bymplay "$BUILD_DIR/bymplay" -projects "$ROOT/studio/projects" -examples "$ROOT/examples"
fi
