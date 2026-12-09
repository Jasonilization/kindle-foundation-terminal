#!/bin/sh
# Builds the two device binaries.
#
#   tools/build.sh
#
# Both are static ARMv7, so there is nothing to install on the Kindle and
# nothing to link at launch. If a Go toolchain is missing, the script says so
# instead of building a host binary into the ARM directory.
set -eu

cd "$(dirname "$0")/.."
ROOT=$(pwd)
PKG="$ROOT/kindle/extensions/scp_archive"
BIN="$PKG/bin"

if ! command -v go >/dev/null 2>&1; then
    echo "go is not on PATH. Install Go 1.22+ and run this again." >&2
    exit 1
fi

echo "go $(go version | awk '{print $3}')"
mkdir -p "$BIN"

echo "building scp-archive"
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' \
    -o "$BIN/scp-archive" ./cmd/terminal

echo "building index-epub"
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' \
    -o "$BIN/index-epub" ./cmd/index-epub

chmod 777 "$BIN/scp-archive" "$BIN/index-epub" 2>/dev/null || \
chmod +x "$BIN/scp-archive" "$BIN/index-epub"

file "$BIN/scp-archive" "$BIN/index-epub"
echo "built into $BIN"