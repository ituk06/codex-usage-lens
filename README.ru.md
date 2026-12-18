# Codex Usage Lens · Статистика токенов и переключение аккаунтов Codex

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

Локальная статистика Codex по аккаунтам, моделям и проектам. Сравнивайте расход токенов, запросы и время задач за сегодня, 7 дней, 30 дней или всю историю.

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/?lang=ru) · **[Скачать статистику · ZIP](https://github.com/ituk06/codex-usage-lens/releases/latest/download/Codex-Statistics.zip)** · macOS · Windows · Linux

**Менеджер аккаунтов macOS · Демонстрационные данные**

<img src="docs/screenshots/manager-ru.png" width="480" alt="Менеджер аккаунтов macOS · Демонстрационные данные">

![Codex · Русский](docs/screenshots/en.png)

## Python 3.9+

Распакуйте ZIP, установите Python 3.9+ и выполните команду в папке архива. Статистика откроется в браузере. Обновить — ↻, остановить — Ctrl+C.

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

Переносная версия только читает статистику. Переключатель для macOS и Windows доступен в исходниках. Для Linux доступна только статистика.

Аккаунт определяется по журналу переключений, а при его отсутствии — по создателю чата. Время параллельных задач суммируется. Кеш и рассуждения включены в итог.

<details>
<summary>Оформление</summary>

![Оформление](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
