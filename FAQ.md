# ❓ FAQ - Go vs Laravel/PHP

## 🌍 **Cross-Platform & Deployment**

### **Q: Go funciona em qualquer Linux e Windows?**

**A:** SIM! Go foi projetado para ser multiplataforma desde o início.

- ✅ **Linux**: Todas as distros (Ubuntu, CentOS, RHEL, Debian, Alpine, etc.)
- ✅ **Windows**: Windows 7+ (32/64-bit)  
- ✅ **macOS**: macOS 10.12+
- ✅ **Containers**: Docker, Kubernetes, qualquer container

### **Q: Posso compilar no Windows e rodar em Linux?**

**A:** SIM! Cross-compilation nativa:

```bash
# Compilar para Linux (do Windows)
set GOOS=linux
set GOARCH=amd64
go build -o app-linux main.go

# Compilar para Windows (do Linux)
export GOOS=windows
export GOARCH=amd64
go build -o app.exe main.go
```

### **Q: Preciso instalar Go no servidor de produção?**

**A:** NÃO! Diferente do Java/C#:

```bash
# Go - Binário estático
./agenda  # ✅ Roda sem instalar nada!

# Java - Precisa runtime
sudo apt install openjdk-17-jre  # ❌ 200MB+
java -jar app.jar

# PHP - Precisa interpreter
sudo apt install php8.1-fpm  # ❌ 300MB+
```

### **Q: Posso enviar para EC2 Ubuntu zerada?**

**A:** SIM! Workflow completo:

```bash
# 1. No seu Windows:
GOOS=linux go build -o agenda main.go

# 2. Upload para EC2:
scp agenda ubuntu@ec2:/home/ubuntu/

# 3. Na EC2 (sem instalar nada):
chmod +x agenda
./agenda
# 🎉 API rodando!
```

## 🔧 **Development Workflow**

### **Q: Como funcionam as migrations no Go?**

**A:** Várias opções disponíveis:

**1. GORM AutoMigrate (nossa implementação):**

```go
db.AutoMigrate(&User{}, &Post{})
// ✅ Simples e automático
// ❌ Não faz rollback
```

**2. Migrate Library (profissional):**

```bash
# Criar migration
migrate create -ext sql -dir migrations create_users

# Executar
migrate -path migrations -database "sqlite3://app.db" up
migrate -path migrations -database "sqlite3://app.db" down
```

**3. Goose (popular):**

```bash
goose create create_users sql
goose postgres "connection_string" up
```

### **Q: Preciso compilar toda vez que fizer uma alteração?**

**A:** NÃO! Use hot reload:

**Air (recomendado):**

```bash
# Instalar
go install github.com/cosmtrek/air@latest

# Executar (recompila automaticamente)
air
# 🎉 Mudou .go? Recompila sozinho!
```

**Fresh (alternativa):**

```bash
go install github.com/gravityblast/fresh@latest
fresh
```

**Nodemon para Go:**

```bash
npm install -g nodemon
nodemon --exec go run main.go --signal SIGTERM
```

## 🧪 **Testing**

### **Q: Go tem equivalente ao PHPUnit?**

**A:** SIM! Várias opções:

**1. Testing nativo (built-in):**

```go
func TestCreateUser(t *testing.T) {
    user := User{Name: "Test"}
    if user.Name != "Test" {
        t.Error("Expected Test, got", user.Name)
    }
}

// Executar
go test ./...
go test -v ./handlers
go test -cover ./...
```

**2. Testify (como PHPUnit):**

```go
import "github.com/stretchr/testify/assert"

func TestUser(t *testing.T) {
    user := User{Name: "Test"}
    assert.Equal(t, "Test", user.Name)
    assert.NotEmpty(t, user.ID)
}
```

### **Q: Tem testes E2E como Laravel Dusk?**

**A:** SIM! Várias ferramentas:

**1. Testcontainers:**

```go
// Sobe containers para teste
postgres, err := testcontainers.GenericContainer(ctx, ...)
// Testa com banco real
```

**2. Chromedp (browser automation):**

```go
chromedp.Run(ctx,
    chromedp.Navigate("http://localhost:3002"),
    chromedp.Click("button[type='submit']"),
)
```

**3. Playwright Go:**

```go
browser, _ := pw.Chromium.Launch()
page, _ := browser.NewPage()
page.Goto("http://localhost:3002")
```

## 🌐 **Frontend Integration**

### **Q: Posso reaproveitar meu frontend PHP/React/Vue?**

**A:** SIM! Qualquer frontend funciona:

**Frontend PHP (legacy):**

