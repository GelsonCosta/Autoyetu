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
// Descriptors for Edit, Delete, Pin and Unpin Messages
// -----------------------------------------------------------------------------

func GetEditMessageTextDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_EDIT_MESSAGE_TEXT",
		DisplayName:    "Telegram: Edit a Text Message",
		Description:    "Edita o texto de uma mensagem enviada anteriormente pelo bot.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "edit", "update"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Message ID",
				Name:        "messageId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1024 ou {{ $json.message_id }}",
			},
			{
				DisplayName: "New Text",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Texto atualizado...",
			},
			{
				DisplayName: "Parse Mode",
				Name:        "parseMode",
				Type:        "options",
				Default:     "HTML",
				Options: []node_definition.OptionValue{
					{Name: "HTML", Value: "HTML"},
					{Name: "MarkdownV2", Value: "MarkdownV2"},
					{Name: "Markdown", Value: "Markdown"},
				},
			},
			VariableNameProperty("editMessageText"),
		},
	}
}

func GetDeleteMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_DELETE_MESSAGE",
		DisplayName:    "Telegram: Delete a Chat Message",
		Description:    "Exclui uma mensagem de um chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "delete", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Message ID",
				Name:        "messageId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1024 ou {{ $json.message_id }}",
			},
			VariableNameProperty("deleteMessage"),
		},
	}
}

func GetPinMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_PIN_MESSAGE",
		DisplayName:    "Telegram: Pin a Chat Message",
		Description:    "Fixa uma mensagem no topo de um chat ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "pin"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Message ID",
				Name:        "messageId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1024 ou {{ $json.message_id }}",
			},
			{
				DisplayName: "Disable Notification",
				Name:        "disableNotification",
				Type:        "boolean",
				Default:     false,
			},
			VariableNameProperty("pinMessage"),
		},
	}
}

func GetUnpinMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_UNPIN_MESSAGE",
		DisplayName:    "Telegram: Unpin a Chat Message",
		Description:    "Desfixa uma mensagem no topo de um chat ou canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "unpin"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Message ID (Opcional)",
				Name:        "messageId",
				Type:        "string",
				Placeholder: "Deixe em branco para desfixar a mensagem mais recente.",
			},
			VariableNameProperty("unpinMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Edit, Delete, Pin and Unpin Messages
// -----------------------------------------------------------------------------

func ExecuteEditMessageText(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	parseMode := getString(params.Data, "parseMode", "HTML")
	varName := getString(params.Data, "variableName", "editMessageText")

	if chatID == "" || msgID == "" || text == "" {
		return nil, fmt.Errorf("chatId, messageId e text são obrigatórios")
	}

	if parseMode == "HTML" {
		text = MarkdownToTelegramHTML(text)
	}

	body := map[string]any{
		"chat_id":    chatID,
		"message_id": msgID,
		"text":       text,
	}
	if parseMode != "" {
		body["parse_mode"] = parseMode
	}

	respBytes, err := telegramRequest(ctx, token, "editMessageText", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteDeleteMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteMessage")

	if chatID == "" || msgID == "" {
		return nil, fmt.Errorf("chatId e messageId são obrigatórios")
	}

	body := map[string]any{
		"chat_id":    chatID,
		"message_id": msgID,
	}

	respBytes, err := telegramRequest(ctx, token, "deleteMessage", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecutePinMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	disableNotif := getBool(params.Data, "disableNotification", false)
	varName := getString(params.Data, "variableName", "pinMessage")

	if chatID == "" || msgID == "" {
		return nil, fmt.Errorf("chatId e messageId são obrigatórios")
	}

	body := map[string]any{
		"chat_id":              chatID,
		"message_id":           msgID,
		"disable_notification": disableNotif,
	}

	respBytes, err := telegramRequest(ctx, token, "pinChatMessage", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteUnpinMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	varName := getString(params.Data, "variableName", "unpinMessage")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{
		"chat_id": chatID,
	}
	if msgID != "" {
		body["message_id"] = msgID
	}

	respBytes, err := telegramRequest(ctx, token, "unpinChatMessage", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
