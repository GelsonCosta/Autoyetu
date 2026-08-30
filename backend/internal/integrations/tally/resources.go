package tally

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Tally in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("tally_forms", fetchForms)
}

func getTallyTokenFromFetcher(db *gorm.DB, cred *model.Credential, params map[string]any) (string, error) {
	execParams := orchestrator.ExecutorParams{
		DB:      db,
		Data:    params,
		Context: make(map[string]any),
	}
	if cred != nil {
		execParams.Data["credentialId"] = cred.ID
	}
	return getTallyToken(execParams)
}

// fetchForms fetches forms from Tally account
func fetchForms(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := getTallyTokenFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := tallyRequest(ctx, token, "GET", "/forms", nil, nil)
	if err != nil {
		return nil, err
	}

	var formResp struct {
		Forms []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"forms"`
	}
	if err := json.Unmarshal(respBytes, &formResp); err != nil {
		return nil, fmt.Errorf("erro ao processar formulários do Tally: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(formResp.Forms))
	for _, f := range formResp.Forms {
		options = append(options, node_definition.OptionValue{
			Name:        f.Name,
			Value:       f.ID,
			Description: fmt.Sprintf("Form ID: %s", f.ID),
		})
	}

	return options, nil
}
