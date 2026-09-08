package webhook

import (
	"time"

	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
)

func RegisterPublicRoutes(public *gin.RouterGroup, handler *Handler) {
	if public == nil {
		return
	}
	public.Any("/webhooks/:workflowId", handler.Trigger)
	public.Any("/webhooks/:workflowId/:webhookPath", handler.Trigger)
	public.Any("/webhook-test/:workflowId", handler.TriggerTest)
	public.Any("/webhook-test/:workflowId/:webhookPath", handler.TriggerTest)

	// Chat Trigger routes with real-time SSE streaming
	public.POST("/chat/:workflowId", handler.TriggerChat)
	public.POST("/chat-test/:workflowId", handler.TriggerChatTest)
}

func RegisterProtectedRoutes(protected *gin.RouterGroup, handler *Handler) {
	if protected == nil {
		return
	}
	execRateLimit := middleware.RateLimit(redis.Client, 100, time.Minute)
	protected.POST("/webhooks/:workflowId/test", execRateLimit, handler.TestTrigger)
	protected.GET("/webhooks/:workflowId/inspections/:nodeId", handler.GetRecentEvents)
	protected.DELETE("/webhooks/:workflowId/inspections/:nodeId", handler.ClearEvents)

	// Webhook Dead Letter Queue (DLQ)
	protected.GET("/webhooks/:workflowId/dead-letters", handler.GetDeadLetters)
	protected.POST("/webhooks/dead-letters/:id/reprocess", handler.ReprocessDeadLetter)
	protected.DELETE("/webhooks/dead-letters/:id", handler.DiscardDeadLetter)
}

func RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, handler *Handler) {
	RegisterPublicRoutes(public, handler)
	RegisterProtectedRoutes(protected, handler)
}
