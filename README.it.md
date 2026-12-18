# Codex Usage Lens · Token Tracker & Account Switcher

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

Statistiche locali di Codex per account, modello e progetto. Confronta token, richieste e durata delle attività per oggi, 7 giorni, 30 giorni o tutta la cronologia.

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/) · [v1.1.0](https://github.com/ituk06/codex-usage-lens/releases/tag/v1.1.0)

[macOS · DMG](https://github.com/ituk06/codex-usage-lens/releases/download/v1.1.0/Codex-Usage-Lens-macOS-universal.dmg) · [Windows · EXE](https://github.com/ituk06/codex-usage-lens/releases/download/v1.1.0/Codex-Usage-Lens-Windows-x64.exe) · [Linux x64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v1.1.0/Codex-Usage-Lens-Linux-amd64.deb) · [Linux ARM64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v1.1.0/Codex-Usage-Lens-Linux-arm64.deb)

**macOS account switcher · Sample accounts**

<img src="docs/screenshots/manager-en.png" width="480" alt="macOS account switcher · Sample accounts">

![Codex · Italiano](docs/screenshots/en.png)

## Standalone installers

macOS 14+ includes the switcher and dashboard. Windows x64 and Debian/Ubuntu installers include the dashboard only. No Python required.

## Python 3.9+ · ZIP

**[Scarica le statistiche · ZIP](https://github.com/ituk06/codex-usage-lens/releases/download/stats-1.0.1/Codex-Statistics.zip)** · macOS · Windows · Linux

Estrai lo ZIP, installa Python 3.9+ ed esegui il comando nella cartella estratta. Il pannello si apre nel browser. Aggiorna con ↻ e termina con Ctrl+C.

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

La versione portatile mostra solo statistiche. Il selettore di account è disponibile come codice sorgente per macOS e Windows. Linux supporta solo le statistiche.

Si usa il registro dei cambi di account o il creatore della chat. Le durate parallele si sommano. Cache e ragionamento inclusi.

<details>
<summary>Aspetto</summary>

![Aspetto](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
