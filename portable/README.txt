Codex Statistics · Windows / Linux / macOS

Распакуйте архив целиком. Нужен Python 3.9 или новее. Других зависимостей нет.
Windows — запустите Windows.cmd. Linux — выполните sh Linux.sh. macOS — sh macOS.command.
Статистика откроется в браузере. Если окно не открылось, скопируйте локальный
адрес из терминала. Для остановки нажмите Ctrl+C. После 30 минут без запросов
сервер завершает работу. Чтобы перечитать историю, нажмите ↻.

Unpack all files. Requires Python 3.9+ with no external packages.
Windows — run Windows.cmd. Linux — run sh Linux.sh. macOS — sh macOS.command.
The viewer opens the default browser. If necessary, copy the local URL from
the terminal. Stop with Ctrl+C. Idle timeout is 30 minutes. Use ↻ to refresh.

Reads CODEX_HOME (default ~/.codex), sessions and archived_sessions.
Optional account mappings in Codex Account Switcher/accounts.json under
%LOCALAPPDATA% (Windows) or $XDG_DATA_HOME (default ~/.local/share on Linux).
A compatible statistics-timeline.json in that folder takes priority.
Without a timeline, events use chat creators. The standalone viewer does
not switch accounts or record new switches. It never needs auth.json.
