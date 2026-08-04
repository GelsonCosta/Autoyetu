package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomNodeHandler struct {
	db       *gorm.DB
	registry *node_definition.NodeRegistry
	engine   *orchestrator.Engine
}

func NewCustomNodeHandler(db *gorm.DB, registry *node_definition.NodeRegistry, engine *orchestrator.Engine) *CustomNodeHandler {
	return &CustomNodeHandler{db: db, registry: registry, engine: engine}
}

func (h *CustomNodeHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID") // ADICIONADO

	var input struct {
		Name            string               `json:"name" binding:"required"`
		Type            model.CustomNodeType `json:"type" binding:"required"`
		Descriptor      model.JSON           `json:"descriptor" binding:"required"`
		ExecutionConfig model.JSON           `json:"execution_config" binding:"required"`
		IsPublic        bool                 `json:"is_public"`
		IntegrationID   string               `json:"integration_id"`
		GroupID         string               `json:"group_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	var desc node_definition.NodeDescriptor
	if bDesc, err := json.Marshal(input.Descriptor); err == nil {
		_ = json.Unmarshal(bDesc, &desc)
	}

	targetType := desc.Type
	if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" {
		slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(input.Name, "_"))
		if slug == "" {
			slug = "NODE"
		}
		shortID := strings.ToUpper(uuid.New().String()[:8])
		targetType = fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
	} else if !strings.HasPrefix(targetType, "CUSTOM_") {
		targetType = "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
	}

	// Check collision with built-in system nodes
	if _, isBuiltin := h.registry.GetDescriptor(strings.TrimPrefix(targetType, "CUSTOM_")); isBuiltin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador reservado por nós nativos do sistema"})
		return
	}

	desc.Type = targetType
	desc.IsCustom = true
	if desc.RootCategoryID == "" {
		desc.RootCategoryID = "custom"
	}
	bDescUpdated, _ := json.Marshal(desc)
	var mapDesc model.JSON
	_ = json.Unmarshal(bDescUpdated, &mapDesc)

	customNode := model.CustomNode{
		ID:              uuid.New().String(),
		UserID:          userID,
		WorkspaceID:     workspaceID,
		Name:            input.Name,
		Type:            input.Type,
		Descriptor:      mapDesc,
		ExecutionConfig: input.ExecutionConfig,
		IsPublic:        input.IsPublic,
		IntegrationID:   input.IntegrationID,
		GroupID:         input.GroupID,
	}

	if err := h.db.Create(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar custom node"})
		return
	}

	h.registerCustomNode(customNode)
	c.JSON(http.StatusCreated, customNode)
}

func (h *CustomNodeHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	var customNodes []model.CustomNode
	if err := h.db.Where("workspace_id = ? OR is_public = ?", workspaceID, true).Find(&customNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar custom nodes"})
		return
	}

	c.JSON(http.StatusOK, customNodes)
}

func (h *CustomNodeHandler) Get(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_public = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) Update(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	var input struct {
		Name            string               `json:"name"`
		Type            model.CustomNodeType `json:"type"`
		Descriptor      model.JSON           `json:"descriptor"`
		ExecutionConfig model.JSON           `json:"execution_config"`
		IsPublic        bool                 `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if input.Name != "" {
		updates["name"] = input.Name
	}
	if input.Type != "" {
		updates["type"] = input.Type
	}
	if input.Descriptor != nil {
		var desc node_definition.NodeDescriptor
		if bDesc, err := json.Marshal(input.Descriptor); err == nil {
			_ = json.Unmarshal(bDesc, &desc)
			if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
				desc.Type = "CUSTOM_" + desc.Type
			}
			desc.IsCustom = true
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
			bDescUpdated, _ := json.Marshal(desc)
			var mapDesc model.JSON
			_ = json.Unmarshal(bDescUpdated, &mapDesc)
			updates["descriptor"] = mapDesc
		} else {
			updates["descriptor"] = input.Descriptor
		}
	}
	if input.ExecutionConfig != nil {
		updates["execution_config"] = input.ExecutionConfig
	}
	updates["is_public"] = input.IsPublic

	if err := h.db.Model(&customNode).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar custom node"})
		return
	}

	h.db.First(&customNode, id)
	h.registerCustomNode(customNode)
	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if err := h.db.Delete(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao eliminar custom node"})
		return
	}

	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(customNode.Descriptor)
	if err := json.Unmarshal(b, &desc); err == nil && desc.Type != "" {
		h.registry.UnregisterCustom(desc.Type)
		if h.engine != nil {
			h.engine.Unregister(desc.Type)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Custom node eliminado com sucesso"})
}

func (h *CustomNodeHandler) registerCustomNode(cn model.CustomNode) {
	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(cn.Descriptor)
	_ = json.Unmarshal(b, &desc)

	if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
		desc.Type = "CUSTOM_" + desc.Type
	}
	desc.IsCustom = true
	if desc.RootCategoryID == "" {
		desc.RootCategoryID = "custom"
	}

	// Injeta hierarquia do custom node
	if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
		desc.IntegrationID = cn.IntegrationID
		if desc.IntegrationID == "" || desc.IntegrationID == "custom_integration" || desc.IntegrationID == "custom" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			desc.IntegrationID = "custom_" + slug
		}
	}
	if desc.GroupID == "" {
		desc.GroupID = cn.GroupID
		if desc.GroupID == "" {
			desc.GroupID = desc.IntegrationID + "_custom_actions"
		}
	}
	bConfig, _ := json.Marshal(cn.ExecutionConfig)
	var exec orchestrator.Executor
	if cn.Type == model.CustomNodeExpr {
		exec = executors.NewExprTransformExecutor(bConfig)
	} else {
		exec = executors.NewCustomHTTPExecutor(bConfig)
	}
	h.registry.RegisterCustom(desc, exec)
	if h.engine != nil {
		h.engine.Register(desc.Type, exec)
	}
}
