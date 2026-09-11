package whatsapp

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
// Descriptor for Send Message Action
// -----------------------------------------------------------------------------

func GetSendMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_SEND_MESSAGE",
		DisplayName:    "WhatsApp: Send Message",
		Description:    "Envia uma mensagem de texto no WhatsApp através da Cloud API da Meta.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_messages",
		Tags:           []string{"whatsapp", "message", "send", "text", "cloud"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			RecipientProperty,
			{
				DisplayName: "Message Text",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    false,
				Default:     "{{ $json.output || $json.text }}",
				Placeholder: "{{ $json.output }} (resposta da IA) ou texto customizado",
				Description: "Corpo do texto a enviar. Se conectado a um AI Agent, envia automaticamente a resposta gerada.",
			},
			{
				DisplayName: "Preview URL",
				Name:        "previewUrl",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, gera automaticamente miniatura caso haja links no texto.",
			},
			VariableNameProperty("sendMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Message Action
// -----------------------------------------------------------------------------

func ExecuteSendMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	phoneID, _ := template.Render(getString(params.Data, "phoneNumberId", ""), params.Context)
	phoneID = strings.TrimSpace(phoneID)

	// Fallbacks para phoneID
	if phoneID == "" {
		for _, key := range []string{"phone_number_id", "phoneNumberId"} {
			if v, ok := params.Context[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); s != "" && s != "0" {
					phoneID = s
					break
				}
			}
		}
	}
	if phoneID == "" {
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, key := range []string{"phone_number_id", "phoneNumberId"} {
					if v, ok := nested[key]; ok && v != nil {
						if s := fmt.Sprintf("%v", v); s != "" && s != "0" {
							phoneID = s
							break
						}
					}
				}
				if phoneID != "" {
					break
				}
			}
		}
	}

	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	to = strings.TrimSpace(to)

	// Fallbacks para destinatário (to)
	if to == "" {
		for _, key := range []string{"from", "to", "phone", "sender", "wa_id", "chatId", "chat_id"} {
			if v, ok := params.Context[key]; ok && v != nil {
				if s := fmt.Sprintf("%v", v); s != "" {
					to = s
					break
				}
			}
		}
	}
	if to == "" {
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, key := range []string{"from", "to", "phone", "sender", "wa_id", "chatId", "chat_id"} {
					if v, ok := nested[key]; ok && v != nil {
						if s := fmt.Sprintf("%v", v); s != "" {
							to = s
							break
						}
					}
				}
				if to != "" {
					break
				}
			}
		}
	}

	// A blank variable would reach the recipient unnoticed; the reporter leaves a trace of what came
	// out empty without changing the message.
	messageReporter := template.NewReporter()
	text := messageReporter.Render(getString(params.Data, "text", ""), params.Context)
	messageReporter.LogMissing("WhatsApp Send Message", params.NodeID)
	text = strings.TrimSpace(text)

	// Fallbacks para texto da mensagem (output do AI Agent ou text)
	if text == "" {
		if out, ok := params.Context["output"].(string); ok && out != "" {
			text = strings.TrimSpace(out)
		} else if txt, ok := params.Context["text"].(string); ok && txt != "" {
			text = strings.TrimSpace(txt)
		}
	}
	if text == "" {
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				if out, ok := nested["output"].(string); ok && out != "" {
					text = strings.TrimSpace(out)
					break
				} else if txt, ok := nested["text"].(string); ok && txt != "" {
					text = strings.TrimSpace(txt)
					break
				}
			}
		}
	}

	if phoneID == "" {
		return nil, fmt.Errorf("phoneNumberId é obrigatório — configure o Phone Number ID ou conecte a um trigger do WhatsApp")
	}
	if to == "" {
		return nil, fmt.Errorf("recipient (to) é obrigatório — configure o número de destino ou conecte a um trigger do WhatsApp")
	}
	if text == "" {
		return nil, fmt.Errorf("text é obrigatório — configure a mensagem ou conecte a um nó que gere saída (ex: AI Agent)")
	}

	// Converte Markdown de IA para a sintaxe nativa do WhatsApp (*negrito*, _itálico_, etc)
	formattedText := MarkdownToWhatsAppFormat(text)

	previewURL := getBool(params.Data, "previewUrl", true)
	varName := getString(params.Data, "variableName", "sendMessage")

	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                cleanPhoneNumber(to),
		"type":              "text",
		"text": map[string]any{
			"preview_url": previewURL,
			"body":        formattedText,
		},
	}

	respBytes, err := whatsappRequest(ctx, token, "POST", fmt.Sprintf("/%s/messages", phoneID), body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
		"text":  formattedText,
		"to":    to,
	}, nil
}
