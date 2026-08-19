package shopify

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Order Actions
// -----------------------------------------------------------------------------

func GetCreateOrderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_CREATE_ORDER",
		DisplayName:    "Create an Order",
		Description:    "Creates a new customer order in Shopify with items, customer details, and pricing.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_orders",
		Tags:           []string{"shopify", "order", "create", "ecommerce", "cart"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Order Data (JSON Object)",
				Name:        "orderData",
				Type:        "json",
				TypeOptions: map[string]any{"rows": 6},
				Required:    true,
				Placeholder: "{\n  \"line_items\": [\n    {\"title\": \"T-Shirt\", \"price\": \"19.99\", \"quantity\": 1}\n  ],\n  \"customer\": {\"email\": \"customer@example.com\"},\n  \"financial_status\": \"paid\"\n}",
				Description: "JSON object representing the order payload (conforms to Shopify Order REST API).",
			},
			{
				DisplayName: "Send Receipt Email",
				Name:        "sendReceipt",
				Type:        "boolean",
				Default:     false,
				Description: "Whether to send an order confirmation receipt to the customer.",
			},
			VariableNameProperty("createOrder"),
		},
	}
}

func GetDeleteOrderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_DELETE_ORDER",
		DisplayName:    "Delete an Order",
		Description:    "Permanently removes an existing cancelled order from Shopify.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_orders",
		Tags:           []string{"shopify", "order", "delete", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Order ID",
				Name:        "orderId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 or {{ $json.id }}",
				Description: "The unique ID of the Shopify order to delete.",
			},
			VariableNameProperty("deleteOrder"),
		},
	}
}

func GetGetOrderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_GET_ORDER",
		DisplayName:    "Get an Order",
		Description:    "Retrieves full details of a specific Shopify order by ID.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_orders",
		Tags:           []string{"shopify", "order", "get", "details", "find"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Order ID",
				Name:        "orderId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 or {{ $json.id }}",
				Description: "The unique ID of the Shopify order.",
			},
			VariableNameProperty("getOrder"),
		},
	}
}

func GetGetManyOrdersDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_GET_MANY_ORDERS",
		DisplayName:    "Get Many Orders",
		Description:    "Retrieves a list of orders from Shopify with optional filtering by status, date, or limit.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_orders",
		Tags:           []string{"shopify", "order", "list", "search", "filter"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Status",
				Name:        "status",
				Type:        "options",
				Default:     "any",
				Options: []node_definition.OptionValue{
					{Name: "Any Status", Value: "any"},
					{Name: "Open", Value: "open"},
					{Name: "Closed", Value: "closed"},
					{Name: "Cancelled", Value: "cancelled"},
				},
				Description: "Filter orders by their operational status.",
			},
			{
				DisplayName: "Financial Status",
				Name:        "financialStatus",
				Type:        "options",
				Default:     "any",
				Options: []node_definition.OptionValue{
					{Name: "Any", Value: "any"},
					{Name: "Paid", Value: "paid"},
					{Name: "Pending", Value: "pending"},
					{Name: "Authorized", Value: "authorized"},
					{Name: "Refunded", Value: "refunded"},
					{Name: "Partially Paid", Value: "partially_paid"},
				},
				Description: "Filter orders by payment status.",
			},
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Maximum number of orders to return (max 250).",
			},
			VariableNameProperty("getOrders"),
		},
	}
}

func GetUpdateOrderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_UPDATE_ORDER",
		DisplayName:    "Update an Order",
		Description:    "Updates fields, tags, notes, or shipping address on an existing Shopify order.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_orders",
		Tags:           []string{"shopify", "order", "update", "edit", "tags", "note"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Order ID",
				Name:        "orderId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 or {{ $json.id }}",
				Description: "The unique ID of the Shopify order to update.",
			},
			{
				DisplayName: "Update Data (JSON Object)",
				Name:        "orderData",
				Type:        "json",
				TypeOptions: map[string]any{"rows": 5},
				Required:    true,
				Placeholder: "{\n  \"note\": \"Customer requested expedited shipping\",\n  \"tags\": \"VIP, expedited\"\n}",
				Description: "Fields to update on the order.",
			},
			VariableNameProperty("updateOrder"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Order Actions
// -----------------------------------------------------------------------------

func ExecuteCreateOrder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	varName := getString(params.Data, "variableName", "createOrder")
	rawOrderData := params.Data["orderData"]
	sendReceipt := false
	if b, ok := params.Data["sendReceipt"].(bool); ok {
		sendReceipt = b
	}

	var orderPayload map[string]any
	switch v := rawOrderData.(type) {
	case string:
		rendered, _ := template.Render(v, params.Context)
		if err := json.Unmarshal([]byte(rendered), &orderPayload); err != nil {
			return nil, fmt.Errorf("invalid orderData JSON: %w", err)
		}
	case map[string]any:
		orderPayload = v
	default:
		return nil, fmt.Errorf("orderData must be a valid JSON object or string")
	}

	// Shopify expects wrapping {"order": { ... }}
	var body map[string]any
	if _, hasWrapper := orderPayload["order"]; hasWrapper {
		body = orderPayload
	} else {
		if sendReceipt {
			orderPayload["send_receipt"] = true
		}
		body = map[string]any{
			"order": orderPayload,
		}
	}

	respBytes, _, err := shopifyRequest(ctx, auth, "POST", "/orders.json", nil, body)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	if orderObj, ok := respData["order"].(map[string]any); ok {
		return orchestrator.WorkflowContext{varName: orderObj}, nil
	}

	return orchestrator.WorkflowContext{varName: respData}, nil
}

