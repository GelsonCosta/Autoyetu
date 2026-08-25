package user

import (
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	adminUsers := protected.Group("/admin/users")
	adminUsers.Use(middleware.AdminRequired())
	{
		adminUsers.POST("", handler.Create)
		adminUsers.GET("", handler.List)
		adminUsers.GET("/:id", handler.Get)
		adminUsers.PUT("/:id", handler.Update)
		adminUsers.DELETE("/:id", handler.Delete)
	}
}
