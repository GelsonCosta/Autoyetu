package node_catalog

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service  *Service
	registry *node_definition.NodeRegistry
}

func NewHandler(service *Service, registry *node_definition.NodeRegistry) *Handler {
	return &Handler{
		service:  service,
		registry: registry,
	}
}

// List returns all registered and active custom node descriptors.
// GET /api/node-types
func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	flat := c.Query("flat") == "true"

	descriptors := h.service.GetAllDescriptors(workspaceID)

	if search != "" {
		var results []node_definition.NodeDescriptor
		for _, d := range descriptors {
			nameMatch := strings.Contains(strings.ToLower(d.DisplayName), search)
			descMatch := strings.Contains(strings.ToLower(d.Description), search)
			typeMatch := strings.Contains(strings.ToLower(d.Type), search)
			tagMatch := false
			for _, tag := range d.Tags {
				if strings.Contains(strings.ToLower(tag), search) {
					tagMatch = true
					break
				}
			}
			if nameMatch || descMatch || typeMatch || tagMatch {
				results = append(results, d)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": results,
			"total":     len(results),
		})
		return
	}

	if flat {
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": descriptors,
		})
		return
	}

	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

	c.JSON(http.StatusOK, gin.H{
		"hierarchy":  tree,
		"nodeTypes":  descriptors,
		"totalNodes": len(descriptors),
	})
}

// Get returns a single node descriptor by type.
// GET /api/node-types/:type
func (h *Handler) Get(c *gin.Context) {
	nodeType := c.Param("type")
	workspaceID := c.GetString("workspaceID")

	if desc, ok := h.registry.GetDescriptor(nodeType); ok {
		c.JSON(http.StatusOK, desc)
		return
	}

	customs := h.service.GetActiveCustomNodeDescriptors(workspaceID)
	for _, desc := range customs {
		if desc.Type == nodeType {
			c.JSON(http.StatusOK, desc)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "node type not found"})
}

// ListIntegrations returns only the available integrations (Level 1),
// grouped by their Root Category (Level 0).
// GET /api/node-types/integrations
func (h *Handler) ListIntegrations(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	descriptors := h.service.GetAllDescriptors(workspaceID)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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
func (h *Handler) ListGroups(c *gin.Context) {
	integID := c.Param("integrationId")
	workspaceID := c.GetString("workspaceID")
	descriptors := h.service.GetAllDescriptors(workspaceID)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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

// GetResourceOptions carrega opções dinâmicas de APIs externas (ex: labels do Gmail, drafts, etc.)
// GET /api/node-types/resources?type=gmail_labels&credentialId=123
func (h *Handler) GetResourceOptions(c *gin.Context) {
	resourceType := c.Query("type")
	credentialID := c.Query("credentialId")
	workspaceID := c.GetString("workspaceID")

	if resourceType == "" || credentialID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type e credentialId são obrigatórios"})
		return
	}

	params := make(map[string]any)
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}

	options, err := h.service.FetchResourceOptions(c.Request.Context(), resourceType, credentialID, workspaceID, params)
	if err != nil {
		if err.Error() == "Credencial não encontrada" || err.Error() == "Recurso dinâmico não suportado" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Erro ao buscar recursos: %v", err)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"options": options})
}

// GetSuggestions returns variables and functions available for intellisense
func (h *Handler) GetSuggestions(c *gin.Context) {
	workflowID := c.Query("workflowId")
	nodeID := c.Query("nodeId")

	variables, functions := h.service.BuildTemplateSuggestions(workflowID, nodeID)

	c.JSON(http.StatusOK, gin.H{
		"variables": variables,
		"functions": functions,
	})
}
