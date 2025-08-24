package routes

import (
	"agenda-go/handlers"
	"agenda-go/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Documentação da API
	r.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, getAPIDocs())
	})

	// Configurar Swagger UI interativo
	SetupSwaggerRoutes(r)

	// Grupo de rotas públicas (sem autenticação)
	public := r.Group("/api")
	{
		public.POST("/register", handlers.Register)
		public.POST("/login", handlers.Login)
	}

	// Grupo de rotas protegidas (com autenticação)
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// Rotas do usuário logado
		protected.GET("/profile", handlers.GetProfile)

		// CRUD de usuários
		protected.GET("/users", handlers.GetUsers)           // Listar todos
		protected.GET("/users/:id", handlers.GetUser)        // Buscar por ID
		protected.PUT("/users/:id", handlers.UpdateUser)     // Atualizar
		protected.DELETE("/users/:id", handlers.DeleteUser)  // Deletar

		// Upload de avatar
		protected.POST("/users/:id/avatar", handlers.UploadAvatar)
	}

	// Rota de health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "API da Agenda funcionando!",
		})
	})
}

func getAPIDocs() string {
	return `<!DOCTYPE html>
<html><head><title>Agenda API - Documentação</title><meta charset="utf-8">
<style>body{font-family:Arial,sans-serif;max-width:1200px;margin:0 auto;padding:20px}
.endpoint{border:1px solid #ddd;margin:10px 0;padding:15px;border-radius:5px}
.method{padding:5px 10px;border-radius:3px;color:white;font-weight:bold;margin-right:10px}
.get{background:#61affe}.post{background:#49cc90}.put{background:#fca130}.delete{background:#f93e3e}
.auth{background:#f0f0f0;padding:10px;margin:10px 0;border-radius:5px}
pre{background:#f5f5f5;padding:10px;border-radius:5px;overflow-x:auto}</style></head>
<body><h1>🚀 Agenda API - Documentação</h1><p><strong>Base URL:</strong> http://localhost:3001</p>
<div class="auth"><h3>🔐 Autenticação</h3><p>Para rotas protegidas, inclua: <code>Authorization: Bearer SEU_TOKEN_JWT</code></p></div>
<h2>📋 Endpoints</h2>
<div class="endpoint"><span class="method get">GET</span><strong>/health</strong><p>Health check da API</p></div>
<div class="endpoint"><span class="method post">POST</span><strong>/api/register</strong><p>Registrar novo usuário</p></div>
<div class="endpoint"><span class="method post">POST</span><strong>/api/login</strong><p>Fazer login e obter token JWT</p></div>
<div class="endpoint"><span class="method get">GET</span><strong>/api/profile</strong> 🔒<p>Obter perfil do usuário logado</p></div>
<div class="endpoint"><span class="method get">GET</span><strong>/api/users</strong> 🔒<p>Listar todos os usuários</p></div>
<div class="endpoint"><span class="method get">GET</span><strong>/api/users/{id}</strong> 🔒<p>Buscar usuário por ID</p></div>
<div class="endpoint"><span class="method put">PUT</span><strong>/api/users/{id}</strong> 🔒<p>Atualizar dados do usuário</p></div>
<div class="endpoint"><span class="method delete">DELETE</span><strong>/api/users/{id}</strong> 🔒<p>Deletar usuário</p></div>
<div class="endpoint"><span class="method post">POST</span><strong>/api/users/{id}/avatar</strong> 🔒<p>Upload de avatar</p></div>
<h2>💡 Go vs PHP Laravel</h2>
<p><strong>Laravel:</strong> Swagger-php com annotations<br>
<strong>Go:</strong> Swaggo com comments ou docs customizadas (como esta)</p>
<p style="text-align:center;margin-top:30px;color:#666">
📚 <strong>Acesse:</strong> <a href="/swagger">http://localhost:3001/swagger</a> para interface CRUD interativa
</p></body></html>`
}
