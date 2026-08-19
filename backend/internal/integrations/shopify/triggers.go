package shopify

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Helper to create standardized Shopify Trigger Descriptors
// -----------------------------------------------------------------------------

func createShopifyTriggerDescriptor(nodeType, displayName, description, topic, icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           nodeType,
		DisplayName:    displayName,
		Description:    description,
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "shopify_trigger",
		GroupID:        "shopify_triggers",
		Tags:           []string{"shopify", "trigger", "webhook", "ecommerce", topic},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			VariableNameProperty("shopifyEvent"),
		},
	}
}

// -----------------------------------------------------------------------------
// Descriptors for Shopify Triggers
// -----------------------------------------------------------------------------

// 1. Pedidos (Orders)
func GetOnOrderCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_ORDER_CREATED",
		"On Order Created",
		"Triggers immediately when a new customer order is placed in Shopify.",
		"orders/create",
		icon,
	)
}

func GetOnOrderPaidDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_ORDER_PAID",
		"On Order Paid",
		"Triggers when an order payment is successfully captured or authorized.",
		"orders/paid",
		icon,
	)
}

func GetOnOrderFulfilledDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_ORDER_FULFILLED",
		"On Order Fulfilled",
		"Triggers when an order is marked as fulfilled and tracking info is available.",
		"orders/fulfilled",
		icon,
	)
}

func GetOnOrderCancelledDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_ORDER_CANCELLED",
		"On Order Cancelled",
		"Triggers when an existing order is cancelled in Shopify.",
		"orders/cancelled",
		icon,
	)
}

func GetOnDraftOrdersCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_DRAFT_ORDER_CREATED",
		"On Draft Orders Created",
		"Triggers when a new draft order is created in Shopify Admin.",
		"draft_orders/create",
		icon,
	)
}

// 2. Carrinho e Checkout (Recuperação de Vendas)
func GetOnCheckoutCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_CHECKOUT_CREATED",
		"On Checkout Created",
		"Triggers when a customer begins the checkout process.",
		"checkouts/create",
		icon,
	)
}

func GetOnCartUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_CART_UPDATED",
		"On Cart Created / Updated",
		"Triggers when a shopping cart is created or modified by a customer.",
		"carts/update",
		icon,
	)
}

// 3. Clientes (Customers)
func GetOnCustomerCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_CUSTOMER_CREATED",
		"On Customer Created",
		"Triggers when a new customer registers or makes their first purchase.",
		"customers/create",
		icon,
	)
}

func GetOnCustomerUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_CUSTOMER_UPDATED",
		"On Customer Updated",
		"Triggers when customer profile details, tags, or addresses are modified.",
		"customers/update",
		icon,
	)
}

// 4. Produtos e Estoque (Products & Inventory)
func GetOnProductUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_PRODUCT_UPDATED",
		"On Product Created / Updated",
		"Triggers when a product or variant is created, edited, or updated in the catalog.",
		"products/update",
		icon,
	)
}

func GetOnInventoryUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_INVENTORY_UPDATED",
		"On Inventory Levels Updated",
		"Triggers when stock/inventory quantity changes for any product item.",
		"inventory_levels/update",
		icon,
	)
}

// 5. Reembolsos (Refunds)
func GetOnRefundCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return createShopifyTriggerDescriptor(
		"SHOPIFY_ON_REFUND_CREATED",
		"On Refund Created",
		"Triggers when a full or partial refund is processed on an order.",
		"refunds/create",
		icon,
	)
}

// -----------------------------------------------------------------------------
// Generic Trigger Executor for Webhook Events
// -----------------------------------------------------------------------------

func ExecuteShopifyTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := getString(params.Data, "variableName", "shopifyEvent")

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
