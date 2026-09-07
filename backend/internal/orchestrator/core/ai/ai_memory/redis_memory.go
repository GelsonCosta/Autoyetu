package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Redis Chat Memory
// -----------------------------------------------------------------------------

func GetRedisMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_REDIS_CHAT",
		DisplayName:    "Redis Chat Memory",
		Description:    "Persiste o histórico de conversas no Redis com suporte a expiração (TTL) e alto desempenho.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "redis", "fast", "ttl"},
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
				DisplayName: "Session TTL (Segundos)",
				Name:        "sessionTtl",
				Type:        "number",
				Default:     86400,
				Description: "Tempo de expiração do histórico da conversa em segundos (padrão: 86400 = 24 horas).",
			},
			{
				DisplayName: "Context Window Length",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de mensagens mais recentes a recuperar para o modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Redis Chat Memory
// -----------------------------------------------------------------------------

func ExecuteRedisMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	ttl := int(getFloat(params.Data, "sessionTtl", 86400))
	if ttl <= 0 {
		ttl = 86400
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 20))
	if windowLength <= 0 {
		windowLength = 20
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "redis",
			"sessionId":           sessionID,
			"rawSessionId":        sessionIDRaw,
			"sessionTtl":          ttl,
			"contextWindowLength": windowLength,
		},
	}, nil
}
