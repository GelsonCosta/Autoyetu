package handler

import (
	"net/http"
	"strconv"

	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

type ScheduleHandler struct {
	scheduler *scheduler.Scheduler
}

func NewScheduleHandler(sched *scheduler.Scheduler) *ScheduleHandler {
	return &ScheduleHandler{scheduler: sched}
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	workflowID := c.Param("id")

	var req struct {
		CronExpr string `json:"cron_expr" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := cron.ParseStandard(req.CronExpr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "expressão cron inválida"})
		return
	}

	sched, err := h.scheduler.AddSchedule(workflowID, req.CronExpr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar agendamento"})
		return
	}

	c.JSON(http.StatusCreated, sched)
}

func (h *ScheduleHandler) DeleteSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := h.scheduler.RemoveSchedule(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao eliminar agendamento"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "agendamento eliminado"})
}

func (h *ScheduleHandler) ListSchedules(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	result := h.scheduler.ListPaginated(workspaceID, roleStr, page, limit)

	c.JSON(http.StatusOK, gin.H{
		"schedules":  result.Schedules,
		"page":       result.Page,
		"limit":      result.Limit,
		"total":      result.Total,
		"totalPages": result.TotalPages,
	})
}
