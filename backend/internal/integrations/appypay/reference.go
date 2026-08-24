package appypay

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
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
				Placeholder: "ex: REF-12345",
				Description: "Identificador único do pedido na sua loja (1 a 15 caracteres).",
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

	rawTxID, _ := template.Render(getString(params.Data, "merchantTransactionId", ""), params.Context)
	rawPhone, _ := template.Render(getString(params.Data, "notifyPhone", ""), params.Context)
	rawEmail, _ := template.Render(getString(params.Data, "notifyEmail", ""), params.Context)
	amount := getFloat(params.Data, "amount", 0)
	expiryMins := getFloat(params.Data, "expiryMinutes", 1440)
	varName := getString(params.Data, "variableName", "mcxReference")

	if amount <= 0 {
		return nil, fmt.Errorf("o valor da referência deve ser superior a 0")
	}

	txID := strings.TrimSpace(rawTxID)
	if txID == "" {
		return nil, fmt.Errorf("o merchantTransactionId é obrigatório")
	}
	if len(txID) > 15 {
		txID = txID[:15]
	}

	expiryDate := time.Now().Add(time.Duration(expiryMins) * time.Minute).Format("2006-01-02T15:04:05Z07:00")

	payload := map[string]any{
		"amount":                amount,
		"currency":              "AOA",
		"merchantTransactionId": txID,
		"paymentMethod":         "REF",
		"paymentInfo": map[string]any{
			"expiryDate": expiryDate,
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
