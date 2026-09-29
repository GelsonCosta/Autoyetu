package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// AuthRateLimit limita tentativas por endereço de origem nos endpoints de autenticação.
//
// O limitador que já existia é indexado por workspace, e um workspace só existe depois do login —
// por isso nunca protegeu o que mais precisa dele. /auth/login aceitava tentativas ilimitadas: uma
// lista de palavras-passe comuns chega para entrar numa conta que use uma delas, e a única defesa
// era a demora de cada pedido. O registo entra no mesmo saco, limitado com mais rigor: criar
// contas em série é o mesmo abuso com outro nome.
//
// Indexa pelo IP e não pela conta. Limitar por conta deixaria qualquer pessoa bloquear o acesso de
// outra só por saber o email dela — trocar uma falha de força bruta por uma de negação de serviço.
//
// Um Redis em baixo deixa passar, com registo. Trancar toda a gente fora da aplicação porque uma
// dependência caiu é pior do que a janela de força bruta que isso evita.
func AuthRateLimit(redisClient *redis.Client, scope string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if redisClient == nil {
			c.Next()
			return
		}

		key := fmt.Sprintf("ratelimit:auth:%s:%s", scope, c.ClientIP())
		ctx := c.Request.Context()

		count, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			log.Printf("Rate limit de autenticação indisponível (Redis): %v", err)
			c.Next()
			return
		}
		if count == 1 {
			redisClient.Expire(ctx, key, window)
		}

		if count > int64(limit) {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Demasiadas tentativas. Tente novamente dentro de alguns minutos.",
			})
			return
		}

		c.Next()
	}
}
