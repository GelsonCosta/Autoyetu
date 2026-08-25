package oauth_app

import "github.com/gin-gonic/gin"

func RegisterPublicRoutes(public *gin.RouterGroup, handler *Handler) {
	if public == nil {
		return
	}
	public.GET("/oauth/callback", handler.Callback)
}

func RegisterProtectedRoutes(protected *gin.RouterGroup, handler *Handler) {
	if protected == nil {
		return
	}
	protected.POST("/oauth-apps", handler.RegisterApp)
	protected.GET("/oauth-apps", handler.ListApps)
	protected.GET("/oauth-apps/:appId/connect", handler.Connect)
	protected.PUT("/oauth-apps/:appId", handler.UpdateApp)
	protected.DELETE("/oauth-apps/:appId", handler.DeleteApp)
}

func RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, handler *Handler) {
	RegisterPublicRoutes(public, handler)
	RegisterProtectedRoutes(protected, handler)
}
