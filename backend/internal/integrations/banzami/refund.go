package banzami

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Refund
// -----------------------------------------------------------------------------

func GetRefundDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "BANZAMI_REFUND",
		DisplayName:    "Banzami: Reembolsar Transação",
		Description:    "Reembolsa total ou parcialmente uma transação paga na Banzami. O valor é indicado em Kwanzas (AOA) e convertido para cêntimos (1 Kz = 100 cêntimos).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "banzami",
		GroupID:        "banzami_transactions",
		Tags:           []string{"banzami", "reembolso", "refund", "estorno", "pagamento", "angola"},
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
				Description: "Identificador da transação original a reembolsar.",
			},
			{
				DisplayName: "Valor a Reembolsar (Kwanzas / AOA)",
				Name:        "amount",
				Type:        "number",
				Placeholder: "ex: 15000.00 (deixe vazio para reembolso total)",
				Description: "Valor parcial a reembolsar, em Kwanzas. Se ficar vazio, é pedido o reembolso total da transação.",
			},
			VariableNameProperty("banzamiRefund"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Refund
// -----------------------------------------------------------------------------

func ExecuteRefund(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveBanzamiConfig(params)
	if err != nil {
		return nil, err
	}

	transactionID := parseParamString(params.Data, "transactionId", params.Context, "")
	amount, hasAmount := parseParamAmount(params.Data, "amount", params.Context)
	varName := getString(params.Data, "variableName", "banzamiRefund")

	if transactionID == "" {
		return nil, fmt.Errorf("o identificador da transação ('transactionId') é obrigatório para o reembolso")
	}
	if hasAmount && amount <= 0 {
		return nil, fmt.Errorf("o valor do reembolso ('amount'), quando informado, deve ser superior a 0 e é expresso em Kwanzas (AOA)")
	}

	payload := map[string]any{}
	amountKey := "total"
	var amountCents int64
	if hasAmount {
		// Conversão Kwanzas -> cêntimos (1 Kz = 100 cêntimos). Ver kwanzasToCents.
		amountCents = kwanzasToCents(amount)
		payload["amount"] = amountCents
		amountKey = fmt.Sprintf("%d", amountCents)
	}

	idempotencyKey := buildIdempotencyKey("refund", params.NodeID, transactionID, amountKey)

	path := "/transactions/" + url.PathEscape(transactionID) + "/refunds"

	respBytes, statusCode, err := banzamiRequest(ctx, cfg, "POST", path, nil, payload, idempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("falha ao reembolsar a transação %s na Banzami: %w", transactionID, err)
	}

	raw := decodeResponse(respBytes, statusCode)

	refundID := getString(raw, "refundId", getString(raw, "id", ""))
	if refundID == "" {
		refundID = extractTransactionID(raw)
	}

	rawCents, hasRawCents := extractAmountCents(raw)
	if !hasRawCents {
		rawCents = amountCents
	}

	result := mergeRaw(map[string]any{
		"success":        true,
		"status":         getString(raw, "status", "pending"),
		"statusCode":     statusCode,
		"refundId":       refundID,
		"transactionId":  transactionID,
		"amount":         centsToKwanzas(rawCents), // Kwanzas; 0 quando é reembolso total
		"amountCents":    rawCents,
		"fullRefund":     !hasAmount,
		"environment":    cfg.Env,
		"idempotencyKey": idempotencyKey,
		"rawResponse":    raw,
	}, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
