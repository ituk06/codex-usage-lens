# Codex Usage Lens installers

Run from the repository root.

* Windows and Linux dashboards use Go 1.27.5 with pinned modules in packaging/go.mod. Run `sh packaging/build-viewer.sh`. The build stages the same HTML and translations as the macOS app and embeds them at compile time. Run `makensis packaging/windows.nsi` with NSIS 3, or `sh packaging/debian.sh` with dpkg-deb on Linux.
* macOS 14+ uses Swift and Sparkle. Run `SWIFT_BUILD_ARCH=universal RELEASE_VERSION=2.2.0 zsh scripts/package-local-app.sh` and then `bash packaging/macos.sh`. This produces an ad hoc signed disk image without notarization. The app shares storage with Codex Account Switcher. Quit the old app before launching Lens. The app checks the Lens stable feed hourly and asks before installing. Run `SPARKLE_BIN=/path/to/sparkle/bin bash packaging/publish-feed.sh 2.2.0` on the signing Mac. The dedicated key lives in the login Keychain. Upload the DMG and verify its checksum before pushing docs/updates/macos/appcast.xml to Pages. Never point the feed at upstream binaries.
* Output goes to `.build/lens`. The Windows installer is per-user. Debian packages require xdg-utils and libnotify-bin. Both launch the dashboard in the default browser. Keep the loopback URL private. Use `--check` to print the number of named profiles, total tokens and skipped entries. The standalone `--no-browser` server exits after 30 minutes without requests.

## Windows and Linux 2.2

Install Codex CLI on PATH. Add account uses the official sign-in flow and separate CODEX_HOME directories. Switch selects a profile for Lens. Open CLI starts a new terminal (x-terminal-emulator or xterm on Linux).

**Desktop ↗ is experimental.** Fully quit Desktop first, including its background process. Lens tries the OpenAI.Codex Windows package (app/Codex.exe) or codex-desktop on Linux. To specify a different installation, set LENS_CODEX_DESKTOP to the absolute path of your trusted desktop executable before starting Lens. This launches a process with the selected CODEX_HOME. An existing instance or a client that ignores this environment variable may still use the old account. Verify the identity inside Desktop before starting work. Lens never forces a quit or copies sign-in files.

Close the browser tab to leave Lens running. The tray menu shows the selected Lens profile and allows opening the dashboard, refreshing, testing notifications and quitting. Linux requires a StatusNotifierItem host for a visible icon and a notification service. Windows notifications use Windows PowerShell and Windows Forms. Quit from the dashboard if the tray is hidden. Quit before upgrading.

Reminders default to off. Pick 5%, 10%, 20% or 30% to enable low-balance and confirmed reset alerts for every profile, for both available windows. A notification can include the profile label. Polling is approximately every five minutes and after a scheduled reset. Delivery depends on system notification settings.

Run tests from .build/lens after staging on macOS with `go test -race viewer.go updates.go updates_test.go profiles.go background.go tray_darwin.go console_unix.go profiles_test.go`. Use console_unix.go and tray.go on Linux.

### Stable updates

The tray checks the Lens stable feed at launch and hourly. Disable Check hourly in the dashboard for manual checks only. The client sends no account details or statistics. An update requires confirmation. Lens verifies the signed manifest and package SHA-256, opens the matching EXE or DEB, then quits. Complete setup in Windows or the Linux software manager. Install 2.2 manually when upgrading from earlier builds.

Release maintainers should bump lensVersion and both installer versions, build all three packages, then run `go run packaging/feed/main.go VERSION INSTALLER_DIR` on the signing Mac. The signing key is stored locally under the user configuration directory in Lens Release Signing with owner-only permissions. Never commit it. The public verification key is in packaging/desktop.pub. Upload packages to the matching vVERSION GitHub release and verify their hashes before publishing docs/updates/desktop/stable.json. The macOS feed is independent.
