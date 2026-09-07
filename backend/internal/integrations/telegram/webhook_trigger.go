package telegram

import (
	"context"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Telegram Instant Webhook Trigger
// -----------------------------------------------------------------------------

func GetOnMessageWebhookDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_ON_MESSAGE_WEBHOOK",
		DisplayName:    "Telegram: On Message (Webhook Instantâneo)",
		Description:    "Dispara instantaneamente em tempo real (<100ms) quando uma nova mensagem for recebida pelo bot via Webhook.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "telegram",
		GroupID:        "telegram_triggers",
		Tags:           []string{"telegram", "message", "webhook", "instant", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Public Base URL (HTTPS)",
				Name:        "publicUrl",
				Type:        "string",
				Required:    true,
				Placeholder: "https://meu-dominio.com ou https://meu-tunnel.ngrok-free.app",
				Description: "URL pública HTTPS onde este Autoyetu está acessível. Usado para registar automaticamente o Webhook no Telegram ao publicar o workflow.",
			},
			{
				DisplayName: "ℹ️ URL do Webhook (auto-gerado)",
				Name:        "webhookUrlNotice",
				Type:        "notice",
				Default:     "O URL deste trigger é gerado automaticamente ao publicar. Formato: {publicUrl}/api/webhooks/{workflowId}/tg-{nodeId} — cada bot Telegram tem o seu próprio URL único.",
				Description: "",
			},
			{
				DisplayName: "Secret Token (Opcional)",
				Name:        "secretToken",
				Type:        "string",
				Required:    false,
				Placeholder: "meu_token_secreto_123",
				Description: "Token secreto enviado pelo Telegram no header X-Telegram-Bot-Api-Secret-Token para validar a autenticidade das mensagens.",
			},
			{
				DisplayName: "Simular Digitação (Typing)",
				Name:        "sendTyping",
				Type:        "boolean",
				Default:     true,
				Description: "Exibe imediatamente o indicador 'a digitar...' no chat do Telegram enquanto os nós subsequentes (como AI Agent) processam.",
			},
			{
				DisplayName: "Enviar Placeholder Inicial",
				Name:        "sendPlaceholder",
				Type:        "boolean",
				Default:     true,
				Description: "Envia imediatamente uma mensagem de placeholder provisória no chat, que será atualizada com a resposta final gerada.",
			},
			{
				DisplayName: "Texto do Placeholder",
				Name:        "placeholderText",
				Type:        "string",
				Default:     "...",
				Placeholder: "... ou ✍️ A pensar...",
				Description: "Conteúdo temporário exibido na mensagem inicial do Telegram.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"sendPlaceholder": {true},
					},
				},
			},
			VariableNameProperty("onMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Descriptors & Executors for Webhook Management Actions (Set / Delete)
// -----------------------------------------------------------------------------

func GetSetWebhookDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_SET_WEBHOOK",
		DisplayName:    "Telegram: Set Webhook",
		Description:    "Registra a URL de Webhook diretamente no Telegram Bot API (setWebhook).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "webhook", "set", "register"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Webhook URL (HTTPS)",
				Name:        "url",
				Type:        "string",
				Required:    true,
				Placeholder: "https://meu-dominio.com/api/webhooks/{{ $workflow.id }}",
				Description: "URL HTTPS pública completa para onde o Telegram deve encaminhar as atualizações do bot.",
			},
			{
				DisplayName: "Secret Token (Opcional)",
				Name:        "secretToken",
				Type:        "string",
				Required:    false,
				Description: "Token secreto para proteção do webhook.",
			},
			{
				DisplayName: "Drop Pending Updates",
				Name:        "dropPendingUpdates",
				Type:        "boolean",
				Default:     true,
				Description: "Descarta mensagens acumuladas na fila do Telegram antes de ativar o webhook.",
			},
			VariableNameProperty("setWebhook"),
		},
	}
}

