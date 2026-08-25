package notion

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

const (
	notionAPIBaseURL  = "https://api.notion.com/v1"
	notionAPIVersion  = "2022-06-28"
	notionIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/notion/default.svg"
)

var notionHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Notion Credential selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Notion Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial Notion conectada (Internal Integration Secret ou OAuth2).",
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

// getNotionToken resolves the Notion Secret / Access Token from credential ID or direct parameters
func getNotionToken(params orchestrator.ExecutorParams) (string, error) {
	if rawToken, ok := params.Data["apiToken"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return strings.TrimSpace(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Notion selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Type == "oauth2" || cred.OAuthAppID != nil {
				token, err := oauthmanager.GetValidToken(params.DB, &cred)
				if err == nil && token != "" {
					return strings.TrimSpace(token), nil
				}
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted), nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "token", "secret", "accessToken", "botToken", "api_key"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val), nil
							}
						}
					}
					return strings.TrimSpace(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token válido para o Notion")
}

// notionRequest executes an authenticated request against the Notion API v1 with automatic 429 retry handling
func notionRequest(ctx context.Context, token, method, endpoint string, query url.Values, payload any) ([]byte, int, error) {
	fullURL := notionAPIBaseURL + endpoint
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if payload != nil {
		switch v := payload.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON para o Notion: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição Notion: %w", err)
	}

	cleanToken := strings.TrimPrefix(token, "Bearer ")
	req.Header.Set("Authorization", "Bearer "+cleanToken)
	req.Header.Set("Notion-Version", notionAPIVersion)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := notionHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("falha na requisição HTTP para o Notion: %w", err)
	}
	defer resp.Body.Close()

	// Rate Limit Retry handling (HTTP 429)
	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfterStr := resp.Header.Get("Retry-After")
		retrySec := 1
		if retryAfterStr != "" {
			if parsedSec, err := strconv.Atoi(retryAfterStr); err == nil && parsedSec > 0 && parsedSec <= 10 {
				retrySec = parsedSec
			}
		}
		select {
		case <-time.After(time.Duration(retrySec) * time.Second):
			// Retry once
			var retryBody io.Reader
			if payload != nil {
				if b, ok := payload.([]byte); ok {
					retryBody = bytes.NewReader(b)
				} else if s, ok := payload.(string); ok {
					retryBody = strings.NewReader(s)
				} else {
					jb, _ := json.Marshal(payload)
					retryBody = bytes.NewReader(jb)
				}
			}
			retryReq, err := http.NewRequestWithContext(ctx, method, fullURL, retryBody)
			if err == nil {
				retryReq.Header.Set("Authorization", "Bearer "+cleanToken)
				retryReq.Header.Set("Notion-Version", notionAPIVersion)
				retryReq.Header.Set("Content-Type", "application/json; charset=utf-8")
				if retryResp, err := notionHTTPClient.Do(retryReq); err == nil {
					defer retryResp.Body.Close()
					rBody, _ := io.ReadAll(retryResp.Body)
					return rBody, retryResp.StatusCode, nil
				}
			}
		case <-ctx.Done():
			return nil, resp.StatusCode, ctx.Err()
		}
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do Notion: %w", err)
	}

	if resp.StatusCode >= 400 {
		var notionErr struct {
			Object  string `json:"object"`
			Status  int    `json:"status"`
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(respBody, &notionErr); err == nil && notionErr.Message != "" {
			return respBody, resp.StatusCode, fmt.Errorf("erro Notion API (%s / %d): %s", notionErr.Code, notionErr.Status, notionErr.Message)
		}
		return respBody, resp.StatusCode, fmt.Errorf("erro Notion API status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, resp.StatusCode, nil
}
