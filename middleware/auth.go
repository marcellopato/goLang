package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("meu-super-secreto-jwt-key") // Em produção, use variável de ambiente

type Claims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

// AuthMiddleware verifica se o token JWT é válido
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token de autorização obrigatório"})
			c.Abort()
			return
		}

		// Verificar se tem o prefixo "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Formato de token inválido"})
			c.Abort()
			return
		}

		// Extrair o token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Validar o token
		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
			c.Abort()
			return
		}

		// Extrair claims e adicionar ao contexto
		if claims, ok := token.Claims.(*Claims); ok {
			c.Set("userID", claims.UserID)
		}

		c.Next()
	}
}

// GetJWTSecret retorna a chave secreta
func GetJWTSecret() []byte {
	return jwtSecret
}
