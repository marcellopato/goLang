package models

import (
	"time"

	"gorm.io/gorm"
)

// User representa um usuário da agenda
type User struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	Name      string         `json:"name" gorm:"not null" binding:"required"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null" binding:"required,email"`
	Password  string         `json:"-" gorm:"not null"` // "-" esconde a senha no JSON
	Phone     string         `json:"phone"`
	Avatar    string         `json:"avatar"` // Caminho para a imagem de perfil
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // Soft delete
}

// UserInput para criação/atualização (sem ID e timestamps)
type UserInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone"`
}

// LoginInput para autenticação
type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UserResponse para resposta da API (sem senha)
type UserResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Avatar    string    `json:"avatar"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName especifica o nome da tabela
func (User) TableName() string {
	return "users"
}
