package typeform

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Typeform in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("typeform_forms", fetchForms)
}

func getTypeformTokenFromFetcher(db *gorm.DB, cred *model.Credential, params map[string]any) (string, error) {
	execParams := orchestrator.ExecutorParams{
		DB:      db,
		Data:    params,
		Context: make(map[string]any),
	}
	if cred != nil {
		execParams.Data["credentialId"] = cred.ID
	}
	return getTypeformToken(execParams)
}

// fetchForms fetches forms from Typeform account
func fetchForms(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := getTypeformTokenFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := typeformRequest(ctx, token, "GET", "/forms", nil, nil)
	if err != nil {
		return nil, err
	}

	var formResp struct {
		Items []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"items"`
	}
	if err := json.Unmarshal(respBytes, &formResp); err != nil {
		return nil, fmt.Errorf("erro ao processar formulários do Typeform: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(formResp.Items))
	for _, f := range formResp.Items {
		options = append(options, node_definition.OptionValue{
			Name:        f.Title,
			Value:       f.ID,
			Description: fmt.Sprintf("Form ID: %s", f.ID),
		})
	}

	return options, nil
}
