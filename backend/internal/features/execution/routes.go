package execution

import (
	"time"

	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes monta as rotas de execução.
//
// rateLimitPerMinute é o teto de pedidos por minuto, por espaço de trabalho, ao
// endpoint que desencadeia execuções. Zero aplica o valor predefinido.
func RegisterRoutes(protected *gin.RouterGroup, handler *Handler, rateLimitPerMinute int) {
	if rateLimitPerMinute <= 0 {
		rateLimitPerMinute = 100
	}
	execRateLimit := middleware.RateLimit(redis.Client, rateLimitPerMinute, time.Minute)

	// Disparo de Execução
	protected.POST("/workflows/:id/execute", execRateLimit, handler.Execute)
	protected.POST("/workflows/:id/test-node/:nodeId", handler.TestSingleNode)

	// Consulta de Execuções e Retoma
	protected.GET("/executions", handler.List)
	protected.GET("/executions/:id", handler.Get)
	protected.POST("/executions/:id/resume", handler.Resume)
	protected.POST("/executions/:id/retry-from-node/:nodeId", handler.RetryFromNode)

	// Logs & Metadados
	protected.GET("/executions/:id/logs", handler.GetExecutionLogs)
	protected.PATCH("/executions/:id/logs/:nodeId", handler.UpdateNodeName)

	// Download/Stream de Binários
	protected.GET("/executions/:id/binary/:fileId", handler.DownloadBinary)
}
