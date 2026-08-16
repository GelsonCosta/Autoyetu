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
// Descriptors for Event Lifecycle Triggers (Created, Updated, Cancelled)
// -----------------------------------------------------------------------------

func GetOnEventCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_ON_EVENT_CREATED",
		DisplayName:    "Google Calendar: On Event Created",
		Description:    "Dispara quando um novo evento é criado em um calendário.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_calendar",
		GroupID:        "calendar_triggers",
		Tags:           []string{"google", "calendar", "event", "created", "new", "trigger"},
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
			VariableNameProperty("eventCreatedTrigger"),
		},
	}
}

func GetOnEventUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_ON_EVENT_UPDATED",
		DisplayName:    "Google Calendar: On Event Updated",
		Description:    "Dispara quando qualquer detalhe de um evento é modificado (horário, título, participantes).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_calendar",
		GroupID:        "calendar_triggers",
		Tags:           []string{"google", "calendar", "event", "updated", "modified", "trigger"},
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
			VariableNameProperty("eventUpdatedTrigger"),
		},
	}
}

func GetOnEventCancelledDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_ON_EVENT_CANCELLED",
		DisplayName:    "Google Calendar: On Event Cancelled",
		Description:    "Dispara quando um evento é cancelado ou excluído em um calendário.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_calendar",
		GroupID:        "calendar_triggers",
		Tags:           []string{"google", "calendar", "event", "cancelled", "deleted", "trigger"},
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
			VariableNameProperty("eventCancelledTrigger"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Event Lifecycle Triggers
// -----------------------------------------------------------------------------

func ExecuteOnEventCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	varName := getString(params.Data, "variableName", "eventCreatedTrigger")

	if calendarID == "" {
		calendarID = "primary"
	}

	queryParams := url.Values{}
	queryParams.Set("showDeleted", "false")
	queryParams.Set("singleEvents", "true")
	queryParams.Set("orderBy", "updated")
	queryParams.Set("maxResults", "20")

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

func ExecuteOnEventUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	varName := getString(params.Data, "variableName", "eventUpdatedTrigger")

	if calendarID == "" {
		calendarID = "primary"
	}

	queryParams := url.Values{}
	queryParams.Set("showDeleted", "false")
	queryParams.Set("singleEvents", "true")
	queryParams.Set("orderBy", "updated")
	queryParams.Set("maxResults", "20")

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

func ExecuteOnEventCancelled(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	varName := getString(params.Data, "variableName", "eventCancelledTrigger")

	if calendarID == "" {
		calendarID = "primary"
	}

	queryParams := url.Values{}
	queryParams.Set("showDeleted", "true")
	queryParams.Set("maxResults", "50")
	queryParams.Set("updatedMin", time.Now().Add(-24*time.Hour).Format(time.RFC3339))

	respBytes, _, err := calendarRequest(ctx, token, "GET", fmt.Sprintf("/calendars/%s/events", url.PathEscape(calendarID)), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var calResp struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal(respBytes, &calResp)

	cancelledItems := make([]map[string]any, 0)
	for _, item := range calResp.Items {
		if status, _ := item["status"].(string); status == "cancelled" {
			cancelledItems = append(cancelledItems, item)
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": cancelledItems,
			"count": len(cancelledItems),
		},
	}, nil
}
