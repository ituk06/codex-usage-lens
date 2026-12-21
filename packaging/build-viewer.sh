#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
dest="$PWD/.build/lens"
mkdir -p "$dest"
cp packaging/*.go packaging/desktop.pub packaging/go.mod packaging/go.sum packaging/tray.png windows/CodexAccountSwitcher/app.ico packaging/profiles.html Sources/CodexAccountSwitcher/Resources/dashboard.html Sources/CodexAccountSwitcher/Resources/languages.txt "$dest"
cd "$dest"
export CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o test-viewer viewer.go updates.go profiles.go background.go tray_darwin.go console_unix.go
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o CodexUsageLens.exe viewer.go updates.go profiles.go background.go tray.go console_windows.go
for arch in amd64 arm64; do
 GOOS=linux GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "lens-$arch" viewer.go updates.go profiles.go background.go tray.go console_unix.go
done
