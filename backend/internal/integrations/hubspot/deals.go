package hubspot

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. HUBSPOT CREATE DEAL ===

func GetCreateDealDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_CREATE_DEAL",
		DisplayName:    "HubSpot - Criar Negócio (Deal)",
		Description:    "Cria uma nova oportunidade comercial no pipeline do HubSpot CRM.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_deals",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Nome do Negócio (Deal Name)",
				Name:        "dealname",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Contrato Anual TI ou {{ $json.deal_title }}",
				Description: "Nome descritivo da oportunidade de venda.",
			},
			{
				DisplayName: "Pipeline",
				Name:        "pipeline",
				Type:        "resourceLocator",
				Required:    false,
				Default:     "default",
				Description: "O funil de vendas onde o deal será criado.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "hubspot_pipelines",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Fase do Funil (Deal Stage)",
				Name:        "dealstage",
				Type:        "resourceLocator",
				Required:    false,
				Placeholder: "appointmentscheduled ou presentationscheduled",
				Description: "Etapa atual do pipeline.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "hubspot_deal_stages",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Valor do Negócio (Amount)",
				Name:        "amount",
				Type:        "number",
				Required:    false,
				Placeholder: "50000 ou {{ $json.value }}",
				Description: "Valor financeiro estimado da oportunidade.",
			},
			{
				DisplayName: "Data de Fechamento Prevista (YYYY-MM-DD)",
				Name:        "closedate",
				Type:        "string",
				Required:    false,
				Placeholder: "2026-12-31 ou {{ $json.closing_date }}",
				Description: "Data estimada para fechamento do contrato.",
			},
			{
				DisplayName: "Propriedades Customizadas (JSON)",
				Name:        "customProperties",
				Type:        "json",
				Required:    false,
				Placeholder: `{"description": "Proposta enviada"}`,
				Description: "Propriedades extras do deal.",
			},
			VariableNameProperty("hubspotCreateDeal"),
		},
	}
}

func ExecuteCreateDeal(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	dealnameRaw, _ := params.Data["dealname"].(string)
	dealname, _ := template.Render(dealnameRaw, params.Context)
	dealname = strings.TrimSpace(dealname)
	if dealname == "" {
		return nil, fmt.Errorf("dealname é obrigatório")
	}

	props := map[string]any{
		"dealname": dealname,
	}

	if plRaw, ok := params.Data["pipeline"].(string); ok && plRaw != "" {
		pl, _ := template.Render(plRaw, params.Context)
		if pl != "" {
			props["pipeline"] = pl
		}
	}
	if dsRaw, ok := params.Data["dealstage"].(string); ok && dsRaw != "" {
		ds, _ := template.Render(dsRaw, params.Context)
		if ds != "" {
			props["dealstage"] = ds
		}
	}
	if amtRaw, ok := params.Data["amount"].(float64); ok && amtRaw > 0 {
		props["amount"] = fmt.Sprintf("%.2f", amtRaw)
	}
	if cdRaw, ok := params.Data["closedate"].(string); ok && cdRaw != "" {
		cd, _ := template.Render(cdRaw, params.Context)
		if cd != "" {
			props["closedate"] = cd
		}
	}

	if customRaw, ok := params.Data["customProperties"]; ok && customRaw != nil {
		switch c := customRaw.(type) {
		case string:
			if strings.TrimSpace(c) != "" {
				renderedJSON, _ := template.Render(c, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					for k, v := range parsed {
						props[k] = v
					}
				}
			}
		case map[string]any:
			for k, v := range c {
				props[k] = v
			}
		}
	}

	bodyMap := map[string]any{
		"properties": props,
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/deals", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotCreateDeal"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. HUBSPOT UPDATE DEAL ===

func GetUpdateDealDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_UPDATE_DEAL",
		DisplayName:    "HubSpot - Atualizar Negócio",
		Description:    "Atualiza estágio, valor ou propriedades de um negócio existente por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_deals",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Negócio (Deal ID)",
				Name:        "dealId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 701 ou {{ $json.deal_id }}",
				Description: "ID único do Deal a atualizar.",
			},
			{
				DisplayName: "Fase do Funil (Deal Stage - Opcional)",
				Name:        "dealstage",
				Type:        "resourceLocator",
				Required:    false,
				Placeholder: "closedwon ou closedlost",
				Description: "Nova etapa do pipeline.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "hubspot_deal_stages",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Propriedades JSON para Atualizar",
				Name:        "properties",
				Type:        "json",
				Required:    true,
				Placeholder: `{"amount": 100000, "dealstage": "closedwon"}`,
				Description: "Objeto com campos que serão atualizados.",
			},
			VariableNameProperty("hubspotUpdateDeal"),
		},
	}
}

