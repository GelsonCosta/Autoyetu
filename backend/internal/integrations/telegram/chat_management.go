package telegram

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Chat Management Actions
// -----------------------------------------------------------------------------

func GetLeaveChatDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_LEAVE_CHAT",
		DisplayName:    "Telegram: Leave a Chat",
		Description:    "Faz o bot sair de um grupo, supergrupo ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "chat", "leave", "exit"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			VariableNameProperty("leaveChat"),
		},
	}
}

func GetSetChatDescriptionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SET_CHAT_DESCRIPTION",
		DisplayName:    "Telegram: Set Description on a Chat",
		Description:    "Altera a descrição de um grupo, supergrupo ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "chat", "description", "set", "update"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Nova descrição do chat...",
			},
			VariableNameProperty("setChatDescription"),
		},
	}
}

func GetSetChatTitleDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SET_CHAT_TITLE",
		DisplayName:    "Telegram: Set a Title on a Chat",
		Description:    "Altera o título de um grupo, supergrupo ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "chat", "title", "set", "rename"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "New Title",
				Name:        "title",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Novo Nome do Grupo",
			},
			VariableNameProperty("setChatTitle"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Chat Management Actions
// -----------------------------------------------------------------------------

func ExecuteLeaveChat(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	varName := getString(params.Data, "variableName", "leaveChat")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{"chat_id": chatID}
	respBytes, err := telegramRequest(ctx, token, "leaveChat", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteSetChatDescription(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	varName := getString(params.Data, "variableName", "setChatDescription")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{
		"chat_id":     chatID,
		"description": desc,
	}
	respBytes, err := telegramRequest(ctx, token, "setChatDescription", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteSetChatTitle(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	title, _ := template.Render(getString(params.Data, "title", ""), params.Context)
	varName := getString(params.Data, "variableName", "setChatTitle")

	if chatID == "" || title == "" {
		return nil, fmt.Errorf("chatId e title são obrigatórios")
	}

	body := map[string]any{
		"chat_id": chatID,
		"title":   title,
	}
	respBytes, err := telegramRequest(ctx, token, "setChatTitle", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
