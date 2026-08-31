package appypay

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

const (
	// Production Endpoints (Official Azure AD OAuth2 & AppyPay Gateway)
	prodGatewayURL  = "https://gwy-api.appypay.co.ao/v2.0"
	prodAuthURL     = "https://login.microsoftonline.com/auth.apppay.co.ao/oauth2/token"
	prodResource    = "bee57785-7a19-4f1c-9c8d-aa03f2f0e333"

	// Sandbox / Test Endpoints (Official Azure AD OAuth2 & AppyPay Test Gateway)
	sandboxGatewayURL = "https://gwy-api-tst.appypay.co.ao/v2.0"
	sandboxAuthURL    = "https://login.microsoftonline.com/appypaydev.onmicrosoft.com/oauth2/token"
	sandboxResource   = "2aed7612-de64-46b5-9e59-1f48f8902d14"

	appypayIconDefault = "https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico"
)

var appypayHTTPClient = &http.Client{
	Timeout: 45 * time.Second,
}

// In-memory token cache to prevent redundant OAuth token requests
type tokenCacheEntry struct {
	AccessToken string
	ExpiresAt   time.Time
}

var (
	tokenCacheMu sync.RWMutex
	tokenCache   = make(map[string]tokenCacheEntry)
)

// CredentialProperty is the standard AppyPay Credential selector
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "AppyPay Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial da AppyPay (Sandbox ou Produção).",
}

// EnvironmentProperty allows overriding or selecting the environment on the node level
var EnvironmentProperty = node_definition.NodeProperty{
	DisplayName: "Ambiente",
	Name:        "environment",
	Type:        "options",
	Default:     "sandbox",
	Options: []node_definition.OptionValue{
		{Name: "Sandbox (Ambiente de Testes)", Value: "sandbox"},
		{Name: "Produção (Live / Real)", Value: "production"},
	},
	Description: "Escolha se a operação deve ser executada contra o Sandbox da AppyPay ou Produção.",
}

// VariableNameProperty creates a standard Variable Name property
func VariableNameProperty(defaultName string) node_definition.NodeProperty {
	return node_definition.NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     defaultName,
		Placeholder: fmt.Sprintf("e.g. %s", defaultName),
		Description: fmt.Sprintf("Referencie os dados de saída deste nó: {{%s.data}}", defaultName),
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok && v != "" {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}

func parseParamString(data map[string]any, key string, ctx orchestrator.WorkflowContext, def string) string {
	val, exists := data[key]
	if !exists || val == nil {
		return def
	}
	s, ok := val.(string)
	if !ok {
		return fmt.Sprintf("%v", val)
	}
	rendered, _ := template.Render(s, ctx)
	return strings.TrimSpace(rendered)
}

func parseParamFloat(data map[string]any, key string, ctx orchestrator.WorkflowContext, def float64) float64 {
	val, exists := data[key]
	if !exists || val == nil {
		return def
	}
	switch v := val.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		rendered, _ := template.Render(v, ctx)
		if f, err := strconv.ParseFloat(strings.TrimSpace(rendered), 64); err == nil {
			return f
		}
	}
	return def
}

type appypayConfig struct {
	Environment  string
	ClientID     string
	ClientSecret string
	Resource     string
	RefKey       string
	GpoKey       string
	GatewayURL   string
	AuthURL      string
}

func (c *appypayConfig) getRefMethod() string {
	key := c.RefKey
	if key == "" {
		key = c.ClientID
	}
	if key != "" && !strings.HasPrefix(key, "REF_") {
		return "REF_" + key
	}
	if key != "" {
		return key
	}
	return "REF"
}

func (c *appypayConfig) getGpoMethod() string {
	key := c.GpoKey
	if key == "" {
		key = c.ClientID
	}
	if key != "" && !strings.HasPrefix(key, "GPO_") {
		return "GPO_" + key
	}
	if key != "" {
		return key
	}
	return "GPO"
}

