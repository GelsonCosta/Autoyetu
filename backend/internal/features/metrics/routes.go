package metrics

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.GET("/metrics", handler.GetMetrics)
	protected.GET("/metrics/stream", handler.StreamMetrics)
}
