package handler

import (
	"net/http"
	"strconv"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ExecutionHandler struct {
	db *gorm.DB
}

func NewExecutionHandler(db *gorm.DB) *ExecutionHandler {
	return &ExecutionHandler{db: db}
}

// List - Lista apenas as execuções do próprio utilizador autenticado
func (h *ExecutionHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var executions []model.Execution
	h.db.
		Preload("Workflow").
		Where("user_id = ?", userID).
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&executions)

	var total int64
	h.db.
		Model(&model.Execution{}).
		Where("user_id = ?", userID).
		Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"executions": executions,
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": (total + int64(limit) - 1) / int64(limit),
	})
}

// Get - Busca detalhes de uma execução garantindo isolamento estrito
// O utilizador só pode ver a sua própria execução. O Admin é impedido por privacidade.
func (h *ExecutionHandler) Get(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	id := c.Param("id")

	var execution model.Execution
	if err := h.db.
		Preload("Workflow").
		Where("id = ?", id).
		First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	// Isolamento Estrito: O utilizador comum só pode ver suas próprias execuções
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