func ExecuteSetWebhook(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	botToken, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	url := resolveParam(params.Data, "url", "", params.Context)
	if url == "" {
		return nil, fmt.Errorf("a 'url' do webhook é obrigatória")
	}

	secretToken := resolveParam(params.Data, "secretToken", "", params.Context)
	dropPending := getBool(params.Data, "dropPendingUpdates", true)
	varName := getString(params.Data, "variableName", "setWebhook")

	reqPayload := map[string]any{
		"url":                   url,
		"drop_pending_updates": dropPending,
	}
	if secretToken != "" {
		reqPayload["secret_token"] = secretToken
	}

	respBytes, err := telegramRequest(ctx, botToken, "setWebhook", reqPayload)
	if err != nil {
		return nil, fmt.Errorf("falha ao registrar webhook no Telegram: %w", err)
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName:   res,
		"success": true,
		"url":     url,
	}, nil
}

func GetDeleteWebhookDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_DELETE_WEBHOOK",
		DisplayName:    "Telegram: Delete Webhook",
		Description:    "Remove o Webhook ativo no Telegram, permitindo voltar a usar o modo Polling.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_chat_actions",
		Tags:           []string{"telegram", "webhook", "delete", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Drop Pending Updates",
				Name:        "dropPendingUpdates",
				Type:        "boolean",
				Default:     false,
				Description: "Descarta mensagens pendentes ao remover o webhook.",
			},
			VariableNameProperty("deleteWebhook"),
		},
	}
}

