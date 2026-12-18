@echo off
cd /d "%~dp0"
where py.exe >nul 2>nul
if errorlevel 1 (
  python -I stats.py
) else (
  py -3 -I stats.py
)
if errorlevel 1 pause
