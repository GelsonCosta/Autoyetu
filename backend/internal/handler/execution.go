package handler

import (
	"net/http"
	"strconv"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ExecutionHandler struct {
	db   *gorm.DB
	pool *orchestrator.WorkerPool
}

func NewExecutionHandler(db *gorm.DB, pool *orchestrator.WorkerPool) *ExecutionHandler {
	return &ExecutionHandler{db: db, pool: pool}
}

// List - Lista apenas as execuções do Workspace atual com filtro opcional por estado
func (h *ExecutionHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var query *gorm.DB
	var countQuery *gorm.DB

	if userRole == "admin" && (workspaceID == "system" || workspaceID == "") {
		query = h.db.
			Preload("Workflow").
			Joins("JOIN workflows ON workflows.id = executions.workflow_id")
		countQuery = h.db.
			Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id")
	} else {
		query = h.db.
			Preload("Workflow").
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
		countQuery = h.db.
			Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
	}

	if status != "" && status != "all" {
		query = query.Where("executions.status = ?", status)
		countQuery = countQuery.Where("executions.status = ?", status)
	}

	var executions []model.Execution
	query.
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&executions)

	var total int64
	countQuery.Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"executions": executions,
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": (total + int64(limit) - 1) / int64(limit),
	})
}

// Get - Busca detalhes de uma execução garantindo isolamento estrito
func (h *ExecutionHandler) Get(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var execution model.Execution
	if err := h.db.
		Preload("Workflow").
		Where("id = ?", id).
		First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	// Verificação de posse por Workspace
	if execution.Workflow.WorkspaceID != workspaceID {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	if execution.UserID != userID {
		if role == "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Administradores não têm acesso aos inputs e outputs confidenciais das execuções dos utilizadores.",
			})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	c.JSON(http.StatusOK, execution)
}

// Resume - Retoma uma execução pausada (WAIT_APPROVAL)
func (h *ExecutionHandler) Resume(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var execution model.Execution
	if err := h.db.Where("id = ?", id).First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	// Acesso restrito ao Workspace
	var wf model.Workflow
	if err := h.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	if execution.UserID != userID {
		if role == "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Administradores não podem retomar execuções de utilizadores."})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	if execution.Status != "PAUSED" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "execução não está pausada"})
		return
	}

	// Marca como aprovada e voltar a QUEUE
	if err := h.db.Model(&execution).Updates(map[string]any{
		"resume_approved": true,
		"status":          "QUEUED",
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao aprovar execução"})
		return
	}

	if h.pool == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "worker pool indisponível"})
		return
	}

	// Re-enfileirar o job. O engine vai ver que resume_approved=true e prosseguir.
	submitted := h.pool.Submit(orchestrator.Job{
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		UserID:      execution.UserID,
		WorkspaceID: workspaceID,
	})
	if !submitted {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "fila Redis cheia ou indisponível"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "execução retomada com sucesso"})
}
