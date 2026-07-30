package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LogHandler struct {
    db *gorm.DB
}

func NewLogHandler(db *gorm.DB) *LogHandler {
    return &LogHandler{db: db}
}

func (h *LogHandler) GetExecutionLogs(c *gin.Context) {
    userID := c.GetUint("userID")
    role, _ := c.Get("userRole")
    workspaceID := c.GetString("workspaceID")
    executionID := c.Param("id")

    var execution model.Execution
    if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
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
            c.JSON(http.StatusForbidden, gin.H{"error": "Administradores não têm acesso aos logs confidenciais de execuções dos utilizadores."})
            return
        }
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    var logs []model.ExecutionLog
    h.db.Where("execution_id = ?", executionID).
        Order("created_at ASC").
        Find(&logs)

    c.JSON(http.StatusOK, gin.H{"logs": logs})
}

type UpdateNodeNameRequest struct {
    NodeName string `json:"node_name" binding:"required"`
}

func (h *LogHandler) UpdateNodeName(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    executionID := c.Param("id")
    nodeID := c.Param("nodeId")

    var execution model.Execution
    if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    var wf model.Workflow
    if err := h.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    if execution.UserID != userID {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    var req UpdateNodeNameRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "node_name é obrigatório"})
        return
    }

    result := h.db.Model(&model.ExecutionLog{}).
        Where("execution_id = ? AND node_id = ?", executionID, nodeID).
        Update("node_name", req.NodeName)

    if result.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "node não encontrado nos logs"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "nome atualizado com sucesso"})
}