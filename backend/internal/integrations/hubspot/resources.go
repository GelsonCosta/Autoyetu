package hubspot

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

// RegisterResources registers all dynamic resource fetchers for HubSpot in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("hubspot_pipelines", fetchPipelines)
	node_definition.RegisterResourceFetcher("hubspot_deal_stages", fetchDealStages)
	node_definition.RegisterResourceFetcher("hubspot_owners", fetchOwners)
}

// resolveHubspotTokenFromCred extracts token from model.Credential
func resolveHubspotTokenFromCred(db *gorm.DB, cred *model.Credential) (string, error) {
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
				for _, k := range []string{"accessToken", "token", "apiKey", "privateAppToken", "pat", "secret"} {
					if val, ok := credData[k].(string); ok && val != "" {
						return strings.TrimSpace(val), nil
					}
				}
			}
			return strings.TrimSpace(decrypted), nil
		}
	}

	return "", fmt.Errorf("token não encontrado na credencial do HubSpot")
}

// fetchPipelines fetches deal pipelines from HubSpot CRM
func fetchPipelines(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveHubspotTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := hubspotRequest(ctx, token, "GET", "/crm/v3/pipelines/deals", nil, nil)
	if err != nil {
		return nil, err
	}

	var pipeResp struct {
		Results []struct {
			ID           string `json:"id"`
			Label        string `json:"label"`
			DisplayOrder int    `json:"displayOrder"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBytes, &pipeResp); err != nil {
		return nil, fmt.Errorf("erro ao processar pipelines do HubSpot: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(pipeResp.Results))
	for _, p := range pipeResp.Results {
		options = append(options, node_definition.OptionValue{
			Name:        p.Label,
			Value:       p.ID,
			Description: fmt.Sprintf("Pipeline ID: %s", p.ID),
		})
	}

	return options, nil
}

// fetchDealStages fetches stages for deal pipelines
func fetchDealStages(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveHubspotTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	pipelineID := "default"
	if p, ok := params["pipeline"].(string); ok && strings.TrimSpace(p) != "" {
		pipelineID = strings.TrimSpace(p)
	}

	endpoint := fmt.Sprintf("/crm/v3/pipelines/deals/%s/stages", pipelineID)
	respBytes, _, err := hubspotRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var stageResp struct {
		Results []struct {
			ID           string `json:"id"`
			Label        string `json:"label"`
			DisplayOrder int    `json:"displayOrder"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBytes, &stageResp); err != nil {
		return nil, fmt.Errorf("erro ao processar etapas do funil HubSpot: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(stageResp.Results))
	for _, s := range stageResp.Results {
		options = append(options, node_definition.OptionValue{
			Name:        s.Label,
			Value:       s.ID,
			Description: fmt.Sprintf("Stage ID: %s", s.ID),
		})
	}

	return options, nil
}

// fetchOwners fetches sales owners / CRM users
func fetchOwners(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := resolveHubspotTokenFromCred(db, cred)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := hubspotRequest(ctx, token, "GET", "/crm/v3/owners", nil, nil)
	if err != nil {
		return nil, err
	}

	var ownerResp struct {
		Results []struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
		} `json:"results"`
	}
	if err := json.Unmarshal(respBytes, &ownerResp); err != nil {
		return nil, fmt.Errorf("erro ao processar responsáveis do HubSpot: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(ownerResp.Results))
	for _, o := range ownerResp.Results {
		fullName := strings.TrimSpace(fmt.Sprintf("%s %s", o.FirstName, o.LastName))
		if fullName == "" {
			fullName = o.Email
		}
		options = append(options, node_definition.OptionValue{
			Name:        fullName,
			Value:       o.ID,
			Description: o.Email,
		})
	}

	return options, nil
}
