#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="1.0.0"
mkdir -p build cmd/installer/payload

go test ./internal/core ./internal/webui

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w -H windowsgui' \
  -o build/HookReminder.exe ./cmd/hookreminder

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w -H windowsgui' \
  -o build/Uninstall.exe ./cmd/uninstaller

cp build/HookReminder.exe cmd/installer/payload/HookReminder.exe
cp build/Uninstall.exe cmd/installer/payload/Uninstall.exe

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w -H windowsgui' \
  -o "build/Hook-Reminder-Setup-${VERSION}.exe" ./cmd/installer

cp build/HookReminder.exe "build/Hook-Reminder-Portable-${VERSION}.exe"
(cd build && sha256sum *.exe > SHA256SUMS.txt)

echo "Build complete: $ROOT/build"
