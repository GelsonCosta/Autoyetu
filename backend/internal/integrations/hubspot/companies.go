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

// === 1. HUBSPOT CREATE COMPANY ===

func GetCreateCompanyDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_CREATE_COMPANY",
		DisplayName:    "HubSpot - Criar Empresa",
		Description:    "Cria um novo registro de empresa no HubSpot CRM.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_companies",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Nome da Empresa",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Unitel ou {{ $json.company_name }}",
				Description: "Razão social ou nome fantasia da empresa.",
			},
			{
				DisplayName: "Domínio / Website",
				Name:        "domain",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: unitel.ao ou {{ $json.domain }}",
				Description: "Domínio principal da empresa na internet.",
			},
			{
				DisplayName: "Cidade / Província",
				Name:        "city",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: Luanda",
				Description: "Localização da sede da empresa.",
			},
			{
				DisplayName: "Setor / Indústria",
				Name:        "industry",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: TELECOMMUNICATIONS ou BANKING",
				Description: "Ramo de atividade da empresa.",
			},
			{
				DisplayName: "Propriedades Customizadas (JSON)",
				Name:        "customProperties",
				Type:        "json",
				Required:    false,
				Placeholder: `{"phone": "+244 923 000 000", "numberofemployees": 50}`,
				Description: "Outros campos e propriedades personalizadas da empresa.",
			},
			VariableNameProperty("hubspotCreateCompany"),
		},
	}
}

func ExecuteCreateCompany(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	nameRaw, _ := params.Data["name"].(string)
	name, _ := template.Render(nameRaw, params.Context)
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name da empresa é obrigatório")
	}

	props := map[string]any{
		"name": name,
	}

	if dRaw, ok := params.Data["domain"].(string); ok && dRaw != "" {
		d, _ := template.Render(dRaw, params.Context)
		if d != "" {
			props["domain"] = d
		}
	}
	if cRaw, ok := params.Data["city"].(string); ok && cRaw != "" {
		c, _ := template.Render(cRaw, params.Context)
		if c != "" {
			props["city"] = c
		}
	}
	if iRaw, ok := params.Data["industry"].(string); ok && iRaw != "" {
		i, _ := template.Render(iRaw, params.Context)
		if i != "" {
			props["industry"] = i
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

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/companies", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotCreateCompany"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. HUBSPOT UPDATE COMPANY ===

func GetUpdateCompanyDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_UPDATE_COMPANY",
		DisplayName:    "HubSpot - Atualizar Empresa",
		Description:    "Atualiza as propriedades de uma empresa no CRM por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_companies",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID da Empresa",
				Name:        "companyId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 501 ou {{ $json.company_id }}",
				Description: "ID único da empresa no HubSpot CRM.",
			},
			{
				DisplayName: "Propriedades JSON para Atualizar",
				Name:        "properties",
				Type:        "json",
				Required:    true,
				Placeholder: `{"name": "Novo Nome", "domain": "novo.com"}`,
				Description: "Campos que serão atualizados.",
			},
			VariableNameProperty("hubspotUpdateCompany"),
		},
	}
}

func ExecuteUpdateCompany(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	companyIDRaw, _ := params.Data["companyId"].(string)
	companyID, _ := template.Render(companyIDRaw, params.Context)
	companyID = strings.TrimSpace(companyID)
	if companyID == "" {
		return nil, fmt.Errorf("companyId é obrigatório")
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

	bodyMap := map[string]any{
		"properties": propsMap,
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "PATCH", fmt.Sprintf("/crm/v3/objects/companies/%s", companyID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotUpdateCompany"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. HUBSPOT GET COMPANY ===

func GetGetCompanyDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_GET_COMPANY",
		DisplayName:    "HubSpot - Obter Empresa",
		Description:    "Busca detalhes e propriedades completas de uma empresa por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_companies",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID da Empresa",
				Name:        "companyId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 501 ou {{ $json.company_id }}",
				Description: "ID único da empresa.",
			},
			{
				DisplayName: "Propriedades Adicionais (separadas por vírgula)",
				Name:        "properties",
				Type:        "string",
				Default:     "name,domain,city,industry,phone,numberofemployees",
				Description: "Propriedades da empresa a serem retornadas.",
			},
			VariableNameProperty("hubspotGetCompany"),
		},
	}
}

func ExecuteGetCompany(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	companyIDRaw, _ := params.Data["companyId"].(string)
	companyID, _ := template.Render(companyIDRaw, params.Context)
	companyID = strings.TrimSpace(companyID)
	if companyID == "" {
		return nil, fmt.Errorf("companyId é obrigatório")
	}

	props, _ := params.Data["properties"].(string)
	if props == "" {
		props = "name,domain,city,industry,phone,numberofemployees"
	}

	queryParams := url.Values{}
	queryParams.Set("properties", props)

	respBytes, statusCode, err := hubspotRequest(ctx, token, "GET", fmt.Sprintf("/crm/v3/objects/companies/%s", companyID), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotGetCompany"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. HUBSPOT SEARCH COMPANIES ===

func GetSearchCompaniesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_SEARCH_COMPANIES",
		DisplayName:    "HubSpot - Buscar Empresas",
		Description:    "Busca empresas no CRM por nome, domínio ou filtros estruturados.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_companies",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Termo de Busca Global (Query)",
				Name:        "query",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: Unitel ou {{ $json.keyword }}",
				Description: "Pesquisa em nome e domínio das empresas.",
			},
			{
				DisplayName: "Filtros JSON Avançados (Opcional)",
				Name:        "filterGroupsJson",
				Type:        "json",
				Required:    false,
				Placeholder: `[{"filters": [{"propertyName": "domain", "operator": "EQ", "value": "unitel.ao"}]}]`,
				Description: "Grupos de filtros da API de busca de empresas.",
			},
			{
				DisplayName: "Limite (Max 100)",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Required:    false,
				Description: "Quantidade máxima de empresas retornadas.",
			},
			VariableNameProperty("hubspotSearchCompanies"),
		},
	}
}

func ExecuteSearchCompanies(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"limit": 50,
		"properties": []string{
			"name", "domain", "city", "industry", "phone", "numberofemployees", "createdate", "lastmodifieddate",
		},
	}

	if limitRaw, ok := params.Data["limit"].(float64); ok && limitRaw > 0 {
		bodyMap["limit"] = int(limitRaw)
	} else if limitInt, ok := params.Data["limit"].(int); ok && limitInt > 0 {
		bodyMap["limit"] = limitInt
	}

	queryRaw, _ := params.Data["query"].(string)
	queryText, _ := template.Render(queryRaw, params.Context)
	if strings.TrimSpace(queryText) != "" {
		bodyMap["query"] = strings.TrimSpace(queryText)
	}

	if filterRaw, ok := params.Data["filterGroupsJson"]; ok && filterRaw != nil {
		switch f := filterRaw.(type) {
		case string:
			if strings.TrimSpace(f) != "" {
				renderedJSON, _ := template.Render(f, params.Context)
				var parsed any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					bodyMap["filterGroups"] = parsed
				}
			}
		case []any:
			bodyMap["filterGroups"] = f
		}
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/companies/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotSearchCompanies"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
