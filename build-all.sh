#!/bin/bash
# build-all.sh - Compila para todas as plataformas

echo "🚀 Compilando Agenda API para todas as plataformas..."

# Criar diretório de builds
mkdir -p builds

# Linux AMD64 (servidores)
echo "🐧 Compilando para Linux AMD64..."
GOOS=linux GOARCH=amd64 go build -o builds/agenda-linux-amd64 main.go

# Linux ARM64 (Raspberry Pi 4, AWS Graviton)
echo "🔧 Compilando para Linux ARM64..."
GOOS=linux GOARCH=arm64 go build -o builds/agenda-linux-arm64 main.go

# Windows AMD64
echo "🪟 Compilando para Windows AMD64..."
GOOS=windows GOARCH=amd64 go build -o builds/agenda-windows-amd64.exe main.go

# macOS AMD64 (Intel Macs)
echo "🍎 Compilando para macOS AMD64..."
GOOS=darwin GOARCH=amd64 go build -o builds/agenda-darwin-amd64 main.go

# macOS ARM64 (Apple Silicon M1/M2)
echo "🍎 Compilando para macOS ARM64..."
GOOS=darwin GOARCH=arm64 go build -o builds/agenda-darwin-arm64 main.go

# FreeBSD (alguns datacenters usam)
echo "🔱 Compilando para FreeBSD..."
GOOS=freebsd GOARCH=amd64 go build -o builds/agenda-freebsd-amd64 main.go

echo "✅ Compilação concluída!"
echo "📦 Binários disponíveis em:"
ls -la builds/

echo ""
echo "🚀 Como usar:"
echo "Linux:   ./builds/agenda-linux-amd64"
echo "Windows: builds\\agenda-windows-amd64.exe"
echo "macOS:   ./builds/agenda-darwin-amd64"
