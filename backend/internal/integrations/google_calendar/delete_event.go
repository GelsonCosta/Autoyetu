package google_calendar

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Delete Event
// -----------------------------------------------------------------------------

func GetDeleteEventDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_DELETE_EVENT",
		DisplayName:    "Google Calendar: Delete Event",
		Description:    "Exclui permanentemente um evento de um calendário.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_calendar",
		GroupID:        "event_actions",
		Tags:           []string{"google", "calendar", "event", "delete", "remove"},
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
				Description: "Identificador único do evento a eliminar.",
			},
			VariableNameProperty("deleteEvent"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Delete Event
// -----------------------------------------------------------------------------

func ExecuteDeleteEvent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	eventID, _ := template.Render(getString(params.Data, "eventId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteEvent")

	if calendarID == "" {
		calendarID = "primary"
	}
	if eventID == "" {
		return nil, fmt.Errorf("eventId é obrigatório")
	}

	_, _, err = calendarRequest(ctx, token, "DELETE", fmt.Sprintf("/calendars/%s/events/%s", url.PathEscape(calendarID), url.PathEscape(eventID)), nil, nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{"id": eventID, "deleted": true},
	}, nil
}
