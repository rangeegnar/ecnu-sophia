@echo off
setlocal
call "%~dp0runtime\wsl.cmd" stop
if errorlevel 1 (pause & exit /b 1)
