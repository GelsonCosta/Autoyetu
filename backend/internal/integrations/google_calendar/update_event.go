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
// Descriptor for Update Event
// -----------------------------------------------------------------------------

func GetUpdateEventDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_UPDATE_EVENT",
		DisplayName:    "Google Calendar: Update Event",
		Description:    "Atualiza as propriedades e informações de um evento existente.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_calendar",
		GroupID:        "event_actions",
		Tags:           []string{"google", "calendar", "event", "update", "modify", "edit"},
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
			{
				DisplayName: "New Title / Summary",
				Name:        "summary",
				Type:        "string",
				Placeholder: "Novo título do evento",
			},
			{
				DisplayName: "New Start Time",
				Name:        "start",
				Type:        "string",
				Placeholder: "2026-08-20T14:00:00Z",
			},
			{
				DisplayName: "New End Time",
				Name:        "end",
				Type:        "string",
				Placeholder: "2026-08-20T15:00:00Z",
			},
			{
				DisplayName: "New Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
			},
			{
				DisplayName: "New Location",
				Name:        "location",
				Type:        "string",
			},
			{
				DisplayName: "Attendees (Emails)",
				Name:        "attendees",
				Type:        "string",
				Placeholder: "maria@empresa.com, joao@empresa.com",
			},
			VariableNameProperty("updateEvent"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Update Event
// -----------------------------------------------------------------------------

func ExecuteUpdateEvent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	eventID, _ := template.Render(getString(params.Data, "eventId", ""), params.Context)
	summary, _ := template.Render(getString(params.Data, "summary", ""), params.Context)
	startStr, _ := template.Render(getString(params.Data, "start", ""), params.Context)
	endStr, _ := template.Render(getString(params.Data, "end", ""), params.Context)
	description, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	location, _ := template.Render(getString(params.Data, "location", ""), params.Context)
	attendeesStr, _ := template.Render(getString(params.Data, "attendees", ""), params.Context)
	varName := getString(params.Data, "variableName", "updateEvent")

	if calendarID == "" {
		calendarID = "primary"
	}
	if eventID == "" {
		return nil, fmt.Errorf("eventId é obrigatório")
	}

	body := make(map[string]any)
	if summary != "" {
		body["summary"] = summary
	}
	if startStr != "" {
		body["start"] = parseDateTimeOrDate(startStr)
	}
	if endStr != "" {
		body["end"] = parseDateTimeOrDate(endStr)
	}
	if description != "" {
		body["description"] = description
	}
	if location != "" {
		body["location"] = location
	}
	if attendeesStr != "" {
		body["attendees"] = parseAttendeesList(attendeesStr)
	}

	respBytes, _, err := calendarRequest(ctx, token, "PATCH", fmt.Sprintf("/calendars/%s/events/%s", url.PathEscape(calendarID), url.PathEscape(eventID)), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
