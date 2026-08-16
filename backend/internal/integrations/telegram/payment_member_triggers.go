package telegram

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptors for Payment & Member Triggers
// -----------------------------------------------------------------------------

func GetOnPreCheckoutQueryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_PRE_CHECKOUT_QUERY",
		DisplayName:    "Telegram: On Pre-Checkout Query",
		Description:    "Dispara antes da confirmação de um pagamento no bot (permite validar estoque ou recusar).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "payment", "checkout", "trigger"},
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
			VariableNameProperty("onPreCheckoutQuery"),
		},
	}
}

func GetOnShippingQueryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_SHIPPING_QUERY",
		DisplayName:    "Telegram: On Shipping Query",
		Description:    "Dispara quando um usuário fornece endereço para entrega durante um fluxo de pagamento.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "payment", "shipping", "trigger"},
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
			VariableNameProperty("onShippingQuery"),
		},
	}
}

func GetOnMyChatMemberDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_MY_CHAT_MEMBER",
		DisplayName:    "Telegram: On My Chat Member",
		Description:    "Dispara quando o status do próprio bot no chat muda (adicionado, removido, promovido a administrador).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "bot", "member", "status", "trigger"},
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
			VariableNameProperty("onMyChatMember"),
		},
	}
}

func GetOnChatJoinRequestDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_CHAT_JOIN_REQUEST",
		DisplayName:    "Telegram: On Chat Join Request",
		Description:    "Dispara quando um usuário solicita entrada em um grupo ou canal privado.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "chat", "join", "request", "trigger"},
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
			VariableNameProperty("onChatJoinRequest"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Payment & Member Triggers
// -----------------------------------------------------------------------------

func ExecuteOnPreCheckoutQuery(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"pre_checkout_query"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onPreCheckoutQuery")
	queries := make([]map[string]any, 0)
	for _, u := range updates {
		if pc, ok := u["pre_checkout_query"].(map[string]any); ok {
			queries = append(queries, pc)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": queries,
			"count": len(queries),
		},
	}, nil
}

func ExecuteOnShippingQuery(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"shipping_query"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onShippingQuery")
	queries := make([]map[string]any, 0)
	for _, u := range updates {
		if sq, ok := u["shipping_query"].(map[string]any); ok {
			queries = append(queries, sq)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": queries,
			"count": len(queries),
		},
	}, nil
}

func ExecuteOnMyChatMember(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"my_chat_member"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onMyChatMember")
	members := make([]map[string]any, 0)
	for _, u := range updates {
		if mcm, ok := u["my_chat_member"].(map[string]any); ok {
			members = append(members, mcm)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": members,
			"count": len(members),
		},
	}, nil
}

func ExecuteOnChatJoinRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"chat_join_request"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onChatJoinRequest")
	requests := make([]map[string]any, 0)
	for _, u := range updates {
		if cjr, ok := u["chat_join_request"].(map[string]any); ok {
			requests = append(requests, cjr)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": requests,
			"count": len(requests),
		},
	}, nil
}
