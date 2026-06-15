#!/bin/bash
# Build script for IP Report - Linux/macOS
# Requires Go 1.21+, run from project root

set -e

echo "========================================"
echo "  IP Report - Multi-platform Build"
echo "========================================"

# Ensure deps
go mod tidy

build() {
    local os=$1 arch=$2 suffix=$3 ldflags="-s -w"
    if [ "$os" = "windows" ]; then
        ldflags="$ldflags -H=windowsgui"
    fi
    echo "[$os/$arch] Building..."
    GOOS=$os GOARCH=$arch go build -ldflags="$ldflags" -o "build/ipreport${suffix}" .
    echo "        Done: build/ipreport${suffix}"
}

mkdir -p build

build windows amd64 .exe
build windows 386 -32.exe
build darwin amd64 -darwin-amd64
build darwin arm64 -darwin-arm64
build linux amd64 -linux-amd64
build linux arm64 -linux-arm64

echo ""
echo "========================================"
echo "  Build complete!"
echo "  Output: build/"
echo "========================================"
ls -1 build/
