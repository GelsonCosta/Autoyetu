package google_sheets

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
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
)

const (
	sheetsAPIBaseURL = "https://sheets.googleapis.com/v4/spreadsheets"
	driveAPIBaseURL  = "https://www.googleapis.com/drive/v3"
	sheetsIcon       = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-sheets/default.svg"
)

var sheetsHTTPClient = &http.Client{
	Timeout: 45 * time.Second,
}

// CredentialProperty is the standard Google Account selector property for Google Sheets
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Google Account",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected Google OAuth2 account.",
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

// getOAuthAccessToken retrieves and decrypts the OAuth2 token from the executor params
func getOAuthAccessToken(params orchestrator.ExecutorParams) (string, error) {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Google selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err == nil {
			// Auto-refresh token if expired using oauthmanager
			tok, err := oauthmanager.GetValidToken(params.DB, &cred)
			if err == nil && tok != "" {
				return tok, nil
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return decrypted, nil
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						if tok, ok := credData["accessToken"].(string); ok && tok != "" {
							return tok, nil
						}
						if tok, ok := credData["token"].(string); ok && tok != "" {
							return tok, nil
						}
					}
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token de acesso OAuth2 válido")
}

// googleHTTPRequest performs an authenticated request to a Google API (Sheets or Drive)
func googleHTTPRequest(ctx context.Context, token, method, fullURL string, bodyPayload any) ([]byte, int, error) {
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
		return nil, 0, fmt.Errorf("falha ao criar requisição para a API do Google: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := sheetsHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("chamada à API do Google falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do Google: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Status  string `json:"status"`
			} `json:"error"`
		}
		if err := json.Unmarshal(respBytes, &apiErr); err == nil && apiErr.Error.Message != "" {
			return respBytes, resp.StatusCode, fmt.Errorf("API do Google retornou erro [%d]: %s", apiErr.Error.Code, apiErr.Error.Message)
		}
		return respBytes, resp.StatusCode, fmt.Errorf("API do Google retornou código de erro HTTP %d", resp.StatusCode)
	}

	return respBytes, resp.StatusCode, nil
}

// sheetsRequest performs an authenticated HTTP request to the Google Sheets REST API
func sheetsRequest(ctx context.Context, token, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	fullURL := sheetsAPIBaseURL + path
	if len(queryParams) > 0 {
		fullURL += "?" + queryParams.Encode()
	}
	return googleHTTPRequest(ctx, token, method, fullURL, bodyPayload)
}

// driveRequest performs an authenticated HTTP request to the Google Drive REST API
func driveRequest(ctx context.Context, token, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	fullURL := driveAPIBaseURL + path
	if len(queryParams) > 0 {
		fullURL += "?" + queryParams.Encode()
	}
	return googleHTTPRequest(ctx, token, method, fullURL, bodyPayload)
}

// Helper types & functions
func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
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