```php
$response = curl_exec(curl_init('http://go-api:3002/api/users'));
$users = json_decode($response, true);
```

**Frontend React:**

```javascript
const users = await fetch('/api/users', {
    headers: { 'Authorization': `Bearer ${token}` }
}).then(r => r.json());
```

**Frontend Vue:**

```javascript
const { data } = await axios.get('/api/users', {
    headers: { Authorization: `Bearer ${token}` }
});
```

## ⚡ **Performance & Comparison**

### **Q: Go é mais rápido que PHP/Laravel?**

**A:** SIM! Benchmarks reais:

```bash
# Requests por segundo
Go API:      1000-5000 req/s
Laravel:     100-500 req/s
Node.js:     500-1000 req/s

# Uso de memória
Go:          50-100MB
Laravel:     200-500MB
```

### **Q: Custo de infraestrutura é menor?**

**A:** SIM! Exemplo AWS:

```bash
# Go
EC2 t3.micro:  $8/mês  (suficiente para 1000+ usuários)

# Laravel
EC2 t3.small:  $16/mês (mínimo necessário)
+ RDS:         $15/mês
+ ElastiCache: $13/mês
Total:         $44/mês
```

## 🚀 **Migration Strategy**

### **Q: Como migrar sistema PHP legado para Go?**

**A:** Estratégia incremental:

**Fase 1: API First**

```bash
# Manter frontend PHP
# Criar API Go
# Frontend PHP consome API Go
```

**Fase 2: Gradual Migration**

```bash
# Migrar módulo por módulo
# Usuários → Go API
# Produtos → Go API
# Pedidos → Go API
```

**Fase 3: Full Migration**

```bash
# Novo frontend (React/Vue)
# 100% Go backend
# Descomissionar PHP
```

### **Q: Vale a pena migrar PHP 5.4 para Go?**

**A:** DEFINITIVAMENTE! Benefícios:

- 🚀 **Performance**: 10x mais rápido
- 💰 **Custo**: 50% menos infraestrutura
- 🔒 **Segurança**: Menos vulnerabilidades
- 🛠️ **Manutenção**: Código mais limpo
- 📱 **Mobile**: APIs nativas
- ☁️ **Cloud**: Container-ready

## 🔧 **Development Tools**

### **Q: Qual IDE usar para Go?**

**A:** Várias excelentes opções:

- **VS Code**: Extensão Go oficial (gratuito)
- **GoLand**: JetBrains (pago, completo)
- **Vim/Neovim**: Com plugins Go
- **Sublime Text**: Plugin Go

### **Q: Como debuggar aplicações Go?**

**A:** Ferramentas nativas:

```bash
# Delve (debugger nativo)
go install github.com/go-delve/delve/cmd/dlv@latest
dlv debug main.go

# VS Code debugging (integrado)
# Breakpoints, variáveis, call stack
```

## 📚 **Recursos Adicionais**

### 📖 **Documentação Oficial**

- [Go Documentation](https://golang.org/doc/)
- [Gin Framework](https://gin-gonic.com/)
- [GORM ORM](https://gorm.io/)

### 🎯 **Para Entrevistas**

- **Conceitos**: Goroutines, Channels, Interfaces
- **Padrões**: Clean Architecture, Dependency Injection
- **Performance**: Benchmarking, Profiling
- **Deploy**: Docker, Kubernetes, Cloud

### 🌟 **Próximos Passos de Estudo**

1. **Concorrência**: Goroutines e Channels
2. **Microservices**: gRPC, Protocol Buffers  
3. **Observabilidade**: Prometheus, Grafana
4. **Message Queue**: RabbitMQ, Apache Kafka
5. **GraphQL**: gqlgen

## 🎖️ **Comparação Final: Go vs Laravel**

| Aspecto | Go | Laravel |
|---------|-------|---------|
| **Performance** | 🟢 1000-5000 req/s | 🟡 100-500 req/s |
| **Memória** | 🟢 50-100MB | 🟡 200-500MB |
| **Deploy** | 🟢 Binário único | 🟡 Runtime + deps |
| **Learning Curve** | 🟡 Médio | 🟢 Fácil |
| **Ecosystem** | 🟡 Crescendo | 🟢 Maduro |
| **Jobs** | 🟢 Alta demanda | 🟢 Muitas vagas |
| **Salários** | 🟢 R$ 8-15k | 🟡 R$ 4-10k |
| **Cloud Native** | 🟢 Excelente | 🟡 Adaptável |

**Conclusão**: Go é o futuro para APIs de alta performance! 🚀
