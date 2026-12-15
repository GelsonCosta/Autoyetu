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
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/ratelimit"
	"github.com/gelsoncosta/autoyetu/internal/model"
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
	chatLimiter *ratelimit.Limiter
}

// NewHandler creates a new Handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		// One copilot request can cost several model calls, so the endpoint is rate limited per
		// user. AI_COPILOT_RATE_LIMIT overrides the default of 30 requests per minute.
		chatLimiter: ratelimit.NewLimiter(intEnv("AI_COPILOT_RATE_LIMIT", 30), time.Minute),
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

	// O workspace vem sempre do middleware, que já verificou a pertença. Aceitar o
	// do corpo deixava um utilizador usar as credenciais de outro workspace.
	req.WorkspaceID = workspaceID
	if req.WorkflowID == "" {
		req.WorkflowID = workflowID
	}
	if req.WorkflowID != "" && !h.service.WorkflowInWorkspace(req.WorkflowID, workspaceID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}
	if req.ConversationID != "" {
		if exists, ok := h.service.ConversationInWorkspace(req.ConversationID, workspaceID); exists && !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "conversa não encontrada"})
			return
		}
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
			Title:       "Multi-Agente (Supervisor + Especialista)",
			Description: "Agente supervisor delegando tarefas complexas a um sub-agente especialista",
			Prompt:      "Crie uma arquitetura multi-agente no mesmo canvas: um supervisor central que delega as tarefas de análise a um sub-agente especialista ligado à sua porta de ferramentas.",
			Category:    "Multi-Agente",
		},
	)

	// Derive the node list from the registry so the UI never advertises a type that does not exist.
	availableNodes := node_definition.AllowedNodeTypes(workspaceID)
	if len(availableNodes) == 0 {
		availableNodes = []string{
			"MANUAL_TRIGGER", "WEBHOOK_TRIGGER", "CRON_TRIGGER",
			"HTTP_REQUEST", "IF", "FILTER", "LOOP", "CODE",
			"AI_AGENT", "AI_MEMORY_WINDOW_BUFFER",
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
	if !h.service.WorkflowInWorkspace(workflowID, c.GetString("workspaceID")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	convs, err := h.service.conversationRepo.ListConversations(c.Request.Context(), domain.ConversationScope{
		Kind:       model.ConversationScopeWorkflow,
		WorkflowID: workflowID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, convs)
}

// GetConversation returns the message history of a specific session
func (h *Handler) GetConversation(c *gin.Context) {
	conversationID := c.Param("conversationId")
	if !h.conversaDoWorkspace(c, conversationID) {
		return
	}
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
	if !h.conversaDoWorkspace(c, conversationID) {
		return
	}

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

// conversaDoWorkspace responde 404 e devolve false quando a conversa não existe ou
// é de outro workspace: ler ou rebobinar uma conversa alheia não pode depender
// apenas de conhecer o seu identificador.
func (h *Handler) conversaDoWorkspace(c *gin.Context, conversationID string) bool {
	if _, ok := h.service.ConversationInWorkspace(conversationID, c.GetString("workspaceID")); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "conversa não encontrada"})
		return false
	}
	return true
}

// Metrics exposes the copilot telemetry counters.
func (h *Handler) Metrics(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.Telemetry().Snapshot())
}
