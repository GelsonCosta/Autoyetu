package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Conversation Summary Memory
// -----------------------------------------------------------------------------

func GetSummaryMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_SUMMARIZER",
		DisplayName:    "Conversation Summary Memory",
		Description:    "Mantém um resumo dinâmico e inteligente das mensagens antigas, economizando tokens e preservando contexto de longo prazo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "summary", "tokens"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa.",
			},
			{
				DisplayName: "Max Messages Before Summary",
				Name:        "maxMessagesBeforeSummary",
				Type:        "number",
				Default:     10,
				Description: "Quantidade de mensagens a partir da qual o histórico antigo será sumarizado.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Conversation Summary Memory
// -----------------------------------------------------------------------------

func ExecuteSummaryMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	maxBeforeSummary := int(getFloat(params.Data, "maxMessagesBeforeSummary", 10))
	if maxBeforeSummary <= 0 {
		maxBeforeSummary = 10
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                     "summary",
			"sessionId":                sessionID,
			"rawSessionId":             sessionIDRaw,
			"maxMessagesBeforeSummary": maxBeforeSummary,
		},
	}, nil
}
