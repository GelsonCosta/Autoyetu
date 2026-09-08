package execution

import (
	"time"

	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	execRateLimit := middleware.RateLimit(redis.Client, 100, time.Minute)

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
