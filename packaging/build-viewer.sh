#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
dest="$PWD/.build/lens"
mkdir -p "$dest"
cp packaging/*.go packaging/profiles.html Sources/CodexAccountSwitcher/Resources/dashboard.html Sources/CodexAccountSwitcher/Resources/languages.txt "$dest"
cd "$dest"
export CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o test-viewer viewer.go profiles.go console_unix.go
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o CodexUsageLens.exe viewer.go profiles.go console_windows.go
for arch in amd64 arm64; do
 GOOS=linux GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "lens-$arch" viewer.go profiles.go console_unix.go
done
