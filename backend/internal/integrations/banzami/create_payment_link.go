package banzami

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Create Payment Link
// -----------------------------------------------------------------------------

func GetCreatePaymentLinkDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "BANZAMI_CREATE_PAYMENT_LINK",
		DisplayName:    "Banzami: Criar Link de Pagamento",
		Description:    "Cria um link de pagamento Banzami para partilhar com o cliente. Se o valor for deixado vazio, o link é de valor aberto (o pagador indica o montante).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "banzami",
		GroupID:        "banzami_payment_links",
		Tags:           []string{"banzami", "link", "pagamento", "checkout", "angola", "cobrança"},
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
				Placeholder: "ex: 15000.00 (deixe vazio para valor aberto)",
				Description: "Valor do link em Kwanzas. Convertido para cêntimos (1 Kz = 100 cêntimos). Vazio = valor aberto, definido pelo pagador.",
			},
			{
				DisplayName: "Descrição",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "ex: Pagamento da encomenda #1234",
				Description: "Descrição apresentada na página de pagamento.",
			},
			VariableNameProperty("banzamiLink"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Create Payment Link
// -----------------------------------------------------------------------------

func ExecuteCreatePaymentLink(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveBanzamiConfig(params)
	if err != nil {
		return nil, err
	}

	amount, hasAmount := parseParamAmount(params.Data, "amount", params.Context)
	description := parseParamString(params.Data, "description", params.Context, "")
	varName := getString(params.Data, "variableName", "banzamiLink")

	if hasAmount && amount <= 0 {
		return nil, fmt.Errorf("o valor do link ('amount'), quando informado, deve ser superior a 0 e é expresso em Kwanzas (AOA); deixe vazio para um link de valor aberto")
	}

	payload := map[string]any{}
	var amountCents int64
	amountKey := "open"
	if hasAmount {
		// Conversão Kwanzas -> cêntimos (1 Kz = 100 cêntimos). Ver kwanzasToCents.
		amountCents = kwanzasToCents(amount)
		payload["amount"] = amountCents
		amountKey = fmt.Sprintf("%d", amountCents)
	}
	if description != "" {
		payload["description"] = description
	}

	idempotencyKey := buildIdempotencyKey("create_payment_link", params.NodeID, description, amountKey)

	respBytes, statusCode, err := banzamiRequest(ctx, cfg, "POST", "/payment-links", nil, payload, idempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar link de pagamento na Banzami: %w", err)
	}

	raw := decodeResponse(respBytes, statusCode)

	linkURL := getString(raw, "url", getString(raw, "link", getString(raw, "paymentUrl", getString(raw, "shortUrl", ""))))

	result := mergeRaw(map[string]any{
		"success":        true,
		"status":         getString(raw, "status", "active"),
		"statusCode":     statusCode,
		"linkId":         getString(raw, "id", getString(raw, "linkId", "")),
		"url":            linkURL,
		"amount":         centsToKwanzas(amountCents), // Kwanzas; 0 quando é valor aberto
		"amountCents":    amountCents,
		"openAmount":     !hasAmount,
		"description":    description,
		"environment":    cfg.Env,
		"idempotencyKey": idempotencyKey,
		"rawResponse":    raw,
	}, raw)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}
