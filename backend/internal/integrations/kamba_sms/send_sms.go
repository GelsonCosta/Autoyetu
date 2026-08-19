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
// Descriptor for Send SMS
// -----------------------------------------------------------------------------

func GetSendSMSDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "KAMBA_SMS_SEND_MESSAGE",
		DisplayName:    "KambaSMS: Enviar SMS",
		Description:    "Envia uma mensagem SMS para qualquer número em Angola (Unitel, Movicel, Africell) com entrega rápida.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "kamba_sms",
		GroupID:        "kamba_messages",
		Tags:           []string{"kamba", "sms", "angola", "mensagem", "unitel", "movicel", "africell", "notificação"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Destinatário (Para)",
				Name:        "to",
				Type:        "string",
				Required:    true,
				Placeholder: "+244923000000 ou 923000000",
				Description: "Número de telefone do destinatário com ou sem o indicativo +244.",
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
				DisplayName: "Sender ID (Remetente Personalizado)",
				Name:        "senderId",
				Type:        "string",
				Placeholder: "ex: SuaMarca",
				Description: "Nome do remetente aprovado na sua conta KambaSMS (opcional).",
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
		return nil, fmt.Errorf("API Key da KambaSMS não encontrada na credencial selecionada")
	}

	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	msgText, _ := template.Render(getString(params.Data, "message", ""), params.Context)
	senderID, _ := template.Render(getString(params.Data, "senderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendSMS")

	if to == "" {
		return nil, fmt.Errorf("o número do destinatário ('to') é obrigatório")
	}
	if msgText == "" {
		return nil, fmt.Errorf("o texto da mensagem é obrigatório")
	}

	cleanTo := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(to), " ", ""), "-", "")
	if !strings.HasPrefix(cleanTo, "+") {
		if strings.HasPrefix(cleanTo, "244") {
			cleanTo = "+" + cleanTo
		} else {
			cleanTo = "+244" + cleanTo
		}
	}

	payload := map[string]any{
		"to":   cleanTo,
		"text": msgText,
	}
	if senderID != "" {
		payload["sender_id"] = senderID
		payload["from"] = senderID
	}

	respBytes, statusCode, err := kambaRequest(ctx, apiKey, "POST", "/messages/send", nil, payload)
	if err != nil {
		return nil, fmt.Errorf("falha ao enviar SMS via KambaSMS: %w", err)
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		respData = map[string]any{
			"raw":        string(respBytes),
			"statusCode": statusCode,
			"success":    true,
		}
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}
