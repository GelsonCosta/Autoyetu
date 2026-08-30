package airtable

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
	airtableAPIBaseURL  = "https://api.airtable.com/v0"
	airtableIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/airtable/default.svg"
)

var airtableHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Airtable Credential selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Airtable Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial do Airtable (Personal Access Token pat... ou OAuth2).",
}

// BaseProperty is the standard Base selector property
var BaseProperty = node_definition.NodeProperty{
	DisplayName: "Airtable Base",
	Name:        "baseId",
	Type:        "resourceLocator",
	Required:    true,
	Placeholder: "Selecione ou insira o ID da Base (ex: appXXXXXXXXXXXXXX)",
	Description: "A base de dados do Airtable.",
	LoadOptions: &node_definition.LoadOptions{
		ResourceType: "airtable_bases",
		DependsOn:    map[string]string{"credentialId": "credentialId"},
	},
}

// TableProperty is the standard Table selector property
var TableProperty = node_definition.NodeProperty{
	DisplayName: "Tabela",
	Name:        "tableIdOrName",
	Type:        "resourceLocator",
	Required:    true,
	Placeholder: "Selecione ou insira o nome/ID da Tabela (ex: tblXXXXXXXXXXXXXX ou Clientes)",
	Description: "A tabela dentro da base selecionada.",
	LoadOptions: &node_definition.LoadOptions{
		ResourceType: "airtable_tables",
		DependsOn:    map[string]string{"credentialId": "credentialId", "baseId": "baseId"},
	},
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

// getAirtableToken resolves the Personal Access Token or OAuth2 token from parameters or database
func getAirtableToken(params orchestrator.ExecutorParams) (string, error) {
	if rawToken, ok := params.Data["apiKey"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return normalizeAirtableToken(rendered), nil
		}
	}
	if rawToken, ok := params.Data["accessToken"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return normalizeAirtableToken(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Airtable selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Type == "oauth2" || cred.OAuthAppID != nil {
				token, err := oauthmanager.GetValidToken(params.DB, &cred)
				if err == nil && token != "" {
					return normalizeAirtableToken(token), nil
				}
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return normalizeAirtableToken(decrypted), nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "accessToken", "token", "pat", "personalAccessToken"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return normalizeAirtableToken(val), nil
							}
						}
					}
					return normalizeAirtableToken(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token válido para o Airtable")
}

func normalizeAirtableToken(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.TrimPrefix(tok, "Bearer ")
	return tok
}

// airtableRequest executes an authenticated request against the Airtable API with rate limit handling (5 req/sec)
func airtableRequest(ctx context.Context, token, method, path string, query url.Values, payload any) ([]byte, int, error) {
	fullURL := airtableAPIBaseURL + path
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
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON para o Airtable: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição Airtable: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := airtableHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("falha na requisição HTTP para o Airtable: %w", err)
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
				if retryResp, err := airtableHTTPClient.Do(retryReq); err == nil {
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
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do Airtable: %w", err)
	}

	if resp.StatusCode >= 400 {
		var airtableErr struct {
			Error struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(respBody, &airtableErr); err == nil && airtableErr.Error.Message != "" {
			return respBody, resp.StatusCode, fmt.Errorf("erro Airtable API (%d - %s): %s", resp.StatusCode, airtableErr.Error.Type, airtableErr.Error.Message)
		}
		return respBody, resp.StatusCode, fmt.Errorf("erro Airtable status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, resp.StatusCode, nil
}
