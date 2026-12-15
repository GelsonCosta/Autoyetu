package esms

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Check Balance
// -----------------------------------------------------------------------------

func GetCheckBalanceDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ESMS_CHECK_BALANCE",
		DisplayName:    "eSMS Africa: Consultar Saldo",
		Description:    "Consulta o saldo de créditos SMS disponíveis na conta eSMS Africa.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "esms",
		GroupID:        "esms_account",
		Tags:           []string{"esms", "sms", "saldo", "créditos", "conta", "balance"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseURLProperty,
			VariableNameProperty("esmsBalance"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Check Balance
// -----------------------------------------------------------------------------

func ExecuteCheckBalance(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("chave de API da eSMS Africa não encontrada na credencial selecionada")
	}

	baseURL := resolveBaseURL(params)
	varName := getString(params.Data, "variableName", "esmsBalance")

	respBytes, statusCode, err := esmsRequest(ctx, apiKey, baseURL, "GET", "/v1/account/balance", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao consultar o saldo na eSMS Africa: %w", err)
	}

	raw := decodeResponse(respBytes, statusCode)

	result := mergeRaw(map[string]any{
		"success":     true,
		"statusCode":  statusCode,
		"rawResponse": raw,
	}, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
