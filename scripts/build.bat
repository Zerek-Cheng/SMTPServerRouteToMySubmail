@echo off
setlocal

set ROOT=%~dp0..
cd /d "%ROOT%"

if not exist dist mkdir dist

set GOROOT=
set GOEXE=%USERPROFILE%\.version-fox\shims\go.exe

"%GOEXE%" build -o dist\smtp-router.exe .
if errorlevel 1 exit /b 1

echo Build completed: dist\smtp-router.exe
