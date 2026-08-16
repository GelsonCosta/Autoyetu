package telegram

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Message Triggers
// -----------------------------------------------------------------------------

func GetOnMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_MESSAGE",
		DisplayName:    "Telegram: On Message",
		Description:    "Dispara sempre que uma nova mensagem (texto, mídia, documento, etc.) for recebida pelo bot.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "message", "trigger", "receive"},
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
				Description: "Intervalo de checagem em segundos.",
			},
			VariableNameProperty("onMessage"),
		},
	}
}

func GetOnEditedMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_EDITED_MESSAGE",
		DisplayName:    "Telegram: On Edited Message",
		Description:    "Dispara quando uma mensagem enviada anteriormente for editada por um usuário.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "message", "edited", "trigger"},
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
			VariableNameProperty("onEditedMessage"),
		},
	}
}

func GetOnChannelPostDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_CHANNEL_POST",
		DisplayName:    "Telegram: On Channel Post",
		Description:    "Dispara quando uma nova publicação/post for feita em um canal do Telegram onde o bot é administrador.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "channel", "post", "trigger"},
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
			VariableNameProperty("onChannelPost"),
		},
	}
}

func GetOnEditedChannelPostDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_EDITED_CHANNEL_POST",
		DisplayName:    "Telegram: On Edited Channel Post",
		Description:    "Dispara quando um post publicado em um canal for editado.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "channel", "edited", "post", "trigger"},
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
			VariableNameProperty("onEditedChannelPost"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Message Triggers
// -----------------------------------------------------------------------------

func fetchTelegramUpdates(ctx context.Context, params orchestrator.ExecutorParams, allowedUpdates []string) ([]map[string]any, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	body := map[string]any{
		"limit": 50,
	}
	if len(allowedUpdates) > 0 {
		body["allowed_updates"] = allowedUpdates
	}

	respBytes, err := telegramRequest(ctx, token, "getUpdates", body)
	if err != nil {
		return nil, err
	}

	var tgResp struct {
		Result []map[string]any `json:"result"`
	}
	_ = json.Unmarshal(respBytes, &tgResp)

	return tgResp.Result, nil
}

func ExecuteOnMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"message"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onMessage")
	messages := make([]map[string]any, 0)
	for _, u := range updates {
		if msg, ok := u["message"].(map[string]any); ok {
			messages = append(messages, msg)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": messages,
			"count": len(messages),
		},
	}, nil
}

func ExecuteOnEditedMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"edited_message"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onEditedMessage")
	messages := make([]map[string]any, 0)
	for _, u := range updates {
		if msg, ok := u["edited_message"].(map[string]any); ok {
			messages = append(messages, msg)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": messages,
			"count": len(messages),
		},
	}, nil
}

func ExecuteOnChannelPost(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"channel_post"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onChannelPost")
	posts := make([]map[string]any, 0)
	for _, u := range updates {
		if post, ok := u["channel_post"].(map[string]any); ok {
			posts = append(posts, post)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": posts,
			"count": len(posts),
		},
	}, nil
}

func ExecuteOnEditedChannelPost(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	updates, err := fetchTelegramUpdates(ctx, params, []string{"edited_channel_post"})
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "onEditedChannelPost")
	posts := make([]map[string]any, 0)
	for _, u := range updates {
		if post, ok := u["edited_channel_post"].(map[string]any); ok {
			posts = append(posts, post)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": posts,
			"count": len(posts),
		},
	}, nil
}