func ExecuteDeleteWebhook(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	botToken, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	dropPending := getBool(params.Data, "dropPendingUpdates", false)
	varName := getString(params.Data, "variableName", "deleteWebhook")

	respBytes, err := telegramRequest(ctx, botToken, "deleteWebhook", map[string]any{
		"drop_pending_updates": dropPending,
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao deletar webhook no Telegram: %w", err)
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName:   res,
		"success": true,
	}, nil
}


// -----------------------------------------------------------------------------
// Executor for Telegram Instant Webhook Trigger
// -----------------------------------------------------------------------------

func ExecuteOnMessageWebhook(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := "onMessage"
	if customVar, ok := params.Data["variableName"].(string); ok && customVar != "" {
		varName = customVar
	}

	payload := params.Context
	if payload == nil {
		payload = make(map[string]any)
	}

	// Localiza o objeto de Update do Telegram:
	// 1. Em params.Context["webhook"]["body"] (quando vem pelo endpoint HTTP /api/webhooks/...)
	// 2. Em params.Context["body"]
	// 3. Diretamente em params.Context (em testes ou injeção direta)
	updateMap := payload
	if wh, ok := payload["webhook"].(map[string]any); ok {
		if b, exists := wh["body"]; exists {
			switch bodyVal := b.(type) {
			case map[string]any:
				updateMap = bodyVal
			case string:
				var parsed map[string]any
				if json.Unmarshal([]byte(bodyVal), &parsed) == nil {
					updateMap = parsed
				}
			}
		}
	} else if b, exists := payload["body"]; exists {
		switch bodyVal := b.(type) {
		case map[string]any:
			updateMap = bodyVal
		case string:
			var parsed map[string]any
			if json.Unmarshal([]byte(bodyVal), &parsed) == nil {
				updateMap = parsed
			}
		}
	}

	result := make(map[string]any)
	for k, v := range updateMap {
		result[k] = v
	}

	var msgMap map[string]any
	if m, ok := updateMap["message"].(map[string]any); ok {
		msgMap = m
	} else if ep, ok := updateMap["edited_message"].(map[string]any); ok {
		msgMap = ep
	} else if cp, ok := updateMap["channel_post"].(map[string]any); ok {
		msgMap = cp
	} else if cb, ok := updateMap["callback_query"].(map[string]any); ok {
		if m, ok := cb["message"].(map[string]any); ok {
			msgMap = m
		}
	}

	if msgMap != nil {
		// Extrai texto da mensagem ou legenda de mídia
		if text, ok := msgMap["text"].(string); ok {
			result["text"] = text
		} else if caption, ok := msgMap["caption"].(string); ok {
			result["text"] = caption
		}

		if msgId, ok := msgMap["message_id"]; ok {
			result["message_id"] = msgId
			result["messageId"] = msgId
		}

		// Extrai Chat Info
		if chat, ok := msgMap["chat"].(map[string]any); ok {
			result["chat"] = chat
			if chatIdRaw, exists := chat["id"]; exists {
				// Telegram IDs são inteiros.
				chatIdInt := toTelegramInt64(chatIdRaw)
				chatIdStr := telegramIDToString(chatIdRaw)
				result["chat_id"] = chatIdInt
				result["chatId"] = chatIdStr
				result["chatIdStr"] = chatIdStr
			}
		}

		// Extrai Sender Info
		if from, ok := msgMap["from"].(map[string]any); ok {
			result["from"] = from
		}
	}

	var chatIdVal any
	if c, ok := result["chat_id"]; ok {
		chatIdVal = c
	}
	chatIdStr, _ := result["chatIdStr"].(string)

	// Simulação de digitação em tempo real (typing) e mensagem de placeholder
	botToken, _ := getBotToken(params)
	if botToken != "" && chatIdVal != nil && chatIdStr != "" && chatIdStr != "0" {
		sendTyping := getBool(params.Data, "sendTyping", true)
		sendPlaceholder := getBool(params.Data, "sendPlaceholder", true)
		placeholderText := getString(params.Data, "placeholderText", "...")
		if placeholderText == "" {
			placeholderText = "..."
		}

		if sendTyping {
			_, _ = telegramRequest(ctx, botToken, "sendChatAction", map[string]any{
				"chat_id": chatIdVal,
				"action":  "typing",
			})
			// Mantém o status "a digitar..." a cada 4.5s enquanto o workflow estiver em execução
			go func() {
				ticker := time.NewTicker(4500 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						_, _ = telegramRequest(context.Background(), botToken, "sendChatAction", map[string]any{
							"chat_id": chatIdVal,
							"action":  "typing",
						})
					}
				}
			}()
		}

		if sendPlaceholder {
			initRespBytes, err := telegramRequest(ctx, botToken, "sendMessage", map[string]any{
				"chat_id": chatIdVal,
				"text":    placeholderText,
			})
			if err == nil {
				var initResp struct {
					OK     bool `json:"ok"`
					Result struct {
						MessageID int64 `json:"message_id"`
					} `json:"result"`
				}
				if json.Unmarshal(initRespBytes, &initResp) == nil && initResp.Result.MessageID > 0 {
					msgID := initResp.Result.MessageID
					result["placeholder_message_id"] = msgID
					result["placeholderMessageId"] = msgID
					result["placeholder_chat_id"] = chatIdVal
				}
			}
		}
	}

	outCtx := orchestrator.WorkflowContext{
		varName:     result,
		"text":      result["text"],
		"chat_id":   chatIdVal,
		"chatId":    chatIdStr,
		"chatIdStr": chatIdStr,
		"chat":      result["chat"],
		"from":      result["from"],
	}
	if pId, ok := result["placeholder_message_id"]; ok {
		outCtx["placeholder_message_id"] = pId
		outCtx["placeholderMessageId"] = pId
		outCtx["placeholder_chat_id"] = result["placeholder_chat_id"]
	}

	return outCtx, nil
}

// toTelegramInt64 converte um ID do Telegram para int64
func toTelegramInt64(v any) int64 {
	switch id := v.(type) {
	case float64:
		return int64(id)
	case int64:
		return id
	case int:
		return int64(id)
	case string:
		var n int64
		fmt.Sscanf(id, "%d", &n)
		return n
	default:
		return 0
	}
}

// telegramIDToString converte um ID do Telegram (float64 do JSON) para string inteira.
// Evita o bug de notação científica: fmt.Sprintf("%v", float64(123456789)) = "1.23456789e+08"
func telegramIDToString(v any) string {
	switch id := v.(type) {
	case float64:
		return fmt.Sprintf("%d", int64(id))
	case int64:
		return fmt.Sprintf("%d", id)
	case int:
		return fmt.Sprintf("%d", id)
	case string:
		return id
	default:
		return fmt.Sprintf("%v", v)
	}
}
