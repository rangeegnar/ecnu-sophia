@echo off
setlocal
for %%P in ("%~dp0..") do set "dir=%%~fP"
for /F "tokens=1,2,* delims=\" %%A in ("%dir%") do (
    set "server=%%A"
    set "distro=%%B"
    set "folder=%%C"
)
if /I "%server%"=="wsl.localhost" goto run
if /I "%server%"=="wsl$" goto run
echo Open the project in \\wsl.localhost\DISTRO\home\... or run ./school from WSL.
exit /b 1
:run
for /F "delims=0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ._-" %%D in ("%distro%") do exit /b 1
wsl.exe -d %distro% --cd "/%folder:\=/%" --exec ./school %1
exit /b %errorlevel%
