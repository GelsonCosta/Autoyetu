package schedule

import "github.com/gin-gonic/gin"

func RegisterRoutes(protected *gin.RouterGroup, handler *Handler) {
	protected.POST("/workflows/:id/schedule", handler.CreateSchedule)
	protected.GET("/schedules", handler.ListSchedules)
	protected.DELETE("/schedules/:id", handler.DeleteSchedule)
}
