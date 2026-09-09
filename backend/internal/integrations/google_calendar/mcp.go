package google_calendar

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Calendar MCP
// -----------------------------------------------------------------------------

var CalendarMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_GOOGLE_CALENDAR",
	DisplayName:    "Google Calendar MCP",
	Description:    "Disponibiliza ao AI Agent um conjunto completo de ferramentas MCP para listar, criar, reagendar e gerir eventos na agenda do Google Calendar.",
	Icon:           calendarIconDefault,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_google_tools",
	Tags:           []string{"ai", "tool", "mcp", "calendar", "google", "events", "meetings"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "googleOAuth", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetCalendarMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "calendar_list_events",
			"description": "Lista compromissos e eventos agendados no Google Calendar dentro de um período de tempo ou por termo de busca.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"calendarId": map[string]any{
						"type":        "string",
						"description": "ID do calendário (opcional, padrão: 'primary').",
					},
					"timeMin": map[string]any{
						"type":        "string",
						"description": "Data/hora de início do período em formato ISO 8601 / RFC 3339 (ex: '2026-09-09T00:00:00Z').",
					},
					"timeMax": map[string]any{
						"type":        "string",
						"description": "Data/hora de término do período em formato ISO 8601 / RFC 3339 (ex: '2026-09-10T23:59:59Z').",
					},
					"query": map[string]any{
						"type":        "string",
						"description": "Termo de busca textual para filtrar eventos por título ou descrição.",
					},
					"maxResults": map[string]any{
						"type":        "integer",
						"description": "Número máximo de eventos a retornar (padrão: 15, máx: 50).",
					},
				},
			},
		},
		{
			"name":        "calendar_get_event",
			"description": "Obtém detalhes de um evento específico do Google Calendar pelo eventId.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"eventId": map[string]any{
						"type":        "string",
						"description": "O ID do evento no Google Calendar.",
					},
					"calendarId": map[string]any{
						"type":        "string",
						"description": "ID do calendário (opcional, padrão: 'primary').",
					},
				},
				"required": []string{"eventId"},
			},
		},
		{
			"name":        "calendar_create_event",
			"description": "Agenda um novo compromisso, reunião ou evento no Google Calendar.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"summary": map[string]any{
						"type":        "string",
						"description": "Título ou resumo do evento (ex: 'Reunião de Alinhamento com Cliente').",
					},
					"startTime": map[string]any{
						"type":        "string",
						"description": "Data/hora de início em formato ISO 8601 / RFC 3339 (ex: '2026-09-10T14:30:00Z').",
					},
					"endTime": map[string]any{
						"type":        "string",
						"description": "Data/hora de término em formato ISO 8601 / RFC 3339 (ex: '2026-09-10T15:30:00Z').",
					},
					"description": map[string]any{
						"type":        "string",
						"description": "Descrição ou pauta detalhada do evento.",
					},
					"location": map[string]any{
						"type":        "string",
						"description": "Localização física ou link de videoconferência do evento.",
					},
					"attendees": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "string",
						},
						"description": "Lista de e-mails dos convidados do evento.",
					},
					"calendarId": map[string]any{
						"type":        "string",
						"description": "ID do calendário (opcional, padrão: 'primary').",
					},
				},
				"required": []string{"summary", "startTime", "endTime"},
			},
		},
		{
			"name":        "calendar_update_event",
			"description": "Reagenda, altera horário, título ou detalhes de um evento existente no Google Calendar.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"eventId": map[string]any{
						"type":        "string",
						"description": "O ID do evento a ser atualizado.",
					},
					"summary": map[string]any{
						"type":        "string",
						"description": "Novo título do evento (opcional).",
					},
					"startTime": map[string]any{
						"type":        "string",
						"description": "Novo horário de início em ISO 8601 / RFC 3339 (opcional).",
					},
					"endTime": map[string]any{
						"type":        "string",
						"description": "Novo horário de término em ISO 8601 / RFC 3339 (opcional).",
					},
					"description": map[string]any{
						"type":        "string",
						"description": "Nova descrição do evento (opcional).",
					},
					"location": map[string]any{
						"type":        "string",
						"description": "Nova localização (opcional).",
					},
					"calendarId": map[string]any{
						"type":        "string",
						"description": "ID do calendário (opcional, padrão: 'primary').",
					},
				},
				"required": []string{"eventId"},
			},
		},
		{
			"name":        "calendar_delete_event",
			"description": "Cancela e remove um evento do Google Calendar.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"eventId": map[string]any{
						"type":        "string",
						"description": "O ID do evento a ser cancelado/excluído.",
					},
					"calendarId": map[string]any{
						"type":        "string",
						"description": "ID do calendário (opcional, padrão: 'primary').",
					},
				},
				"required": []string{"eventId"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteCalendarMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "google_calendar",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetCalendarMCPToolSpecs(),
		},
	}, nil
}

