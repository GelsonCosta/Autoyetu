package notion

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Notion in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("notion_databases", fetchDatabases)
	node_definition.RegisterResourceFetcher("notion_pages", fetchPages)
	node_definition.RegisterResourceFetcher("notion_users", fetchUsers)
}

// resolveTokenFromCred extracts token from model.Credential
func resolveTokenFromCred(db *gorm.DB, cred *model.Credential) (string, error) {
	if cred == nil {
		return "", fmt.Errorf("credencial inválida")
	}

	if cred.Type == "oauth2" || cred.OAuthAppID != nil {
		token, err := oauthmanager.GetValidToken(db, cred)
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

	return "", fmt.Errorf("token não encontrado na credencial")
}

// fetchDatabases fetches all shared databases in the workspace
func fetchDatabases(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"page_size": 100,
		"filter": map[string]any{
			"value":    "database",
			"property": "object",
		},
	}

	respBytes, _, err := notionRequest(ctx, token, "POST", "/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var searchResp struct {
		Results []struct {
			ID    string `json:"id"`
			Title []struct {
				PlainText string `json:"plain_text"`
			} `json:"title"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBytes, &searchResp); err != nil {
		return nil, fmt.Errorf("erro ao processar databases do Notion: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(searchResp.Results))
	for _, r := range searchResp.Results {
		name := "Sem Título"
		if len(r.Title) > 0 && r.Title[0].PlainText != "" {
			name = r.Title[0].PlainText
		}
		options = append(options, node_definition.OptionValue{
			Name:        name,
			Value:       r.ID,
			Description: fmt.Sprintf("Database ID: %s", r.ID),
		})
	}

	return options, nil
}

// fetchPages fetches pages in the workspace
func fetchPages(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"page_size": 100,
		"filter": map[string]any{
			"value":    "page",
			"property": "object",
		},
	}

	respBytes, _, err := notionRequest(ctx, token, "POST", "/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var searchResp struct {
		Results []struct {
			ID         string                 `json:"id"`
			Properties map[string]any         `json:"properties"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBytes, &searchResp); err != nil {
		return nil, fmt.Errorf("erro ao processar páginas do Notion: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(searchResp.Results))
	for _, p := range searchResp.Results {
		title := extractPageTitle(p.Properties)
		options = append(options, node_definition.OptionValue{
			Name:        title,
			Value:       p.ID,
			Description: fmt.Sprintf("Page ID: %s", p.ID),
		})
	}

	return options, nil
}

func extractPageTitle(properties map[string]any) string {
	for _, propAny := range properties {
		if propMap, ok := propAny.(map[string]any); ok {
			if propType, ok := propMap["type"].(string); ok && propType == "title" {
				if titleList, ok := propMap["title"].([]any); ok && len(titleList) > 0 {
					if firstTitle, ok := titleList[0].(map[string]any); ok {
						if plainText, ok := firstTitle["plain_text"].(string); ok && plainText != "" {
							return plainText
						}
					}
				}
			}
		}
	}
	return "Página sem título"
}

// fetchUsers fetches workspace members
func fetchUsers(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := notionRequest(ctx, token, "GET", "/users", nil, nil)
	if err != nil {
		return nil, err
	}

	var userResp struct {
		Results []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			Person struct {
				Email string `json:"email"`
			} `json:"person"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBytes, &userResp); err != nil {
		return nil, fmt.Errorf("erro ao processar usuários do Notion: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(userResp.Results))
	for _, u := range userResp.Results {
		name := u.Name
		if name == "" {
			name = u.Person.Email
		}
		if name == "" {
			name = u.ID
		}
		desc := u.Type
		if u.Person.Email != "" {
			desc += " • " + u.Person.Email
		}
		options = append(options, node_definition.OptionValue{
			Name:        name,
			Value:       u.ID,
			Description: desc,
		})
	}

	return options, nil
}
