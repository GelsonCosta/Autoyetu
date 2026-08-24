package appypay

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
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

	if params.Context != nil {
		if payload, exists := params.Context[varName]; exists && payload != nil {
			return params.Context, nil
		}
		if body, exists := params.Context["body"]; exists && body != nil {
			return orchestrator.WorkflowContext{
				varName: body,
			}, nil
		}
		return params.Context, nil
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": "ready",
		},
	}, nil
}
