@echo off
REM build-all.bat - Compila para todas as plataformas (Windows)

echo 🚀 Compilando Agenda API para todas as plataformas...

REM Criar diretório de builds
if not exist builds mkdir builds

REM Linux AMD64 (servidores)
echo 🐧 Compilando para Linux AMD64...
set GOOS=linux
set GOARCH=amd64
go build -o builds/agenda-linux-amd64 main.go

REM Linux ARM64 (Raspberry Pi 4, AWS Graviton)
echo 🔧 Compilando para Linux ARM64...
set GOOS=linux
set GOARCH=arm64
go build -o builds/agenda-linux-arm64 main.go

REM Windows AMD64
echo 🪟 Compilando para Windows AMD64...
set GOOS=windows
set GOARCH=amd64
go build -o builds/agenda-windows-amd64.exe main.go

REM macOS AMD64 (Intel Macs)
echo 🍎 Compilando para macOS AMD64...
set GOOS=darwin
set GOARCH=amd64
go build -o builds/agenda-darwin-amd64 main.go

REM macOS ARM64 (Apple Silicon M1/M2)
echo 🍎 Compilando para macOS ARM64...
set GOOS=darwin
set GOARCH=arm64
go build -o builds/agenda-darwin-arm64 main.go

REM FreeBSD
echo 🔱 Compilando para FreeBSD...
set GOOS=freebsd
set GOARCH=amd64
go build -o builds/agenda-freebsd-amd64 main.go

echo ✅ Compilação concluída!
echo 📦 Binários disponíveis em:
dir builds

echo.
echo 🚀 Como usar:
echo Linux:   ./builds/agenda-linux-amd64
echo Windows: builds\agenda-windows-amd64.exe
echo macOS:   ./builds/agenda-darwin-amd64

REM Restaurar variáveis
set GOOS=
set GOARCH=
