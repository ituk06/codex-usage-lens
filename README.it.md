# Codex Usage Lens · Token Tracker & Account Switcher

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

Statistiche locali di Codex per account, modello e progetto. Confronta token, richieste e durata delle attività per oggi, 7 giorni, 30 giorni o tutta la cronologia.

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/) · [macOS 2.2](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.2.0) · [Windows / Linux 2.0](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.0.0)

[macOS 2.2 · DMG](https://github.com/ituk06/codex-usage-lens/releases/download/v2.2.0/Codex-Usage-Lens-macOS-universal.dmg) · [Windows · EXE](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Windows-x64.exe) · [Linux x64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-amd64.deb) · [Linux ARM64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-arm64.deb)

**macOS account switcher · Sample accounts**

<img src="docs/screenshots/manager-en.png" width="480" alt="macOS account switcher · Sample accounts">

![Codex · Italiano](docs/screenshots/en.png)

## Standalone installers

macOS 14+ includes native switching and reminders. Windows and Debian/Ubuntu include analytics, CLI profiles and limits. No Python required. Install the official Codex CLI on PATH and restart Lens. Choose Add account to sign in, then Switch and Open CLI. Each profile has its own session history. Only new terminals opened from Lens use your selection. Codex Desktop and existing terminals stay unchanged. Linux needs x-terminal-emulator or xterm.

## Python 3.9+ · ZIP

**[Scarica le statistiche · ZIP](https://github.com/ituk06/codex-usage-lens/releases/download/stats-1.0.1/Codex-Statistics.zip)** · macOS · Windows · Linux

Estrai lo ZIP, installa Python 3.9+ ed esegui il comando nella cartella estratta. Il pannello si apre nel browser. Aggiorna con ↻ e termina con Ctrl+C.

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

Si usa il registro dei cambi di account o il creatore della chat. Le durate parallele si sommano. Cache e ragionamento inclusi.

<details>
<summary>Aspetto</summary>

![Aspetto](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
