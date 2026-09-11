package telegram

import (
	"context"
	"fmt"
	"strings"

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
				Required:    false,
				Default:     "{{ $json.output || $json.text }}",
				Placeholder: "{{ $json.output }} (resposta do AI Agent) ou texto customizado",
				Description: "Texto da mensagem a enviar. Se conectado após um AI Agent, envia automaticamente a resposta gerada.",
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
			{
				DisplayName: "Atualizar Placeholder se Existir",
				Name:        "updatePlaceholder",
				Type:        "boolean",
				Default:     true,
				Description: "Se houver uma mensagem de placeholder anterior (ex: enviada pelo Telegram Trigger com '...'), edita diretamente essa mensagem em vez de criar uma nova.",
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
	chatID = strings.TrimSpace(chatID)

	// Fallback 1: aliases planos no context raiz (chatId, chat_id, chatIdStr)
	if chatID == "" {
		for _, key := range []string{"chatIdStr", "chatId", "chat_id"} {
			if v, ok := params.Context[key]; ok && v != nil {
				s := telegramIDToString(v)
				if s != "" && s != "0" {
					chatID = s
					break
				}
			}
		}
	}

	// Fallback 2: procurar dentro de saídas anteriores (ex: onMessage, AI Agent com metadados)
	if chatID == "" {
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, key := range []string{"chatIdStr", "chatId", "chat_id"} {
					if v, ok := nested[key]; ok && v != nil {
						s := telegramIDToString(v)
						if s != "" && s != "0" {
							chatID = s
							break
						}
					}
				}
				if chatID == "" {
					if chat, ok := nested["chat"].(map[string]any); ok {
						chatID = telegramIDToString(chat["id"])
					}
				}
			}
			if chatID != "" {
				break
			}
		}
	}

	// Fallback 3: chat direto no context
	if chatID == "" {
		if chat, ok := params.Context["chat"].(map[string]any); ok {
			chatID = telegramIDToString(chat["id"])
		}
	}

	if chatID == "" || chatID == "0" {
		return nil, fmt.Errorf("chatId é obrigatório — configure o campo Chat ID ou conecte a um trigger do Telegram")
	}

	// A blank variable would reach the chat unnoticed; the reporter leaves a trace of what came out
	// empty without changing the message.
	messageReporter := template.NewReporter()
	text := messageReporter.Render(getString(params.Data, "text", ""), params.Context)
	messageReporter.LogMissing("Telegram Send Message", params.NodeID)
	text = strings.TrimSpace(text)

	// Fallback para output de nó AI Agent ou texto anterior se não configurado explicitamente
	if text == "" {
		if out, ok := params.Context["output"].(string); ok && out != "" {
			text = strings.TrimSpace(out)
		} else if txt, ok := params.Context["text"].(string); ok && txt != "" {
			text = strings.TrimSpace(txt)
		}
	}

	if text == "" {
		return nil, fmt.Errorf("text é obrigatório — configure a mensagem ou conecte a um nó que gere saída (ex: AI Agent)")
	}

	parseMode := getString(params.Data, "parseMode", "HTML")
	disablePreview := getBool(params.Data, "disableWebPagePreview", false)
	disableNotif := getBool(params.Data, "disableNotification", false)
	varName := getString(params.Data, "variableName", "sendMessage")

	// Converte Markdown de IAs (**negrito**, `código`, links, cabeçalhos) em tags HTML nativas do Telegram
	if parseMode == "HTML" {
		text = MarkdownToTelegramHTML(text)
	}

	// Telegram limita mensagens a 4096 caracteres.
	// Dividimos respostas longas de IA em blocos de até 4000 caracteres.
	const maxTelegramLength = 4000
	var chunks []string
	if len(text) <= maxTelegramLength {
		chunks = []string{text}
	} else {
		runes := []rune(text)
		for len(runes) > 0 {
			if len(runes) <= maxTelegramLength {
				chunks = append(chunks, string(runes))
				break
			}
			cut := maxTelegramLength
			for i := maxTelegramLength; i > maxTelegramLength-500 && i > 0; i-- {
				if runes[i] == '\n' || runes[i] == ' ' {
					cut = i + 1
					break
				}
			}
			chunks = append(chunks, string(runes[:cut]))
			runes = runes[cut:]
		}
	}

	updatePlaceholder := getBool(params.Data, "updatePlaceholder", true)
	var placeholderMsgID int64
	if updatePlaceholder {
		for _, key := range []string{"placeholder_message_id", "placeholderMessageId"} {
			if v, ok := params.Context[key]; ok && v != nil {
				placeholderMsgID = toTelegramInt64(v)
				if placeholderMsgID > 0 {
					break
				}
			}
		}
		if placeholderMsgID == 0 {
			for _, item := range params.InputItems {
				for _, key := range []string{"placeholder_message_id", "placeholderMessageId"} {
					if v, ok := item[key]; ok && v != nil {
						placeholderMsgID = toTelegramInt64(v)
						if placeholderMsgID > 0 {
							break
						}
					}
				}
				if placeholderMsgID > 0 {
					break
				}
			}
		}
		if placeholderMsgID == 0 {
			for _, varOutput := range params.Context {
				if nested, ok := varOutput.(map[string]any); ok {
					for _, key := range []string{"placeholder_message_id", "placeholderMessageId"} {
						if v, ok := nested[key]; ok && v != nil {
							placeholderMsgID = toTelegramInt64(v)
							if placeholderMsgID > 0 {
								break
							}
						}
					}
					if placeholderMsgID > 0 {
						break
					}
				}
			}
		}
	}

	var lastRes map[string]any

	// Se houver mensagem de placeholder (ex: enviada pelo Trigger com '...'),
	// atualiza diretamente a mensagem existente via editMessageText
	if placeholderMsgID > 0 && len(chunks) > 0 {
		editBody := map[string]any{
			"chat_id":    toTelegramChatID(chatID),
			"message_id": placeholderMsgID,
			"text":       chunks[0],
		}
		if parseMode != "" {
			editBody["parse_mode"] = parseMode
		}

		respBytes, err := telegramRequest(ctx, token, "editMessageText", editBody)
		if err != nil && parseMode != "" {
			delete(editBody, "parse_mode")
			respBytes, err = telegramRequest(ctx, token, "editMessageText", editBody)
		}

		if err == nil {
			_ = json.Unmarshal(respBytes, &lastRes)
			// Primeiro bloco atualizado com sucesso no placeholder; restantes serão novas mensagens
			chunks = chunks[1:]
		}
	}

	for _, chunk := range chunks {
		body := map[string]any{
			"chat_id":                  toTelegramChatID(chatID),
			"text":                     chunk,
			"disable_web_page_preview": disablePreview,
			"disable_notification":     disableNotif,
		}
		if parseMode != "" {
			body["parse_mode"] = parseMode
		}

		respBytes, err := telegramRequest(ctx, token, "sendMessage", body)
		if err != nil {
			// Se falhar devido a erro de parse_mode (ex: HTML/Markdown inválido gerado pela IA),
			// tenta reenviar como texto puro
			if parseMode != "" {
				delete(body, "parse_mode")
				respBytes, err = telegramRequest(ctx, token, "sendMessage", body)
			}
			if err != nil {
				return nil, err
			}
		}

		_ = json.Unmarshal(respBytes, &lastRes)
	}

	return orchestrator.WorkflowContext{
		varName: lastRes,
		"text":  text,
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
