#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
src=${1:-".build/universal-apple-macosx/release/Codex Account Switcher.app"}
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
mkdir -p "$dir/disk" .build/lens
app="$dir/disk/Codex Usage Lens.app"
cp -RX "$src" "$app"
plist="$app/Contents/Info.plist"
plutil -replace CFBundleVersion -string "2.0.0" "$plist"
plutil -replace CFBundleShortVersionString -string "2.0.0" "$plist"
plutil -replace CFBundleName -string "Codex Usage Lens" "$plist"
plutil -replace CFBundleDisplayName -string "Codex Usage Lens" "$plist"
plutil -replace SUEnableAutomaticChecks -bool false "$plist"
lipo "$app/Contents/MacOS/CodexAccountSwitcher" -verify_arch arm64 x86_64
codesign --force --deep --sign - "$app"
codesign --verify --deep --strict "$app"
ln -s /Applications "$dir/disk/Applications"
out=".build/lens/Codex-Usage-Lens-macOS-universal.dmg"
hdiutil create -ov -format UDZO -fs HFS+ -volname 'Codex Usage Lens' -srcfolder "$dir/disk" "$out"
hdiutil verify "$out"
