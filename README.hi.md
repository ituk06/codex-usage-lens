# Codex Usage Lens · Token Tracker & Account Switcher

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

खाते, मॉडल और प्रोजेक्ट के अनुसार Codex के स्थानीय आँकड़े। आज, 7 दिन, 30 दिन या पूरे इतिहास के टोकन, अनुरोध और कार्य समय की तुलना करें।

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/) · [macOS 2.2](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.2.0) · [Windows / Linux 2.0](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.0.0)

[macOS 2.2 · DMG](https://github.com/ituk06/codex-usage-lens/releases/download/v2.2.0/Codex-Usage-Lens-macOS-universal.dmg) · [Windows · EXE](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Windows-x64.exe) · [Linux x64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-amd64.deb) · [Linux ARM64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-arm64.deb)

**macOS account switcher · Sample accounts**

<img src="docs/screenshots/manager-en.png" width="480" alt="macOS account switcher · Sample accounts">

![Codex · हिन्दी](docs/screenshots/en.png)

## Standalone installers

macOS 14+ includes native switching and reminders. Windows and Debian/Ubuntu include analytics, CLI profiles and limits. No Python required. Install the official Codex CLI on PATH and restart Lens. Choose Add account to sign in, then Switch and Open CLI. Each profile has its own session history. Only new terminals opened from Lens use your selection. Codex Desktop and existing terminals stay unchanged. Linux needs x-terminal-emulator or xterm.

## Python 3.9+ · ZIP

**[आँकड़े डाउनलोड करें · ZIP](https://github.com/ituk06/codex-usage-lens/releases/download/stats-1.0.1/Codex-Statistics.zip)** · macOS · Windows · Linux

ZIP खोलें, Python 3.9 या नया संस्करण स्थापित करें और निकाले गए फ़ोल्डर में आदेश चलाएँ। डैशबोर्ड ब्राउज़र में खुलेगा। ↻ से ताज़ा करें और Ctrl+C से रोकें।

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

खाता बदलने का रिकॉर्ड न होने पर चैट निर्माता का उपयोग होता है। समानांतर कार्यों का समय जोड़ा जाता है। कैश और तर्क कुल में शामिल हैं।

<details>
<summary>थीम</summary>

![थीम](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
