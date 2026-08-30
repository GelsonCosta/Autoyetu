package airtable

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

// === 1. TRIGGER: ON RECORD CREATED ===

func GetOnRecordCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_TRIGGER_ON_RECORD_CREATED",
		DisplayName:    "Airtable - Novo Registro na Tabela",
		Description:    "Dispara quando uma nova linha/registro é inserido na tabela do Airtable.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "airtable_trigger",
		GroupID:        "airtable_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo entre verificações de novos registros.",
			},
			VariableNameProperty("airtableNewRecord"),
		},
	}
}

func ExecuteOnRecordCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	if baseID == "" || tableIDOrName == "" {
		return nil, fmt.Errorf("baseId e tableIdOrName são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("maxRecords", "10")
	queryParams.Set("sort[0][field]", "createdTime")
	queryParams.Set("sort[0][direction]", "desc")

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		queryParams.Set("filterByFormula", fmt.Sprintf("IS_AFTER(CREATED_TIME(), '%s')", lastChecked))
	}

	endpoint := fmt.Sprintf("/%s/%s", baseID, url.PathEscape(tableIDOrName))
	respBytes, statusCode, err := airtableRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Records []map[string]any `json:"records"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar registros do Airtable: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableNewRecord"
	}

	var firstRecord map[string]any
	if len(parsedResp.Records) > 0 {
		firstRecord = parsedResp.Records[0]
	} else {
		firstRecord = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"record":      firstRecord,
			"records":     parsedResp.Records,
			"total_found": len(parsedResp.Records),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 2. TRIGGER: ON RECORD UPDATED ===

func GetOnRecordUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_TRIGGER_ON_RECORD_UPDATED",
		DisplayName:    "Airtable - Registro Atualizado",
		Description:    "Dispara quando um registro existente é modificado no Airtable.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "airtable_trigger",
		GroupID:        "airtable_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Campo de Última Modificação",
				Name:        "lastModifiedField",
				Type:        "string",
				Placeholder: "ex: Last Modified ou Ultima Modificacao",
				Description: "Nome do campo do tipo 'Last Modified Time' na tabela.",
			},
			VariableNameProperty("airtableUpdatedRecord"),
		},
	}
}

func ExecuteOnRecordUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	if baseID == "" || tableIDOrName == "" {
		return nil, fmt.Errorf("baseId e tableIdOrName são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("maxRecords", "10")

	modFieldRaw, _ := params.Data["lastModifiedField"].(string)
	modField, _ := template.Render(modFieldRaw, params.Context)
	modField = strings.TrimSpace(modField)

	if modField != "" {
		queryParams.Set("sort[0][field]", modField)
		queryParams.Set("sort[0][direction]", "desc")

		if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
			queryParams.Set("filterByFormula", fmt.Sprintf("IS_AFTER({%s}, '%s')", modField, lastChecked))
		}
	}

	endpoint := fmt.Sprintf("/%s/%s", baseID, url.PathEscape(tableIDOrName))
	respBytes, statusCode, err := airtableRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Records []map[string]any `json:"records"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar alterações do Airtable: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableUpdatedRecord"
	}

	var firstRecord map[string]any
	if len(parsedResp.Records) > 0 {
		firstRecord = parsedResp.Records[0]
	} else {
		firstRecord = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"record":      firstRecord,
			"records":     parsedResp.Records,
			"total_found": len(parsedResp.Records),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
