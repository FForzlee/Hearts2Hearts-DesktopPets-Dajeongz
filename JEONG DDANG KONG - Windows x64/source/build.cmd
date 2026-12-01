@echo off
setlocal
pushd "%~dp0"
go version >nul 2>&1
if errorlevel 1 (
  echo Install Go 1.24 or newer from https://go.dev/dl/ and reopen this script.
  popd
  exit /b 1
)
set GO111MODULE=off
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w -H=windowsgui" -o "../JEONG DDANG KONG.exe" .
set BUILD_EXIT=%ERRORLEVEL%
popd
exit /b %BUILD_EXIT%
