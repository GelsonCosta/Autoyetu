package auth

import "github.com/gin-gonic/gin"

func RegisterPublicRoutes(public *gin.RouterGroup, handler *Handler) {
	if public == nil {
		return
	}
	public.POST("/auth/register", handler.Register)
	public.POST("/auth/login", handler.Login)
	public.POST("/auth/logout", handler.Logout)
}

func RegisterProtectedRoutes(protected *gin.RouterGroup, handler *Handler) {
	if protected == nil {
		return
	}
	protected.GET("/auth/me", handler.Me)
	protected.GET("/auth/ws-token", handler.WsToken)
}

func RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, handler *Handler) {
	RegisterPublicRoutes(public, handler)
	RegisterProtectedRoutes(protected, handler)
}
