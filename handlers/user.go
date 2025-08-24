package handlers

import (
	"agenda-go/config"
	"agenda-go/models"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// GetUsers godoc
// @Summary      Listar usuários
// @Description  Retorna lista de todos os usuários
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /users [get]

// GetUsers retorna todos os usuários (apenas admins ou para demonstração)
func GetUsers(c *gin.Context) {
	var users []models.User
	if err := config.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar usuários"})
		return
	}

	// Converter para UserResponse (sem senhas)
	var response []models.UserResponse
	for _, user := range users {
		response = append(response, models.UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Phone:     user.Phone,
			Avatar:    user.Avatar,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"users": response,
		"count": len(response),
	})
}

// GetUser retorna um usuário específico
func GetUser(c *gin.Context) {
	userID := c.Param("id")
	id, err := strconv.Atoi(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	response := models.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	c.JSON(http.StatusOK, gin.H{"user": response})
}

// UpdateUser atualiza um usuário existente
func UpdateUser(c *gin.Context) {
	userID := c.Param("id")
	id, err := strconv.Atoi(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	// Verificar se o usuário existe
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	// Verificar se o usuário logado pode editar (só pode editar próprio perfil)
	loggedUserID, exists := c.Get("userID")
	if !exists || loggedUserID.(uint) != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para editar este usuário"})
		return
	}

	var input models.UserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar se o novo email já está em uso por outro usuário
	if input.Email != user.Email {
		var existingUser models.User
		if err := config.DB.Where("email = ? AND id != ?", input.Email, user.ID).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Email já está em uso"})
			return
		}
	}

	// Atualizar campos
	user.Name = input.Name
	user.Email = input.Email
	user.Phone = input.Phone

	// Atualizar senha apenas se fornecida
	if input.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao processar senha"})
			return
		}
		user.Password = string(hashedPassword)
	}

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar usuário"})
		return
	}

	response := models.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Usuário atualizado com sucesso",
		"user":    response,
	})
}

// DeleteUser remove um usuário (soft delete)
func DeleteUser(c *gin.Context) {
	userID := c.Param("id")
	id, err := strconv.Atoi(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	// Verificar se o usuário logado pode deletar (só pode deletar próprio perfil)
	loggedUserID, exists := c.Get("userID")
	if !exists || loggedUserID.(uint) != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para deletar este usuário"})
		return
	}

	// Soft delete
	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao deletar usuário"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Usuário deletado com sucesso"})
}

// UploadAvatar faz upload da foto de perfil do usuário
func UploadAvatar(c *gin.Context) {
	userID := c.Param("id")
	id, err := strconv.Atoi(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	// Verificar se o usuário existe
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	// Verificar se o usuário logado pode fazer upload (só no próprio perfil)
	loggedUserID, exists := c.Get("userID")
	if !exists || loggedUserID.(uint) != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para alterar este avatar"})
		return
	}

	// Receber o arquivo
	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Arquivo obrigatório"})
		return
	}

	// Validar tipo de arquivo
	allowedTypes := []string{".jpg", ".jpeg", ".png", ".gif"}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	isValidType := false
	for _, allowedType := range allowedTypes {
		if ext == allowedType {
			isValidType = true
			break
		}
	}

	if !isValidType {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo de arquivo não permitido. Use: jpg, jpeg, png, gif"})
		return
	}

	// Validar tamanho (max 5MB)
	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Arquivo muito grande. Máximo 5MB"})
		return
	}

	// Gerar nome único para o arquivo
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("avatar_%d_%d%s", user.ID, timestamp, ext)
	uploadPath := filepath.Join("uploads", filename)

	// Criar diretório se não existir
	if err := os.MkdirAll("uploads", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar diretório de upload"})
		return
	}

	// Salvar arquivo
	if err := c.SaveUploadedFile(file, uploadPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar arquivo"})
		return
	}

	// Remover avatar anterior se existir
	if user.Avatar != "" {
		oldPath := user.Avatar
		if strings.HasPrefix(oldPath, "/uploads/") {
			oldPath = strings.TrimPrefix(oldPath, "/")
		}
		os.Remove(oldPath) // Ignora erro se arquivo não existe
	}

	// Atualizar caminho do avatar no banco
	user.Avatar = "/uploads/" + filename
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar avatar no banco"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Avatar atualizado com sucesso",
		"avatar":  user.Avatar,
	})
}

// GetProfile retorna o perfil do usuário logado
func GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	response := models.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	c.JSON(http.StatusOK, gin.H{"user": response})
}
