package slack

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
	slackAPIBaseURL  = "https://slack.com/api"
	slackIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/slack/default.svg"
)

var slackHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Slack Credential selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Slack Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a sua credencial do Slack conectada (Bot Token xoxb-... ou OAuth2).",
}

// ChannelProperty is the standard Channel selector property
var ChannelProperty = node_definition.NodeProperty{
	DisplayName: "Canal do Slack",
	Name:        "channelId",
	Type:        "resourceLocator",
	Required:    true,
	Placeholder: "Selecione ou insira o ID do canal (ex: C1234567890)",
	Description: "O canal público ou privado onde a ação será executada.",
	LoadOptions: &node_definition.LoadOptions{
		ResourceType: "slack_channels",
		DependsOn:    map[string]string{"credentialId": "credentialId"},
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

// getSlackToken resolves the Slack Bot Token / User Token from credential ID or direct parameters
func getSlackToken(params orchestrator.ExecutorParams) (string, error) {
	if rawToken, ok := params.Data["botToken"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return normalizeSlackToken(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Slack selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Type == "oauth2" || cred.OAuthAppID != nil {
				token, err := oauthmanager.GetValidToken(params.DB, &cred)
				if err == nil && token != "" {
					return normalizeSlackToken(token), nil
				}
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return normalizeSlackToken(decrypted), nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"botToken", "token", "accessToken", "apiKey", "userToken"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return normalizeSlackToken(val), nil
							}
						}
					}
					return normalizeSlackToken(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token válido para o Slack")
}

func normalizeSlackToken(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.TrimPrefix(tok, "Bearer ")
	return tok
}

// slackRequest executes an authenticated request against the Slack Web API
func slackRequest(ctx context.Context, token, endpoint string, isGet bool, query url.Values, payload any) ([]byte, error) {
	fullURL := slackAPIBaseURL + endpoint

	var req *http.Request
	var err error

	if isGet {
		if len(query) > 0 {
			fullURL += "?" + query.Encode()
		}
		req, err = http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	} else {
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
					return nil, fmt.Errorf("falha ao serializar payload JSON para o Slack: %w", err)
				}
				bodyReader = bytes.NewReader(jsonBytes)
			}
		}
		req, err = http.NewRequestWithContext(ctx, "POST", fullURL, bodyReader)
	}

	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição Slack: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if !isGet {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := slackHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha na requisição HTTP para o Slack: %w", err)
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
			retryReq, err := http.NewRequestWithContext(ctx, req.Method, fullURL, retryBody)
			if err == nil {
				retryReq.Header.Set("Authorization", "Bearer "+token)
				if !isGet {
					retryReq.Header.Set("Content-Type", "application/json; charset=utf-8")
				}
				if retryResp, err := slackHTTPClient.Do(retryReq); err == nil {
					defer retryResp.Body.Close()
					rBody, _ := io.ReadAll(retryResp.Body)
					return rBody, nil
				}
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta da API do Slack: %w", err)
	}

	var slackResp struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respBody, &slackResp); err == nil {
		if !slackResp.OK && slackResp.Error != "" {
			return respBody, fmt.Errorf("erro Slack API: %s", slackResp.Error)
		}
	}

	return respBody, nil
}
