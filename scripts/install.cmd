@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" -ExtSource "%~dp0..\adapters\extension"
pause
