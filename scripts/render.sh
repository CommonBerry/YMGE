#!/bin/sh
# Compile a .ymgl/.ymas (or use a .bym directly) and render it to WAV.
#
# Usage: scripts/render.sh [options] INPUT
#   -o, --output FILE   WAV path (default: sandbox/out/<name>.wav)
#       --rate N        output sample rate (default: 48000)
#       --seconds N     render exactly N seconds
#       --repeat N      render N full passes
#       --loop          honour looping (requires --seconds)
#       --no-loop       play once, ignoring the file loop flag (default)
#
# Anything after the input is forwarded to bymplay.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build"}
OUT_DIR=${OUT_DIR:-"$ROOT/sandbox/out"}

usage() {
  printf 'Usage: %s [-o FILE] [--rate N] [--seconds N] [--repeat N] [--loop|--no-loop] INPUT\n' "$0" >&2
  exit "${1:-1}"
}

OUTPUT=
ARGS=
INPUT=
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o|--output)
      [ "$#" -ge 2 ] || usage
      OUTPUT=$2
      shift 2
      ;;
    -h|--help)
      usage 0
      ;;
    --rate|--seconds|--repeat)
      [ "$#" -ge 2 ] || usage
      ARGS="$ARGS $1 $2"
      shift 2
      ;;
    --loop|--no-loop|--tail)
      if [ "$1" = "--tail" ]; then
        [ "$#" -ge 2 ] || usage
        ARGS="$ARGS $1 $2"
        shift 2
      else
        ARGS="$ARGS $1"
        shift
      fi
      ;;
    -*)
      printf 'render.sh: unknown option %s\n' "$1" >&2
      usage
      ;;
    *)
      [ -z "$INPUT" ] || { printf 'render.sh: extra argument %s\n' "$1" >&2; usage; }
      INPUT=$1
      shift
      ;;
  esac
done

[ -n "$INPUT" ] || usage
[ -f "$INPUT" ] || { printf 'render.sh: no such file: %s\n' "$INPUT" >&2; exit 2; }

if [ ! -x "$BUILD_DIR/ymglc" ] || [ ! -x "$BUILD_DIR/ymas" ] || \
   [ ! -x "$BUILD_DIR/bymplay" ]; then
  printf '==> Building tools first\n'
  "$ROOT/scripts/build.sh"
fi

mkdir -p "$OUT_DIR"
NAME=$(basename "$INPUT")
NAME=${NAME%.*}
BYM=

case "$INPUT" in
  *.ymgl)
    BYM="$OUT_DIR/$NAME.bym"
    "$BUILD_DIR/ymglc" --bym "$INPUT" -o "$BYM"
    ;;
  *.ymas)
    BYM="$OUT_DIR/$NAME.bym"
    "$BUILD_DIR/ymas" "$INPUT" -o "$BYM"
    ;;
  *.bym)
    BYM=$INPUT
    ;;
  *)
    printf 'render.sh: expected .ymgl, .ymas or .bym: %s\n' "$INPUT" >&2
    exit 2
    ;;
esac

[ -n "$OUTPUT" ] || OUTPUT="$OUT_DIR/$NAME.wav"

# Whole-song renders should stop at the end even when the file loops.
case " $ARGS " in
  *" --loop "*) ;;
  *) ARGS="$ARGS --no-loop" ;;
esac

printf '==> Rendering %s\n' "$OUTPUT"
# shellcheck disable=SC2086
"$BUILD_DIR/bymplay" --wav "$OUTPUT" $ARGS "$BYM"

printf '\nBYM: %s\nWAV: %s\n' "$BYM" "$OUTPUT"
