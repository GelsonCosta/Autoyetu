package ai_assistant

import "github.com/gin-gonic/gin"

// RegisterRoutes registers AI Assistant endpoints
func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	// Chat SSE stream endpoints
	protected.POST("/workflows/:id/assistant/chat", handler.ChatStream)
	protected.POST("/ai-assistant/chat", handler.ChatStream)

	// Context & dynamic suggestions
	protected.GET("/ai-assistant/context", handler.GetWorkspaceContext)
	protected.GET("/workflows/:id/assistant/context", handler.GetWorkspaceContext)

	// Conversation persistence & history
	protected.GET("/workflows/:id/assistant/conversations", handler.ListConversations)
	protected.GET("/workflows/:id/assistant/conversations/:conversationId", handler.GetConversation)
}
