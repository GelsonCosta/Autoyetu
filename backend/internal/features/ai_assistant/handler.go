package ai_assistant

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
)

// intEnv reads an integer environment variable with a fallback.
func intEnv(name string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}

// Handler handles AI Assistant HTTP & SSE requests
type Handler struct {
	service     *Service
	chatLimiter *rateLimiter
}

// NewHandler creates a new Handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		// One copilot request can cost several model calls, so the endpoint is rate limited per
		// user. AI_COPILOT_RATE_LIMIT overrides the default of 30 requests per minute.
		chatLimiter: newRateLimiter(intEnv("AI_COPILOT_RATE_LIMIT", 30), time.Minute),
	}
}

// ChatStream handles streaming conversation and graph generation via SSE
func (h *Handler) ChatStream(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	workflowID := c.Param("id")

	if !h.chatLimiter.Allow(fmt.Sprintf("%d", userID), time.Now()) {
		c.Header("Retry-After", "60")
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "demasiados pedidos ao copilot. Tenta novamente dentro de um minuto.",
		})
		return
	}

	var req domain.AssistantChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.WorkspaceID == "" {
		req.WorkspaceID = workspaceID
	}
	if req.WorkflowID == "" {
		req.WorkflowID = workflowID
	}

	// Prepare Server-Sent Events headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	eventChan := make(chan domain.StreamEvent, 64)

	go func() {
		_ = h.service.ProcessChatStream(c.Request.Context(), userID, req, eventChan)
	}()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case event, ok := <-eventChan:
			if !ok {
				return false
			}

			payloadBytes, _ := json.Marshal(event.Payload)
			fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event.Type, string(payloadBytes))
			c.Writer.Flush()
			return true
		}
	})
}

// GetWorkspaceContext provides credential metadata, capabilities and dynamic suggestions
func (h *Handler) GetWorkspaceContext(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	if workspaceID == "" {
		workspaceID = c.Query("workspaceId")
	}

	creds, _ := h.service.contextEnricher.GetWorkspaceCredentials(c.Request.Context(), workspaceID)

	suggested := make([]domain.SuggestedPrompt, 0)
	hasGoogle := false
	hasSlack := false
	for _, cr := range creds {
		t := strings.ToLower(cr.Type)
		if strings.Contains(t, "google") || strings.Contains(t, "sheets") {
			hasGoogle = true
		}
		if strings.Contains(t, "slack") {
			hasSlack = true
		}
	}

	if hasGoogle {
		suggested = append(suggested, domain.SuggestedPrompt{
			Title:       "Receber Webhook e Salvar no Google Sheets",
			Description: "Capturar dados via Webhook, validar e gravar em planilha Google",
			Prompt:      "Crie um workflow com Webhook POST que valide se o payload contém email, salve na planilha Google Sheets e retorne sucesso.",
			Category:    "Google Sheets",
		})
	}
	if hasSlack {
		suggested = append(suggested, domain.SuggestedPrompt{
			Title:       "Monitoramento HTTP com Alerta no Slack",
			Description: "Consultar endpoint a cada 15 min e alertar em caso de erro",
			Prompt:      "Crie um workflow agendado a cada 15 minutos com nó HTTP Request que verifique uma API e, se o status não for 200, envie mensagem no Slack.",
			Category:    "Slack",
		})
	}

	suggested = append(suggested,
		domain.SuggestedPrompt{
			Title:       "Fluxo Condicional (IF / Else)",
			Description: "Automação determinística com validação e bifurcação de caminhos",
			Prompt:      "Crie um workflow determinístico iniciado por Trigger Manual que consulte uma API de clientes, use um nó IF para verificar se o retorno tem dados, e execute ações diferentes para os ramos de sucesso e alternativa.",
			Category:    "Automação",
		},
		domain.SuggestedPrompt{
			Title:       "Agente Inteligente com Ferramentas",
			Description: "AI Agent autônomo com modelo de linguagem, memória e ferramentas",
			Prompt:      "Monte um Agente de IA com modelo de chat, buffer de memória para conversação e ferramentas conectadas para responder a solicitações.",
			Category:    "AI Agent",
		},
		domain.SuggestedPrompt{
			Title:       "Multi-Agente Modular (Supervisor + Especialista)",
			Description: "Agente supervisor delegando tarefas complexas para sub-workflows",
			Prompt:      "Crie uma arquitetura multi-agente em modo sub-workflow com um Supervisor central e um especialista dedicado para análise e processamento.",
			Category:    "Multi-Agente",
		},
	)

	// Derive the node list from the registry so the UI never advertises a type that does not exist.
	availableNodes := node_definition.AllowedNodeTypes(workspaceID)
	if len(availableNodes) == 0 {
		availableNodes = []string{
			"MANUAL_TRIGGER", "WEBHOOK_TRIGGER", "CRON_TRIGGER",
			"HTTP_REQUEST", "IF", "FILTER", "LOOP", "CODE",
			"AI_AGENT", "AI_TOOL_AGENT", "AI_MEMORY_WINDOW_BUFFER",
			"DEEPSEEK_CHAT_MODEL", "GEMINI_CHAT_MODEL", "OPENAI_CHAT_MODEL",
		}
	}

	c.JSON(http.StatusOK, domain.WorkspaceContextResponse{
		Credentials:      creds,
		AvailableNodes:   availableNodes,
		SuggestedPrompts: suggested,
	})
}

