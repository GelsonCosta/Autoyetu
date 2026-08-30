package resend

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Resend in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("resend_domains", fetchDomains)
}

func getResendTokenFromFetcher(db *gorm.DB, cred *model.Credential, params map[string]any) (string, error) {
	execParams := orchestrator.ExecutorParams{
		DB:      db,
		Data:    params,
		Context: make(map[string]any),
	}
	if cred != nil {
		execParams.Data["credentialId"] = cred.ID
	}
	return getResendToken(execParams)
}

// fetchDomains fetches verified domains from Resend
func fetchDomains(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := getResendTokenFromFetcher(db, cred, params)
	if err != nil {
		return nil, err
	}

	respBytes, _, err := resendRequest(ctx, token, "GET", "/domains", nil, nil)
	if err != nil {
		return nil, err
	}

	var domainResp struct {
		Data []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &domainResp); err != nil {
		return nil, fmt.Errorf("erro ao processar domínios do Resend: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(domainResp.Data))
	for _, d := range domainResp.Data {
		options = append(options, node_definition.OptionValue{
			Name:        fmt.Sprintf("%s (%s)", d.Name, strings.ToUpper(d.Status)),
			Value:       d.Name,
			Description: fmt.Sprintf("Domain ID: %s", d.ID),
		})
	}

	return options, nil
}
