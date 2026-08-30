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
// Descriptor for Send Unitel Money Charge (UMM)
// -----------------------------------------------------------------------------

func GetSendUnitelMoneyDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_SEND_UNITEL_MONEY",
		DisplayName:    "Send Unitel Money Charge",
		Description:    "Inicia uma solicitação de cobrança para a carteira digital Unitel Money do cliente.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_unitel",
		Tags:           []string{"appypay", "unitel", "money", "carteira", "mobile", "pagamento", "angola"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "Número Unitel Money",
				Name:        "phoneNumber",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 923000000 ou {{ $json.phone }}",
				Description: "Número de telefone Unitel do cliente associado à conta Unitel Money.",
			},
			{
				DisplayName: "Valor (Kwanzas / AOA)",
				Name:        "amount",
				Type:        "number",
				Required:    true,
				Placeholder: "ex: 5000.00",
				Description: "Valor da cobrança em Kwanzas.",
			},
			{
				DisplayName: "ID da Transação do Comerciante",
				Name:        "merchantTransactionId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: UMM-12345",
				Description: "Identificador único do pedido na sua loja (1 a 15 caracteres).",
			},
			VariableNameProperty("unitelMoneyPayment"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Unitel Money Charge
// -----------------------------------------------------------------------------

func ExecuteSendUnitelMoney(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	rawPhone, _ := template.Render(getString(params.Data, "phoneNumber", ""), params.Context)
	rawTxID, _ := template.Render(getString(params.Data, "merchantTransactionId", ""), params.Context)
	amount := getFloat(params.Data, "amount", 0)
	varName := getString(params.Data, "variableName", "unitelMoneyPayment")

	cleanPhone := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(rawPhone), " ", ""), "-", "")
	cleanPhone = strings.TrimPrefix(cleanPhone, "+244")
	cleanPhone = strings.TrimPrefix(cleanPhone, "244")

	if cleanPhone == "" {
		return nil, fmt.Errorf("o número de telefone Unitel Money é obrigatório")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("o valor deve ser superior a 0")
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
		"paymentMethod":         cfg.getUmmMethod(),
		"paymentInfo": map[string]any{
			"phoneNumber": cleanPhone,
		},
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
