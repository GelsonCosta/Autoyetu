package kamba_sms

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
// Descriptor for Send Bulk SMS
// -----------------------------------------------------------------------------

func GetSendBulkSMSDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "KAMBA_SMS_SEND_BULK",
		DisplayName:    "KambaSMS: Enviar SMS em Lote",
		Description:    "Envia uma mensagem SMS para múltiplos destinatários simultaneamente em Angola.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "kamba_sms",
		GroupID:        "kamba_messages",
		Tags:           []string{"kamba", "sms", "lote", "bulk", "campanha", "marketing", "disparo"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Destinatários (Lista ou Separados por Vírgula)",
				Name:        "recipients",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "+244923000001, +244912000002, +244900000003 ou {{ $json.recipients }}",
				Description: "Lista de números de telefone separados por vírgula ou quebras de linha.",
			},
			{
				DisplayName: "Mensagem (Texto)",
				Name:        "message",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Mensagem a ser disparada para todos os contatos.",
				Description: "Texto do SMS.",
			},
			{
				DisplayName: "Sender ID (Remetente)",
				Name:        "senderId",
				Type:        "string",
				Placeholder: "ex: SuaMarca",
				Description: "Nome do remetente aprovado.",
			},
			VariableNameProperty("sendBulkSMS"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Bulk SMS
// -----------------------------------------------------------------------------

func ExecuteSendBulkSMS(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da KambaSMS não encontrada na credencial selecionada")
	}

	rawRecipients, _ := template.Render(getString(params.Data, "recipients", ""), params.Context)
	msgText, _ := template.Render(getString(params.Data, "message", ""), params.Context)
	senderID, _ := template.Render(getString(params.Data, "senderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendBulkSMS")

	if rawRecipients == "" {
		return nil, fmt.Errorf("a lista de destinatários ('recipients') é obrigatória")
	}
	if msgText == "" {
		return nil, fmt.Errorf("o texto da mensagem é obrigatório")
	}

	// Normaliza lista de números
	parts := strings.FieldsFunc(rawRecipients, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	})

	var normalizedList []string
	for _, p := range parts {
		clean := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(p), " ", ""), "-", "")
		if clean != "" {
			if !strings.HasPrefix(clean, "+") {
				if strings.HasPrefix(clean, "244") {
					clean = "+" + clean
				} else {
					clean = "+244" + clean
				}
			}
			normalizedList = append(normalizedList, clean)
		}
	}

	if len(normalizedList) == 0 {
		return nil, fmt.Errorf("nenhum número de telefone válido encontrado")
	}

	payload := map[string]any{
		"recipients": normalizedList,
		"text":       msgText,
	}
	if senderID != "" {
		payload["sender_id"] = senderID
	}

	respBytes, statusCode, err := kambaRequest(ctx, apiKey, "POST", "/messages/send-bulk", nil, payload)
	if err != nil {
		// Fallback: se o endpoint send-bulk não estiver disponível, dispara individualmente
		sentCount := 0
		var results []map[string]any
		for _, num := range normalizedList {
			singlePayload := map[string]any{
				"to":   num,
				"text": msgText,
			}
			if senderID != "" {
				singlePayload["sender_id"] = senderID
			}
			sBytes, sCode, sErr := kambaRequest(ctx, apiKey, "POST", "/messages/send", nil, singlePayload)
			if sErr == nil && sCode < 400 {
				sentCount++
				var itemResp map[string]any
				if json.Unmarshal(sBytes, &itemResp) == nil {
					results = append(results, itemResp)
				}
			}
		}

		return orchestrator.WorkflowContext{
			varName: map[string]any{
				"total":   len(normalizedList),
				"sent":    sentCount,
				"success": sentCount > 0,
				"results": results,
			},
		}, nil
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		respData = map[string]any{
			"raw":        string(respBytes),
			"statusCode": statusCode,
			"total":      len(normalizedList),
			"success":    true,
		}
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}
