package node_catalog

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	// Descriptores do Catálogo de Nós
	protected.GET("/node-types", handler.List)
	protected.GET("/node-types/integrations", handler.ListIntegrations)
	protected.GET("/node-types/integrations/:integrationId/groups", handler.ListGroups)
	protected.GET("/node-types/resources", handler.GetResourceOptions)
	protected.GET("/node-types/:type", handler.Get)

	// Sugestões de Intellisense / Templates
	protected.GET("/template-suggestions", handler.GetSuggestions)
}
