#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
for arch in amd64 arm64; do
 root=".build/lens/pkg-$arch"
 mkdir -p "$root/DEBIAN" "$root/usr/bin" "$root/usr/share/applications" "$root/usr/share/icons/hicolor/scalable/apps" "$root/usr/share/doc/codex-usage-lens"
 install -m755 ".build/lens/lens-$arch" "$root/usr/bin/codex-usage-lens"
 cp docs/lens.svg "$root/usr/share/icons/hicolor/scalable/apps/codex-usage-lens.svg"
 cp LICENSE "$root/usr/share/doc/codex-usage-lens/copyright"
 cp packaging/THIRD-PARTY.txt "$root/usr/share/doc/codex-usage-lens/"
 cat > "$root/DEBIAN/control" <<CONTROL
Package: codex-usage-lens
Version: 2.2.0
Architecture: $arch
Maintainer: ituk06 <125300866+ituk06@users.noreply.github.com>
Section: utils
Priority: optional
Depends: xdg-utils, libnotify-bin, ca-certificates
Homepage: https://ituk06.github.io/codex-usage-lens/
Description: Local Codex CLI profile manager and usage dashboard
CONTROL
 cat > "$root/usr/share/applications/codex-usage-lens.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Codex Usage Lens
Comment=Explore local Codex usage
Exec=/usr/bin/codex-usage-lens
Icon=codex-usage-lens
Terminal=false
Categories=Development;Utility;
DESKTOP
 dpkg-deb --root-owner-group -Zxz --build "$root" ".build/lens/Codex-Usage-Lens-Linux-$arch.deb"
done
