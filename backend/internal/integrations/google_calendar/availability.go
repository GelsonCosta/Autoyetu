package google_calendar

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Get Availability
// -----------------------------------------------------------------------------

func GetGetAvailabilityDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_CALENDAR_GET_AVAILABILITY",
		DisplayName:    "Google Calendar: Get Availability",
		Description:    "Consulta a disponibilidade (horários ocupados e livres) de um calendário em um intervalo de tempo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_calendar",
		GroupID:        "calendar_actions",
		Tags:           []string{"google", "calendar", "availability", "freebusy", "slots"},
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
				Description: "Selecione o calendário para consulta de disponibilidade.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_calendar_calendars",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Time Min (Início)",
				Name:        "timeMin",
				Type:        "string",
				Required:    true,
				Placeholder: "2026-08-20T08:00:00Z ou {{ $json.dataInicio }}",
				Description: "Data/hora inicial em formato ISO 8601 (ex: 2026-08-20T08:00:00Z).",
			},
			{
				DisplayName: "Time Max (Término)",
				Name:        "timeMax",
				Type:        "string",
				Required:    true,
				Placeholder: "2026-08-20T18:00:00Z ou {{ $json.dataFim }}",
				Description: "Data/hora final em formato ISO 8601 (ex: 2026-08-20T18:00:00Z).",
			},
			{
				DisplayName: "Timezone",
				Name:        "timezone",
				Type:        "string",
				Default:     "UTC",
				Placeholder: "e.g. UTC, America/Sao_Paulo, Africa/Luanda",
				Description: "Fuso horário de referência para a consulta.",
			},
			VariableNameProperty("getAvailability"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Get Availability
// -----------------------------------------------------------------------------

func ExecuteGetAvailability(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	calendarID, _ := template.Render(getString(params.Data, "calendarId", "primary"), params.Context)
	timeMin, _ := template.Render(getString(params.Data, "timeMin", ""), params.Context)
	timeMax, _ := template.Render(getString(params.Data, "timeMax", ""), params.Context)
	timezone, _ := template.Render(getString(params.Data, "timezone", "UTC"), params.Context)
	varName := getString(params.Data, "variableName", "getAvailability")

	if calendarID == "" {
		calendarID = "primary"
	}
	if timeMin == "" {
		timeMin = time.Now().Format(time.RFC3339)
	}
	if timeMax == "" {
		timeMax = time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	}

	body := map[string]any{
		"timeMin":  timeMin,
		"timeMax":  timeMax,
		"timeZone": timezone,
		"items": []map[string]string{
			{"id": calendarID},
		},
	}

	respBytes, _, err := calendarRequest(ctx, token, "POST", "/freeBusy", nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
