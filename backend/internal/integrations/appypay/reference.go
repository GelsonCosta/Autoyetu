package appypay

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Create Multicaixa Reference (REF)
// -----------------------------------------------------------------------------

func GetCreateReferenceDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_CREATE_REFERENCE",
		DisplayName:    "Create Multicaixa Reference",
		Description:    "Gera uma Entidade e Referência de pagamento Multicaixa para liquidação em caixas ATM ou Internet Banking.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_ref",
		Tags:           []string{"appypay", "referência", "multicaixa", "atm", "entidade", "pagamento", "angola"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "Valor (Kwanzas / AOA)",
				Name:        "amount",
				Type:        "number",
				Required:    true,
				Placeholder: "ex: 25000.00",
				Description: "Valor total a pagar por referência em Kwanzas.",
			},
			{
				DisplayName: "ID da Transação do Comerciante",
				Name:        "merchantTransactionId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: REF-12345 ou {{ $json.orderId }}",
				Description: "Identificador único do pedido na sua loja (1 a 15 caracteres).",
			},
			{
				DisplayName: "Descrição do Pedido (Opcional)",
				Name:        "description",
				Type:        "string",
				Placeholder: "ex: Pagamento Pedido #1234",
				Description: "Descrição que aparecerá no extrato do cliente.",
			},
			{
				DisplayName: "Número de Referência Personalizado (Opcional)",
				Name:        "referenceNumber",
				Type:        "string",
				Placeholder: "ex: 123456789 (deixe vazio para gerar automaticamente)",
				Description: "Número de 9 dígitos para a referência bancária.",
			},
			{
				DisplayName: "Validade em Minutos (Opcional)",
				Name:        "expiryMinutes",
				Type:        "number",
				Default:     1440, // 24 horas padrão
				Description: "Tempo em minutos até a referência expirar (padrão: 1440 min = 24h).",
			},
			{
				DisplayName: "Telefone do Cliente para SMS (Opcional)",
				Name:        "notifyPhone",
				Type:        "string",
				Placeholder: "ex: 923000000",
				Description: "Se informado, a AppyPay envia um SMS com os dados da referência para o cliente.",
			},
			{
				DisplayName: "Email do Cliente (Opcional)",
				Name:        "notifyEmail",
				Type:        "string",
				Placeholder: "ex: cliente@email.com",
				Description: "Email do cliente para envio dos dados da referência.",
			},
			VariableNameProperty("mcxReference"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Create Multicaixa Reference
// -----------------------------------------------------------------------------

func ExecuteCreateReference(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	txID := parseParamString(params.Data, "merchantTransactionId", params.Context, "")
	rawPhone := parseParamString(params.Data, "notifyPhone", params.Context, "")
	rawEmail := parseParamString(params.Data, "notifyEmail", params.Context, "")
	rawDesc := parseParamString(params.Data, "description", params.Context, "")
	rawRefNum := parseParamString(params.Data, "referenceNumber", params.Context, "")
	amount := parseParamFloat(params.Data, "amount", params.Context, 0)
	expiryMins := parseParamFloat(params.Data, "expiryMinutes", params.Context, 1440)
	varName := getString(params.Data, "variableName", "mcxReference")

	if amount <= 0 {
		return nil, fmt.Errorf("o valor da referência deve ser superior a 0")
	}

	if txID == "" {
		txID = fmt.Sprintf("TX%d", time.Now().UnixNano()%10000000000)
	}
	if len(txID) > 15 {
		txID = txID[:15]
	}

	refNum := strings.TrimSpace(rawRefNum)
	if refNum == "" {
		refNum = fmt.Sprintf("%09d", 100000000+rand.Intn(900000000))
	}

	// AppyPay expects dueDate formatted as ISO without ms: YYYY-MM-DDTHH:MM:SS
	dueDate := time.Now().Add(time.Duration(expiryMins) * time.Minute).UTC().Format("2006-01-02T15:04:05")

	desc := strings.TrimSpace(rawDesc)
	if desc == "" {
		desc = fmt.Sprintf("Pedido %s", txID)
	}

	paymentMethod := cfg.getRefMethod()

	payload := map[string]any{
		"amount":                amount,
		"currency":              "AOA",
		"description":           desc,
		"merchantTransactionId": txID,
		"paymentMethod":         paymentMethod,
		"paymentInfo": map[string]any{
			"referenceNumber": refNum,
			"dueDate":         dueDate,
		},
	}

	cleanPhone := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(rawPhone), " ", ""), "-", "")
	cleanPhone = strings.TrimPrefix(cleanPhone, "+244")
	cleanPhone = strings.TrimPrefix(cleanPhone, "244")

	if cleanPhone != "" || rawEmail != "" {
		notifyObj := map[string]any{}
		if cleanPhone != "" {
			notifyObj["telephone"] = cleanPhone
		}
		if rawEmail != "" {
			notifyObj["email"] = rawEmail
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

	// Extract entity and reference details accurately from AppyPay responseStatus
	entity := "10116" // Default AppyPay Multicaixa Entity
	if respStatus, ok := rawResp["responseStatus"].(map[string]any); ok {
		if refMap, ok := respStatus["reference"].(map[string]any); ok {
			if ent, ok := refMap["entity"].(string); ok && ent != "" {
				entity = ent
			}
			if rNum, ok := refMap["referenceNumber"].(string); ok && rNum != "" {
				refNum = rNum
			}
			if dDate, ok := refMap["dueDate"].(string); ok && dDate != "" {
				dueDate = dDate
			}
		}
	}
	if ent, ok := rawResp["entity"].(string); ok && ent != "" {
		entity = ent
	}

	txIDResp := getString(rawResp, "id", getString(rawResp, "transactionId", txID))

	statusStr := "PENDING"
	if s, ok := rawResp["status"].(string); ok && s != "" {
		statusStr = s
	} else if respStatus, ok := rawResp["responseStatus"].(map[string]any); ok {
		if s, ok := respStatus["status"].(string); ok && s != "" {
			statusStr = s
		}
	}

	result := map[string]any{
		"success":               statusCode < 400,
		"status":                statusStr,
		"statusCode":            statusCode,
		"transactionId":         txIDResp,
		"merchantTransactionId": txID,
		"entity":                entity,
		"referenceNumber":       refNum,
		"amount":                amount,
		"dueDate":               dueDate,
		"method":                "REF",
		"paymentMethod":         paymentMethod,
		"rawResponse":           rawResp,
	}

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
