#!/bin/sh
# Compatibility wrapper around scripts/render.sh.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

if [ "$#" -eq 0 ]; then
  printf 'Arquivo .ymgl/.ymas/.bym: '
  IFS= read -r INPUT
  exec "$ROOT/scripts/render.sh" "$INPUT"
fi

exec "$ROOT/scripts/render.sh" "$@"
