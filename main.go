package main

import (
	"agenda-go/config"
	"agenda-go/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Conectar ao banco de dados
	config.ConnectDatabase()

	// Configurar Gin
	r := gin.Default()

	// Middleware para servir arquivos estáticos (uploads)
	r.Static("/uploads", "./uploads")

	// Configurar rotas
	routes.SetupRoutes(r)

	// Iniciar servidor
	log.Println("🚀 Servidor rodando na porta 3002")
	log.Fatal(r.Run(":3002"))
}
