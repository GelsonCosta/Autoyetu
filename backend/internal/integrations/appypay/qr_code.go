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
// Descriptor for Generate Multicaixa QR Code
// -----------------------------------------------------------------------------

func GetGenerateQRCodeDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_GENERATE_QR_CODE",
		DisplayName:    "Generate Multicaixa QR Code",
		Description:    "Gera um QR Code dinâmico ou estático no padrão EMV do Multicaixa Express para leitura e pagamento pelo cliente.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_mcx",
		Tags:           []string{"appypay", "qr", "qrcode", "multicaixa", "emv", "pagamento", "angola"},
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
				Placeholder: "ex: 10000.00",
				Description: "Valor do QR Code em Kwanzas.",
			},
			{
				DisplayName: "ID da Transação do Comerciante",
				Name:        "merchantTransactionId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: QR-12345",
				Description: "Identificador único do pedido na sua loja (1 a 15 caracteres).",
			},
			{
				DisplayName: "QR Code Dinâmico",
				Name:        "dynamic",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, gera um QR Code com valor fixo exclusivo para esta transação.",
			},
			VariableNameProperty("mcxQRCode"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Generate Multicaixa QR Code
// -----------------------------------------------------------------------------

func ExecuteGenerateQRCode(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	rawTxID, _ := template.Render(getString(params.Data, "merchantTransactionId", ""), params.Context)
	amount := getFloat(params.Data, "amount", 0)
	dynamic := true
	if b, ok := params.Data["dynamic"].(bool); ok {
		dynamic = b
	}
	varName := getString(params.Data, "variableName", "mcxQRCode")

	if amount <= 0 {
		return nil, fmt.Errorf("o valor do QR Code deve ser superior a 0")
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
		"paymentMethod":         "GPO_QR",
		"paymentInfo": map[string]any{
			"dynamic": dynamic,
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
