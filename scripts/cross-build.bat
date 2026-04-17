@echo off
setlocal

set ROOT=%~dp0..
cd /d "%ROOT%"

if not exist dist mkdir dist

set GOROOT=
set GOEXE=%USERPROFILE%\.version-fox\shims\go.exe

set GOOS=windows
set GOARCH=amd64
"%GOEXE%" build -o dist\smtp-router-windows-amd64.exe .
if errorlevel 1 exit /b 1

set GOOS=linux
set GOARCH=amd64
"%GOEXE%" build -o dist\smtp-router-linux-amd64 .
if errorlevel 1 exit /b 1

echo Cross build completed: dist\smtp-router-windows-amd64.exe and dist\smtp-router-linux-amd64
