package workspace

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.GET("/workspaces", handler.List)
	protected.POST("/workspaces", handler.Create)
	protected.GET("/workspaces/:id/members", handler.ListMembers)
	protected.POST("/workspaces/:id/invite", handler.Invite)
	protected.PUT("/workspaces/:id/members/:userId", handler.UpdateMemberRole)
}
