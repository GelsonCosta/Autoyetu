package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for PostgreSQL Chat Memory
// -----------------------------------------------------------------------------

func GetPostgresMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_POSTGRES_CHAT",
		DisplayName:    "PostgreSQL Chat Memory",
		Description:    "Armazena permanentemente o histórico de mensagens de chat no banco de dados PostgreSQL.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "postgres", "sql", "database"},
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
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Context Window Length",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de mensagens mais recentes a carregar no contexto.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for PostgreSQL Chat Memory
// -----------------------------------------------------------------------------

func ExecutePostgresMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 20))
	if windowLength <= 0 {
		windowLength = 20
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "postgres",
			"sessionId":           sessionID,
			"rawSessionId":        sessionIDRaw,
			"contextWindowLength": windowLength,
		},
	}, nil
}
