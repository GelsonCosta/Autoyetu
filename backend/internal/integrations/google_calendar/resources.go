package google_calendar

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Google Calendar in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("google_calendar_calendars", fetchCalendars)
}

// fetchCalendars fetches the user's calendars from Google Calendar API
func fetchCalendars(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	queryParams := url.Values{}
	queryParams.Set("minAccessRole", "reader")

	respBytes, _, err := calendarRequest(ctx, token, "GET", "/users/me/calendarList", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var calResp struct {
		Items []struct {
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
			Primary     bool   `json:"primary"`
		} `json:"items"`
	}
	if err := json.Unmarshal(respBytes, &calResp); err != nil {
		return nil, fmt.Errorf("erro ao processar lista de calendários: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(calResp.Items))
	for _, item := range calResp.Items {
		name := item.Summary
		if item.Primary {
			name = fmt.Sprintf("%s (Principal)", item.Summary)
		}
		options = append(options, node_definition.OptionValue{
			Name:        name,
			Value:       item.ID,
			Description: item.Description,
		})
	}

	return options, nil
}
