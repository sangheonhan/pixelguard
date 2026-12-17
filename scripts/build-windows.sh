#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

mkdir -p dist
"${WINDRES:-windres}" -i assets/PixelGuard.rc -O coff -o dist/PixelGuard.o
CGO_ENABLED=1 GOOS=windows go build -trimpath \
    -ldflags="-H=windowsgui -s -w -linkmode=external -extldflags=dist/PixelGuard.o" \
    -o dist/pixelguard.exe .
