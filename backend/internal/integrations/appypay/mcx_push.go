package appypay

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
// Descriptor for Send Multicaixa Express Payment (GPO Push)
// -----------------------------------------------------------------------------

func GetSendMCXPushDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_SEND_MCX_PUSH",
		DisplayName:    "Send Multicaixa Express Payment",
		Description:    "Envia uma solicitação de pagamento push direto para o telemóvel do cliente no aplicativo Multicaixa Express (MCX).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_mcx",
		Tags:           []string{"appypay", "multicaixa", "express", "mcx", "push", "pagamento", "angola"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "Número de Telefone (MCX)",
				Name:        "phoneNumber",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 923000000 ou {{ $json.phone }}",
				Description: "Número de telefone cadastrado no Multicaixa Express do cliente (sem +244 ou com 9 dígitos).",
			},
			{
				DisplayName: "Valor (Kwanzas / AOA)",
				Name:        "amount",
				Type:        "number",
				Required:    true,
				Placeholder: "ex: 15000.00",
				Description: "Valor do pagamento a ser cobrado em Kwanzas (AOA).",
			},
			{
				DisplayName: "ID da Transação do Comerciante",
				Name:        "merchantTransactionId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: PED-12345 ou {{ $json.orderId }}",
				Description: "Identificador único do pedido na sua loja/sistema (1 a 15 caracteres alfanuméricos).",
			},
			{
				DisplayName: "Nome do Cliente (Opcional)",
				Name:        "customerName",
				Type:        "string",
				Placeholder: "ex: João Manuel",
				Description: "Nome do comprador para registo.",
			},
			{
				DisplayName: "Email do Cliente (Opcional)",
				Name:        "customerEmail",
				Type:        "string",
				Placeholder: "ex: cliente@email.com",
				Description: "Email para envio de notificação/recibo.",
			},
			VariableNameProperty("mcxPayment"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Multicaixa Express Payment
// -----------------------------------------------------------------------------

func ExecuteSendMCXPush(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	rawPhone, _ := template.Render(getString(params.Data, "phoneNumber", ""), params.Context)
	rawTxID, _ := template.Render(getString(params.Data, "merchantTransactionId", ""), params.Context)
	rawCustName, _ := template.Render(getString(params.Data, "customerName", ""), params.Context)
	rawCustEmail, _ := template.Render(getString(params.Data, "customerEmail", ""), params.Context)
	amount := getFloat(params.Data, "amount", 0)
	varName := getString(params.Data, "variableName", "mcxPayment")

	cleanPhone := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(rawPhone), " ", ""), "-", "")
	cleanPhone = strings.TrimPrefix(cleanPhone, "+244")
	cleanPhone = strings.TrimPrefix(cleanPhone, "244")

	if cleanPhone == "" {
		return nil, fmt.Errorf("o número de telefone do Multicaixa Express é obrigatório")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("o valor do pagamento deve ser superior a 0")
	}

	txID := strings.TrimSpace(rawTxID)
	if txID == "" {
		return nil, fmt.Errorf("o merchantTransactionId é obrigatório")
	}
	if len(txID) > 15 {
		txID = txID[:15]
	}

	payload := map[string]any{
		"amount":                amount,
		"currency":              "AOA",
		"merchantTransactionId": txID,
		"paymentMethod":         "GPO",
		"paymentInfo": map[string]any{
			"phoneNumber": cleanPhone,
		},
	}

	if rawCustName != "" || rawCustEmail != "" {
		notifyObj := map[string]any{
			"telephone": cleanPhone,
		}
		if rawCustName != "" {
			notifyObj["name"] = rawCustName
		}
		if rawCustEmail != "" {
			notifyObj["email"] = rawCustEmail
		}
		payload["notify"] = notifyObj
	}

	respBytes, statusCode, err := appypayRequest(ctx, cfg, "POST", "/charges", nil, payload)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		respData = map[string]any{
			"raw":        string(respBytes),
			"statusCode": statusCode,
			"success":    statusCode < 400,
		}
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}
