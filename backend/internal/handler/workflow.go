package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gin-gonic/gin"
)

type WorkflowHandler struct {
	workflowService *service.WorkflowService
}

func NewWorkflowHandler(workflowService *service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{
		workflowService: workflowService,
	}
}

func (h *WorkflowHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	var req struct {
		Name     string  `json:"name" binding:"required,min=2,max=255"`
		FolderID *string `json:"folder_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.workflowService.Create(service.CreateWorkflowInput{
		Name:        req.Name,
		FolderID:    req.FolderID,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("search"))
	folderID := c.Query("folder_id")
	all := c.Query("all") == "true" || folderID == "all" || folderID == "*"

	workflows, total, folderPaths, err := h.workflowService.List(workspaceID, roleStr, page, limit, search, folderID, all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao listar workflows"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflows":    workflows,
		"page":         page,
		"limit":        limit,
		"total":        total,
		"totalPages":   (total + int64(limit) - 1) / int64(limit),
		"folder_paths": folderPaths,
	})
}

func (h *WorkflowHandler) Get(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)
	id := c.Param("id")

	workflow, err := h.workflowService.Get(id, workspaceID, roleStr, c.Query("version"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req struct {
		Name          *string            `json:"name"`
		WebhookSecret *string            `json:"webhook_secret"`
		Nodes         []model.Node       `json:"nodes"`
		Connections   []model.Connection `json:"connections"`
		FolderID      *string            `json:"folder_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, warnings, err := h.workflowService.Update(id, workspaceID, userID, req.Name, req.WebhookSecret, req.FolderID, req.Nodes, req.Connections)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "prefixo reservado") || strings.Contains(err.Error(), "palavra reservada") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow": workflow,
		"warnings": warnings,
	})
}

func (h *WorkflowHandler) Publish(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req struct {
		Version int `json:"version"`
	}
	_ = c.ShouldBindJSON(&req)

	workflow, err := h.workflowService.Publish(id, workspaceID, req.Version)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") || strings.Contains(err.Error(), "não encontrada") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "workflow publicado com sucesso",
		"workflow": workflow,
	})
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	if err := h.workflowService.Delete(id, workspaceID); err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workflow removido com sucesso"})
}

func (h *WorkflowHandler) ListVersions(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	versions, err := h.workflowService.ListVersions(id, workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"versions": versions})
}

func (h *WorkflowHandler) RestoreVersion(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")
	versionID := c.Param("versionId")

	workflow, err := h.workflowService.RestoreVersion(id, workspaceID, versionID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Versão restaurada com sucesso no rascunho",
		"workflow": workflow,
	})
}
