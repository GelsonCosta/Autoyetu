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
// Descriptors for Rich Messages & Chat Actions
// -----------------------------------------------------------------------------

func GetSendRichMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_RICH_MESSAGE",
		DisplayName:    "Telegram: Send a Rich Message",
		Description:    "Envia mensagens avançadas com formatação HTML/Markdown e botões inline estruturados.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "rich", "buttons", "inline"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Text",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "<b>Pedido Confirmado!</b>\nClique no botão abaixo para rastrear.",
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
			{
				DisplayName: "Reply Markup (JSON)",
				Name:        "replyMarkup",
				Type:        "json",
				Placeholder: `{"inline_keyboard": [[{"text": "Acessar Link", "url": "https://example.com"}]]}`,
				Description: "Objeto JSON contendo inline_keyboard ou reply_keyboard.",
			},
			VariableNameProperty("sendRichMessage"),
		},
	}
}

func GetSendRichMessageDraftDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_RICH_MESSAGE_DRAFT",
		DisplayName:    "Telegram: Send a Rich Message Draft",
		Description:    "Cria um rascunho de mensagem rica formatada pronta para aprovação.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "rich", "draft"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Text",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
			},
			{
				DisplayName: "Reply Markup (JSON)",
				Name:        "replyMarkup",
				Type:        "json",
			},
			VariableNameProperty("sendRichMessageDraft"),
		},
	}
}

func GetSendChatActionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_CHAT_ACTION",
		DisplayName:    "Telegram: Send a Chat Action",
		Description:    "Emite um indicador de status no chat (ex: 'digitando...', 'enviando foto...', 'gravando áudio...').",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "chat", "action", "typing", "status"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Action",
				Name:        "action",
				Type:        "options",
				Default:     "typing",
				Options: []node_definition.OptionValue{
					{Name: "Typing (A digitar...)", Value: "typing"},
					{Name: "Upload Photo (A enviar foto...)", Value: "upload_photo"},
					{Name: "Record Video (A gravar vídeo...)", Value: "record_video"},
					{Name: "Upload Video (A enviar vídeo...)", Value: "upload_video"},
					{Name: "Record Voice (A gravar áudio...)", Value: "record_voice"},
					{Name: "Upload Voice (A enviar áudio...)", Value: "upload_voice"},
					{Name: "Upload Document (A enviar documento...)", Value: "upload_document"},
					{Name: "Choose Sticker (A escolher sticker...)", Value: "choose_sticker"},
					{Name: "Find Location (A procurar localização...)", Value: "find_location"},
				},
				Description: "Tipo de ação a exibir.",
			},
			VariableNameProperty("sendChatAction"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Rich Messages & Chat Actions
// -----------------------------------------------------------------------------

func ExecuteSendRichMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	parseMode := getString(params.Data, "parseMode", "HTML")
	replyMarkupRaw := params.Data["replyMarkup"]
	varName := getString(params.Data, "variableName", "sendRichMessage")

	if chatID == "" || text == "" {
		return nil, fmt.Errorf("chatId e text são obrigatórios")
	}

	body := map[string]any{
		"chat_id": chatID,
		"text":    text,
	}
	if parseMode != "" {
		body["parse_mode"] = parseMode
	}

	if replyMarkupRaw != nil {
		if str, ok := replyMarkupRaw.(string); ok && str != "" {
			rendered, _ := template.Render(str, params.Context)
			var parsed map[string]any
			if err := json.Unmarshal([]byte(rendered), &parsed); err == nil {
				body["reply_markup"] = parsed
			}
		} else {
			body["reply_markup"] = replyMarkupRaw
		}
	}

	respBytes, err := telegramRequest(ctx, token, "sendMessage", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteSendRichMessageDraft(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendRichMessageDraft")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"chat_id":      chatID,
			"text":         text,
			"reply_markup": params.Data["replyMarkup"],
			"is_draft":     true,
		},
	}, nil
}

func ExecuteSendChatAction(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	action := getString(params.Data, "action", "typing")
	varName := getString(params.Data, "variableName", "sendChatAction")

	if chatID == "" {
		return nil, fmt.Errorf("chatId é obrigatório")
	}

	body := map[string]any{
		"chat_id": chatID,
		"action":  action,
	}

	respBytes, err := telegramRequest(ctx, token, "sendChatAction", body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
