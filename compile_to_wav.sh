#!/bin/sh

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
OUT_DIR="$ROOT/sandbox/out"
BUILD_DIR="$ROOT/sandbox/build"

if [ "$#" -gt 1 ]; then
  printf 'Usage: %s [FILE.ymgl]\n' "$0" >&2
  exit 1
fi

if [ "$#" -eq 1 ]; then
  INPUT=$1
else
  printf 'Arquivo .ymgl: '
  IFS= read -r INPUT
fi

case "$INPUT" in
  /*) SOURCE=$INPUT ;;
  *) SOURCE="$PWD/$INPUT" ;;
esac

if [ ! -f "$SOURCE" ]; then
  printf 'Arquivo não encontrado: %s\n' "$SOURCE" >&2
  exit 2
fi

case "$SOURCE" in
  *.ymgl) ;;
  *) printf 'A entrada precisa ter extensão .ymgl: %s\n' "$SOURCE" >&2; exit 2 ;;
esac

mkdir -p "$OUT_DIR"
NAME=$(basename "$SOURCE" .ymgl)
YMAS="$OUT_DIR/$NAME.ymas"
BYM="$OUT_DIR/$NAME.bym"
WAV="$OUT_DIR/$NAME.wav"

"$BUILD_DIR/ymglc" "$SOURCE" --dump > "$YMAS"
"$BUILD_DIR/ymglc" --bym "$SOURCE" -o "$BYM"
"$BUILD_DIR/bymbench" --seconds 60 --repeat 1 --wav "$WAV" "$BYM"

printf '\nGerados:\n%s\n%s\n%s\n' "$YMAS" "$BYM" "$WAV"
