package hubspot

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
	hubspotAPIBaseURL  = "https://api.hubapi.com"
	hubspotIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/hubspot/default.svg"
)

var hubspotHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard HubSpot Credential selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "HubSpot Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial HubSpot conectada (Private App Token pat-... ou OAuth2).",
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

// getHubspotToken resolves the HubSpot Private App Token or OAuth token
func getHubspotToken(params orchestrator.ExecutorParams) (string, error) {
	if rawToken, ok := params.Data["accessToken"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return normalizeHubspotToken(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do HubSpot selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Type == "oauth2" || cred.OAuthAppID != nil {
				token, err := oauthmanager.GetValidToken(params.DB, &cred)
				if err == nil && token != "" {
					return normalizeHubspotToken(token), nil
				}
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return normalizeHubspotToken(decrypted), nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"accessToken", "token", "apiKey", "privateAppToken", "pat", "secret"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return normalizeHubspotToken(val), nil
							}
						}
					}
					return normalizeHubspotToken(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token válido para o HubSpot CRM")
}

func normalizeHubspotToken(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.TrimPrefix(tok, "Bearer ")
	return tok
}

// hubspotRequest executes an authenticated request against the HubSpot CRM API v3
func hubspotRequest(ctx context.Context, token, method, endpoint string, query url.Values, payload any) ([]byte, int, error) {
	fullURL := hubspotAPIBaseURL + endpoint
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
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON para o HubSpot: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição HubSpot: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := hubspotHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("falha na requisição HTTP para o HubSpot: %w", err)
	}
	defer resp.Body.Close()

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
			var retryBody io.Reader
			if payload != nil {
				jb, _ := json.Marshal(payload)
				retryBody = bytes.NewReader(jb)
			}
			retryReq, err := http.NewRequestWithContext(ctx, method, fullURL, retryBody)
			if err == nil {
				retryReq.Header.Set("Authorization", "Bearer "+token)
				if payload != nil {
					retryReq.Header.Set("Content-Type", "application/json; charset=utf-8")
				}
				if retryResp, err := hubspotHTTPClient.Do(retryReq); err == nil {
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
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do HubSpot: %w", err)
	}

	if resp.StatusCode >= 400 {
		var hsErr struct {
			Status   string `json:"status"`
			Message  string `json:"message"`
			Category string `json:"category"`
		}
		if err := json.Unmarshal(respBody, &hsErr); err == nil && hsErr.Message != "" {
			return respBody, resp.StatusCode, fmt.Errorf("erro HubSpot CRM API (%d): %s", resp.StatusCode, hsErr.Message)
		}
		return respBody, resp.StatusCode, fmt.Errorf("erro HubSpot CRM status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, resp.StatusCode, nil
}
