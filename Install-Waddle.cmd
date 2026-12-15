@echo off
powershell.exe -NoProfile -File "%~dp0setup.ps1"
if errorlevel 1 (
  echo Check Go, PowerShell policy and network access with your IT team.
  pause
)