func ExecuteUpdateDeal(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	dealIDRaw, _ := params.Data["dealId"].(string)
	dealID, _ := template.Render(dealIDRaw, params.Context)
	dealID = strings.TrimSpace(dealID)
	if dealID == "" {
		return nil, fmt.Errorf("dealId é obrigatório")
	}

	propsMap := make(map[string]any)
	if customRaw, ok := params.Data["properties"]; ok && customRaw != nil {
		switch c := customRaw.(type) {
		case string:
			if strings.TrimSpace(c) != "" {
				renderedJSON, _ := template.Render(c, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					propsMap = parsed
				}
			}
		case map[string]any:
			propsMap = c
		}
	}

	if dsRaw, ok := params.Data["dealstage"].(string); ok && dsRaw != "" {
		ds, _ := template.Render(dsRaw, params.Context)
		if ds != "" {
			propsMap["dealstage"] = ds
		}
	}

	bodyMap := map[string]any{
		"properties": propsMap,
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "PATCH", fmt.Sprintf("/crm/v3/objects/deals/%s", dealID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotUpdateDeal"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. HUBSPOT GET DEAL ===

func GetGetDealDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_GET_DEAL",
		DisplayName:    "HubSpot - Obter Negócio",
		Description:    "Busca detalhes e propriedades completas de um Deal por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_deals",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Negócio",
				Name:        "dealId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 701 ou {{ $json.deal_id }}",
				Description: "ID único do deal no HubSpot CRM.",
			},
			{
				DisplayName: "Propriedades Adicionais (separadas por vírgula)",
				Name:        "properties",
				Type:        "string",
				Default:     "dealname,amount,pipeline,dealstage,closedate",
				Description: "Propriedades a serem retornadas.",
			},
			VariableNameProperty("hubspotGetDeal"),
		},
	}
}

func ExecuteGetDeal(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	dealIDRaw, _ := params.Data["dealId"].(string)
	dealID, _ := template.Render(dealIDRaw, params.Context)
	dealID = strings.TrimSpace(dealID)
	if dealID == "" {
		return nil, fmt.Errorf("dealId é obrigatório")
	}

	props, _ := params.Data["properties"].(string)
	if props == "" {
		props = "dealname,amount,pipeline,dealstage,closedate"
	}

	queryParams := url.Values{}
	queryParams.Set("properties", props)

	respBytes, statusCode, err := hubspotRequest(ctx, token, "GET", fmt.Sprintf("/crm/v3/objects/deals/%s", dealID), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotGetDeal"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. HUBSPOT ASSOCIATE OBJECTS ===

func GetAssociateObjectsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_ASSOCIATE_OBJECTS",
		DisplayName:    "HubSpot - Associar Registros",
		Description:    "Associa registros entre si no CRM (ex: Contato a Empresa, Deal a Contato).",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_deals",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Tipo de Objeto de Origem (From)",
				Name:        "fromObjectType",
				Type:        "select",
				Default:     "contacts",
				Options: []node_definition.OptionValue{
					{Name: "Contatos (contacts)", Value: "contacts"},
					{Name: "Empresas (companies)", Value: "companies"},
					{Name: "Negócios (deals)", Value: "deals"},
					{Name: "Tickets (tickets)", Value: "tickets"},
				},
				Description: "Tipo do objeto principal.",
			},
			{
				DisplayName: "ID do Objeto de Origem (From ID)",
				Name:        "fromObjectId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 101 ou {{ $json.contact_id }}",
				Description: "ID do objeto de origem.",
			},
			{
				DisplayName: "Tipo de Objeto de Destino (To)",
				Name:        "toObjectType",
				Type:        "select",
				Default:     "companies",
				Options: []node_definition.OptionValue{
					{Name: "Empresas (companies)", Value: "companies"},
					{Name: "Contatos (contacts)", Value: "contacts"},
					{Name: "Negócios (deals)", Value: "deals"},
					{Name: "Tickets (tickets)", Value: "tickets"},
				},
				Description: "Tipo do objeto a ser vinculado.",
			},
			{
				DisplayName: "ID do Objeto de Destino (To ID)",
				Name:        "toObjectId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 501 ou {{ $json.company_id }}",
				Description: "ID do objeto de destino.",
			},
			VariableNameProperty("hubspotAssociate"),
		},
	}
}

func ExecuteAssociateObjects(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	fromType, _ := params.Data["fromObjectType"].(string)
	if fromType == "" {
		fromType = "contacts"
	}
	fromIDRaw, _ := params.Data["fromObjectId"].(string)
	fromID, _ := template.Render(fromIDRaw, params.Context)
	fromID = strings.TrimSpace(fromID)

	toType, _ := params.Data["toObjectType"].(string)
	if toType == "" {
		toType = "companies"
	}
	toIDRaw, _ := params.Data["toObjectId"].(string)
	toID, _ := template.Render(toIDRaw, params.Context)
	toID = strings.TrimSpace(toID)

	if fromID == "" || toID == "" {
		return nil, fmt.Errorf("fromObjectId e toObjectId são obrigatórios")
	}

	associationType := fmt.Sprintf("%s_to_%s", strings.TrimSuffix(fromType, "s"), strings.TrimSuffix(toType, "s"))
	endpoint := fmt.Sprintf("/crm/v3/objects/%s/%s/associations/%s/%s/%s", fromType, fromID, toType, toID, associationType)

	respBytes, statusCode, err := hubspotRequest(ctx, token, "PUT", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &parsedResp)
	} else {
		parsedResp = map[string]any{"success": true, "association": associationType}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotAssociate"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
