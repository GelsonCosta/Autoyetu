package esms

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Send SMS
// -----------------------------------------------------------------------------

func GetSendSMSDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ESMS_SEND_SMS",
		DisplayName:    "eSMS Africa: Enviar SMS",
		Description:    "Envia uma mensagem SMS através da eSMS Africa com autenticação por chave de API.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "esms",
		GroupID:        "esms_messages",
		Tags:           []string{"esms", "sms", "mensagem", "angola", "africa", "notificação", "envio"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseURLProperty,
			{
				DisplayName: "Destinatário (Para)",
				Name:        "to",
				Type:        "string",
				Required:    true,
				Placeholder: "+244923000000 ou 923000000",
				Description: "Número de telefone do destinatário. O número é normalizado automaticamente para o formato +244.",
			},
			{
				DisplayName: "Mensagem (Texto)",
				Name:        "message",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Olá! O seu pedido foi confirmado com sucesso.",
				Description: "Texto da mensagem SMS a ser enviada.",
			},
			{
				DisplayName: "Sender ID (Remetente)",
				Name:        "senderId",
				Type:        "string",
				Placeholder: "ex: SuaMarca",
				Description: "Nome do remetente aprovado na sua conta eSMS Africa (opcional).",
			},
			VariableNameProperty("sendSMS"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send SMS
// -----------------------------------------------------------------------------

func ExecuteSendSMS(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("chave de API da eSMS Africa não encontrada na credencial selecionada")
	}

	baseURL := resolveBaseURL(params)
	to := parseParamString(params.Data, "to", params.Context, "")
	msgText := parseParamString(params.Data, "message", params.Context, "")
	senderID := parseParamString(params.Data, "senderId", params.Context, "")
	varName := getString(params.Data, "variableName", "sendSMS")

	if to == "" {
		return nil, fmt.Errorf("o número do destinatário ('to') é obrigatório")
	}
	if msgText == "" {
		return nil, fmt.Errorf("o texto da mensagem é obrigatório")
	}

	cleanTo := normalizeAngolaNumber(to)
	if cleanTo == "" || cleanTo == "+244" {
		return nil, fmt.Errorf("o número do destinatário ('to') é inválido: %q", to)
	}

	payload := map[string]any{
		"to":      cleanTo,
		"message": msgText,
	}
	if senderID != "" {
		payload["sender_id"] = senderID
		payload["from"] = senderID
	}

	respBytes, statusCode, err := esmsRequest(ctx, apiKey, baseURL, "POST", "/v1/sms/send", nil, payload)
	if err != nil {
		return nil, fmt.Errorf("falha ao enviar SMS via eSMS Africa: %w", err)
	}

	raw := decodeResponse(respBytes, statusCode)

	result := mergeRaw(map[string]any{
		"success":     true,
		"statusCode":  statusCode,
		"to":          cleanTo,
		"message":     msgText,
		"senderId":    senderID,
		"rawResponse": raw,
	}, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
