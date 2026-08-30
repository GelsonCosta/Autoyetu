package jira

import (
	"bytes"
	"context"
	"encoding/base64"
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
	jiraIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/jira/default.svg"
)

var jiraHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Jira Credential selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Jira Cloud Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Selecione a credencial do Jira Cloud (Email + API Token ou OAuth2).",
}

// DomainProperty is the standard Jira Cloud Domain selector property
var DomainProperty = node_definition.NodeProperty{
	DisplayName: "Jira Domain / URL",
	Name:        "domain",
	Type:        "string",
	Required:    false,
	Placeholder: "ex: sua-empresa.atlassian.net (ou herdado da credencial)",
	Description: "Domínio Atlassian Cloud da sua organização.",
}

// ProjectProperty is the standard Jira Project selector property
var ProjectProperty = node_definition.NodeProperty{
	DisplayName: "Projeto",
	Name:        "projectKey",
	Type:        "resourceLocator",
	Required:    true,
	Placeholder: "Selecione o Projeto (ex: PROJ ou DEV)",
	Description: "O projeto no Jira onde a issue pertence.",
	LoadOptions: &node_definition.LoadOptions{
		ResourceType: "jira_projects",
		DependsOn:    map[string]string{"credentialId": "credentialId", "domain": "domain"},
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

type jiraAuth struct {
	BaseURL    string
	AuthHeader string
}

// resolveJiraAuth extracts domain and auth header from params/credential
func resolveJiraAuth(params orchestrator.ExecutorParams) (*jiraAuth, error) {
	domainInput, _ := params.Data["domain"].(string)
	domainRendered, _ := template.Render(domainInput, params.Context)
	domainRendered = strings.TrimSpace(domainRendered)

	// Check direct token / basic auth in params
	if apiTokenRaw, ok := params.Data["apiToken"].(string); ok && apiTokenRaw != "" {
		emailRaw, _ := params.Data["email"].(string)
		email, _ := template.Render(emailRaw, params.Context)
		apiToken, _ := template.Render(apiTokenRaw, params.Context)
		if email != "" && apiToken != "" {
			basic := base64.StdEncoding.EncodeToString([]byte(email + ":" + apiToken))
			baseURL := formatJiraBaseURL(domainRendered)
			return &jiraAuth{
				BaseURL:    baseURL,
				AuthHeader: "Basic " + basic,
			}, nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return nil, fmt.Errorf("nenhuma credencial do Jira selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Type == "oauth2" || cred.OAuthAppID != nil {
				token, err := oauthmanager.GetValidToken(params.DB, &cred)
				if err == nil && token != "" {
					baseURL := formatJiraBaseURL(domainRendered)
					return &jiraAuth{
						BaseURL:    baseURL,
						AuthHeader: "Bearer " + strings.TrimSpace(token),
					}, nil
				}
			}

			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					baseURL := formatJiraBaseURL(domainRendered)
					return &jiraAuth{
						BaseURL:    baseURL,
						AuthHeader: "Bearer " + strings.TrimSpace(decrypted),
					}, nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						credDomain, _ := credData["domain"].(string)
						if domainRendered == "" && credDomain != "" {
							domainRendered = credDomain
						}
						email, _ := credData["email"].(string)
						apiToken, _ := credData["apiToken"].(string)
						if apiToken == "" {
							apiToken, _ = credData["token"].(string)
						}
						if email != "" && apiToken != "" {
							basic := base64.StdEncoding.EncodeToString([]byte(email + ":" + apiToken))
							return &jiraAuth{
								BaseURL:    formatJiraBaseURL(domainRendered),
								AuthHeader: "Basic " + basic,
							}, nil
						}
						if bearer, ok := credData["accessToken"].(string); ok && bearer != "" {
							return &jiraAuth{
								BaseURL:    formatJiraBaseURL(domainRendered),
								AuthHeader: "Bearer " + bearer,
							}, nil
						}
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("a credencial selecionada não possui credenciais válidas para o Jira Cloud")
}

func formatJiraBaseURL(domain string) string {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		domain = "https://your-domain.atlassian.net"
	}
	if !strings.HasPrefix(domain, "http://") && !strings.HasPrefix(domain, "https://") {
		domain = "https://" + domain
	}
	return strings.TrimRight(domain, "/") + "/rest/api/3"
}

// jiraRequest executes an authenticated request against the Jira REST API v3
func jiraRequest(ctx context.Context, auth *jiraAuth, method, endpoint string, query url.Values, payload any) ([]byte, int, error) {
	fullURL := auth.BaseURL + endpoint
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
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON para o Jira: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição Jira: %w", err)
	}

	req.Header.Set("Authorization", auth.AuthHeader)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := jiraHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("falha na requisição HTTP para o Jira: %w", err)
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
				retryReq.Header.Set("Authorization", auth.AuthHeader)
				retryReq.Header.Set("Accept", "application/json")
				if payload != nil {
					retryReq.Header.Set("Content-Type", "application/json; charset=utf-8")
				}
				if retryResp, err := jiraHTTPClient.Do(retryReq); err == nil {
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
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do Jira: %w", err)
	}

	if resp.StatusCode >= 400 {
		var jiraErr struct {
			ErrorMessages []string          `json:"errorMessages"`
			Errors        map[string]string `json:"errors"`
		}
		if err := json.Unmarshal(respBody, &jiraErr); err == nil {
			if len(jiraErr.ErrorMessages) > 0 {
				return respBody, resp.StatusCode, fmt.Errorf("erro Jira API (%d): %s", resp.StatusCode, strings.Join(jiraErr.ErrorMessages, ", "))
			}
			if len(jiraErr.Errors) > 0 {
				var errs []string
				for k, v := range jiraErr.Errors {
					errs = append(errs, fmt.Sprintf("%s: %s", k, v))
				}
				return respBody, resp.StatusCode, fmt.Errorf("erro Jira API (%d): %s", resp.StatusCode, strings.Join(errs, ", "))
			}
		}
		return respBody, resp.StatusCode, fmt.Errorf("erro Jira status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, resp.StatusCode, nil
}

// textToADF converts plain text into Jira Atlassian Document Format (ADF)
func textToADF(text string) map[string]any {
	text = strings.TrimSpace(text)
	if text == "" {
		return map[string]any{
			"version": 1,
			"type":    "doc",
			"content": []any{},
		}
	}

	lines := strings.Split(text, "\n")
	content := make([]any, 0, len(lines))
	for _, l := range lines {
		content = append(content, map[string]any{
			"type": "paragraph",
			"content": []any{
				map[string]any{
					"type": "text",
					"text": l,
				},
			},
		})
	}

	return map[string]any{
		"version": 1,
		"type":    "doc",
		"content": content,
	}
}
