#!/bin/sh
# Build a relocatable SDK archive for the current platform (TODO T9.2).
#
# Layout inside ymge-<version>-<os>-<arch>/:
#   bin/            ymglc, ymas, bymdump, bymplay, bymbench
#   lib/            libbym.a, libymfm.a
#   include/bym/    public headers
#   examples/       official .ymgl/.ymas songs
#   docs/           FORMAT, NOTES, AUDIO, QUICKSTART, VERSIONING, RELEASE...
#   README.md, CHANGELOG.md, VERSION
#
# The Go tools are cross-compilable with GOOS/GOARCH. The C++ runtime must be
# built on the target platform (or with a matching cross toolchain); run this
# script on each platform to produce its archive.
#
# Environment:
#   BUILD_DIR    CMake build directory (default: <repo>/build-release)
#   BUILD_TYPE   CMake build type (default: Release)
#   DIST_DIR     output directory (default: <repo>/dist)

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=${BUILD_DIR:-"$ROOT/build-release"}
BUILD_TYPE=${BUILD_TYPE:-Release}
DIST_DIR=${DIST_DIR:-"$ROOT/dist"}
VERSION=$(tr -d '[:space:]' < "$ROOT/compiler/internal/version/VERSION")

OS=$(uname -s)
case "$OS" in
  Linux*) OS=linux ;;
  Darwin*) OS=macos ;;
  MINGW*|MSYS*|CYGWIN*) OS=windows ;;
  *) OS=$(printf '%s' "$OS" | tr '[:upper:]' '[:lower:]') ;;
esac

ARCH=$(uname -m)
case "$ARCH" in
  x86_64|amd64) ARCH=x86_64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  i386|i686) ARCH=x86 ;;
esac

NAME="ymge-$VERSION-$OS-$ARCH"
STAGE="$DIST_DIR/$NAME"
ARCHIVE="$DIST_DIR/$NAME.tar.gz"

printf '==> Building YMGE %s for %s/%s\n' "$VERSION" "$OS" "$ARCH"
BUILD_DIR="$BUILD_DIR" BUILD_TYPE="$BUILD_TYPE" "$ROOT/scripts/build.sh"

rm -rf "$STAGE"
mkdir -p "$STAGE/bin" "$STAGE/lib" "$STAGE/include" "$STAGE/examples" \
         "$STAGE/docs"

printf '==> Staging C++ runtime and tools\n'
cmake --install "$BUILD_DIR" --prefix "$STAGE" >/dev/null

printf '==> Staging Go tools\n'
for tool in ymglc ymas bymdump; do
  if [ -x "$BUILD_DIR/$tool" ]; then
    cp "$BUILD_DIR/$tool" "$STAGE/bin/$tool"
  elif [ -x "$BUILD_DIR/$tool.exe" ]; then
    cp "$BUILD_DIR/$tool.exe" "$STAGE/bin/$tool.exe"
  else
    printf 'package.sh: missing %s in %s\n' "$tool" "$BUILD_DIR" >&2
    exit 1
  fi
done

printf '==> Staging examples and documentation\n'
cp "$ROOT"/examples/*.ymgl "$ROOT"/examples/*.ymas "$STAGE/examples/"
cp "$ROOT"/docs/*.md "$STAGE/docs/"
cp "$ROOT/README.md" "$ROOT/CHANGELOG.md" "$STAGE/"
cp "$ROOT/compiler/internal/version/VERSION" "$STAGE/VERSION"
if [ -f "$ROOT/LICENSE" ]; then
  cp "$ROOT/LICENSE" "$STAGE/"
fi
if [ -f "$ROOT/LICENSE-THE-XENONS-RUINS.md" ]; then
  cp "$ROOT/LICENSE-THE-XENONS-RUINS.md" "$STAGE/"
fi
cp "$ROOT/third_party/ymfm/LICENSE" "$STAGE/LICENSE-ymfm.txt"

printf '%s\n' "$VERSION" > "$STAGE/VERSION"

printf '==> Creating %s\n' "$ARCHIVE"
rm -f "$ARCHIVE"
( cd "$DIST_DIR" && cmake -E tar czf "$ARCHIVE" "$NAME" )

printf '\nSDK ready: %s\n' "$ARCHIVE"
printf '  stage: %s\n' "$STAGE"
printf '  contents: bin/ lib/ include/ examples/ docs/\n'
