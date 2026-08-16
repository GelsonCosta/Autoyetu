package google_calendar

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Reading Events
// -----------------------------------------------------------------------------

func GetGetEventDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_GET_EVENT",
		DisplayName:    "Google Calendar: Get Event",
		Description:    "Obtém todos os dados e metadados de um evento específico.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_calendar",
		GroupID:        "event_actions",
		Tags:           []string{"google", "calendar", "event", "get", "details"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Calendar",
				Name:        "calendarId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_calendar_calendars",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Event ID",
				Name:        "eventId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 7abc1234def ou {{ $json.id }}",
			},
			VariableNameProperty("getEvent"),
		},
	}
}

func GetGetManyEventsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_GET_MANY_EVENTS",
		DisplayName:    "Google Calendar: Get Many Events",
		Description:    "Lista múltiplos eventos de um calendário com filtros por intervalo de datas e termos de busca.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_calendar",
		GroupID:        "event_actions",
		Tags:           []string{"google", "calendar", "events", "list", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Calendar",
				Name:        "calendarId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_calendar_calendars",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Time Min (A partir de)",
				Name:        "timeMin",
				Type:        "string",
				Placeholder: "2026-08-01T00:00:00Z ou {{ $json.inicio }}",
				Description: "Limite inferior de data/hora (ISO 8601).",
			},
			{
				DisplayName: "Time Max (Até)",
				Name:        "timeMax",
				Type:        "string",
				Placeholder: "2026-08-31T23:59:59Z ou {{ $json.fim }}",
				Description: "Limite superior de data/hora (ISO 8601).",
			},
			{
				DisplayName: "Query / Search Term",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. Alinhamento ou Cliente X",
				Description: "Filtra eventos que contenham o termo no título ou descrição.",
			},
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Número máximo de eventos a retornar.",
			},
			VariableNameProperty("getManyEvents"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Reading Events
// -----------------------------------------------------------------------------

func ExecuteGetEvent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	eventID, _ := template.Render(getString(params.Data, "eventId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getEvent")

	if calendarID == "" {
		calendarID = "primary"
	}
	if eventID == "" {
		return nil, fmt.Errorf("eventId é obrigatório")
	}

	respBytes, _, err := calendarRequest(ctx, token, "GET", fmt.Sprintf("/calendars/%s/events/%s", url.PathEscape(calendarID), url.PathEscape(eventID)), nil, nil)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteGetManyEvents(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	timeMin, _ := template.Render(getString(params.Data, "timeMin", ""), params.Context)
	timeMax, _ := template.Render(getString(params.Data, "timeMax", ""), params.Context)
	searchQuery, _ := template.Render(getString(params.Data, "query", ""), params.Context)
	limit := int(getFloat(params.Data, "limit", 50))
	varName := getString(params.Data, "variableName", "getManyEvents")

	if calendarID == "" {
		calendarID = "primary"
	}

	queryParams := url.Values{}
	queryParams.Set("singleEvents", "true")
	queryParams.Set("orderBy", "startTime")
	if timeMin != "" {
		queryParams.Set("timeMin", timeMin)
	}
	if timeMax != "" {
		queryParams.Set("timeMax", timeMax)
	}
	if searchQuery != "" {
		queryParams.Set("q", searchQuery)
	}
	if limit > 0 {
		queryParams.Set("maxResults", fmt.Sprintf("%d", limit))
	}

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
