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
// Descriptors for Chat Information Actions
// -----------------------------------------------------------------------------

func GetGetChatDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_GET_CHAT",
		DisplayName:    "Telegram: Get a Chat",
		Description:    "Obtém metadados e informações detalhadas sobre um chat (título, descrição, foto, tipo).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "chat", "info", "get"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			VariableNameProperty("getChat"),
		},
	}
}

func GetGetChatMemberDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_GET_CHAT_MEMBER",
		DisplayName:    "Telegram: Get a Member in a Chat",
		Description:    "Busca informações sobre o status de um membro específico dentro de um chat ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "chat", "member", "status"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "User ID",
				Name:        "userId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 123456789 ou {{ $json.from.id }}",
				Description: "ID único do usuário no Telegram.",
			},
			VariableNameProperty("getChatMember"),
		},
	}
}

func GetGetChatAdministratorsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_GET_CHAT_ADMINISTRATORS",
		DisplayName:    "Telegram: Get All Administrators in a Chat",
		Description:    "Lista todos os administradores e proprietários de um chat, grupo ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "chat", "administrators", "admins", "list"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			VariableNameProperty("getChatAdministrators"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Chat Information Actions
// -----------------------------------------------------------------------------

func ExecuteGetChat(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getChat")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{"chat_id": chatID}
	respBytes, err := telegramRequest(ctx, token, "getChat", body)
	if err != nil {
		return nil, err
	}

	var res struct {
		Result map[string]any `json:"result"`
	}
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res.Result,
	}, nil
}

func ExecuteGetChatMember(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	userID, _ := template.Render(getString(params.Data, "userId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getChatMember")

	if chatID == "" || userID == "" {
		return nil, fmt.Errorf("chatId e userId são obrigatórios")
	}

	body := map[string]any{
		"chat_id": chatID,
		"user_id": userID,
	}
	respBytes, err := telegramRequest(ctx, token, "getChatMember", body)
	if err != nil {
		return nil, err
	}

	var res struct {
		Result map[string]any `json:"result"`
	}
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res.Result,
	}, nil
}

func ExecuteGetChatAdministrators(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getChatAdministrators")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{"chat_id": chatID}
	respBytes, err := telegramRequest(ctx, token, "getChatAdministrators", body)
	if err != nil {
		return nil, err
	}

	var res struct {
		Result []map[string]any `json:"result"`
	}
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": res.Result,
			"count": len(res.Result),
		},
	}, nil
}
