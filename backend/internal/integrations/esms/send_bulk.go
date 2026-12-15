package esms

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Send Bulk SMS
// -----------------------------------------------------------------------------

func GetSendBulkDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ESMS_SEND_BULK",
		DisplayName:    "eSMS Africa: Enviar SMS em Lote",
		Description:    "Envia a mesma mensagem SMS para vários destinatários num único pedido. Limite de 1000 destinatários por pedido.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "esms",
		GroupID:        "esms_messages",
		Tags:           []string{"esms", "sms", "lote", "bulk", "campanha", "marketing", "disparo"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseURLProperty,
			{
				DisplayName: "Destinatários (Lista)",
				Name:        "recipients",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "923000001, 924000002, 925000003 ou {{ $json.recipients }}",
				Description: "Números de telefone separados por vírgula, ponto e vírgula ou quebra de linha (máximo 1000). Todos são normalizados para +244.",
			},
			{
				DisplayName: "Mensagem (Texto)",
				Name:        "message",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Mensagem a ser disparada para todos os contactos.",
				Description: "Texto do SMS enviado a todos os destinatários.",
			},
			{
				DisplayName: "Sender ID (Remetente)",
				Name:        "senderId",
				Type:        "string",
				Placeholder: "ex: SuaMarca",
				Description: "Nome do remetente aprovado na sua conta eSMS Africa (opcional).",
			},
			VariableNameProperty("sendBulk"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Bulk SMS
// -----------------------------------------------------------------------------

func ExecuteSendBulk(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("chave de API da eSMS Africa não encontrada na credencial selecionada")
	}

	baseURL := resolveBaseURL(params)
	rawRecipients := parseParamString(params.Data, "recipients", params.Context, "")
	msgText := parseParamString(params.Data, "message", params.Context, "")
	senderID := parseParamString(params.Data, "senderId", params.Context, "")
	varName := getString(params.Data, "variableName", "sendBulk")

	if rawRecipients == "" {
		return nil, fmt.Errorf("a lista de destinatários ('recipients') é obrigatória")
	}
	if msgText == "" {
		return nil, fmt.Errorf("o texto da mensagem é obrigatório")
	}

	recipients := parseRecipientList(rawRecipients)
	if len(recipients) == 0 {
		return nil, fmt.Errorf("nenhum número de telefone válido encontrado na lista de destinatários")
	}

	// Limite documentado da eSMS Africa: 1000 destinatários por pedido.
	if len(recipients) > esmsMaxBulkRecipients {
		return nil, fmt.Errorf("a lista de destinatários excede o limite de %d números por pedido (recebidos: %d)", esmsMaxBulkRecipients, len(recipients))
	}

	payload := map[string]any{
		"recipients": recipients,
		"message":    msgText,
	}
	if senderID != "" {
		payload["sender_id"] = senderID
		payload["from"] = senderID
	}

	respBytes, statusCode, err := esmsRequest(ctx, apiKey, baseURL, "POST", "/v1/sms/send-bulk", nil, payload)
	if err != nil {
		return nil, fmt.Errorf("falha ao enviar SMS em lote via eSMS Africa: %w", err)
	}

	raw := decodeResponse(respBytes, statusCode)

	result := mergeRaw(map[string]any{
		"success":     true,
		"statusCode":  statusCode,
		"total":       len(recipients),
		"recipients":  recipients,
		"message":     msgText,
		"senderId":    senderID,
		"rawResponse": raw,
	}, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
