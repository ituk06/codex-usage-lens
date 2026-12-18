# Codex Usage Lens installers

Run from the repository root.

* Windows and Linux dashboards use Go 1.24+ and the standard library. Run `sh packaging/build-viewer.sh`. The build stages the same HTML and translations as the macOS app and embeds them at compile time. Run `makensis packaging/windows.nsi` with NSIS 3, or `sh packaging/debian.sh` with dpkg-deb on Linux.
* macOS 14+ uses Swift and Sparkle. Run `SWIFT_BUILD_ARCH=universal RELEASE_VERSION=1.1.0 zsh scripts/package-local-app.sh` and then `bash packaging/macos.sh`. This produces an ad hoc signed disk image without notarization. The app shares storage with Codex Account Switcher. Quit the old app before launching Lens. The upstream update feed is retained, with automatic checks off by default.
* Output goes to `.build/lens`. The Windows installer is per-user. Debian packages require xdg-utils. Both launch the dashboard in the default browser via a loopback server that exits after 30 minutes without requests. Keep the local URL private. Use `--check` to print the number of named profiles, total tokens and skipped entries. The Go viewer reads local session metadata and existing account mappings. It does not change accounts.
