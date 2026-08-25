package metrics

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetMetrics(c *gin.Context) {
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	ctx := context.Background()

	if role == "admin" {
		data := h.service.GetAdminMetrics(ctx)
		c.JSON(http.StatusOK, data)
		return
	}

	data := h.service.GetUserMetrics(workspaceID)
	c.JSON(http.StatusOK, data)
}
