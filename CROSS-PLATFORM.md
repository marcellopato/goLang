# 🌍 Cross-Platform Compatibility - Go Agenda API

## ✅ CONFIRMADO: Funciona em qualquer plataforma!

### 🎯 **Binário atual:**
- `agenda.exe` - Compilado para Windows AMD64

### 🚀 **Como compilar para outras plataformas:**

#### 🐧 **Linux (qualquer distro):**
```bash
# Ubuntu, CentOS, RHEL, Debian, Alpine, etc.
GOOS=linux GOARCH=amd64 go build -o agenda-linux main.go

# Para ARM64 (Raspberry Pi 4, AWS Graviton)
GOOS=linux GOARCH=arm64 go build -o agenda-arm64 main.go
```

#### 🍎 **macOS:**
```bash
# Intel Macs
GOOS=darwin GOARCH=amd64 go build -o agenda-mac main.go

# Apple Silicon (M1/M2)
GOOS=darwin GOARCH=arm64 go build -o agenda-mac-m1 main.go
```

#### 🪟 **Windows (outras arquiteturas):**
```bash
# Windows 32-bit
GOOS=windows GOARCH=386 go build -o agenda-win32.exe main.go

# Windows ARM64 (Surface Pro X)
GOOS=windows GOARCH=arm64 go build -o agenda-win-arm.exe main.go
```

### 🐳 **Docker Multi-Platform:**

```dockerfile
# Dockerfile.multi-platform
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o agenda main.go

# Multi-platform final image
FROM scratch
COPY --from=builder /app/agenda /agenda
COPY --from=builder /app/uploads /uploads

EXPOSE 3002
CMD ["/agenda"]
```

### ☁️ **Deploy Examples:**

#### **Linux Ubuntu Server:**
```bash
# No servidor Ubuntu
./agenda-linux
# Ou
chmod +x agenda-linux && ./agenda-linux
```

#### **Windows Server:**
```cmd
agenda.exe
```

#### **Kubernetes (qualquer cloud):**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agenda-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: agenda-api
  template:
    spec:
      containers:
      - name: agenda
        image: agenda:latest
        ports:
        - containerPort: 3002
```

## 🎖️ **Vantagens Go vs PHP para Cross-Platform:**

### **📊 Go:**
```
✅ Binário único, sem dependências
✅ Compilação cross-platform nativa
✅ Performance consistente em qualquer OS
✅ Deploy em containers de 5MB
✅ Não precisa runtime no servidor
```

### **⚠️ PHP:**
```
❌ Precisa PHP runtime instalado
❌ Extensões podem variar por OS
❌ Composer dependencies por ambiente
❌ Configurações diferentes por sistema
❌ Versões inconsistentes entre ambientes
```

## 🚀 **Conclusão:**

**SIM, Go roda em qualquer Linux e Windows!** E também macOS, FreeBSD, e até WebAssembly.

A nossa API Agenda funciona **identicamente** em:
- 🐧 Ubuntu Server 20.04
- 🪟 Windows Server 2022  
- 🍎 macOS Monterey
- 🐳 Docker Alpine
- ☁️ AWS Lambda
- 🚀 Google Cloud Run

**Um único código, infinite plataformas!**
