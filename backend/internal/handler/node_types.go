package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NodeTypesHandler serves node type descriptors to the frontend.
type NodeTypesHandler struct {
	registry *node_definition.NodeRegistry
	db       *gorm.DB
}

func NewNodeTypesHandler(registry *node_definition.NodeRegistry, db *gorm.DB) *NodeTypesHandler {
	return &NodeTypesHandler{registry: registry, db: db}
}

// getActiveCustomNodeDescriptors queries active CustomNode records directly from PostgreSQL.
func (h *NodeTypesHandler) getActiveCustomNodeDescriptors(workspaceID string) []node_definition.NodeDescriptor {
	if h.db == nil {
		return nil
	}

	var customNodes []model.CustomNode
	query := h.db.Where("active_version > 0")
	if workspaceID != "" {
		query = query.Where("workspace_id = ? OR is_native = ?", workspaceID, true)
	}
	if err := query.Find(&customNodes).Error; err != nil {
		return nil
	}

	result := make([]node_definition.NodeDescriptor, 0, len(customNodes))
	for _, cn := range customNodes {
		var desc node_definition.NodeDescriptor
		if b, err := json.Marshal(cn.Descriptor); err == nil {
			_ = json.Unmarshal(b, &desc)
		}
		if cn.Name != "" {
			desc.DisplayName = cn.Name
		}
		if cn.ActiveVersion > 0 {
			desc.Version = cn.ActiveVersion
		}
		if desc.Type == "" || h.registry.IsBuiltin(desc.Type) {
			cleanSlug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(cn.Name, "_"))
			if cleanSlug == "" {
				cleanSlug = "NODE"
			}
			shortID := cn.ID
			if len(shortID) >= 8 {
				shortID = shortID[:8]
			}
			if cn.IsNative {
				desc.Type = fmt.Sprintf("NATIVE_%s_%s", cleanSlug, shortID)
			} else {
				desc.Type = fmt.Sprintf("CUSTOM_%s_%s", cleanSlug, shortID)
			}
		}
		if !cn.IsNative {
			if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
				desc.Type = "CUSTOM_" + desc.Type
			}
			desc.IsCustom = true
			desc.WorkspaceID = cn.WorkspaceID
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
		} else {
			if !strings.HasPrefix(desc.Type, "NATIVE_") && desc.Type != "" {
				desc.Type = "NATIVE_" + desc.Type
			}
			desc.IsCustom = false
			desc.WorkspaceID = ""
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "action"
			}
		}
		if cn.IntegrationID != "" {
			desc.IntegrationID = cn.IntegrationID
		}
		if cn.GroupID != "" {
			desc.GroupID = cn.GroupID
		}

		if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			if cn.IsNative {
				desc.IntegrationID = slug
			} else {
				desc.IntegrationID = "custom_" + slug
			}
		}
		if desc.GroupID == "" {
			if cn.IsNative {
				desc.GroupID = desc.IntegrationID + "_actions"
			} else {
				desc.GroupID = desc.IntegrationID + "_custom_actions"
			}
		}
		result = append(result, desc)
	}
	return result
}

// getAllDescriptors combines static built-in descriptors with live PostgreSQL custom node descriptors.
func (h *NodeTypesHandler) getAllDescriptors(workspaceID string) []node_definition.NodeDescriptor {
	builtins := h.registry.BuiltinDescriptors()
	customs := h.getActiveCustomNodeDescriptors(workspaceID)

	seenType := make(map[string]bool)
	seenName := make(map[string]bool)
	combined := make([]node_definition.NodeDescriptor, 0, len(builtins)+len(customs))

	for _, d := range builtins {
		key := strings.ToLower(d.Type)
		nameKey := strings.ToLower(strings.TrimSpace(d.DisplayName))
		if !seenType[key] {
			seenType[key] = true
			if nameKey != "" {
				seenName[nameKey] = true
			}
			combined = append(combined, d)
		}
	}
	for _, d := range customs {
		key := strings.ToLower(d.Type)
		nameKey := strings.ToLower(strings.TrimSpace(d.DisplayName))
		if !seenType[key] && (nameKey == "" || !seenName[nameKey]) {
			seenType[key] = true
			if nameKey != "" {
				seenName[nameKey] = true
			}
			combined = append(combined, d)
		}
	}
	return combined
}

// List returns all registered and active custom node descriptors.
// GET /api/node-types
func (h *NodeTypesHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	flat := c.Query("flat") == "true"

	descriptors := h.getAllDescriptors(workspaceID)

	// 1. Modo Busca (Search)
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

	// 2. Modo Lista Plana (Flat)
	if flat {
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": descriptors,
		})
		return
	}

	// 3. Modo Padrão: Retorna a árvore hierárquica completa (4 níveis)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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
	workspaceID := c.GetString("workspaceID")

	if desc, ok := h.registry.GetDescriptor(nodeType); ok {
		c.JSON(http.StatusOK, desc)
		return
	}

	customs := h.getActiveCustomNodeDescriptors(workspaceID)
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
func (h *NodeTypesHandler) ListIntegrations(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	descriptors := h.getAllDescriptors(workspaceID)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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
	workspaceID := c.GetString("workspaceID")
	descriptors := h.getAllDescriptors(workspaceID)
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
func (h *NodeTypesHandler) GetResourceOptions(c *gin.Context) {
	resourceType := c.Query("type")
	credentialID := c.Query("credentialId")
	workspaceID := c.GetString("workspaceID")

	if resourceType == "" || credentialID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type e credentialId são obrigatórios"})
		return
	}

	// 1. Buscar credencial na BD (com isolamento por workspace)
	var cred model.Credential
	if err := h.db.Where("id = ? AND workspace_id = ?", credentialID, workspaceID).First(&cred).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Credencial não encontrada"})
		return
	}

	// 2. Buscar o fetcher registrado no ResourceRegistry
	fetcher, ok := node_definition.GetResourceFetcher(resourceType)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Recurso dinâmico não suportado"})
		return
	}

	// 3. Coletar todos os query params para passar ao fetcher (ex: spreadsheetId, sheetName)
	params := make(map[string]any)
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}

	// 4. Executar a busca na API externa
	options, err := fetcher(c.Request.Context(), h.db, &cred, params)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Erro ao buscar recursos: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"options": options})
}


