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
// Descriptors for Product Actions
// -----------------------------------------------------------------------------

func GetCreateProductDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_CREATE_PRODUCT",
		DisplayName:    "Create a Product",
		Description:    "Creates a new product in Shopify with title, description, price, vendor, variants, and images.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_products",
		Tags:           []string{"shopify", "product", "create", "inventory", "catalog"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Product Title",
				Name:        "title",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Classic Cotton T-Shirt",
				Description: "The name or title of the product.",
			},
			{
				DisplayName: "Description (HTML / Body)",
				Name:        "bodyHtml",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "<p>Premium 100% organic cotton t-shirt.</p>",
				Description: "Product description (can contain HTML).",
			},
			{
				DisplayName: "Vendor",
				Name:        "vendor",
				Type:        "string",
				Placeholder: "e.g. Nike, Apple, MyBrand",
				Description: "Brand or vendor name.",
			},
			{
				DisplayName: "Product Type",
				Name:        "productType",
				Type:        "string",
				Placeholder: "e.g. Shirts, Electronics, Books",
				Description: "Category or classification for the product.",
			},
			{
				DisplayName: "Price",
				Name:        "price",
				Type:        "string",
				Placeholder: "e.g. 29.99",
				Description: "Price for the default product variant.",
			},
			{
				DisplayName: "Tags",
				Name:        "tags",
				Type:        "string",
				Placeholder: "e.g. summer, apparel, featured",
				Description: "Comma-separated list of tags.",
			},
			{
				DisplayName: "Status",
				Name:        "status",
				Type:        "options",
				Default:     "active",
				Options: []node_definition.OptionValue{
					{Name: "Active (Published)", Value: "active"},
					{Name: "Draft", Value: "draft"},
					{Name: "Archived", Value: "archived"},
				},
				Description: "Product visibility status.",
			},
			VariableNameProperty("createProduct"),
		},
	}
}

func GetDeleteProductDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_DELETE_PRODUCT",
		DisplayName:    "Delete a Product",
		Description:    "Permanently removes a product and all its variants from Shopify.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_products",
		Tags:           []string{"shopify", "product", "delete", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Product ID",
				Name:        "productId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 or {{ $json.id }}",
				Description: "The unique ID of the Shopify product to delete.",
			},
			VariableNameProperty("deleteProduct"),
		},
	}
}

func GetGetProductDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_GET_PRODUCT",
		DisplayName:    "Get a Product",
		Description:    "Retrieves full details of a single Shopify product by ID including variants and images.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_products",
		Tags:           []string{"shopify", "product", "get", "details", "find"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Product ID",
				Name:        "productId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 or {{ $json.id }}",
				Description: "The unique ID of the Shopify product.",
			},
			VariableNameProperty("getProduct"),
		},
	}
}

func GetGetManyProductsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_GET_MANY_PRODUCTS",
		DisplayName:    "Get Many Products",
		Description:    "Retrieves a list of products from Shopify with optional collection or status filters.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_products",
		Tags:           []string{"shopify", "product", "list", "search", "catalog"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Collection ID (Optional)",
				Name:        "collectionId",
				Type:        "string",
				Placeholder: "e.g. 9876543210",
				Description: "Filter products belonging to a specific collection.",
			},
			{
				DisplayName: "Status",
				Name:        "status",
				Type:        "options",
				Default:     "all",
				Options: []node_definition.OptionValue{
					{Name: "All", Value: "all"},
					{Name: "Active", Value: "active"},
					{Name: "Draft", Value: "draft"},
					{Name: "Archived", Value: "archived"},
				},
				Description: "Filter products by status.",
			},
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Maximum number of products to return (max 250).",
			},
			VariableNameProperty("getProducts"),
		},
	}
}

func GetUpdateProductDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "SHOPIFY_UPDATE_PRODUCT",
		DisplayName:    "Update a Product",
		Description:    "Updates fields, price, title, tags, or description of an existing Shopify product.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "shopify",
		GroupID:        "shopify_products",
		Tags:           []string{"shopify", "product", "update", "edit", "price", "title"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ShopDomainProperty,
			{
				DisplayName: "Product ID",
				Name:        "productId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1234567890 or {{ $json.id }}",
				Description: "The unique ID of the product to update.",
			},
			{
				DisplayName: "Title (Optional)",
				Name:        "title",
				Type:        "string",
				Placeholder: "New product title",
				Description: "Leave empty to keep existing title.",
			},
			{
				DisplayName: "Description / Body HTML (Optional)",
				Name:        "bodyHtml",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "<p>Updated description...</p>",
				Description: "Leave empty to keep existing description.",
			},
			{
				DisplayName: "Tags (Optional)",
				Name:        "tags",
				Type:        "string",
				Placeholder: "e.g. sale, winter, featured",
				Description: "Leave empty to keep existing tags.",
			},
			{
				DisplayName: "Status (Optional)",
				Name:        "status",
				Type:        "options",
				Default:     "",
				Options: []node_definition.OptionValue{
					{Name: "Keep Current Status", Value: ""},
					{Name: "Active", Value: "active"},
					{Name: "Draft", Value: "draft"},
					{Name: "Archived", Value: "archived"},
				},
				Description: "Update publication status.",
			},
			VariableNameProperty("updateProduct"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Product Actions
// -----------------------------------------------------------------------------

func ExecuteCreateProduct(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	title, _ := template.Render(getString(params.Data, "title", ""), params.Context)
	bodyHtml, _ := template.Render(getString(params.Data, "bodyHtml", ""), params.Context)
	vendor, _ := template.Render(getString(params.Data, "vendor", ""), params.Context)
	productType, _ := template.Render(getString(params.Data, "productType", ""), params.Context)
	price, _ := template.Render(getString(params.Data, "price", ""), params.Context)
	tags, _ := template.Render(getString(params.Data, "tags", ""), params.Context)
	status := getString(params.Data, "status", "active")
	varName := getString(params.Data, "variableName", "createProduct")

	if title == "" {
		return nil, fmt.Errorf("product title is required")
	}

	productPayload := map[string]any{
		"title":  title,
		"status": status,
	}
	if bodyHtml != "" {
		productPayload["body_html"] = bodyHtml
	}
	if vendor != "" {
		productPayload["vendor"] = vendor
	}
	if productType != "" {
		productPayload["product_type"] = productType
	}
	if tags != "" {
		productPayload["tags"] = tags
	}
	if price != "" {
		productPayload["variants"] = []map[string]any{
			{"price": price},
		}
	}

	body := map[string]any{
		"product": productPayload,
	}

	respBytes, _, err := shopifyRequest(ctx, auth, "POST", "/products.json", nil, body)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	if prodObj, ok := respData["product"].(map[string]any); ok {
		return orchestrator.WorkflowContext{varName: prodObj}, nil
	}

	return orchestrator.WorkflowContext{varName: respData}, nil
}

func ExecuteDeleteProduct(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	rawID, _ := template.Render(getString(params.Data, "productId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteProduct")

	productID := strings.TrimSpace(rawID)
	if productID == "" {
		return nil, fmt.Errorf("product ID is required")
	}

	path := fmt.Sprintf("/products/%s.json", productID)
	respBytes, statusCode, err := shopifyRequest(ctx, auth, "DELETE", path, nil, nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"success":    statusCode == 200,
			"productId":  productID,
			"statusCode": statusCode,
			"message":    string(respBytes),
		},
	}, nil
}

func ExecuteGetProduct(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	rawID, _ := template.Render(getString(params.Data, "productId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getProduct")

	productID := strings.TrimSpace(rawID)
	if productID == "" {
		return nil, fmt.Errorf("product ID is required")
	}

	path := fmt.Sprintf("/products/%s.json", productID)
	respBytes, _, err := shopifyRequest(ctx, auth, "GET", path, nil, nil)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	if prodObj, ok := respData["product"].(map[string]any); ok {
		return orchestrator.WorkflowContext{varName: prodObj}, nil
	}

	return orchestrator.WorkflowContext{varName: respData}, nil
}

func ExecuteGetManyProducts(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	collectionID, _ := template.Render(getString(params.Data, "collectionId", ""), params.Context)
	status := getString(params.Data, "status", "all")
	limit := getInt(params.Data, "limit", 50)
	varName := getString(params.Data, "variableName", "getProducts")

	q := url.Values{}
	if collectionID != "" {
		q.Set("collection_id", strings.TrimSpace(collectionID))
	}
	if status != "" && status != "all" {
		q.Set("status", status)
	}
	if limit > 0 {
		if limit > 250 {
			limit = 250
		}
		q.Set("limit", strconv.Itoa(limit))
	}

	respBytes, _, err := shopifyRequest(ctx, auth, "GET", "/products.json", q, nil)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	products, _ := respData["products"].([]any)
	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"total":    len(products),
			"products": products,
		},
	}, nil
}

func ExecuteUpdateProduct(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveShopifyAuth(params)
	if err != nil {
		return nil, err
	}

	rawID, _ := template.Render(getString(params.Data, "productId", ""), params.Context)
	title, _ := template.Render(getString(params.Data, "title", ""), params.Context)
	bodyHtml, _ := template.Render(getString(params.Data, "bodyHtml", ""), params.Context)
	tags, _ := template.Render(getString(params.Data, "tags", ""), params.Context)
	status := getString(params.Data, "status", "")
	varName := getString(params.Data, "variableName", "updateProduct")

	productID := strings.TrimSpace(rawID)
	if productID == "" {
		return nil, fmt.Errorf("product ID is required")
	}

	updatePayload := map[string]any{
		"id": productID,
	}
	if title != "" {
		updatePayload["title"] = title
	}
	if bodyHtml != "" {
		updatePayload["body_html"] = bodyHtml
	}
	if tags != "" {
		updatePayload["tags"] = tags
	}
	if status != "" {
		updatePayload["status"] = status
	}

	body := map[string]any{
		"product": updatePayload,
	}

	path := fmt.Sprintf("/products/%s.json", productID)
	respBytes, _, err := shopifyRequest(ctx, auth, "PUT", path, nil, body)
	if err != nil {
		return nil, err
	}

	var respData map[string]any
	if err := json.Unmarshal(respBytes, &respData); err != nil {
		return nil, fmt.Errorf("failed to parse Shopify response: %w", err)
	}

	if prodObj, ok := respData["product"].(map[string]any); ok {
		return orchestrator.WorkflowContext{varName: prodObj}, nil
	}

	return orchestrator.WorkflowContext{varName: respData}, nil
}
