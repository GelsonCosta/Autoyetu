package airtable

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

// RegisterResources registers all dynamic resource fetchers for Airtable in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("airtable_bases", fetchBases)
	node_definition.RegisterResourceFetcher("airtable_tables", fetchTables)
	node_definition.RegisterResourceFetcher("airtable_views", fetchViews)
}

// resolveAirtableTokenFromCred extracts token from model.Credential
func resolveAirtableTokenFromCred(db *gorm.DB, cred *model.Credential) (string, error) {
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
				for _, k := range []string{"apiKey", "accessToken", "token", "pat", "personalAccessToken"} {
					if val, ok := credData[k].(string); ok && val != "" {
						return strings.TrimSpace(val), nil
					}
				}
			}
			return strings.TrimSpace(decrypted), nil
		}
	}

	return "", fmt.Errorf("token não encontrado na credencial do Airtable")
}

// fetchBases fetches all accessible Airtable bases
func fetchBases(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveAirtableTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := airtableRequest(ctx, token, "GET", "/meta/bases", nil, nil)
	if err != nil {
		return nil, err
	}

	var baseResp struct {
		Bases []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"bases"`
	}
	if err := json.Unmarshal(respBytes, &baseResp); err != nil {
		return nil, fmt.Errorf("erro ao processar bases do Airtable: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(baseResp.Bases))
	for _, b := range baseResp.Bases {
		options = append(options, node_definition.OptionValue{
			Name:        b.Name,
			Value:       b.ID,
			Description: fmt.Sprintf("Base ID: %s", b.ID),
		})
	}

	return options, nil
}

// fetchTables fetches tables in a specific base via metadata API
func fetchTables(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveAirtableTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	baseID := ""
	if b, ok := params["baseId"].(string); ok && strings.TrimSpace(b) != "" {
		baseID = strings.TrimSpace(b)
	}
	if baseID == "" {
		return []node_definition.OptionValue{}, nil
	}

	endpoint := fmt.Sprintf("/meta/bases/%s/tables", baseID)
	respBytes, _, err := airtableRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var tableResp struct {
		Tables []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"tables"`
	}
	if err := json.Unmarshal(respBytes, &tableResp); err != nil {
		return nil, fmt.Errorf("erro ao processar tabelas do Airtable: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(tableResp.Tables))
	for _, t := range tableResp.Tables {
		desc := fmt.Sprintf("Table ID: %s", t.ID)
		if t.Description != "" {
			desc += " • " + t.Description
		}
		options = append(options, node_definition.OptionValue{
			Name:        t.Name,
			Value:       t.ID,
			Description: desc,
		})
	}

	return options, nil
}

// fetchViews fetches views of a table in a base
func fetchViews(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveAirtableTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	baseID := ""
	if b, ok := params["baseId"].(string); ok && strings.TrimSpace(b) != "" {
		baseID = strings.TrimSpace(b)
	}
	tableID := ""
	if t, ok := params["tableIdOrName"].(string); ok && strings.TrimSpace(t) != "" {
		tableID = strings.TrimSpace(t)
	}

	if baseID == "" || tableID == "" {
		return []node_definition.OptionValue{}, nil
	}

	endpoint := fmt.Sprintf("/meta/bases/%s/tables", baseID)
	respBytes, _, err := airtableRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var tableResp struct {
		Tables []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Views []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"views"`
		} `json:"tables"`
	}
	if err := json.Unmarshal(respBytes, &tableResp); err != nil {
		return nil, fmt.Errorf("erro ao processar views do Airtable: %w", err)
	}

	options := make([]node_definition.OptionValue, 0)
	for _, t := range tableResp.Tables {
		if t.ID == tableID || t.Name == tableID {
			for _, v := range t.Views {
				options = append(options, node_definition.OptionValue{
					Name:        v.Name,
					Value:       v.ID,
					Description: fmt.Sprintf("View (%s) ID: %s", v.Type, v.ID),
				})
			}
		}
	}

	return options, nil
}
