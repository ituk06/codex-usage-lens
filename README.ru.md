# Codex Usage Lens · Статистика токенов и переключение аккаунтов Codex

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

Локальная статистика Codex по аккаунтам, моделям и проектам. Сравнивайте расход токенов, запросы и время задач за сегодня, 7 дней, 30 дней или всю историю.

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/ru.html) · [macOS 2.2](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.2.0) · [Windows / Linux 2.0](https://github.com/ituk06/codex-usage-lens/releases/tag/v2.0.0)

[macOS 2.2 · DMG](https://github.com/ituk06/codex-usage-lens/releases/download/v2.2.0/Codex-Usage-Lens-macOS-universal.dmg) · [Windows · EXE](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Windows-x64.exe) · [Linux x64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-amd64.deb) · [Linux ARM64 · DEB](https://github.com/ituk06/codex-usage-lens/releases/download/v2.0.0/Codex-Usage-Lens-Linux-arm64.deb)

**Менеджер аккаунтов macOS · Демонстрационные данные**

<img src="docs/screenshots/manager-ru.png" width="480" alt="Менеджер аккаунтов macOS · Демонстрационные данные">

![Codex · Русский](docs/screenshots/en.png)

## Без Python

macOS 14+ — меню, переключение аккаунтов и напоминания. Windows и Debian/Ubuntu — статистика, профили CLI и лимиты. Python не нужен. Установите официальный Codex CLI так, чтобы команда codex была доступна в PATH, и перезапустите Lens. Нажмите «Добавить аккаунт», войдите, затем нажмите «Выбрать» и «Открыть CLI». У каждого профиля своя история. Выбор действует только для новых терминалов из Lens. Codex Desktop и открытые сеансы останутся на прежнем аккаунте. Для Linux нужен x-terminal-emulator или xterm.

## Python 3.9+ · ZIP

**[Скачать статистику · ZIP](https://github.com/ituk06/codex-usage-lens/releases/download/stats-1.0.1/Codex-Statistics.zip)** · macOS · Windows · Linux

Распакуйте ZIP, установите Python 3.9+ и выполните команду в папке архива. Статистика откроется в браузере. Обновить — ↻, остановить — Ctrl+C.

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

Аккаунт определяется по журналу переключений, а при его отсутствии — по создателю чата. Время параллельных задач суммируется. Кеш и рассуждения включены в итог.

<details>
<summary>Оформление</summary>

![Оформление](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