// resolveAppyPayConfig extracts OAuth2 credentials and environment configuration
func resolveAppyPayConfig(params orchestrator.ExecutorParams) (*appypayConfig, error) {
	cfg := &appypayConfig{
		Environment: getString(params.Data, "environment", "sandbox"),
	}

	if directEnv := getString(params.Data, "env", ""); directEnv != "" {
		cfg.Environment = directEnv
	}

	// 1. Read from direct params if provided
	if cid := getString(params.Data, "clientId", ""); cid != "" {
		cfg.ClientID = cid
	}
	if csec := getString(params.Data, "clientSecret", ""); csec != "" {
		cfg.ClientSecret = csec
	}
	if res := getString(params.Data, "resource", ""); res != "" {
		cfg.Resource = res
	}
	if refK := getString(params.Data, "refKey", ""); refK != "" {
		cfg.RefKey = refK
	}
	if gpoK := getString(params.Data, "gpoKey", ""); gpoK != "" {
		cfg.GpoKey = gpoK
	}
	if gwy := getString(params.Data, "gatewayUrl", ""); gwy != "" {
		cfg.GatewayURL = gwy
	}
	if authU := getString(params.Data, "authUrl", ""); authU != "" {
		cfg.AuthURL = authU
	}

	// 2. Read from Credential if configured
	credID := getString(params.Data, "credentialId", "")
	if credID != "" && params.DB != nil {
		var cred model.Credential
		if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err == nil {
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						if env, ok := credData["environment"].(string); ok && env != "" {
							cfg.Environment = env
						}
						if cid, ok := credData["clientId"].(string); ok && cid != "" {
							cfg.ClientID = cid
						}
						if csec, ok := credData["clientSecret"].(string); ok && csec != "" {
							cfg.ClientSecret = csec
						}
						if res, ok := credData["resource"].(string); ok && res != "" {
							cfg.Resource = res
						}
						if refK, ok := credData["refKey"].(string); ok && refK != "" {
							cfg.RefKey = refK
						}
						if gpoK, ok := credData["gpoKey"].(string); ok && gpoK != "" {
							cfg.GpoKey = gpoK
						}
						if gwy, ok := credData["gatewayUrl"].(string); ok && gwy != "" {
							cfg.GatewayURL = gwy
						}
						if authU, ok := credData["authUrl"].(string); ok && authU != "" {
							cfg.AuthURL = authU
						}
					}
				}
			}
		}
	}

	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, fmt.Errorf("AppyPay Client ID e Client Secret são obrigatórios na credencial")
	}

	// Configure Gateway, Auth URLs, and Resource according to environment
	isProd := strings.EqualFold(cfg.Environment, "production") || strings.EqualFold(cfg.Environment, "prod")
	if isProd {
		if cfg.GatewayURL == "" {
			cfg.GatewayURL = prodGatewayURL
		}
		if cfg.AuthURL == "" {
			cfg.AuthURL = prodAuthURL
		}
		if cfg.Resource == "" {
			cfg.Resource = prodResource
		}
	} else {
		if cfg.GatewayURL == "" {
			cfg.GatewayURL = sandboxGatewayURL
		}
		if cfg.AuthURL == "" {
			cfg.AuthURL = sandboxAuthURL
		}
		if cfg.Resource == "" {
			cfg.Resource = sandboxResource
		}
	}

	return cfg, nil
}

// getAppyPayOAuthToken requests or reuses a cached Bearer token via Azure AD OAuth2 client_credentials
func getAppyPayOAuthToken(ctx context.Context, cfg *appypayConfig) (string, error) {
	cacheKey := fmt.Sprintf("%s:%s", cfg.ClientID, cfg.Environment)

	tokenCacheMu.RLock()
	entry, exists := tokenCache[cacheKey]
	tokenCacheMu.RUnlock()

	// Reuse token if valid (with 2 min safety margin)
	if exists && time.Now().Before(entry.ExpiresAt) {
		return entry.AccessToken, nil
	}

	// Request new OAuth token from Microsoft Azure AD endpoint
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", cfg.ClientID)
	data.Set("client_secret", cfg.ClientSecret)
	if cfg.Resource != "" {
		data.Set("resource", cfg.Resource)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", cfg.AuthURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("falha ao criar requisição de autenticação AppyPay: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-AppyPay/2.0")

	resp, err := appypayHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("falha na conexão com o servidor de autenticação Azure AD da AppyPay: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("falha ao ler resposta de autenticação: %w", err)
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("falha na autenticação AppyPay (%d): %s", resp.StatusCode, string(respBytes))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   any    `json:"expires_in"` // Can be int or string
	}

	if err := json.Unmarshal(respBytes, &tokenResp); err != nil {
		return "", fmt.Errorf("falha ao interpretar token da AppyPay: %w", err)
	}

	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("token de acesso não retornado pela AppyPay")
	}

	expiresIn := 3600
	switch v := tokenResp.ExpiresIn.(type) {
	case float64:
		expiresIn = int(v)
	case int:
		expiresIn = v
	case string:
		var parsed int
		if _, err := fmt.Sscanf(v, "%d", &parsed); err == nil && parsed > 0 {
			expiresIn = parsed
		}
	}
	if expiresIn <= 0 {
		expiresIn = 3600
	}

	// Cache with 2 min safety margin
	expiryTime := time.Now().Add(time.Duration(expiresIn-120) * time.Second)

	tokenCacheMu.Lock()
	tokenCache[cacheKey] = tokenCacheEntry{
		AccessToken: tokenResp.AccessToken,
		ExpiresAt:   expiryTime,
	}
	tokenCacheMu.Unlock()

	return tokenResp.AccessToken, nil
}

// appypayRequest performs an authenticated HTTP request to the AppyPay Gateway API
func appypayRequest(ctx context.Context, cfg *appypayConfig, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	token, err := getAppyPayOAuthToken(ctx, cfg)
	if err != nil {
		return nil, 0, err
	}

	fullURL := strings.TrimRight(cfg.GatewayURL, "/") + path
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
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição para AppyPay: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-AppyPay/2.0")
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := appypayHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("requisição à API da AppyPay falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da AppyPay: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBytes, resp.StatusCode, fmt.Errorf("erro da API AppyPay (%d): %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, resp.StatusCode, nil
}
