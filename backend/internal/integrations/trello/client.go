package trello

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
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

const (
	trelloAPIBaseURL  = "https://api.trello.com/1"
	trelloIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/trello/default.svg"
)

var trelloHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Trello Credential selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Trello Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a credencial do Trello (API Key + Token).",
}

// BoardProperty is the standard Board selector property
var BoardProperty = node_definition.NodeProperty{
	DisplayName: "Quadro (Board)",
	Name:        "boardId",
	Type:        "resourceLocator",
	Required:    true,
	Placeholder: "Selecione o Quadro do Trello",
	Description: "O quadro Kanban onde as listas e cartões estão organizados.",
	LoadOptions: &node_definition.LoadOptions{
		ResourceType: "trello_boards",
		DependsOn:    map[string]string{"credentialId": "credentialId"},
	},
}

// ListProperty is the standard List selector property
var ListProperty = node_definition.NodeProperty{
	DisplayName: "Lista / Coluna (List)",
	Name:        "listId",
	Type:        "resourceLocator",
	Required:    true,
	Placeholder: "Selecione a Lista (ex: A Fazer, Em Andamento, Concluído)",
	Description: "A coluna do quadro onde o cartão será alocado.",
	LoadOptions: &node_definition.LoadOptions{
		ResourceType: "trello_lists",
		DependsOn:    map[string]string{"credentialId": "credentialId", "boardId": "boardId"},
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

type trelloAuth struct {
	APIKey string
	Token  string
}

// resolveTrelloAuth resolves the API Key and Token for Trello API requests
func resolveTrelloAuth(params orchestrator.ExecutorParams) (*trelloAuth, error) {
	if apiKeyRaw, ok := params.Data["apiKey"].(string); ok && apiKeyRaw != "" {
		tokenRaw, _ := params.Data["token"].(string)
		apiKey, _ := template.Render(apiKeyRaw, params.Context)
		token, _ := template.Render(tokenRaw, params.Context)
		if apiKey != "" && token != "" {
			return &trelloAuth{
				APIKey: strings.TrimSpace(apiKey),
				Token:  strings.TrimSpace(token),
			}, nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return nil, fmt.Errorf("nenhuma credencial do Trello selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						apiKey, _ := credData["apiKey"].(string)
						token, _ := credData["token"].(string)
						if token == "" {
							token, _ = credData["accessToken"].(string)
						}
						if apiKey != "" && token != "" {
							return &trelloAuth{
								APIKey: strings.TrimSpace(apiKey),
								Token:  strings.TrimSpace(token),
							}, nil
						}
					}
				}
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					// Fallback if apiKey is in other fields
					return &trelloAuth{
						Token: strings.TrimSpace(decrypted),
					}, nil
				}
			}
		}
	}

	return nil, fmt.Errorf("a credencial selecionada não possui chaves válidas para o Trello")
}

// trelloRequest executes an authenticated request against the Trello REST API v1
func trelloRequest(ctx context.Context, auth *trelloAuth, method, endpoint string, query url.Values, payload any) ([]byte, int, error) {
	if query == nil {
		query = url.Values{}
	}
	if auth.APIKey != "" {
		query.Set("key", auth.APIKey)
	}
	if auth.Token != "" {
		query.Set("token", auth.Token)
	}

	fullURL := trelloAPIBaseURL + endpoint + "?" + query.Encode()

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
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON para o Trello: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição Trello: %w", err)
	}

	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := trelloHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("falha na requisição HTTP para o Trello: %w", err)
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
				if payload != nil {
					retryReq.Header.Set("Content-Type", "application/json; charset=utf-8")
				}
				if retryResp, err := trelloHTTPClient.Do(retryReq); err == nil {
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
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do Trello: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBody, resp.StatusCode, fmt.Errorf("erro Trello API (%d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, resp.StatusCode, nil
}
