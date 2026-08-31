package appypay

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Payment Management Actions
// -----------------------------------------------------------------------------

func GetGetChargeDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_GET_CHARGE",
		DisplayName:    "Get Payment Details",
		Description:    "Consulta o estado atual e detalhes completos de uma transação na AppyPay.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_management",
		Tags:           []string{"appypay", "detalhes", "consultar", "status", "pagamento"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "ID da Cobrança ou Transação",
				Name:        "chargeId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: ch_123456 ou {{ $json.id }}",
				Description: "ID da cobrança retornado pela AppyPay ou o seu merchantTransactionId.",
			},
			VariableNameProperty("paymentDetails"),
		},
	}
}

func GetListChargesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_LIST_CHARGES",
		DisplayName:    "List Payments",
		Description:    "Lista as transações e cobranças realizadas na AppyPay com filtros opcionais.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_management",
		Tags:           []string{"appypay", "listar", "transações", "extrato", "relatório"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "Filtrar por Status",
				Name:        "status",
				Type:        "options",
				Default:     "all",
				Options: []node_definition.OptionValue{
					{Name: "Todos os Estados", Value: "all"},
					{Name: "Sucesso / Pago (Success)", Value: "Success"},
					{Name: "Pendente (Pending)", Value: "Pending"},
					{Name: "Falhou (Failed)", Value: "Failed"},
					{Name: "Expirado (Expired)", Value: "Expired"},
					{Name: "Cancelado (Cancelled)", Value: "Cancelled"},
				},
				Description: "Filtre as transações pelo estado de liquidação.",
			},
			{
				DisplayName: "Limite de Resultados",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Quantidade máxima de registros a retornar.",
			},
			VariableNameProperty("paymentsList"),
		},
	}
}

func GetRefundPaymentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_REFUND_PAYMENT",
		DisplayName:    "Refund / Reverse Payment",
		Description:    "Executa o estorno ou reembolso (total ou parcial) de uma cobrança liquidada.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_management",
		Tags:           []string{"appypay", "estorno", "reembolso", "devolução", "reversal"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "ID da Transação",
				Name:        "transactionId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: tx_123456 ou {{ $json.transactionId }}",
				Description: "ID da transação que será estornada.",
			},
			{
				DisplayName: "Valor do Estorno (Opcional)",
				Name:        "amount",
				Type:        "number",
				Placeholder: "Deixe vazio para estorno total",
				Description: "Valor parcial a ser devolvido em Kwanzas. Se omitido, estorna o valor total da compra.",
			},
			{
				DisplayName: "Motivo do Reembolso (Opcional)",
				Name:        "reason",
				Type:        "string",
				Placeholder: "ex: Devolução de produto com defeito",
				Description: "Motivo ou justificativa do estorno.",
			},
			VariableNameProperty("refundResult"),
		},
	}
}

func GetCancelPaymentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "APPYPAY_CANCEL_PAYMENT",
		DisplayName:    "Cancel Payment",
		Description:    "Cancela uma solicitação de pagamento pendente antes que seja autorizada.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "appypay",
		GroupID:        "appypay_management",
		Tags:           []string{"appypay", "cancelar", "anular", "cancel"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			{
				DisplayName: "ID da Cobrança / Transação",
				Name:        "chargeId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: ch_123456 ou {{ $json.chargeId }}",
				Description: "Identificador da cobrança a cancelar.",
			},
			VariableNameProperty("cancelResult"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors
// -----------------------------------------------------------------------------

func ExecuteGetCharge(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	chargeID := parseParamString(params.Data, "chargeId", params.Context, "")
	if chargeID == "" {
		chargeID = parseParamString(params.Data, "transactionId", params.Context, "")
	}
	varName := getString(params.Data, "variableName", "paymentDetails")

	if chargeID == "" {
		return nil, fmt.Errorf("o ID da cobrança é obrigatório")
	}

	path := fmt.Sprintf("/charges/%s", chargeID)
	respBytes, _, err := appypayRequest(ctx, cfg, "GET", path, nil, nil)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta da AppyPay: %w", err)
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}

func ExecuteListCharges(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	status := getString(params.Data, "status", "all")
	limit := int(parseParamFloat(params.Data, "limit", params.Context, 50))
	varName := getString(params.Data, "variableName", "paymentsList")

	q := url.Values{}
	if status != "" && status != "all" {
		q.Set("status", status)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}

	respBytes, _, err := appypayRequest(ctx, cfg, "GET", "/charges", q, nil)
	if err != nil {
		return nil, err
	}

	var respData any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta da AppyPay: %w", err)
	}

	return orchestrator.WorkflowContext{
		varName: respData,
	}, nil
}

func ExecuteRefundPayment(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	txID := parseParamString(params.Data, "transactionId", params.Context, "")
	if txID == "" {
		txID = parseParamString(params.Data, "chargeId", params.Context, "")
	}
	rawReason := parseParamString(params.Data, "reason", params.Context, "")
	amount := parseParamFloat(params.Data, "amount", params.Context, 0)
	varName := getString(params.Data, "variableName", "refundResult")

	if txID == "" {
		return nil, fmt.Errorf("o transactionId é obrigatório")
	}

	payload := map[string]any{
		"transactionId": txID,
	}
	if amount > 0 {
		payload["amount"] = amount
	}
	if rawReason != "" {
		payload["reason"] = rawReason
	}

	path := fmt.Sprintf("/charges/%s/refund", txID)
	respBytes, statusCode, err := appypayRequest(ctx, cfg, "POST", path, nil, payload)
	if err != nil {
		// Fallback para endpoint genérico /refunds
		respBytes, statusCode, err = appypayRequest(ctx, cfg, "POST", "/refunds", nil, payload)
		if err != nil {
			return nil, fmt.Errorf("falha ao estornar pagamento na AppyPay: %w", err)
		}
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

func ExecuteCancelPayment(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveAppyPayConfig(params)
	if err != nil {
		return nil, err
	}

	chargeID := parseParamString(params.Data, "chargeId", params.Context, "")
	if chargeID == "" {
		chargeID = parseParamString(params.Data, "transactionId", params.Context, "")
	}
	varName := getString(params.Data, "variableName", "cancelResult")

	if chargeID == "" {
		return nil, fmt.Errorf("o chargeId é obrigatório")
	}

	path := fmt.Sprintf("/charges/%s/cancel", chargeID)
	respBytes, statusCode, err := appypayRequest(ctx, cfg, "POST", path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao cancelar cobrança na AppyPay: %w", err)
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
