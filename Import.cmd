@echo off
setlocal
call "%~dp0runtime\wsl.cmd" check
if errorlevel 1 (pause & exit /b 1)
start "" "http://127.0.0.1:18780/platform/knowledge-bases"
