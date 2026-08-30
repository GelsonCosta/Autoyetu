package appypay

import (
	"context"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Helper to create standardized AppyPay Trigger Descriptors
// -----------------------------------------------------------------------------

func createAppyPayTriggerDescriptor(nodeType, displayName, description, topic, icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           nodeType,
		DisplayName:    displayName,
		Description:    description,
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "appypay_trigger",
		GroupID:        "appypay_triggers",
		Tags:           []string{"appypay", "trigger", "webhook", "pagamento", "multicaixa", topic},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			EnvironmentProperty,
			VariableNameProperty("appypayEvent"),
		},
	}
}

// -----------------------------------------------------------------------------
// Descriptors for AppyPay Triggers
// -----------------------------------------------------------------------------

func GetOnPaymentSucceededDescriptor(icon string) node_definition.NodeDescriptor {
	return createAppyPayTriggerDescriptor(
		"APPYPAY_ON_PAYMENT_SUCCEEDED",
		"On Payment Succeeded",
		"Dispara em tempo real quando um pagamento é aprovado e liquidado com sucesso na AppyPay (Multicaixa Express, Referência ou QR Code).",
		"payment.success",
		icon,
	)
}

func GetOnPaymentFailedDescriptor(icon string) node_definition.NodeDescriptor {
	return createAppyPayTriggerDescriptor(
		"APPYPAY_ON_PAYMENT_FAILED",
		"On Payment Failed",
		"Dispara quando uma tentativa de pagamento falha, é recusada pelo cliente ou rejeitada pelo banco.",
		"payment.failed",
		icon,
	)
}

func GetOnPaymentExpiredDescriptor(icon string) node_definition.NodeDescriptor {
	return createAppyPayTriggerDescriptor(
		"APPYPAY_ON_PAYMENT_EXPIRED",
		"On Payment Expired",
		"Dispara quando uma referência Multicaixa ou push do MCX atinge a data limite sem liquidação.",
		"payment.expired",
		icon,
	)
}

func GetOnPaymentCancelledDescriptor(icon string) node_definition.NodeDescriptor {
	return createAppyPayTriggerDescriptor(
		"APPYPAY_ON_PAYMENT_CANCELLED",
		"On Payment Cancelled",
		"Dispara quando uma transação pendente é cancelada pelo comerciante ou lojista.",
		"payment.cancelled",
		icon,
	)
}

func GetOnRefundProcessedDescriptor(icon string) node_definition.NodeDescriptor {
	return createAppyPayTriggerDescriptor(
		"APPYPAY_ON_REFUND_PROCESSED",
		"On Refund Processed",
		"Dispara quando um estorno / reembolso é processado e liquidado com sucesso na AppyPay.",
		"payment.refunded",
		icon,
	)
}

// -----------------------------------------------------------------------------
// Generic Trigger Executor for AppyPay Webhooks
// -----------------------------------------------------------------------------

func ExecuteAppyPayTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := getString(params.Data, "variableName", "appypayEvent")

	var rawPayload map[string]any

	if params.Context != nil {
		if payload, exists := params.Context[varName].(map[string]any); exists && payload != nil {
			rawPayload = payload
		} else if body, exists := params.Context["body"]; exists && body != nil {
			switch b := body.(type) {
			case map[string]any:
				rawPayload = b
			case string:
				var parsed map[string]any
				if err := json.Unmarshal([]byte(b), &parsed); err == nil {
					rawPayload = parsed
				}
			}
		}
	}

	if rawPayload == nil {
		return orchestrator.WorkflowContext{
			varName: map[string]any{
				"status": "ready",
			},
		}, nil
	}

	// Normalize status and fields following Monopera reference
	rawStatus := ""
	if respStatus, ok := rawPayload["responseStatus"].(map[string]any); ok {
		if s, ok := respStatus["status"].(string); ok {
			rawStatus = strings.ToUpper(s)
		}
		if succ, ok := respStatus["successful"].(bool); ok && succ {
			rawStatus = "SUCCESS"
		}
	}
	if rawStatus == "" {
		if s, ok := rawPayload["status"].(string); ok {
			rawStatus = strings.ToUpper(s)
		}
	}

	isSuccess := rawStatus == "SUCCESS" || rawStatus == "SUCCESSFUL" || rawStatus == "PAID"
	statusNormalized := "EXPIRED"
	if isSuccess {
		statusNormalized = "SUCCESS"
	} else if rawStatus == "FAILED" || rawStatus == "REJECTED" {
		statusNormalized = "FAILED"
	}

	txID := getString(rawPayload, "id", getString(rawPayload, "transactionId", ""))
	merchantTxID := getString(rawPayload, "merchantTransactionId", "")

	refNum := ""
	if respStatus, ok := rawPayload["responseStatus"].(map[string]any); ok {
		if refMap, ok := respStatus["reference"].(map[string]any); ok {
			refNum = getString(refMap, "referenceNumber", "")
		}
	}
	if refNum == "" {
		if refMap, ok := rawPayload["reference"].(map[string]any); ok {
			refNum = getString(refMap, "referenceNumber", "")
		}
	}
	if refNum == "" {
		if payInfo, ok := rawPayload["paymentInfo"].(map[string]any); ok {
			refNum = getString(payInfo, "referenceNumber", "")
		}
	}
	if refNum == "" {
		refNum = getString(rawPayload, "referenceNumber", "")
	}

	paidAt := getString(rawPayload, "paidAt", getString(rawPayload, "updatedAt", time.Now().UTC().Format(time.RFC3339)))

	normalizedEvent := map[string]any{
		"isSuccess":             isSuccess,
		"status":                statusNormalized,
		"rawStatus":             rawStatus,
		"transactionId":         txID,
		"merchantTransactionId": merchantTxID,
		"amount":                getFloat(rawPayload, "amount", 0),
		"referenceNumber":       refNum,
		"paidAt":                paidAt,
		"rawPayload":            rawPayload,
	}

	return orchestrator.WorkflowContext{
		varName: normalizedEvent,
	}, nil
}
