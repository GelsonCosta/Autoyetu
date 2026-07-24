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
	executionID := c.Param("id")

	// Verificar ownership da execução
	var execution model.Execution
	if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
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
