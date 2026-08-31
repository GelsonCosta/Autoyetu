package appypay

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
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
				Description: "Número de telefone cadastrado no Multicaixa Express do cliente (9 dígitos).",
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
				DisplayName: "Descrição do Pedido (Opcional)",
				Name:        "description",
				Type:        "string",
				Placeholder: "ex: Pedido Loja Online #1234",
				Description: "Descrição que aparecerá na notificação do MCX.",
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

	rawPhone := parseParamString(params.Data, "phoneNumber", params.Context, "")
	if rawPhone == "" {
		rawPhone = parseParamString(params.Data, "phone", params.Context, "")
	}
	rawTxID := parseParamString(params.Data, "merchantTransactionId", params.Context, "")
	rawDesc := parseParamString(params.Data, "description", params.Context, "")
	rawCustName := parseParamString(params.Data, "customerName", params.Context, "")
	rawCustEmail := parseParamString(params.Data, "customerEmail", params.Context, "")
	amount := parseParamFloat(params.Data, "amount", params.Context, 0)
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
		txID = fmt.Sprintf("TX%d", time.Now().UnixNano()%10000000000)
	}
	if len(txID) > 15 {
		txID = txID[:15]
	}

	apiPhone := cleanPhone
	if strings.EqualFold(cfg.Environment, "sandbox") && (cleanPhone == "900000000" || cleanPhone == "") {
		apiPhone = "900000000"
	}

	desc := strings.TrimSpace(rawDesc)
	if desc == "" {
		desc = fmt.Sprintf("Pedido %s", txID)
	}

	paymentMethod := cfg.getGpoMethod()

	payload := map[string]any{
		"amount":                amount,
		"currency":              "AOA",
		"description":           desc,
		"merchantTransactionId": txID,
		"paymentMethod":         paymentMethod,
		"paymentInfo": map[string]any{
			"phoneNumber": apiPhone,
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

	var rawResp map[string]any
	if err := json.Unmarshal(respBytes, &rawResp); err != nil {
		rawResp = map[string]any{
			"raw": string(respBytes),
		}
	}

	status := "PENDING"
	if respStatus, ok := rawResp["responseStatus"].(map[string]any); ok {
		if s, ok := respStatus["status"].(string); ok && s != "" {
			status = strings.ToUpper(s)
		}
	}
	if s, ok := rawResp["status"].(string); ok && s != "" {
		status = strings.ToUpper(s)
	}

	txIDResp := getString(rawResp, "id", getString(rawResp, "transactionId", txID))

	result := map[string]any{
		"success":               statusCode < 400,
		"status":                status,
		"statusCode":            statusCode,
		"transactionId":         txIDResp,
		"merchantTransactionId": txID,
		"phoneNumber":           cleanPhone,
		"amount":                amount,
		"method":                "GPO",
		"paymentMethod":         paymentMethod,
		"rawResponse":           rawResp,
	}

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
