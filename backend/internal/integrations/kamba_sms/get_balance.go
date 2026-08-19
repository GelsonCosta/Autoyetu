package kamba_sms

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Get Balance
// -----------------------------------------------------------------------------

func GetBalanceDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "KAMBA_SMS_GET_BALANCE",
		DisplayName:    "KambaSMS: Consultar Saldo de Créditos",
		Description:    "Consulta o saldo de créditos SMS disponíveis na conta KambaSMS.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "kamba_sms",
		GroupID:        "kamba_messages",
		Tags:           []string{"kamba", "sms", "saldo", "créditos", "conta", "balance"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("smsBalance"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Get Balance
// -----------------------------------------------------------------------------

func ExecuteGetBalance(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da KambaSMS não encontrada na credencial selecionada")
	}

	varName := getString(params.Data, "variableName", "smsBalance")

	respBytes, statusCode, err := kambaRequest(ctx, apiKey, "GET", "/account/balance", nil, nil)
	if err != nil {
		// Tenta endpoint alternativo /balance
		respBytes, statusCode, err = kambaRequest(ctx, apiKey, "GET", "/balance", nil, nil)
		if err != nil {
			return nil, fmt.Errorf("falha ao consultar saldo na KambaSMS: %w", err)
		}
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		respData = map[string]any{
			"raw":        string(respBytes),
			"statusCode": statusCode,
		}
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}
