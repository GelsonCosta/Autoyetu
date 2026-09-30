package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// authUserKey é onde o utilizador carregado fica guardado para os middlewares seguintes.
const authUserKey = "authUser"

func AuthRequired(secret string, db *gorm.DB) gin.HandlerFunc {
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

		// Não se aceita token na query string. Aceitou-se, para o WebSocket, e o resultado é que
		// JWTs de 24 horas ficavam em claro nos logs de acesso, no histórico do browser e em
		// qualquer Referer que saísse da página. Com o SPA e a API na mesma origem, o cookie
		// autentica também o handshake do WebSocket.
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

		// Uma leitura por chave primária. É o preço de haver revogação: um token sem estado só
		// descobre que foi invalidado se alguém lhe disser.
		if db != nil {
			var user model.User
			if err := db.First(&user, claims.UserID).Error; err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sessão inválida"})
				return
			}

			// Tokens emitidos antes da última revogação deixam de valer — é o que faz uma troca de
			// senha expulsar quem estava ligado noutro sítio.
			if user.TokenValidAfter != nil {
				issued := issuedAt(claims)
				if issued.IsZero() || issued.Before(*user.TokenValidAfter) {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "a sessão foi terminada"})
					return
				}
			}

			c.Set(authUserKey, &user)
			c.Set("userRole", user.Role)
		} else {
			c.Set("userRole", claims.Role)
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}

// RequireVerified é o portão do painel: só contas com o email confirmado passam.
//
// Vive separado do AuthRequired de propósito. As rotas de /auth têm de continuar a funcionar para
// quem ainda não confirmou — é preciso ver o estado, reenviar o link e definir uma senha — e
// enfiar excepções por caminho dentro do autenticador seria uma lista que envelhece mal.
func RequireVerified(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := AuthUser(c)
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
			return
		}

		if !user.EmailVerified {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":            "confirme o seu email para aceder ao painel",
				"email_unverified": true,
			})
			return
		}

		c.Next()
	}
}

// AuthUser devolve o utilizador carregado pelo AuthRequired, ou nil.
func AuthUser(c *gin.Context) *model.User {
	if raw, ok := c.Get(authUserKey); ok {
		if user, ok := raw.(*model.User); ok {
			return user
		}
	}
	return nil
}

// issuedAt lê a data de emissão do token. Devolve o zero quando o token não a traz — tratado como
// "anterior a tudo", que é o lado seguro para uma verificação de revogação.
func issuedAt(claims *jwt.Claims) time.Time {
	if claims.IssuedAt == nil {
		return time.Time{}
	}
	return claims.IssuedAt.Time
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
