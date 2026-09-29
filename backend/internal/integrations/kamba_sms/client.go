package kamba_sms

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
	kambaAPIBaseURL  = "https://api.kambasms.ao"
	kambaIconDefault = "https://kambasms.ao/apple-touch-icon.png"
)

var kambaHTTPClient = &http.Client{
	Timeout: 20 * time.Second,
}

// CredentialProperty is the standard KambaSMS API Key credential selector
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Credencial KambaSMS",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial com a API Key da KambaSMS (kamba_...).",
}

// VariableNameProperty creates a standard Variable Name property
func VariableNameProperty(defaultName string) node_definition.NodeProperty {
	return node_definition.NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     defaultName,
		Placeholder: fmt.Sprintf("e.g. %s", defaultName),
		Description: fmt.Sprintf("Referencie o resultado deste nó em nós subsequentes: {{%s.data}}", defaultName),
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok && v != "" {
		return v
	}
	return def
}

// resolveApiKey extracts the KambaSMS API key from credential or direct params
func resolveApiKey(params orchestrator.ExecutorParams) string {
	if apiKey, ok := params.Data["apiKey"].(string); ok && apiKey != "" {
		return strings.TrimSpace(apiKey)
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return decrypted
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						if k, ok := credData["apiKey"].(string); ok && k != "" {
							return k
						}
						if k, ok := credData["key"].(string); ok && k != "" {
							return k
						}
						if k, ok := credData["token"].(string); ok && k != "" {
							return k
						}
					}
					return decrypted
				}
			}
		}
	}

	return ""
}

// kambaRequest executes an authenticated HTTP request to the KambaSMS API
func kambaRequest(ctx context.Context, apiKey, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	fullURL := strings.TrimRight(kambaAPIBaseURL, "/") + path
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
		return nil, 0, fmt.Errorf("falha ao criar requisição para KambaSMS: %w", err)
	}

	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Autoyetu-Integration/1.0")
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := kambaHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("chamada à API KambaSMS falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da KambaSMS: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBytes, resp.StatusCode, fmt.Errorf("erro da API KambaSMS (%d): %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, resp.StatusCode, nil
}
