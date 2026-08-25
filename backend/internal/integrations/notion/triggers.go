package notion

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. TRIGGER: ON DATABASE ITEM CREATED ===

func GetOnDatabaseItemCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_TRIGGER_ON_DATABASE_ITEM_CREATED",
		DisplayName:    "Notion - Novo Registro no Banco",
		Description:    "Dispara quando uma nova linha/página é criada no banco de dados do Notion.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "notion_trigger",
		GroupID:        "notion_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Database ID",
				Name:        "databaseId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione o banco de dados a monitorar",
				Description: "O banco de dados que será escutado para novas entradas.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_databases",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo para verificação de novas páginas no Notion.",
			},
			VariableNameProperty("notionNewItem"),
		},
	}
}

func ExecuteOnDatabaseItemCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	databaseIDRaw, _ := params.Data["databaseId"].(string)
	databaseID, _ := template.Render(databaseIDRaw, params.Context)
	databaseID = strings.TrimSpace(databaseID)
	if databaseID == "" {
		return nil, fmt.Errorf("databaseId é obrigatório")
	}

	bodyMap := map[string]any{
		"page_size": 10,
		"sorts": []map[string]any{
			{
				"timestamp": "created_time",
				"direction": "descending",
			},
		},
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		bodyMap["filter"] = map[string]any{
			"timestamp": "created_time",
			"created_time": map[string]any{
				"after": lastChecked,
			},
		}
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "POST", fmt.Sprintf("/databases/%s/query", databaseID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Results []map[string]any `json:"results"`
		HasMore bool             `json:"has_more"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta do trigger Notion: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionNewItem"
	}

	var firstItem map[string]any
	if len(parsedResp.Results) > 0 {
		firstItem = parsedResp.Results[0]
	} else {
		firstItem = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"data":        firstItem,
			"items":       parsedResp.Results,
			"total_found": len(parsedResp.Results),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 2. TRIGGER: ON DATABASE ITEM UPDATED ===

func GetOnDatabaseItemUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_TRIGGER_ON_DATABASE_ITEM_UPDATED",
		DisplayName:    "Notion - Registro Atualizado",
		Description:    "Dispara quando propriedades de um registro/página são alteradas no banco de dados.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "notion_trigger",
		GroupID:        "notion_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Database ID",
				Name:        "databaseId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione o banco de dados a monitorar",
				Description: "O banco de dados a ser monitorado por alterações.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_databases",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("notionUpdatedItem"),
		},
	}
}

func ExecuteOnDatabaseItemUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	databaseIDRaw, _ := params.Data["databaseId"].(string)
	databaseID, _ := template.Render(databaseIDRaw, params.Context)
	databaseID = strings.TrimSpace(databaseID)
	if databaseID == "" {
		return nil, fmt.Errorf("databaseId é obrigatório")
	}

	bodyMap := map[string]any{
		"page_size": 10,
		"sorts": []map[string]any{
			{
				"timestamp": "last_edited_time",
				"direction": "descending",
			},
		},
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		bodyMap["filter"] = map[string]any{
			"timestamp": "last_edited_time",
			"last_edited_time": map[string]any{
				"after": lastChecked,
			},
		}
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "POST", fmt.Sprintf("/databases/%s/query", databaseID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Results []map[string]any `json:"results"`
		HasMore bool             `json:"has_more"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta de alteração Notion: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionUpdatedItem"
	}

	var firstItem map[string]any
	if len(parsedResp.Results) > 0 {
		firstItem = parsedResp.Results[0]
	} else {
		firstItem = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"data":        firstItem,
			"items":       parsedResp.Results,
			"total_found": len(parsedResp.Results),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
