package telegram

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptors for Interactive Triggers (Callback, Inline, Poll)
// -----------------------------------------------------------------------------

func GetOnCallbackQueryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_CALLBACK_QUERY",
		DisplayName:    "Telegram: On Callback Query",
		Description:    "Dispara quando um usuário clica em um botão inline de uma mensagem enviada pelo bot.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "callback", "query", "button", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
			},
			VariableNameProperty("onCallbackQuery"),
		},
	}
}

func GetOnInlineQueryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_INLINE_QUERY",
		DisplayName:    "Telegram: On Inline Query",
		Description:    "Dispara quando um usuário digita @nome_do_bot em qualquer conversa para realizar uma busca inline.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "inline", "query", "search", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
			},
			VariableNameProperty("onInlineQuery"),
		},
	}
}

func GetOnPollChangeDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_POLL_CHANGE",
		DisplayName:    "Telegram: On Poll Change",
		Description:    "Dispara quando ocorrem alterações em enquetes (novos votos, encerramento de enquete, etc.).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "poll", "vote", "change", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
			},
			VariableNameProperty("onPollChange"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Interactive Triggers
// -----------------------------------------------------------------------------

func ExecuteOnCallbackQuery(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"callback_query"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onCallbackQuery")
	queries := make([]map[string]any, 0)
	for _, u := range updates {
		if cb, ok := u["callback_query"].(map[string]any); ok {
			queries = append(queries, cb)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": queries,
			"count": len(queries),
		},
	}, nil
}

func ExecuteOnInlineQuery(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"inline_query"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onInlineQuery")
	queries := make([]map[string]any, 0)
	for _, u := range updates {
		if iq, ok := u["inline_query"].(map[string]any); ok {
			queries = append(queries, iq)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": queries,
			"count": len(queries),
		},
	}, nil
}

func ExecuteOnPollChange(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"poll", "poll_answer"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onPollChange")
	polls := make([]map[string]any, 0)
	for _, u := range updates {
		if p, ok := u["poll"].(map[string]any); ok {
			polls = append(polls, p)
		} else if pa, ok := u["poll_answer"].(map[string]any); ok {
			polls = append(polls, pa)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": polls,
			"count": len(polls),
		},
	}, nil
}
