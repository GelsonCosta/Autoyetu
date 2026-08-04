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

// List returns all registered node descriptors.
// GET /api/node-types
// Query params:
//
//	?search=texto  → busca textual em todos os nodes (displayName, description, tags)
//	?flat=true     → retorna apenas uma lista flat de nodes (sem a árvore hierárquica)
func (h *NodeTypesHandler) List(c *gin.Context) {
	search := c.Query("search")
	flat := c.Query("flat") == "true"

	// 1. Modo Busca (Search)
	if search != "" {
		results := h.registry.SearchNodes(search)
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": results,
			"total":     len(results),
		})
		return
	}

	// 2. Modo Lista Plana (Flat)
	if flat {
		descriptors := h.registry.AllDescriptors()
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": descriptors,
		})
		return
	}

	// 3. Modo Padrão: Retorna a árvore hierárquica completa (4 níveis)
	tree := h.registry.GetHierarchyTree()

	// Mantemos AllDescriptors também para retrocompatibilidade com possíveis
	// componentes antigos do frontend que esperavam uma lista plana.
	descriptors := h.registry.AllDescriptors()

	c.JSON(http.StatusOK, gin.H{
		"hierarchy":  tree,
		"nodeTypes":  descriptors,
		"totalNodes": len(descriptors),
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

// ListIntegrations returns only the available integrations (Level 1),
// grouped by their Root Category (Level 0).
// GET /api/node-types/integrations
func (h *NodeTypesHandler) ListIntegrations(c *gin.Context) {
	tree := h.registry.GetHierarchyTree()

	// Para facilitar o frontend, retornamos as integrações com o ID da sua categoria raiz
	type IntegrationWithRoot struct {
		node_definition.Integration
		RootCategoryID string `json:"rootCategoryId"`
	}

	var integrations []IntegrationWithRoot

	for _, rootCat := range tree.RootCategories {
		for _, integ := range rootCat.Integrations {
			integrations = append(integrations, IntegrationWithRoot{
				Integration:    integ.Integration,
				RootCategoryID: rootCat.ID,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"integrations": integrations,
	})
}

// ListGroups returns the action groups (Level 2) for a specific integration.
// GET /api/node-types/integrations/:integrationId/groups
func (h *NodeTypesHandler) ListGroups(c *gin.Context) {
	integID := c.Param("integrationId")
	tree := h.registry.GetHierarchyTree()

	// Percorre a árvore para encontrar a integração solicitada
	for _, rootCat := range tree.RootCategories {
		for _, integ := range rootCat.Integrations {
			if integ.ID == integID {
				c.JSON(http.StatusOK, gin.H{
					"groups": integ.Groups,
				})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "integration not found"})
}
