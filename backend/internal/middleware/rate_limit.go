package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimit cria um middleware que limita execuções por workspace usando Redis
func RateLimit(redisClient *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if redisClient == nil {
			c.Next()
			return
		}

		workspaceID := c.GetString("workspaceID")
		if workspaceID == "" {
			c.Next()
			return
		}

		key := fmt.Sprintf("ratelimit:exec:%s", workspaceID)
		ctx := c.Request.Context()

		count, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			log.Printf("Rate limit fallback (Redis indisponível): %v", err)
			// Se o Redis falhar, preferimos permitir a execução a negar (fail-open)
			c.Next()
			return
		}

		if count == 1 {
			redisClient.Expire(ctx, key, window)
		}

		if count > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit excedido. Muitas execuções disparadas em pouco tempo.",
			})
			return
		}

		c.Next()
	}
}
