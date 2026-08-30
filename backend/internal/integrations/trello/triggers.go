package trello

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

// === 1. TRIGGER: ON CARD CREATED ===

func GetOnCardCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_TRIGGER_ON_CARD_CREATED",
		DisplayName:    "Trello - Novo Cartão na Lista",
		Description:    "Dispara quando um novo cartão é adicionado a uma lista do Trello.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "trello_trigger",
		GroupID:        "trello_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BoardProperty,
			ListProperty,
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo para checar novos cartões.",
			},
			VariableNameProperty("trelloNewCard"),
		},
	}
}

func ExecuteOnCardCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	listIDRaw, _ := params.Data["listId"].(string)
	listID, _ := template.Render(listIDRaw, params.Context)
	listID = strings.TrimSpace(listID)
	if listID == "" {
		return nil, fmt.Errorf("listId é obrigatório")
	}

	queryParams := url.Values{}
	queryParams.Set("limit", "10")

	endpoint := fmt.Sprintf("/lists/%s/cards", listID)
	respBytes, statusCode, err := trelloRequest(ctx, auth, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var cards []map[string]any
	if err := json.Unmarshal(respBytes, &cards); err != nil {
		return nil, fmt.Errorf("falha ao interpretar cartões do Trello: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloNewCard"
	}

	var firstCard map[string]any
	if len(cards) > 0 {
		firstCard = cards[0]
	} else {
		firstCard = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"card":        firstCard,
			"cards":       cards,
			"total_found": len(cards),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 2. TRIGGER: ON CARD MOVED ===

func GetOnCardMovedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TRELLO_TRIGGER_ON_CARD_MOVED",
		DisplayName:    "Trello - Cartão Movido para Lista",
		Description:    "Dispara quando um cartão é transferido para a lista especificada.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "trello_trigger",
		GroupID:        "trello_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BoardProperty,
			ListProperty,
			VariableNameProperty("trelloCardMoved"),
		},
	}
}

func ExecuteOnCardMoved(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveTrelloAuth(params)
	if err != nil {
		return nil, err
	}

	boardIDRaw, _ := params.Data["boardId"].(string)
	boardID, _ := template.Render(boardIDRaw, params.Context)
	boardID = strings.TrimSpace(boardID)

	listIDRaw, _ := params.Data["listId"].(string)
	listID, _ := template.Render(listIDRaw, params.Context)
	listID = strings.TrimSpace(listID)

	if boardID == "" || listID == "" {
		return nil, fmt.Errorf("boardId e listId são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("filter", "updateCard:idList")
	queryParams.Set("limit", "10")

	endpoint := fmt.Sprintf("/boards/%s/actions", boardID)
	respBytes, statusCode, err := trelloRequest(ctx, auth, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var actions []struct {
		ID   string         `json:"id"`
		Data map[string]any `json:"data"`
		Date string         `json:"date"`
	}
	if err := json.Unmarshal(respBytes, &actions); err != nil {
		return nil, fmt.Errorf("falha ao interpretar ações do Trello: %w", err)
	}

	var filteredActions []any
	for _, a := range actions {
		if listDest, ok := a.Data["listAfter"].(map[string]any); ok {
			if idAfter, ok := listDest["id"].(string); ok && idAfter == listID {
				filteredActions = append(filteredActions, a)
			}
		}
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "trelloCardMoved"
	}

	var firstItem any
	if len(filteredActions) > 0 {
		firstItem = filteredActions[0]
	} else {
		firstItem = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"action":      firstItem,
			"actions":     filteredActions,
			"total_found": len(filteredActions),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
