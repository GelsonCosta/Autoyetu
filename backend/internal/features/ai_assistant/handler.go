package ai_assistant

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
)

// Handler handles AI Assistant HTTP & SSE requests
type Handler struct {
	service *Service
}

// NewHandler creates a new Handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ChatStream handles streaming conversation and graph generation via SSE
func (h *Handler) ChatStream(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	workflowID := c.Param("id")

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

	c.JSON(http.StatusOK, domain.WorkspaceContextResponse{
		Credentials: creds,
		AvailableNodes: []string{
			"MANUAL_TRIGGER", "WEBHOOK_TRIGGER", "SCHEDULE_TRIGGER",
			"HTTP_REQUEST", "IF", "LOOP", "CODE", "CUSTOM_CODE",
			"GOOGLE_SHEETS_APPEND_ROW", "GOOGLE_SHEETS_READ", "SLACK_SEND_MESSAGE", "GMAIL_SEND",
			"AI_AGENT", "AI_TOOL_AGENT", "AI_MEMORY_WINDOW_BUFFER",
			"DEEPSEEK_CHAT_MODEL", "GEMINI_CHAT_MODEL", "OPENAI_CHAT_MODEL",
		},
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
