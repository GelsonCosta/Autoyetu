package shopify

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	json "github.com/goccy/go-json"
)

const (
	defaultAPIVersion  = "2024-04"
	shopifyIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg"
)

var shopifyHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

// CredentialProperty is the standard Shopify Admin API credential selector
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Shopify Account",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected Shopify Store credential.",
}

// ShopDomainProperty allows configuring the myshopify.com domain
var ShopDomainProperty = node_definition.NodeProperty{
	DisplayName: "Store Subdomain / Domain",
	Name:        "shopDomain",
	Type:        "string",
	Required:    false,
	Placeholder: "ex: your-store or your-store.myshopify.com",
	Description: "Shopify store domain (can be configured in credential or directly here).",
}

// VariableNameProperty creates a standard Variable Name property
func VariableNameProperty(defaultName string) node_definition.NodeProperty {
	return node_definition.NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     defaultName,
		Placeholder: fmt.Sprintf("e.g. %s", defaultName),
		Description: fmt.Sprintf("Reference this node's output in subsequent nodes: {{%s.data}}", defaultName),
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok && v != "" {
		return v
	}
	return def
}

func getInt(data map[string]any, key string, def int) int {
	if v, ok := data[key].(float64); ok {
		return int(v)
	}
	if v, ok := data[key].(int); ok {
		return v
	}
	return def
}

type shopifyAuth struct {
	AccessToken string
	ShopDomain  string
	APIVersion  string
}

// resolveShopifyAuth extracts the access token and shop domain from credential or direct params
func resolveShopifyAuth(params orchestrator.ExecutorParams) (*shopifyAuth, error) {
	auth := &shopifyAuth{
		APIVersion: defaultAPIVersion,
	}

	if ver := getString(params.Data, "apiVersion", ""); ver != "" {
		auth.APIVersion = ver
	}

	// 1. Check direct params
	if domain := getString(params.Data, "shopDomain", ""); domain != "" {
		auth.ShopDomain = domain
	}
	if token := getString(params.Data, "accessToken", ""); token != "" {
		auth.AccessToken = token
	}

	// 2. Check Credential if configured
	credID := getString(params.Data, "credentialId", "")
	if credID != "" && params.DB != nil {
		var cred model.Credential
		if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					auth.AccessToken = decrypted
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						if tok, ok := credData["accessToken"].(string); ok && tok != "" {
							auth.AccessToken = tok
						}
						if tok, ok := credData["token"].(string); ok && tok != "" {
							auth.AccessToken = tok
						}
						if tok, ok := credData["apiKey"].(string); ok && tok != "" {
							auth.AccessToken = tok
						}
						if dom, ok := credData["shopDomain"].(string); ok && dom != "" {
							if auth.ShopDomain == "" {
								auth.ShopDomain = dom
							}
						}
						if dom, ok := credData["shop"].(string); ok && dom != "" {
							if auth.ShopDomain == "" {
								auth.ShopDomain = dom
							}
						}
						if dom, ok := credData["domain"].(string); ok && dom != "" {
							if auth.ShopDomain == "" {
								auth.ShopDomain = dom
							}
						}
					} else if auth.AccessToken == "" {
						auth.AccessToken = decrypted
					}
				}
			}
		}
	}

	if auth.AccessToken == "" {
		return nil, fmt.Errorf("Shopify Admin Access Token is missing or invalid")
	}

	// Normalize shop domain
	domain := strings.TrimSpace(auth.ShopDomain)
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimRight(domain, "/")
	if domain == "" {
		return nil, fmt.Errorf("Shopify Store Subdomain / Domain is required")
	}
	if !strings.Contains(domain, ".") {
		domain = domain + ".myshopify.com"
	}
	auth.ShopDomain = domain

	return auth, nil
}

// shopifyRequest executes an authenticated request to the Shopify Admin REST API
func shopifyRequest(ctx context.Context, auth *shopifyAuth, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	baseURL := fmt.Sprintf("https://%s/admin/api/%s", auth.ShopDomain, auth.APIVersion)
	fullURL := baseURL + path
	if len(queryParams) > 0 {
		fullURL += "?" + queryParams.Encode()
	}

	var bodyReader io.Reader
	if bodyPayload != nil {
		switch v := bodyPayload.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				return nil, 0, fmt.Errorf("failed to serialize Shopify JSON payload: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request for Shopify API: %w", err)
	}

	req.Header.Set("X-Shopify-Access-Token", auth.AccessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-Integration/1.0")
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := shopifyHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("Shopify API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read Shopify API response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBytes, resp.StatusCode, fmt.Errorf("Shopify API error (%d): %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, resp.StatusCode, nil
}
