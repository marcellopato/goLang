# 📋 Agenda API em Go

Uma API RESTful completa para gerenciamento de usuários com autenticação JWT e upload de imagens, desenvolvida em Go usando Gin, GORM e SQLite.

## 🚀 Tecnologias Utilizadas

- **Go 1.21+** - Linguagem de programação
- **Gin** - Web framework rápido e minimalista
- **GORM** - ORM para Go
- **SQLite** - Banco de dados leve
- **JWT** - Autenticação stateless
- **bcrypt** - Hash de senhas
- **Multipart** - Upload de arquivos

## 📁 Estrutura do Projeto

```
agenda-go/
├── main.go              # Ponto de entrada da aplicação
├── go.mod               # Gerenciamento de dependências
├── config/
│   └── database.go      # Configuração do banco de dados
├── models/
│   └── user.go          # Modelos de dados
├── handlers/
│   ├── auth.go          # Handlers de autenticação
│   └── user.go          # Handlers CRUD de usuários
├── middleware/
│   └── auth.go          # Middleware de autenticação JWT
├── routes/
│   └── routes.go        # Configuração das rotas
├── uploads/             # Diretório para upload de imagens
└── README.md
```

## 🛠️ Instalação e Execução

### 1. Clone o repositório ou baixe os arquivos

### 2. Instale as dependências
```bash
go mod tidy
```

### 3. Execute a aplicação
```bash
go run main.go
```

A API estará disponível em: `http://localhost:8080`

## 📚 Endpoints da API

### 🔐 Autenticação

#### Registrar Usuário
```http
POST /api/register
Content-Type: application/json

{
  "name": "João Silva",
  "email": "joao@email.com",
  "password": "123456",
  "phone": "(11) 99999-9999"
}
```

#### Login
```http
POST /api/login
Content-Type: application/json

{
  "email": "joao@email.com",
  "password": "123456"
}
```

**Resposta:**
```json
{
  "message": "Login realizado com sucesso",
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "name": "João Silva",
    "email": "joao@email.com",
    "phone": "(11) 99999-9999",
    "avatar": "",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

### 👤 Usuários (Requer Autenticação)

**Headers obrigatórios para rotas protegidas:**
```
Authorization: Bearer seu_jwt_token_aqui
```

#### Listar Usuários
```http
GET /api/users
```

#### Buscar Usuário por ID
```http
GET /api/users/1
```

#### Perfil do Usuário Logado
```http
GET /api/profile
```

#### Atualizar Usuário
```http
PUT /api/users/1
Content-Type: application/json

{
  "name": "João Santos",
  "email": "joao.santos@email.com",
  "phone": "(11) 88888-8888",
  "password": "nova_senha"  // opcional
}
```

#### Deletar Usuário
```http
DELETE /api/users/1
```

#### Upload de Avatar
```http
POST /api/users/1/avatar
Content-Type: multipart/form-data

avatar: [arquivo de imagem]
```

**Formatos aceitos:** JPG, JPEG, PNG, GIF  
**Tamanho máximo:** 5MB

### 🏥 Health Check
```http
GET /health
```

## 🧪 Testando a API

### Usando curl:

```bash
# 1. Registrar usuário
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"name":"João Silva","email":"joao@email.com","password":"123456","phone":"(11) 99999-9999"}'

# 2. Fazer login
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"joao@email.com","password":"123456"}'

# 3. Usar o token nas requisições protegidas
curl -X GET http://localhost:8080/api/profile \
  -H "Authorization: Bearer SEU_TOKEN_AQUI"

# 4. Upload de avatar
curl -X POST http://localhost:8080/api/users/1/avatar \
  -H "Authorization: Bearer SEU_TOKEN_AQUI" \
  -F "avatar=@caminho/para/sua/imagem.jpg"
```

## 🔧 Conceitos Go Demonstrados

### 1. **Structs e Tags**
```go
type User struct {
    ID    uint   `json:"id" gorm:"primarykey"`
    Name  string `json:"name" gorm:"not null" binding:"required"`
    Email string `json:"email" gorm:"uniqueIndex;not null" binding:"required,email"`
}
```

### 2. **Interfaces (Implícitas)**
```go
// GORM implementa interfaces automaticamente
func (User) TableName() string {
    return "users"
}
```

### 3. **Error Handling**
```go
if err := config.DB.Create(&user).Error; err != nil {
    c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar usuário"})
    return
}
```

### 4. **Packages e Imports**
- Organização modular com packages separados
- Imports locais e externos
- Gerenciamento de dependências com `go.mod`

### 5. **Pointers e Valores**
```go
// GORM trabalha com pointers para otimização
func (c *gin.Context) ShouldBindJSON(&input)
```

### 6. **Slices e Maps**
```go
var users []models.User // slice
gin.H{"error": "mensagem"} // map[string]interface{}
```

## 🔒 Segurança

- **Passwords**: Hash com bcrypt
- **JWT**: Tokens com expiração de 24h
- **Validação**: Binding e validação de dados
- **CORS**: Configurável no Gin
- **File Upload**: Validação de tipo e tamanho

## 🗄️ Banco de Dados

- **SQLite**: Arquivo `agenda.db` criado automaticamente
- **Auto Migration**: Tabelas criadas pelo GORM
- **Soft Delete**: Usuários não são deletados fisicamente

## 🚦 Códigos de Status HTTP

- `200` - OK
- `201` - Criado
- `400` - Requisição inválida
- `401` - Não autorizado
- `403` - Proibido
- `404` - Não encontrado
- `409` - Conflito (email já existe)
- `500` - Erro interno do servidor

## 💡 Próximos Passos

- [ ] Adicionar paginação
- [ ] Implementar cache com Redis
- [ ] Adicionar logs estruturados
- [ ] Dockerização
- [ ] Testes unitários
- [ ] Documentação com Swagger
- [ ] Rate limiting
- [ ] CORS configurável

## ❓ FAQ - Perguntas Frequentes

Criamos um FAQ completo comparando Go com Laravel/PHP para responder todas as principais dúvidas sobre:

- 🌍 **Cross-Platform & Deployment**: Compatibilidade, compilação, deploy em produção
- 🔧 **Development Workflow**: Migrations, hot reload, ferramentas de desenvolvimento  
- 🧪 **Testing**: Equivalentes ao PHPUnit, testes E2E, frameworks de teste
- 🌐 **Frontend Integration**: Como integrar com frontends existentes (PHP, React, Vue)
- ⚡ **Performance & Comparison**: Benchmarks, custos de infraestrutura
- 🚀 **Migration Strategy**: Como migrar sistemas PHP legados para Go

**👉 [Acesse o FAQ completo aqui](./FAQ.md)**

## 📚 Recursos Adicionais

### 📖 Documentação Oficial
- [Go Documentation](https://golang.org/doc/)
- [Gin Framework](https://gin-gonic.com/)
- [GORM ORM](https://gorm.io/)

### 🎯 Para Entrevistas
- **Conceitos**: Goroutines, Channels, Interfaces
- **Padrões**: Clean Architecture, Dependency Injection
- **Performance**: Benchmarking, Profiling
- **Deploy**: Docker, Kubernetes, Cloud

### 🌟 Próximos Passos de Estudo
1. **Concorrência**: Goroutines e Channels
2. **Microservices**: gRPC, Protocol Buffers  
3. **Observabilidade**: Prometheus, Grafana
4. **Message Queue**: RabbitMQ, Apache Kafka
5. **GraphQL**: gqlgen

## 📝 Licença

Este projeto é para fins educacionais e de demonstração.
