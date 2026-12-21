# Codex Usage Lens · Token Tracker & Account Switcher

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

按账户、模型和项目查看本地 Codex 统计。可比较今天、近 7 天、近 30 天或全部历史的令牌、请求和任务耗时。

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/) · [macOS 2.2](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.2.0) · [Windows / Linux 2.0](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.0.0)

[macOS 2.2 · DMG](https://github.com/ituk06/codex-usage-lens/releases/download/v2.2.0/Codex-Usage-Lens-macOS-universal.dmg) · [Windows · EXE](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Windows-x64.exe) · [Linux x64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-amd64.deb) · [Linux ARM64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-arm64.deb)

**macOS account switcher · Sample accounts**

<img src="docs/screenshots/manager-en.png" width="480" alt="macOS account switcher · Sample accounts">

![Codex · 简体中文](docs/screenshots/en.png)

## Standalone installers

macOS 14+ includes native switching and reminders. Windows and Debian/Ubuntu include analytics, CLI profiles and limits. No Python required. Install the official Codex CLI on PATH and restart Lens. Choose Add account to sign in, then Switch and Open CLI. Each profile has its own session history. Only new terminals opened from Lens use your selection. Codex Desktop and existing terminals stay unchanged. Linux needs x-terminal-emulator or xterm.

## Python 3.9+ · ZIP

**[下载统计面板 · ZIP](https://github.com/ituk06/codex-usage-lens/releases/download/stats-1.0.1/Codex-Statistics.zip)** · macOS · Windows · Linux

解压 ZIP，安装 Python 3.9+，在解压目录运行下方命令。面板将通过浏览器打开。点击 ↻ 刷新，按 Ctrl+C 停止。

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

优先按账户切换记录归属，否则使用对话创建者。并行任务时长累加。缓存和推理已计入总数。

<details>
<summary>外观</summary>

![外观](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
