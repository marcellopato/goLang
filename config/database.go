package config

import (
	"agenda-go/models"
	"log"

	"github.com/glebarez/sqlite" // Driver CGO-free
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("agenda.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Falha ao conectar com o banco de dados:", err)
	}

	log.Println("✅ Conectado ao banco de dados SQLite")

	// Auto Migration - cria as tabelas automaticamente
	database.AutoMigrate(&models.User{})

	DB = database
}
