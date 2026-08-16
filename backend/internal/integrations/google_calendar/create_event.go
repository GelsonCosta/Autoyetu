package google_calendar

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Create Event
// -----------------------------------------------------------------------------

func GetCreateEventDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_CREATE_EVENT",
		DisplayName:    "Google Calendar: Create Event",
		Description:    "Cria um novo evento em um calendário com título, datas, participantes e descrição.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_calendar",
		GroupID:        "event_actions",
		Tags:           []string{"google", "calendar", "event", "create", "meeting", "schedule"},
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
				DisplayName: "Title / Summary",
				Name:        "summary",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Reunião de Planeamento Semanal",
			},
			{
				DisplayName: "Start Time",
				Name:        "start",
				Type:        "string",
				Required:    true,
				Placeholder: "2026-08-20T10:00:00Z ou {{ $json.inicio }}",
				Description: "Horário de início (ISO 8601 ou AAAA-MM-DD para dia inteiro).",
			},
			{
				DisplayName: "End Time",
				Name:        "end",
				Type:        "string",
				Required:    true,
				Placeholder: "2026-08-20T11:00:00Z ou {{ $json.fim }}",
				Description: "Horário de término (ISO 8601 ou AAAA-MM-DD para dia inteiro).",
			},
			{
				DisplayName: "Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "Pauta da reunião...",
			},
			{
				DisplayName: "Location",
				Name:        "location",
				Type:        "string",
				Placeholder: "e.g. Sala 3 ou Google Meet",
			},
			{
				DisplayName: "Attendees (Emails)",
				Name:        "attendees",
				Type:        "string",
				Placeholder: "maria@empresa.com, joao@empresa.com",
				Description: "E-mails dos participantes separados por vírgula.",
			},
			VariableNameProperty("createEvent"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Create Event
// -----------------------------------------------------------------------------

func parseDateTimeOrDate(val string) map[string]string {
	res := make(map[string]string)
	if strings.Contains(val, "T") || strings.Contains(val, ":") {
		res["dateTime"] = val
	} else {
		res["date"] = val
	}
	return res
}

func parseAttendeesList(attStr string) []map[string]string {
	if attStr == "" {
		return nil
	}
	parts := strings.Split(attStr, ",")
	list := make([]map[string]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			list = append(list, map[string]string{"email": trimmed})
		}
	}
	return list
}

func ExecuteCreateEvent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	summary, _ := template.Render(getString(params.Data, "summary", "Novo Evento"), params.Context)
	startStr, _ := template.Render(getString(params.Data, "start", ""), params.Context)
	endStr, _ := template.Render(getString(params.Data, "end", ""), params.Context)
	description, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	location, _ := template.Render(getString(params.Data, "location", ""), params.Context)
	attendeesStr, _ := template.Render(getString(params.Data, "attendees", ""), params.Context)
	varName := getString(params.Data, "variableName", "createEvent")

	if calendarID == "" {
		calendarID = "primary"
	}
	if startStr == "" {
		startStr = time.Now().Format(time.RFC3339)
	}
	if endStr == "" {
		endStr = time.Now().Add(1 * time.Hour).Format(time.RFC3339)
	}

	body := map[string]any{
		"summary":     summary,
		"start":       parseDateTimeOrDate(startStr),
		"end":         parseDateTimeOrDate(endStr),
		"description": description,
		"location":    location,
	}

	if atts := parseAttendeesList(attendeesStr); len(atts) > 0 {
		body["attendees"] = atts
	}

	respBytes, _, err := calendarRequest(ctx, token, "POST", fmt.Sprintf("/calendars/%s/events", url.PathEscape(calendarID)), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
