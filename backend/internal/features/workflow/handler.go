package workflow

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, err := h.service.Create(CreateWorkflowInput{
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

func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("search"))
	folderID := c.Query("folder_id")
	all := c.Query("all") == "true" || folderID == "all" || folderID == "*"

	workflows, total, folderPaths, err := h.service.List(workspaceID, roleStr, page, limit, search, folderID, all)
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

func (h *Handler) Get(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)
	id := c.Param("id")

	workflow, err := h.service.Get(id, workspaceID, roleStr, c.Query("version"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, workflow)
}

func (h *Handler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow, warnings, err := h.service.Update(id, workspaceID, userID, req.Name, req.WebhookSecret, req.FolderID, req.Nodes, req.Connections)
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

func (h *Handler) Publish(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req PublishWorkflowRequest
	_ = c.ShouldBindJSON(&req)

	workflow, err := h.service.Publish(id, workspaceID, req.Version)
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

func (h *Handler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	if err := h.service.Delete(id, workspaceID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}

func (h *Handler) ListVersions(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	versions, err := h.service.ListVersions(id, workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"versions": versions})
}

func (h *Handler) RestoreVersion(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")
	versionId := c.Param("versionId")

	workflow, err := h.service.RestoreVersion(id, workspaceID, versionId, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "versão restaurada com sucesso",
		"workflow": workflow,
	})
}
