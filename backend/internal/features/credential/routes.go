package credential

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.POST("/credentials", handler.Create)
	protected.GET("/credentials", handler.List)
	protected.GET("/credentials/:id", handler.Get)
	protected.PUT("/credentials/:id", handler.Update)
	protected.DELETE("/credentials/:id", handler.Delete)
	protected.POST("/credentials/:id/restore", handler.Restore)
	protected.GET("/credentials/:id/reconnect", handler.Reconnect)
	protected.POST("/credentials/:id/test", handler.Test)
}
