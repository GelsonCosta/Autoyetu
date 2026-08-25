package folder

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.GET("/folders", handler.List)
	protected.POST("/folders", handler.Create)
	protected.PUT("/folders/:id", handler.Update)
	protected.DELETE("/folders/:id", handler.Delete)
}
