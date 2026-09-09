package metrics

import (
	"fmt"
	"net/http"
	"time"

	json "github.com/goccy/go-json"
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
	if workspaceID == "" {
		workspaceID = c.Query("workspace_id")
	}
	if workspaceID == "" {
		workspaceID = c.Query("workspaceId")
	}
	if workspaceID == "" {
		if cookie, err := c.Cookie("x-workspace-id"); err == nil && cookie != "" {
			workspaceID = cookie
		}
	}
	ctx := c.Request.Context()

	if role == "admin" && (workspaceID == "" || workspaceID == "system") {
		data := h.service.GetAdminMetrics(ctx)
		c.JSON(http.StatusOK, data)
		return
	}

	data := h.service.GetUserMetrics(ctx, workspaceID)
	c.JSON(http.StatusOK, data)
}

// StreamMetrics establishes a real-time SSE stream sending metrics updates
func (h *Handler) StreamMetrics(c *gin.Context) {
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	if workspaceID == "" {
		workspaceID = c.Query("workspace_id")
	}
	if workspaceID == "" {
		workspaceID = c.Query("workspaceId")
	}
	if workspaceID == "" {
		if cookie, err := c.Cookie("x-workspace-id"); err == nil && cookie != "" {
			workspaceID = cookie
		}
	}
	ctx := c.Request.Context()

	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache, no-transform")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.Flush()

	sendMetrics := func() error {
		var data any
		if role == "admin" && (workspaceID == "" || workspaceID == "system") {
			data = h.service.GetAdminMetrics(ctx)
		} else {
			data = h.service.GetUserMetrics(ctx, workspaceID)
		}

		payload, err := json.Marshal(data)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(c.Writer, "data: %s\n\n", string(payload))
		if err != nil {
			return err
		}
		c.Writer.Flush()
		return nil
	}

	// 1. Send initial snapshot immediately
	if err := sendMetrics(); err != nil {
		return
	}

	// 2. Ticker every 1.5 seconds for live real-time updates
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Client disconnected (tab closed or navigated away)
			return
		case <-ticker.C:
			if err := sendMetrics(); err != nil {
				return
			}
		}
	}
}