// ListConversations returns all copilot sessions for a workflow
func (h *Handler) ListConversations(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		workflowID = c.Query("workflowId")
	}

	convs, err := h.service.conversationRepo.ListConversations(c.Request.Context(), workflowID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, convs)
}

// GetConversation returns the message history of a specific session
func (h *Handler) GetConversation(c *gin.Context) {
	conversationID := c.Param("conversationId")
	msgs, err := h.service.conversationRepo.GetConversationHistory(c.Request.Context(), conversationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, msgs)
}

// RewindRequest is the payload of a "restore to this message" request.
type RewindRequest struct {
	// MessageID identifies the message directly.
	MessageID string `json:"messageId,omitempty"`
	// Index identifies the message by its 0-based position in the conversation, which is what a
	// client that keeps the thread locally can always provide.
	Index *int `json:"index,omitempty"`
}

// RewindConversation removes every message after the target one and returns the canvas snapshot to
// restore, so the editor can travel back in the conversation exactly like a chat rewind.
func (h *Handler) RewindConversation(c *gin.Context) {
	conversationID := c.Param("conversationId")

	var req RewindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var (
		message *domain.AIMessageDTO
		err     error
	)
	switch {
	case req.MessageID != "":
		message, err = h.service.conversationRepo.RewindConversation(c.Request.Context(), conversationID, req.MessageID)
	case req.Index != nil:
		message, err = h.service.conversationRepo.RewindConversationByIndex(c.Request.Context(), conversationID, *req.Index)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "indica 'messageId' ou 'index'"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": message,
		"canvas":  message.Canvas,
		"plan":    message.Plan,
	})
}

// MaterializeSubWorkflowsRequest carries the specialists of an applied plan.
type MaterializeSubWorkflowsRequest struct {
	Specs []domain.SubWorkflowSpec `json:"specs" binding:"required"`
}

// MaterializeSubWorkflows creates the child workflows of a plan the user decided to apply.
//
// Generation never persists child workflows, so discarding a plan leaves no orphans; this endpoint
// is called by the editor at apply time.
func (h *Handler) MaterializeSubWorkflows(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	if workspaceID == "" {
		workspaceID = c.Query("workspaceId")
	}
	userID := c.GetUint("userID")

	var req MaterializeSubWorkflowsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := h.service.MaterializeSubWorkflows(c.Request.Context(), workspaceID, userID, req.Specs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"created": results,
			"partial": len(results) > 0,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"subWorkflows": results})
}

// Metrics exposes the copilot telemetry counters.
func (h *Handler) Metrics(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.Telemetry().Snapshot())
}