func ExecuteDeleteOrder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	rawID, _ := template.Render(getString(params.Data, "orderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteOrder")

	orderID := strings.TrimSpace(rawID)
	if orderID == "" {
		return nil, fmt.Errorf("order ID is required")
	}

	path := fmt.Sprintf("/orders/%s.json", orderID)
	respBytes, statusCode, err := shopifyRequest(ctx, auth, "DELETE", path, nil, nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"success":    statusCode == 200,
			"orderId":    orderID,
			"statusCode": statusCode,
			"message":    string(respBytes),
		},
	}, nil
}

func ExecuteGetOrder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	rawID, _ := template.Render(getString(params.Data, "orderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getOrder")

	orderID := strings.TrimSpace(rawID)
	if orderID == "" {
		return nil, fmt.Errorf("order ID is required")
	}

	path := fmt.Sprintf("/orders/%s.json", orderID)
	respBytes, _, err := shopifyRequest(ctx, auth, "GET", path, nil, nil)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	if orderObj, ok := respData["order"].(map[string]any); ok {
		return orchestrator.WorkflowContext{varName: orderObj}, nil
	}

	return orchestrator.WorkflowContext{varName: respData}, nil
}

func ExecuteGetManyOrders(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	status := getString(params.Data, "status", "any")
	financialStatus := getString(params.Data, "financialStatus", "any")
	limit := getInt(params.Data, "limit", 50)
	varName := getString(params.Data, "variableName", "getOrders")

	q := url.Values{}
	if status != "" && status != "any" {
		q.Set("status", status)
	}
	if financialStatus != "" && financialStatus != "any" {
		q.Set("financial_status", financialStatus)
	}
	if limit > 0 {
		if limit > 250 {
			limit = 250
		}
		q.Set("limit", strconv.Itoa(limit))
	}

	respBytes, _, err := shopifyRequest(ctx, auth, "GET", "/orders.json", q, nil)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	orders, _ := respData["orders"].([]any)
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"total":  len(orders),
			"orders": orders,
		},
	}, nil
}

func ExecuteUpdateOrder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	rawID, _ := template.Render(getString(params.Data, "orderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "updateOrder")
	rawOrderData := params.Data["orderData"]

	orderID := strings.TrimSpace(rawID)
	if orderID == "" {
		return nil, fmt.Errorf("order ID is required")
	}

	var updatePayload map[string]any
	switch v := rawOrderData.(type) {
	case string:
		rendered, _ := template.Render(v, params.Context)
		if err := json.Unmarshal([]byte(rendered), &updatePayload); err != nil {
			return nil, fmt.Errorf("invalid orderData JSON: %w", err)
		}
	case map[string]any:
		updatePayload = v
	default:
		return nil, fmt.Errorf("orderData must be a valid JSON object or string")
	}

	var body map[string]any
	if _, hasWrapper := updatePayload["order"]; hasWrapper {
		body = updatePayload
	} else {
		updatePayload["id"] = orderID
		body = map[string]any{
			"order": updatePayload,
		}
	}

	path := fmt.Sprintf("/orders/%s.json", orderID)
	respBytes, _, err := shopifyRequest(ctx, auth, "PUT", path, nil, body)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	if orderObj, ok := respData["order"].(map[string]any); ok {
		return orchestrator.WorkflowContext{varName: orderObj}, nil
	}

	return orchestrator.WorkflowContext{varName: respData}, nil
}
