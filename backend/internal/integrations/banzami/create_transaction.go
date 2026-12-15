package banzami

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Create Transaction
// -----------------------------------------------------------------------------

func GetCreateTransactionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:        "BANZAMI_CREATE_TRANSACTION",
		DisplayName: "Banzami: Criar Transação",
		Description: "Cria uma transação de pagamento na Banzami (infraestrutura de pagamentos angolana). " +
			"O valor é indicado em Kwanzas (AOA) e convertido internamente para cêntimos (1 Kz = 100 cêntimos). " +
			"Nota para webhooks: a Banzami assina os eventos no cabeçalho 'banza-signature' (HMAC) — use o nó nativo CRYPTO_HMAC para validar a assinatura antes de confiar no evento.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "banzami",
		GroupID:        "banzami_transactions",
		Tags:           []string{"banzami", "pagamento", "transação", "angola", "aoa", "checkout", "cobrança"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseURLProperty,
			{
				DisplayName: "Valor (Kwanzas / AOA)",
				Name:        "amount",
				Type:        "number",
				Required:    true,
				Placeholder: "ex: 15000.00",
				Description: "Valor da transação em Kwanzas. É convertido automaticamente para cêntimos (1 Kz = 100 cêntimos) antes de ser enviado à Banzami.",
			},
			{
				DisplayName: "Moeda",
				Name:        "currency",
				Type:        "string",
				Default:     "AOA",
				Placeholder: "AOA",
				Description: "Código ISO da moeda (padrão: AOA).",
			},
			{
				DisplayName: "Descrição",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "ex: Pedido #1234",
				Description: "Descrição da transação apresentada ao pagador.",
			},
			{
				DisplayName: "Referência (Opcional)",
				Name:        "reference",
				Type:        "string",
				Placeholder: "ex: PED-12345 ou {{ $json.orderId }}",
				Description: "Referência única do seu sistema. Serve também para tornar a chave de idempotência estável entre tentativas.",
			},
			VariableNameProperty("banzamiPayment"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Create Transaction
// -----------------------------------------------------------------------------

func ExecuteCreateTransaction(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveBanzamiConfig(params)
	if err != nil {
		return nil, err
	}

	amount, hasAmount := parseParamAmount(params.Data, "amount", params.Context)
	currency := parseParamString(params.Data, "currency", params.Context, "AOA")
	description := parseParamString(params.Data, "description", params.Context, "")
	reference := parseParamString(params.Data, "reference", params.Context, "")
	varName := getString(params.Data, "variableName", "banzamiPayment")

	if !hasAmount || amount <= 0 {
		return nil, fmt.Errorf("o valor da transação ('amount') deve ser superior a 0 e é expresso em Kwanzas (AOA)")
	}
	if currency == "" {
		currency = "AOA"
	}

	// Conversão Kwanzas -> cêntimos (1 Kz = 100 cêntimos). Ver kwanzasToCents.
	amountCents := kwanzasToCents(amount)

	payload := map[string]any{
		"amount":   amountCents,
		"currency": currency,
	}
	if description != "" {
		payload["description"] = description
	}
	if reference != "" {
		payload["reference"] = reference
	}

	idempotencyKey := buildIdempotencyKey("create_transaction", params.NodeID, reference, description, fmt.Sprintf("%d", amountCents), currency)

	respBytes, statusCode, err := banzamiRequest(ctx, cfg, "POST", "/transactions", nil, payload, idempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar transação na Banzami: %w", err)
	}

	raw := decodeResponse(respBytes, statusCode)

	transactionID := extractTransactionID(raw)
	status := getString(raw, "status", "pending")
	rawCents, hasRawCents := extractAmountCents(raw)
	if !hasRawCents {
		rawCents = amountCents
	}

	result := mergeRaw(map[string]any{
		"success":        true,
		"status":         status,
		"statusCode":     statusCode,
		"transactionId":  transactionID,
		"amount":         centsToKwanzas(rawCents), // Kwanzas (unidade da interface do nó)
		"amountCents":    rawCents,                 // unidade menor enviada à API
		"currency":       currency,
		"description":    description,
		"reference":      reference,
		"environment":    cfg.Env,
		"idempotencyKey": idempotencyKey,
		"rawResponse":    raw,
	}, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
