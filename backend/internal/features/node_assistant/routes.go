package node_assistant

import "github.com/gin-gonic/gin"

// RegisterRoutes registers the custom-node copilot endpoints.
func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.POST("/node-assistant/chat", handler.ChatStream)
	// The descriptor contract, served so the editor and the model validate against the same one.
	protected.GET("/node-assistant/descriptor-schema", handler.DescriptorSchema)
	// Whether the search toggle should be offered at all.
	protected.GET("/node-assistant/capabilities", handler.CanSearch)

	// Threads, so a node's authoring session survives a reload and can be rewound.
	protected.GET("/node-assistant/conversations", handler.ListConversations)
	protected.GET("/node-assistant/conversations/:conversationId", handler.GetConversation)
	protected.POST("/node-assistant/conversations/:conversationId/rewind", handler.RewindConversation)
	protected.DELETE("/node-assistant/conversations/:conversationId", handler.DeleteConversation)
}
