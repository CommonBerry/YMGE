#!/bin/sh
# Build the Studio preview engine: libbym + ymfm -> WebAssembly (Emscripten).
# Requires emsdk (https://emscripten.org) installed at $EMSDK (default
# ~/tools/emsdk). Outputs: engine.js for the Node parity test and a bundled
# preview-worklet.js (engine + processor, with WASM embedded) for the browser.
# Both Vite dev and the Go embed serve the same generated files.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
EMSDK=${EMSDK:-"$HOME/tools/emsdk"}
OUT_DIR="$ROOT/studio/web/public/wasm"

# shellcheck disable=SC1091
. "$EMSDK/emsdk_env.sh"

mkdir -p "$OUT_DIR"

VERSION=$(cat "$ROOT/compiler/internal/version/VERSION" | tr -d '[:space:]')

printf '==> em++ libbym + ymfm -> %s/engine.js\n' "$OUT_DIR"
em++ -std=c++20 -O3 \
  -include cstdlib \
  -include cstring \
  -DYMGE_VERSION="\"$VERSION\"" \
  -I"$ROOT/include" \
  -I"$ROOT/third_party/ymfm/src" \
  "$ROOT/src/chip.cpp" \
  "$ROOT/src/engine.cpp" \
  "$ROOT/src/format.cpp" \
  "$ROOT/src/version.cpp" \
  "$ROOT/src/vm.cpp" \
  "$ROOT"/third_party/ymfm/src/*.cpp \
  "$ROOT/studio/wasm/engine_wasm.cpp" \
  -o "$OUT_DIR/engine.js" \
  -sSINGLE_FILE=1 \
  -sMODULARIZE=1 \
  -sEXPORT_NAME=BYMModule \
  -sENVIRONMENT=web,worker,node \
  -sALLOW_MEMORY_GROWTH=1 \
  -sEXPORTED_FUNCTIONS='["_song_create","_song_destroy","_song_render","_song_reset","_song_set_loop","_song_finished","_song_tick_rate","_song_loop_flag","_song_seek_seconds","_malloc","_free"]' \
  -sEXPORTED_RUNTIME_METHODS='["HEAP16","HEAPU8"]'

# Worklets cannot import other scripts. Keep the Emscripten factory and the
# processor in one module scope; SINGLE_FILE already embeds the WASM bytes.
{
  cat "$OUT_DIR/engine.js"
  printf '\n'
  cat "$ROOT/studio/wasm/preview-worklet.js"
} > "$OUT_DIR/preview-worklet.js"

printf 'done: %s (%s), preview-worklet.js (%s)\n' \
  "$OUT_DIR/engine.js" "$(du -h "$OUT_DIR/engine.js" | cut -f1)" \
  "$(du -h "$OUT_DIR/preview-worklet.js" | cut -f1)"
