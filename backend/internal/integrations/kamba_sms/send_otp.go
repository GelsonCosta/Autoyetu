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
// Descriptor for Send OTP (Verification Code)
// -----------------------------------------------------------------------------

func GetSendOTPDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "KAMBA_SMS_SEND_OTP",
		DisplayName:    "KambaSMS: Enviar Código OTP (2FA)",
		Description:    "Envia um código de autenticação/verificação de uso único (OTP/2FA) para o cliente.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "kamba_sms",
		GroupID:        "kamba_messages",
		Tags:           []string{"kamba", "sms", "otp", "2fa", "verificação", "código", "autenticação"},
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
				Description: "Número de telefone do usuário.",
			},
			{
				DisplayName: "Código OTP",
				Name:        "code",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 489201 ou {{ $json.otpCode }}",
				Description: "Código numérico ou alfanumérico a ser enviado.",
			},
			{
				DisplayName: "Nome do Serviço / Aplicação",
				Name:        "serviceName",
				Type:        "string",
				Default:     "Autoyetu",
				Placeholder: "ex: Autoyetu, SeuBanco, SeuApp",
				Description: "Nome do serviço exibido no modelo do SMS.",
			},
			{
				DisplayName: "Sender ID (Opcional)",
				Name:        "senderId",
				Type:        "string",
				Placeholder: "ex: SeuApp",
				Description: "Nome do remetente aprovado.",
			},
			VariableNameProperty("sendOTP"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send OTP
// -----------------------------------------------------------------------------

func ExecuteSendOTP(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da KambaSMS não encontrada na credencial selecionada")
	}

	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	code, _ := template.Render(getString(params.Data, "code", ""), params.Context)
	serviceName, _ := template.Render(getString(params.Data, "serviceName", "Autoyetu"), params.Context)
	senderID, _ := template.Render(getString(params.Data, "senderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendOTP")

	if to == "" {
		return nil, fmt.Errorf("o número do destinatário ('to') é obrigatório")
	}
	if code == "" {
		return nil, fmt.Errorf("o código OTP é obrigatório")
	}

	cleanTo := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(to), " ", ""), "-", "")
	if !strings.HasPrefix(cleanTo, "+") {
		if strings.HasPrefix(cleanTo, "244") {
			cleanTo = "+" + cleanTo
		} else {
			cleanTo = "+244" + cleanTo
		}
	}

	messageText := fmt.Sprintf("O seu código de verificação para %s é: %s. Não o partilhe com ninguém.", serviceName, code)

	payload := map[string]any{
		"to":   cleanTo,
		"text": messageText,
	}
	if senderID != "" {
		payload["sender_id"] = senderID
	}

	respBytes, statusCode, err := kambaRequest(ctx, apiKey, "POST", "/messages/send", nil, payload)
	if err != nil {
		return nil, fmt.Errorf("falha ao enviar código OTP via KambaSMS: %w", err)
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
