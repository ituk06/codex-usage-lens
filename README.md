# Codex Usage Lens · Token Tracker & Account Switcher

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

Track OpenAI Codex token usage locally by account, model and project. The macOS menu bar also shows five-hour limit reset times and a countdown for each account. Compare daily tokens, turns and task time across today, 7 days, 30 days or all history.

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/) · [macOS 2.2](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.2.0) · [Windows / Linux 2.0](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.0.0)

[macOS 2.2 · DMG](https://github.com/ituk06/codex-usage-lens/releases/download/v2.2.0/Codex-Usage-Lens-macOS-universal.dmg) · [Windows · EXE](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Windows-x64.exe) · [Linux x64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-amd64.deb) · [Linux ARM64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-arm64.deb)

**macOS account switcher · Sample accounts**

<img src="docs/screenshots/manager-en.png" width="480" alt="macOS account switcher · Sample accounts">

![Codex · English](docs/screenshots/en.png)

## Standalone installers

macOS 14+ includes native switching and reminders. Windows and Debian/Ubuntu include analytics, CLI profiles and limits. No Python required. Install the official Codex CLI on PATH and restart Lens. Choose Add account to sign in, then Switch and Open CLI. Each profile has its own session history. Only new terminals opened from Lens use your selection. Codex Desktop and existing terminals stay unchanged. Linux needs x-terminal-emulator or xterm.

## Python 3.9+ · ZIP

**[Download statistics · ZIP](https://github.com/ituk06/codex-usage-lens/releases/download/stats-1.0.1/Codex-Statistics.zip)** · macOS · Windows · Linux

Extract the ZIP, install Python 3.9+ and run the command below in the extracted folder. The dashboard opens in your browser. Refresh with ↻ and stop with Ctrl+C.

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

Accounts come from the switch log when available, otherwise from the chat creator. Parallel tasks overlap. Cached and reasoning tokens already count toward totals.

<details>
<summary>Appearance</summary>

![Appearance](docs/screenshots/ru.png)

</details>

## Native builds

On macOS 14+ with Swift 6.2+, run `zsh scripts/package-local-app.sh`. On Windows x64, see [build requirements](windows/README.md) and run `./scripts/package-windows.ps1`. The Windows dashboard needs the Python launcher. Native update feeds still point to upstream and can replace fork-specific features.

The Mac menu shows five-hour reset times and a countdown. A local timeline records confirmed account changes. Older events use the chat creator, so attribution can be approximate. The viewer reads local session metadata and serves the dashboard on loopback. Keep the local URL private. Screenshot profile names are anonymized.

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
