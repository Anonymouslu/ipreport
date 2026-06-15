@echo off
REM Build script for IP Report - Windows
REM Requires Go 1.21+, run from project root

setlocal

echo ========================================
echo   IP Report - Multi-platform Build
echo ========================================
echo.

REM Ensure deps
go mod tidy

echo [1/3] Building Windows 64-bit...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w -H=windowsgui" -o build\ipreport.exe . || exit /b 1
echo       Done: build\ipreport.exe

echo [2/3] Building Windows 32-bit...
set GOOS=windows
set GOARCH=386
go build -ldflags="-s -w -H=windowsgui" -o build\ipreport-32.exe . || exit /b 1
echo       Done: build\ipreport-32.exe

echo [3/3] Building macOS (amd64)...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -o build\ipreport-darwin-amd64 . || exit /b 1
echo       Done: build\ipreport-darwin-amd64

echo [4/4] Building macOS (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -ldflags="-s -w" -o build\ipreport-darwin-arm64 . || exit /b 1
echo       Done: build\ipreport-darwin-arm64

echo [5/5] Building Linux (amd64)...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o build\ipreport-linux-amd64 . || exit /b 1
echo       Done: build\ipreport-linux-amd64

echo [6/5] Building Linux (arm64)...
set GOOS=linux
set GOARCH=arm64
go build -ldflags="-s -w" -o build\ipreport-linux-arm64 . || exit /b 1
echo       Done: build\ipreport-linux-arm64

echo.
echo ========================================
echo   Build complete!
echo   Output: build\
echo ========================================
dir /b build\