// -----------------------------------------------------------------------------
// MCP Tool Call Dispatcher (Executes calls made by the LLM)
// -----------------------------------------------------------------------------

func ExecuteMCPToolCall(
	ctx context.Context,
	toolName string,
	args map[string]any,
	nodeData map[string]any,
	params orchestrator.ExecutorParams,
) (any, error) {
	if params.Data == nil {
		params.Data = make(map[string]any)
	}
	for k, v := range nodeData {
		if _, exists := params.Data[k]; !exists {
			params.Data[k] = v
		}
	}

	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, fmt.Errorf("autenticação Google Calendar MCP falhou: %w", err)
	}

	calID, _ := args["calendarId"].(string)
	if strings.TrimSpace(calID) == "" {
		calID = "primary"
	}

	switch toolName {
	case "calendar_list_events":
		query := url.Values{}
		query.Set("singleEvents", "true")
		query.Set("orderBy", "startTime")

		maxResults := 15
		if mr, ok := args["maxResults"].(float64); ok && mr > 0 {
			maxResults = int(mr)
		} else if mr, ok := args["maxResults"].(int); ok && mr > 0 {
			maxResults = mr
		}
		if maxResults > 50 {
			maxResults = 50
		}
		query.Set("maxResults", fmt.Sprintf("%d", maxResults))

		if tMin, ok := args["timeMin"].(string); ok && tMin != "" {
			query.Set("timeMin", tMin)
		} else {
			// Default to start of current day in UTC
			now := time.Now().UTC()
			startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			query.Set("timeMin", startOfDay.Format(time.RFC3339))
		}

		if tMax, ok := args["timeMax"].(string); ok && tMax != "" {
			query.Set("timeMax", tMax)
		}
		if qStr, ok := args["query"].(string); ok && qStr != "" {
			query.Set("q", qStr)
		}

		path := fmt.Sprintf("/calendars/%s/events", url.PathEscape(calID))
		respBytes, _, err := calendarRequest(ctx, token, "GET", path, query, nil)
		if err != nil {
			return nil, err
		}

		var eventsResp struct {
			Summary string `json:"summary"`
			Items   []struct {
				ID          string `json:"id"`
				Status      string `json:"status"`
				Summary     string `json:"summary"`
				Description string `json:"description"`
				Location    string `json:"location"`
				Start       struct {
					DateTime string `json:"dateTime"`
					Date     string `json:"date"`
				} `json:"start"`
				End struct {
					DateTime string `json:"dateTime"`
					Date     string `json:"date"`
				} `json:"end"`
				HtmlLink string `json:"htmlLink"`
			} `json:"items"`
		}
		_ = json.Unmarshal(respBytes, &eventsResp)

		type EventSummary struct {
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Start       string `json:"start"`
			End         string `json:"end"`
			Description string `json:"description,omitempty"`
			Location    string `json:"location,omitempty"`
			HtmlLink    string `json:"htmlLink,omitempty"`
		}

		summaries := make([]EventSummary, len(eventsResp.Items))
		for i, item := range eventsResp.Items {
			st := item.Start.DateTime
			if st == "" {
				st = item.Start.Date
			}
			et := item.End.DateTime
			if et == "" {
				et = item.End.Date
			}
			summaries[i] = EventSummary{
				ID:          item.ID,
				Summary:     item.Summary,
				Start:       st,
				End:         et,
				Description: item.Description,
				Location:    item.Location,
				HtmlLink:    item.HtmlLink,
			}
		}

		return map[string]any{
			"calendar": eventsResp.Summary,
			"count":    len(summaries),
			"events":   summaries,
		}, nil

	case "calendar_get_event":
		eventID, _ := args["eventId"].(string)
		if strings.TrimSpace(eventID) == "" {
			return nil, fmt.Errorf("eventId é obrigatório")
		}

		path := fmt.Sprintf("/calendars/%s/events/%s", url.PathEscape(calID), url.PathEscape(eventID))
		respBytes, _, err := calendarRequest(ctx, token, "GET", path, nil, nil)
		if err != nil {
			return nil, err
		}

		var eventData map[string]any
		_ = json.Unmarshal(respBytes, &eventData)
		return eventData, nil

	case "calendar_create_event":
		summary, _ := args["summary"].(string)
		startTime, _ := args["startTime"].(string)
		endTime, _ := args["endTime"].(string)

		if summary == "" || startTime == "" || endTime == "" {
			return nil, fmt.Errorf("summary, startTime e endTime são obrigatórios")
		}

		eventBody := map[string]any{
			"summary": summary,
			"start": map[string]string{
				"dateTime": startTime,
			},
			"end": map[string]string{
				"dateTime": endTime,
			},
		}

		if desc, ok := args["description"].(string); ok && desc != "" {
			eventBody["description"] = desc
		}
		if loc, ok := args["location"].(string); ok && loc != "" {
			eventBody["location"] = loc
		}

		if attendeesRaw, ok := args["attendees"].([]any); ok && len(attendeesRaw) > 0 {
			attendeeList := make([]map[string]string, 0, len(attendeesRaw))
			for _, a := range attendeesRaw {
				if emailStr, ok := a.(string); ok && emailStr != "" {
					attendeeList = append(attendeeList, map[string]string{"email": emailStr})
				}
			}
			if len(attendeeList) > 0 {
				eventBody["attendees"] = attendeeList
			}
		}

		path := fmt.Sprintf("/calendars/%s/events", url.PathEscape(calID))
		respBytes, _, err := calendarRequest(ctx, token, "POST", path, nil, eventBody)
		if err != nil {
			return nil, err
		}

		var createdEvent map[string]any
		_ = json.Unmarshal(respBytes, &createdEvent)

		return map[string]any{
			"status":   "event_created",
			"id":       createdEvent["id"],
			"summary":  summary,
			"start":    startTime,
			"end":      endTime,
			"htmlLink": createdEvent["htmlLink"],
		}, nil

	case "calendar_update_event":
		eventID, _ := args["eventId"].(string)
		if strings.TrimSpace(eventID) == "" {
			return nil, fmt.Errorf("eventId é obrigatório")
		}

		patchBody := make(map[string]any)
		if sum, ok := args["summary"].(string); ok && sum != "" {
			patchBody["summary"] = sum
		}
		if st, ok := args["startTime"].(string); ok && st != "" {
			patchBody["start"] = map[string]string{"dateTime": st}
		}
		if et, ok := args["endTime"].(string); ok && et != "" {
			patchBody["end"] = map[string]string{"dateTime": et}
		}
		if desc, ok := args["description"].(string); ok {
			patchBody["description"] = desc
		}
		if loc, ok := args["location"].(string); ok {
			patchBody["location"] = loc
		}

		path := fmt.Sprintf("/calendars/%s/events/%s", url.PathEscape(calID), url.PathEscape(eventID))
		respBytes, _, err := calendarRequest(ctx, token, "PATCH", path, nil, patchBody)
		if err != nil {
			return nil, err
		}

		var updatedEvent map[string]any
		_ = json.Unmarshal(respBytes, &updatedEvent)

		return map[string]any{
			"status":   "event_updated",
			"id":       eventID,
			"htmlLink": updatedEvent["htmlLink"],
		}, nil

	case "calendar_delete_event":
		eventID, _ := args["eventId"].(string)
		if strings.TrimSpace(eventID) == "" {
			return nil, fmt.Errorf("eventId é obrigatório")
		}

		path := fmt.Sprintf("/calendars/%s/events/%s", url.PathEscape(calID), url.PathEscape(eventID))
		_, statusCode, err := calendarRequest(ctx, token, "DELETE", path, nil, nil)
		if err != nil && statusCode != 204 {
			return nil, err
		}

		return map[string]any{
			"status":  "event_deleted",
			"eventId": eventID,
		}, nil

	default:
		return nil, fmt.Errorf("ferramenta Google Calendar MCP desconhecida: '%s'", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("google_calendar", ExecuteMCPToolCall)
}
