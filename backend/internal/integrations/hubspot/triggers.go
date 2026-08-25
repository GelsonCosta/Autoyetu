package hubspot

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// === 1. TRIGGER: ON CONTACT CREATED ===

func GetOnContactCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_TRIGGER_ON_CONTACT_CREATED",
		DisplayName:    "HubSpot - Novo Contato",
		Description:    "Dispara quando um novo lead ou contato é cadastrado no HubSpot CRM.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "hubspot_trigger",
		GroupID:        "hubspot_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo para verificação de novos contatos no HubSpot.",
			},
			VariableNameProperty("hubspotNewContact"),
		},
	}
}

func ExecuteOnContactCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"limit": 10,
		"sorts": []map[string]any{
			{
				"propertyName": "createdate",
				"direction":    "DESCENDING",
			},
		},
		"properties": []string{
			"firstname", "lastname", "email", "phone", "company", "createdate", "lifecyclestage",
		},
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		bodyMap["filterGroups"] = []map[string]any{
			{
				"filters": []map[string]any{
					{
						"propertyName": "createdate",
						"operator":     "GT",
						"value":        lastChecked,
					},
				},
			},
		}
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/contacts/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Results []map[string]any `json:"results"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, err
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotNewContact"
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
			"contact":     firstItem,
			"results":     parsedResp.Results,
			"total_found": len(parsedResp.Results),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 2. TRIGGER: ON CONTACT UPDATED ===

func GetOnContactUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_TRIGGER_ON_CONTACT_UPDATED",
		DisplayName:    "HubSpot - Contato Atualizado",
		Description:    "Dispara quando dados ou propriedades de um contato existente são modificados.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "hubspot_trigger",
		GroupID:        "hubspot_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("hubspotUpdatedContact"),
		},
	}
}

func ExecuteOnContactUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"limit": 10,
		"sorts": []map[string]any{
			{
				"propertyName": "lastmodifieddate",
				"direction":    "DESCENDING",
			},
		},
		"properties": []string{
			"firstname", "lastname", "email", "phone", "company", "lastmodifieddate",
		},
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		bodyMap["filterGroups"] = []map[string]any{
			{
				"filters": []map[string]any{
					{
						"propertyName": "lastmodifieddate",
						"operator":     "GT",
						"value":        lastChecked,
					},
				},
			},
		}
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/contacts/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Results []map[string]any `json:"results"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, err
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotUpdatedContact"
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
			"contact":     firstItem,
			"results":     parsedResp.Results,
			"total_found": len(parsedResp.Results),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 3. TRIGGER: ON DEAL CREATED ===

func GetOnDealCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_TRIGGER_ON_DEAL_CREATED",
		DisplayName:    "HubSpot - Novo Negócio (Deal)",
		Description:    "Dispara quando uma nova oportunidade de venda (Deal) é criada no CRM.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "hubspot_trigger",
		GroupID:        "hubspot_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("hubspotNewDeal"),
		},
	}
}

func ExecuteOnDealCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"limit": 10,
		"sorts": []map[string]any{
			{
				"propertyName": "createdate",
				"direction":    "DESCENDING",
			},
		},
		"properties": []string{
			"dealname", "amount", "pipeline", "dealstage", "closedate", "createdate",
		},
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		bodyMap["filterGroups"] = []map[string]any{
			{
				"filters": []map[string]any{
					{
						"propertyName": "createdate",
						"operator":     "GT",
						"value":        lastChecked,
					},
				},
			},
		}
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/deals/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Results []map[string]any `json:"results"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, err
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotNewDeal"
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
			"deal":        firstItem,
			"results":     parsedResp.Results,
			"total_found": len(parsedResp.Results),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 4. TRIGGER: ON DEAL STAGE CHANGED ===

func GetOnDealStageChangedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_TRIGGER_ON_DEAL_STAGE_CHANGED",
		DisplayName:    "HubSpot - Fase de Negócio Alterada",
		Description:    "Dispara quando um deal avança ou muda de estágio no funil de vendas.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "hubspot_trigger",
		GroupID:        "hubspot_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("hubspotDealStageChanged"),
		},
	}
}

func ExecuteOnDealStageChanged(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"limit": 10,
		"sorts": []map[string]any{
			{
				"propertyName": "hs_lastmodifieddate",
				"direction":    "DESCENDING",
			},
		},
		"properties": []string{
			"dealname", "amount", "pipeline", "dealstage", "hs_lastmodifieddate",
		},
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		bodyMap["filterGroups"] = []map[string]any{
			{
				"filters": []map[string]any{
					{
						"propertyName": "hs_lastmodifieddate",
						"operator":     "GT",
						"value":        lastChecked,
					},
				},
			},
		}
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/deals/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Results []map[string]any `json:"results"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, err
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotDealStageChanged"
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
			"deal":        firstItem,
			"results":     parsedResp.Results,
			"total_found": len(parsedResp.Results),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
