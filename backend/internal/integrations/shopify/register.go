package shopify

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Shopify action and trigger nodes with the central NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = shopifyIconDefault
	}

	// 1. Order Actions (5)
	r.Register(GetCreateOrderDescriptor(icon), ExecuteCreateOrder)
	r.Register(GetDeleteOrderDescriptor(icon), ExecuteDeleteOrder)
	r.Register(GetGetOrderDescriptor(icon), ExecuteGetOrder)
	r.Register(GetGetManyOrdersDescriptor(icon), ExecuteGetManyOrders)
	r.Register(GetUpdateOrderDescriptor(icon), ExecuteUpdateOrder)

	// 2. Product Actions (5)
	r.Register(GetCreateProductDescriptor(icon), ExecuteCreateProduct)
	r.Register(GetDeleteProductDescriptor(icon), ExecuteDeleteProduct)
	r.Register(GetGetProductDescriptor(icon), ExecuteGetProduct)
	r.Register(GetGetManyProductsDescriptor(icon), ExecuteGetManyProducts)
	r.Register(GetUpdateProductDescriptor(icon), ExecuteUpdateProduct)

	// 3. Triggers (12)
	r.Register(GetOnOrderCreatedDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnOrderPaidDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnOrderFulfilledDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnOrderCancelledDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnDraftOrdersCreatedDescriptor(icon), ExecuteShopifyTrigger)

	r.Register(GetOnCheckoutCreatedDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnCartUpdatedDescriptor(icon), ExecuteShopifyTrigger)

	r.Register(GetOnCustomerCreatedDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnCustomerUpdatedDescriptor(icon), ExecuteShopifyTrigger)

	r.Register(GetOnProductUpdatedDescriptor(icon), ExecuteShopifyTrigger)
	r.Register(GetOnInventoryUpdatedDescriptor(icon), ExecuteShopifyTrigger)

	r.Register(GetOnRefundCreatedDescriptor(icon), ExecuteShopifyTrigger)
}
