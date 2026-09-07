package whatsapp

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestWhatsAppDescriptors(t *testing.T) {
	trigDesc := GetOnMessagesDescriptor("icon.svg")
	if trigDesc.Type != "WHATSAPP_ON_MESSAGES" {
		t.Errorf("esperado WHATSAPP_ON_MESSAGES, obtido %s", trigDesc.Type)
	}
	if !trigDesc.IsTrigger {
		t.Errorf("esperado IsTrigger=true")
	}

	sendDesc := GetSendMessageDescriptor("icon.svg")
	if sendDesc.Type != "WHATSAPP_SEND_MESSAGE" {
		t.Errorf("esperado WHATSAPP_SEND_MESSAGE, obtido %s", sendDesc.Type)
	}
	if sendDesc.Category != "action" {
		t.Errorf("esperado category action, obtido %s", sendDesc.Category)
	}

	mediaDesc := GetSendMediaDescriptor("icon.svg")
	if mediaDesc.Type != "WHATSAPP_SEND_MEDIA" {
		t.Errorf("esperado WHATSAPP_SEND_MEDIA, obtido %s", mediaDesc.Type)
	}
	if mediaDesc.Category != "action" {
		t.Errorf("esperado category action, obtido %s", mediaDesc.Category)
	}
	foundBinaryProp := false
	for _, p := range mediaDesc.Properties {
		if p.Name == "binaryPropertyName" {
			foundBinaryProp = true
			break
		}
	}
	if !foundBinaryProp {
		t.Errorf("esperado propriedade binaryPropertyName no descritor de WHATSAPP_SEND_MEDIA")
	}
}

func TestExecuteOnMessagesMetaPayload(t *testing.T) {
	// Payload oficial enviado pelo Meta WhatsApp Cloud API quando um usuário manda mensagem
	metaPayload := map[string]any{
		"webhook": map[string]any{
			"body": map[string]any{
				"object": "whatsapp_business_account",
				"entry": []any{
					map[string]any{
						"id": "WABA_ID_123456",
						"changes": []any{
							map[string]any{
								"field": "messages",
								"value": map[string]any{
									"messaging_product": "whatsapp",
									"metadata": map[string]any{
										"display_phone_number": "15550255555",
										"phone_number_id":      "104829104819201",
									},
									"contacts": []any{
										map[string]any{
											"profile": map[string]any{
												"name": "Gelson Costa",
											},
											"wa_id": "244923456789",
										},
									},
									"messages": []any{
										map[string]any{
											"from":      "244923456789",
											"id":        "wamid.HBgLMjQ0OTIzNDU2Nzg5FQIAEhgg...",
											"timestamp": "1725488100",
											"type":      "text",
											"text": map[string]any{
												"body": "Qual é a capital de Angola?",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	res, err := ExecuteOnMessages(context.Background(), orchestrator.ExecutorParams{
		Context: metaPayload,
		Data:    map[string]any{"variableName": "onMessages"},
	})

	if err != nil {
		t.Fatalf("erro inesperado ao executar trigger do WhatsApp: %v", err)
	}

	if res["text"] != "Qual é a capital de Angola?" {
		t.Errorf("esperado texto 'Qual é a capital de Angola?', obtido %v", res["text"])
	}

	if res["from"] != "244923456789" {
		t.Errorf("esperado from '244923456789', obtido %v", res["from"])
	}

	if res["phone_number_id"] != "104829104819201" {
		t.Errorf("esperado phone_number_id '104829104819201', obtido %v", res["phone_number_id"])
	}

	if res["sender_name"] != "Gelson Costa" {
		t.Errorf("esperado sender_name 'Gelson Costa', obtido %v", res["sender_name"])
	}
}

func TestMarkdownToWhatsAppFormat(t *testing.T) {
	input := "A capital de Angola é **Luanda**.\n\n# Principais Características\n- População: **2.5 milhões**\n- Saiba mais no site [Governo](https://governo.gov.ao)\n\nVeja o código:\n```python\nprint('Olá Angola')\n```"

	formatted := MarkdownToWhatsAppFormat(input)

	// Negrito deve ser *Luanda* no WhatsApp
	if !strings.Contains(formatted, "*Luanda*") {
		t.Errorf("esperado conter '*Luanda*', obtido: %s", formatted)
	}

	// Cabeçalho deve ser *Principais Características*
	if !strings.Contains(formatted, "*Principais Características*") {
		t.Errorf("esperado conter '*Principais Características*', obtido: %s", formatted)
	}

	// Link deve ser convertido para texto legível
	if !strings.Contains(formatted, "Governo (https://governo.gov.ao)") {
		t.Errorf("esperado link formatado, obtido: %s", formatted)
	}

	// Bloco de código deve ter ```
	if !strings.Contains(formatted, "```print('Olá Angola')```") {
		t.Errorf("esperado bloco de código, obtido: %s", formatted)
	}
}
