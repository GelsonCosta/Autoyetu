package middleware

import (
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func AuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		var token string

		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}

		if token == "" {
			cookieToken, err := c.Cookie("token")
			if err == nil && cookieToken != "" {
				token = cookieToken
			}
		}

		if token == "" {
			token = c.Query("token")
		}

		if token == "" {
			// No implicit identity, ever. A previous version granted admin access whenever
			// APP_ENV=development and no token was sent, which made every protected endpoint public in
			// any deployment shipping a development .env: the SPA's own /auth/me succeeded, so the
			// route guard let unauthenticated visitors into the dashboard and logout appeared broken
			// (the next /auth/me returned the default admin again).
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token não fornecido ou inválido"})
			return
		}

		claims, err := jwt.ValidateToken(token, secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// AdminRequired garante que apenas utilizadores com role "admin" têm acesso
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("userRole")
		if !exists || role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "acesso restrito a administradores"})
			return
		}
		c.Next()
	}
}
