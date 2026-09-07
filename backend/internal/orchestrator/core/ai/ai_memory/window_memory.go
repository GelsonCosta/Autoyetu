package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Window Buffer Memory
// -----------------------------------------------------------------------------

func GetWindowMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_WINDOW_BUFFER",
		DisplayName:    "Window Buffer Memory",
		Description:    "Mantém na memória as últimas N mensagens da conversa para dar contexto contínuo ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "window", "buffer"},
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
				DisplayName: "Context Window Length (Mensagens)",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     10,
				Description: "Número máximo de mensagens anteriores a incluir no contexto do modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Window Buffer Memory
// -----------------------------------------------------------------------------

func ExecuteWindowMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 10))
	if windowLength <= 0 {
		windowLength = 10
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "window",
			"sessionId":           sessionID,
			"rawSessionId":        sessionIDRaw,
			"contextWindowLength": windowLength,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
