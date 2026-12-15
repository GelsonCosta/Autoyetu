package banzami

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Get Transaction
// -----------------------------------------------------------------------------

func GetGetTransactionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "BANZAMI_GET_TRANSACTION",
		DisplayName:    "Banzami: Consultar Transação",
		Description:    "Consulta o estado e os detalhes de uma transação existente na Banzami.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "banzami",
		GroupID:        "banzami_transactions",
		Tags:           []string{"banzami", "transação", "estado", "consulta", "pagamento", "angola"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseURLProperty,
			{
				DisplayName: "ID da Transação",
				Name:        "transactionId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: txn_123456789 ou {{ $json.banzamiPayment.data.transactionId }}",
				Description: "Identificador da transação devolvido pela Banzami na criação.",
			},
			VariableNameProperty("banzamiTransaction"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Get Transaction
// -----------------------------------------------------------------------------

func ExecuteGetTransaction(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveBanzamiConfig(params)
	if err != nil {
		return nil, err
	}

	transactionID := parseParamString(params.Data, "transactionId", params.Context, "")
	varName := getString(params.Data, "variableName", "banzamiTransaction")

	if transactionID == "" {
		return nil, fmt.Errorf("o identificador da transação ('transactionId') é obrigatório")
	}

	path := "/transactions/" + url.PathEscape(transactionID)

	respBytes, statusCode, err := banzamiRequest(ctx, cfg, "GET", path, nil, nil, "")
	if err != nil {
		return nil, fmt.Errorf("falha ao consultar a transação %s na Banzami: %w", transactionID, err)
	}

	raw := decodeResponse(respBytes, statusCode)

	status := getString(raw, "status", "unknown")
	amountCents, hasAmountCents := extractAmountCents(raw)

	result := map[string]any{
		"success":       true,
		"status":        status,
		"statusCode":    statusCode,
		"transactionId": getString(raw, "id", getString(raw, "transactionId", transactionID)),
		"currency":      getString(raw, "currency", "AOA"),
		"environment":   cfg.Env,
		"rawResponse":   raw,
	}
	if hasAmountCents {
		result["amount"] = centsToKwanzas(amountCents) // Kwanzas
		result["amountCents"] = amountCents
	}

	result = mergeRaw(result, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
