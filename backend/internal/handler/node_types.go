package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
)

// NodeTypesHandler serves node type descriptors to the frontend.
type NodeTypesHandler struct {
	registry *node_definition.NodeRegistry
}

func NewNodeTypesHandler(registry *node_definition.NodeRegistry) *NodeTypesHandler {
	return &NodeTypesHandler{registry: registry}
}

// List returns all registered node descriptors grouped by category.
// GET /api/node-types
func (h *NodeTypesHandler) List(c *gin.Context) {
	descriptors := h.registry.AllDescriptors()

	// Group by category for easier frontend consumption
	grouped := make(map[string][]node_definition.NodeDescriptor)
	for _, desc := range descriptors {
		grouped[desc.Category] = append(grouped[desc.Category], desc)
	}

	c.JSON(http.StatusOK, gin.H{
		"nodeTypes": descriptors,
		"grouped":   grouped,
	})
}

// Get returns a single node descriptor by type.
// GET /api/node-types/:type
func (h *NodeTypesHandler) Get(c *gin.Context) {
	nodeType := c.Param("type")
	desc, ok := h.registry.GetDescriptor(nodeType)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "node type not found"})
		return
	}
	c.JSON(http.StatusOK, desc)
}
