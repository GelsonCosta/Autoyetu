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
// Descriptors for Sending Text Messages
// -----------------------------------------------------------------------------

func GetSendMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_MESSAGE",
		DisplayName:    "Telegram: Send a Text Message",
		Description:    "Envia uma mensagem de texto simples ou formatada (Markdown / HTML) para um chat.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "send", "text"},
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
				Placeholder: "Olá! O seu pedido {{ $json.pedido }} foi processado.",
				Description: "Texto da mensagem a enviar.",
			},
			{
				DisplayName: "Parse Mode",
				Name:        "parseMode",
				Type:        "options",
				Default:     "HTML",
				Options: []node_definition.OptionValue{
					{Name: "HTML", Value: "HTML"},
					{Name: "MarkdownV2", Value: "MarkdownV2"},
					{Name: "Markdown (Legacy)", Value: "Markdown"},
					{Name: "None (Texto Puro)", Value: ""},
				},
				Description: "Modo de formatação do texto.",
			},
			{
				DisplayName: "Disable Web Page Preview",
				Name:        "disableWebPagePreview",
				Type:        "boolean",
				Default:     false,
			},
			{
				DisplayName: "Disable Notification (Silencioso)",
				Name:        "disableNotification",
				Type:        "boolean",
				Default:     false,
			},
			VariableNameProperty("sendMessage"),
		},
	}
}

func GetSendAndWaitDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_AND_WAIT",
		DisplayName:    "Telegram: Send Message and Wait for Response",
		Description:    "Envia uma mensagem para o chat com botões de resposta e aguarda a interação do usuário.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "wait", "response", "interactive"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Prompt Message",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Por favor confirme a operação para prosseguir:",
			},
			{
				DisplayName: "Options / Buttons (Comma separated)",
				Name:        "options",
				Type:        "string",
				Default:     "Aprovar, Rejeitar",
				Placeholder: "Aprovar, Rejeitar",
				Description: "Lista de botões de resposta exibidos ao usuário.",
			},
			VariableNameProperty("sendAndWait"),
		},
	}
}

func GetSendMessageDraftDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SEND_MESSAGE_DRAFT",
		DisplayName:    "Telegram: Send a Message Draft",
		Description:    "Cria uma mensagem em modo rascunho / simulação pronta para revisão.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "message", "draft", "prepare"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "Draft Text",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
			},
			VariableNameProperty("sendMessageDraft"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Sending Text Messages
// -----------------------------------------------------------------------------

func ExecuteSendMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	parseMode := getString(params.Data, "parseMode", "HTML")
	disablePreview := getBool(params.Data, "disableWebPagePreview", false)
	disableNotif := getBool(params.Data, "disableNotification", false)
	varName := getString(params.Data, "variableName", "sendMessage")

	if chatID == "" || text == "" {
		return nil, fmt.Errorf("chatId e text são obrigatórios")
	}

	body := map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": disablePreview,
		"disable_notification":     disableNotif,
	}
	if parseMode != "" {
		body["parse_mode"] = parseMode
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

func ExecuteSendAndWait(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	optionsStr, _ := template.Render(getString(params.Data, "options", "Aprovar, Rejeitar"), params.Context)
	varName := getString(params.Data, "variableName", "sendAndWait")

	if chatID == "" || text == "" {
		return nil, fmt.Errorf("chatId e text são obrigatórios")
	}

	// Build inline keyboard from comma-separated options
	keyboard := make([][]map[string]string, 0)
	buttonRow := make([]map[string]string, 0)
	for _, opt := range parseOptionsList(optionsStr) {
		buttonRow = append(buttonRow, map[string]string{
			"text":          opt,
			"callback_data": opt,
		})
	}
	if len(buttonRow) > 0 {
		keyboard = append(keyboard, buttonRow)
	}

	body := map[string]any{
		"chat_id": chatID,
		"text":    text,
		"reply_markup": map[string]any{
			"inline_keyboard": keyboard,
		},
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

func ExecuteSendMessageDraft(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	chatID, _ := template.Render(getString(params.Data, "chatId", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendMessageDraft")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"chat_id":  chatID,
			"text":     text,
			"is_draft": true,
		},
	}, nil
}

func parseOptionsList(optStr string) []string {
	if optStr == "" {
		return []string{"Sim", "Não"}
	}
	parts := make([]string, 0)
	for _, p := range jsonOrCommaList(optStr) {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

func jsonOrCommaList(s string) []string {
	var list []string
	if err := json.Unmarshal([]byte(s), &list); err == nil && len(list) > 0 {
		return list
	}
	for _, item := range []string{s} {
		for _, part := range stringsSplitTrim(item, ",") {
			if part != "" {
				list = append(list, part)
			}
		}
	}
	return list
}

func stringsSplitTrim(s, sep string) []string {
	var res []string
	for _, p := range stringsSplit(s, sep) {
		res = append(res, stringsTrim(p))
	}
	return res
}

func stringsSplit(s, sep string) []string {
	var res []string
	var cur string
	for i := 0; i < len(s); i++ {
		if string(s[i]) == sep {
			res = append(res, cur)
			cur = ""
		} else {
			cur += string(s[i])
		}
	}
	res = append(res, cur)
	return res
}

func stringsTrim(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
