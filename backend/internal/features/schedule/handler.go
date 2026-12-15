package schedule

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateSchedule(c *gin.Context) {
	workflowID := c.Param("id")

	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sched, err := h.service.CreateSchedule(workflowID, c.GetString("workspaceID"), req.CronExpr)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		} else if err.Error() == "expressão cron inválida" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar agendamento"})
		}
		return
	}

	c.JSON(http.StatusCreated, sched)
}

func (h *Handler) DeleteSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteSchedule(id, c.GetString("workspaceID")); err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "agendamento não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao eliminar agendamento"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "agendamento eliminado"})
}

func (h *Handler) ListSchedules(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	result := h.service.ListSchedules(workspaceID, roleStr, page, limit)

	c.JSON(http.StatusOK, gin.H{
		"schedules":  result.Schedules,
		"page":       result.Page,
		"limit":      result.Limit,
		"total":      result.Total,
		"totalPages": result.TotalPages,
	})
}
