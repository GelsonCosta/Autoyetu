package node_assistant

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/ratelimit"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
)

type Handler struct {
	service     *Service
	chatLimiter *ratelimit.Limiter
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		// Its own budget, not shared with the workflow copilot: authoring a node is a heavier turn
		// and one of them running dry should not silence the other.
		chatLimiter: ratelimit.NewLimiter(20, time.Minute),
	}
}

// ChatStream authors a node definition over SSE, in the same wire format as the workflow copilot so
// the frontend can reuse its stream reader.
func (h *Handler) ChatStream(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	if !h.chatLimiter.Allow(fmt.Sprintf("%d", userID), time.Now()) {
		c.Header("Retry-After", "60")
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "demasiados pedidos ao copilot. Tenta novamente dentro de um minuto.",
		})
		return
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	eventChan := make(chan domain.StreamEvent, 64)

	go func() {
		defer close(eventChan)
		h.service.Process(c.Request.Context(), userID, workspaceID, req, eventChan)
	}()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case event, ok := <-eventChan:
			if !ok {
				return false
			}
			payload, _ := json.Marshal(event.Payload)
			fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event.Type, string(payload))
			c.Writer.Flush()
			return true
		}
	})
}

// DescriptorSchema serves the contract the editor validates the descriptor JSON tab against.
//
// Served rather than copied into the frontend so there is one owner: the schema was previously
// hand-written in TypeScript only, and had already drifted from what the form can render.
func (h *Handler) DescriptorSchema(c *gin.Context) {
	c.JSON(http.StatusOK, DescriptorSchema())
}

// ListConversations returns the threads for one node, newest first.
func (h *Handler) ListConversations(c *gin.Context) {
	scope := domain.ConversationScope{
		Kind:   model.ConversationScopeNode,
		NodeID: c.Query("nodeId"),
	}
	conversations, err := h.service.ConversationRepository().ListConversations(c.Request.Context(), scope)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"conversations": conversations})
}

// GetConversation returns one thread with its messages, so the editor can pick up where it left off.
func (h *Handler) GetConversation(c *gin.Context) {
	messages, err := h.service.ConversationRepository().GetConversationHistory(c.Request.Context(), c.Param("conversationId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

// RewindConversation drops every turn after the target one and returns it, so the editor can be put
// back to the node definition it produced.
func (h *Handler) RewindConversation(c *gin.Context) {
	var body struct {
		MessageID string `json:"messageId"`
		Index     *int   `json:"index"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	repo := h.service.ConversationRepository()
	conversationID := c.Param("conversationId")

	var (
		message *domain.AIMessageDTO
		err     error
	)
	if body.MessageID != "" {
		message, err = repo.RewindConversation(c.Request.Context(), conversationID, body.MessageID)
	} else if body.Index != nil {
		message, err = repo.RewindConversationByIndex(c.Request.Context(), conversationID, *body.Index)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "é preciso messageId ou index"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": message})
}

// DeleteConversation is "new conversation": the thread is removed and the editor starts over.
func (h *Handler) DeleteConversation(c *gin.Context) {
	if err := h.service.DeleteConversation(c.Request.Context(), c.Param("conversationId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// CanSearch reports whether this deployment has a search backend, so the editor hides the toggle
// rather than offering something that cannot work.
func (h *Handler) CanSearch(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"canSearch": h.service.CanSearch(),
	})
}
