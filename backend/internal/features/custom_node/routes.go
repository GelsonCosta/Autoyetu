package custom_node

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.GET("/custom-nodes", handler.List)
	protected.POST("/custom-nodes", handler.Create)
	protected.POST("/custom-nodes/import", handler.Import)
	protected.GET("/custom-nodes/export", handler.Export)
	protected.GET("/custom-nodes/by-type/:type/published-versions", handler.GetPublishedVersionDescriptors)
	protected.GET("/custom-nodes/published-descriptors/:type", handler.GetPublishedVersionDescriptors)
	// Runs a draft definition — possibly never saved — without publishing anything.
	protected.POST("/custom-nodes/test", handler.TestNode)
	protected.GET("/custom-nodes/:id", handler.Get)
	protected.PUT("/custom-nodes/:id", handler.Update)
	protected.DELETE("/custom-nodes/:id", handler.Delete)
	protected.POST("/custom-nodes/:id/publish", handler.PublishVersion)
	protected.GET("/custom-nodes/:id/versions", handler.ListVersions)
	protected.POST("/custom-nodes/:id/versions/:version/restore", handler.RestoreVersion)
	protected.POST("/custom-nodes/:id/versions/:version/publish", handler.SetPublishedVersion)
}
