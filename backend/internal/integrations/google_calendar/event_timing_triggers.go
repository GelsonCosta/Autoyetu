package google_calendar

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Event Timing Triggers (Started, Ended)
// -----------------------------------------------------------------------------

func GetOnEventStartedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_ON_EVENT_STARTED",
		DisplayName:    "Google Calendar: On Event Started",
		Description:    "Dispara no momento em que um evento programado tem início.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_calendar",
		GroupID:        "calendar_triggers",
		Tags:           []string{"google", "calendar", "event", "started", "begin", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Calendar",
				Name:        "calendarId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o calendário a monitorar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_calendar_calendars",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
				Description: "Frequência de checagem em segundos.",
			},
			VariableNameProperty("eventStartedTrigger"),
		},
	}
}

func GetOnEventEndedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_ON_EVENT_ENDED",
		DisplayName:    "Google Calendar: On Event Ended",
		Description:    "Dispara assim que um evento chega ao seu horário de término.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_calendar",
		GroupID:        "calendar_triggers",
		Tags:           []string{"google", "calendar", "event", "ended", "finished", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Calendar",
				Name:        "calendarId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o calendário a monitorar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_calendar_calendars",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
				Description: "Frequência de checagem em segundos.",
			},
			VariableNameProperty("eventEndedTrigger"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Event Timing Triggers
// -----------------------------------------------------------------------------

func ExecuteOnEventStarted(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	varName := getString(params.Data, "variableName", "eventStartedTrigger")

	if calendarID == "" {
		calendarID = "primary"
	}

	now := time.Now()
	queryParams := url.Values{}
	queryParams.Set("showDeleted", "false")
	queryParams.Set("singleEvents", "true")
	queryParams.Set("orderBy", "startTime")
	queryParams.Set("timeMin", now.Add(-5*time.Minute).Format(time.RFC3339))
	queryParams.Set("timeMax", now.Add(10*time.Minute).Format(time.RFC3339))

	respBytes, _, err := calendarRequest(ctx, token, "GET", fmt.Sprintf("/calendars/%s/events", url.PathEscape(calendarID)), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var calResp struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal(respBytes, &calResp)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": calResp.Items,
			"count": len(calResp.Items),
		},
	}, nil
}

func ExecuteOnEventEnded(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	varName := getString(params.Data, "variableName", "eventEndedTrigger")

	if calendarID == "" {
		calendarID = "primary"
	}

	now := time.Now()
	queryParams := url.Values{}
	queryParams.Set("showDeleted", "false")
	queryParams.Set("singleEvents", "true")
	queryParams.Set("orderBy", "startTime")
	queryParams.Set("timeMax", now.Format(time.RFC3339))
	queryParams.Set("timeMin", now.Add(-1*time.Hour).Format(time.RFC3339))

	respBytes, _, err := calendarRequest(ctx, token, "GET", fmt.Sprintf("/calendars/%s/events", url.PathEscape(calendarID)), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var calResp struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal(respBytes, &calResp)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": calResp.Items,
			"count": len(calResp.Items),
		},
	}, nil
}
