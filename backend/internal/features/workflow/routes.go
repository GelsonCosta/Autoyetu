package workflow

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.POST("/workflows", handler.Create)
	protected.GET("/workflows", handler.List)
	protected.POST("/workflows/eval-expression", handler.EvalExpression)
	protected.GET("/workflows/:id", handler.Get)
	// O segredo do webhook tem endpoint próprio: sai do payload geral do workflow (ver Handler.Get)
	// e só é servido a quem o pede, para o copiar para o fornecedor.
	protected.GET("/workflows/:id/webhook-secret", handler.GetWebhookSecret)
	protected.PUT("/workflows/:id", handler.Update)
	protected.DELETE("/workflows/:id", handler.Delete)
	protected.POST("/workflows/:id/publish", handler.Publish)
	protected.GET("/workflows/:id/versions", handler.ListVersions)
	protected.POST("/workflows/:id/versions/:versionId/restore", handler.RestoreVersion)
}
