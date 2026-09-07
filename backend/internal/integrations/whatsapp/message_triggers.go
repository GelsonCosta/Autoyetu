package whatsapp

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for On Messages Trigger
// -----------------------------------------------------------------------------

func GetOnMessagesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_MESSAGES",
		DisplayName:    "WhatsApp: On Messages",
		Description:    "Dispara no recebimento de novas mensagens enviadas por contatos no WhatsApp (texto, mídias, botões, localização).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "message", "incoming", "receive", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Phone Number ID (Opcional)",
				Name:        "phoneNumberId",
				Type:        "string",
				Required:    false,
				Placeholder: "e.g. 104829104819201 ou deixe vazio para automático",
				Description: "ID do número de telefone no Meta Developers. Se vazio, detecta automaticamente pelo webhook.",
			},
			{
				DisplayName: "ℹ️ URL do Webhook da Meta",
				Name:        "webhookUrlNotice",
				Type:        "notice",
				Default:     "Configure este URL no painel Meta for Developers (WhatsApp > Configuração): {publicUrl}/api/webhooks/{workflowId}/wa-{nodeId}",
				Description: "",
			},
			{
				DisplayName: "Verify Token (Opcional)",
				Name:        "verifyToken",
				Type:        "string",
				Required:    false,
				Placeholder: "meu_token_secreto_meta",
				Description: "Token de verificação configurado no painel da Meta para validar o webhook.",
			},
			VariableNameProperty("onMessages"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for On Messages Trigger
// -----------------------------------------------------------------------------

func ExecuteOnMessages(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := getString(params.Data, "variableName", "onMessages")

	payload := params.Context
	if payload == nil {
		payload = make(map[string]any)
	}

	// 1. Desempacota payload de Webhook HTTP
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

	// 2. Extrai dados da Meta Cloud API:
	// Estrutura padrão: entry[0].changes[0].value
	var textBody string
	var senderPhone string
	var senderName string
	var messageID string
	var msgType string
	var phoneID string
	var timestamp string

	if entries, ok := updateMap["entry"].([]any); ok && len(entries) > 0 {
		if entryMap, ok := entries[0].(map[string]any); ok {
			if changes, ok := entryMap["changes"].([]any); ok && len(changes) > 0 {
				if changeMap, ok := changes[0].(map[string]any); ok {
					if val, ok := changeMap["value"].(map[string]any); ok {
						// Metadata (phone_number_id do bot da empresa)
						if meta, ok := val["metadata"].(map[string]any); ok {
							if pid, ok := meta["phone_number_id"].(string); ok {
								phoneID = pid
							}
						}

						// Contatos (Nome do utilizador)
						if contacts, ok := val["contacts"].([]any); ok && len(contacts) > 0 {
							if contact, ok := contacts[0].(map[string]any); ok {
								if prof, ok := contact["profile"].(map[string]any); ok {
									if name, ok := prof["name"].(string); ok {
										senderName = name
									}
								}
							}
						}

						// Mensagens
						if msgs, ok := val["messages"].([]any); ok && len(msgs) > 0 {
							if msg, ok := msgs[0].(map[string]any); ok {
								if id, ok := msg["id"].(string); ok {
									messageID = id
								}
								if from, ok := msg["from"].(string); ok {
									senderPhone = from
								}
								if ts, ok := msg["timestamp"].(string); ok {
									timestamp = ts
								}
								if t, ok := msg["type"].(string); ok {
									msgType = t
								}

								// Extração do conteúdo conforme o tipo
								switch msgType {
								case "text":
									if txtObj, ok := msg["text"].(map[string]any); ok {
										if b, ok := txtObj["body"].(string); ok {
											textBody = b
										}
									}
								case "interactive":
									if inter, ok := msg["interactive"].(map[string]any); ok {
										if br, ok := inter["button_reply"].(map[string]any); ok {
											textBody = getString(br, "title", getString(br, "id", ""))
										} else if lr, ok := inter["list_reply"].(map[string]any); ok {
											textBody = getString(lr, "title", getString(lr, "id", ""))
										}
									}
								case "button":
									if btn, ok := msg["button"].(map[string]any); ok {
										textBody = getString(btn, "text", getString(btn, "payload", ""))
									}
								case "image", "video", "audio", "document":
									if mediaObj, ok := msg[msgType].(map[string]any); ok {
										textBody = getString(mediaObj, "caption", "")
										result["media_id"] = getString(mediaObj, "id", "")
									}
								}
							}
						}
					}
				}
			}
		}
	}

	// Fallback direto se o payload já estiver semi-extraído (ex: testes ou injeção simplificada)
	if textBody == "" {
		if t, ok := updateMap["text"].(string); ok {
			textBody = t
		}
	}
	if senderPhone == "" {
		if f, ok := updateMap["from"].(string); ok {
			senderPhone = f
		} else if f, ok := updateMap["phone"].(string); ok {
			senderPhone = f
		} else if f, ok := updateMap["to"].(string); ok {
			senderPhone = f
		}
	}

	// Injeta variáveis planas no resultado
	result["text"] = textBody
	result["from"] = senderPhone
	result["to"] = senderPhone
	result["sender"] = senderPhone
	result["phone"] = senderPhone
	result["name"] = senderName
	result["sender_name"] = senderName
	result["contact_name"] = senderName
	result["message_id"] = messageID
	result["messageId"] = messageID
	result["type"] = msgType
	result["timestamp"] = timestamp
	if phoneID != "" {
		result["phone_number_id"] = phoneID
		result["phoneNumberId"] = phoneID
	}

	return orchestrator.WorkflowContext{
		varName:           result,
		"text":            textBody,
		"from":            senderPhone,
		"to":              senderPhone,
		"sender":          senderPhone,
		"phone":           senderPhone,
		"name":            senderName,
		"sender_name":     senderName,
		"contact_name":    senderName,
		"message_id":      messageID,
		"messageId":       messageID,
		"type":            msgType,
		"phone_number_id": phoneID,
		"phoneNumberId":   phoneID,
		"timestamp":       timestamp,
	}, nil
}

