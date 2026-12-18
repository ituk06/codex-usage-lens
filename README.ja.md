# Codex Usage Lens · Token Tracker & Account Switcher

[English](README.md) · [Русский](README.ru.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Português](README.pt.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [हिन्दी](README.hi.md) · [العربية](README.ar.md)

アカウント、モデル、プロジェクト別に Codex の利用状況を集計。今日、7 日間、30 日間、全期間のトークン、リクエスト、処理時間を比較できます。

[Codex Usage Lens ↗](https://ituk06.github.io/codex-usage-lens/) · **[統計をダウンロード · ZIP](https://github.com/ituk06/codex-usage-lens/releases/latest/download/Codex-Statistics.zip)** · macOS · Windows · Linux

**macOS account switcher · Sample accounts**

<img src="docs/screenshots/manager-en.png" width="480" alt="macOS account switcher · Sample accounts">

![Codex · 日本語](docs/screenshots/en.png)

## Python 3.9+

ZIP を展開し、Python 3.9 以上をインストールして、展開先で下記のコマンドを実行します。ブラウザで表示されます。↻ で更新、Ctrl+C で停止します。

| OS | Terminal |
| --- | --- |
| Windows | `cmd /c Windows.cmd` |
| macOS | `sh macOS.command` |
| Linux | `sh Linux.sh` |

ポータブル版は統計専用です。アカウント切り替え機能は macOS と Windows 向けのソースで提供されます。Linux は統計のみです。

切り替え記録がなければチャット作成者に集計します。並列処理の時間は合算されます。キャッシュと推論は合計に含まれます。

<details>
<summary>外観</summary>

![外観](docs/screenshots/ru.png)

</details>

[Upstream · liuzhao1225](https://github.com/liuzhao1225/codex-account-switcher) · [MIT](LICENSE) · [Source](portable/stats.py)
