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

// === 1. HUBSPOT CREATE CONTACT ===

func GetCreateContactDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_CREATE_CONTACT",
		DisplayName:    "HubSpot - Criar Contato",
		Description:    "Cria um novo contato / lead no HubSpot CRM com propriedades mapeadas.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_contacts",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Email do Contato",
				Name:        "email",
				Type:        "string",
				Required:    true,
				Placeholder: "joao.silva@exemplo.com ou {{ $json.email }}",
				Description: "Endereço de email único do contato.",
			},
			{
				DisplayName: "Primeiro Nome",
				Name:        "firstname",
				Type:        "string",
				Required:    false,
				Placeholder: "João ou {{ $json.firstname }}",
				Description: "Primeiro nome do lead.",
			},
			{
				DisplayName: "Sobrenome",
				Name:        "lastname",
				Type:        "string",
				Required:    false,
				Placeholder: "Silva ou {{ $json.lastname }}",
				Description: "Sobrenome do lead.",
			},
			{
				DisplayName: "Telefone",
				Name:        "phone",
				Type:        "string",
				Required:    false,
				Placeholder: "+244 923 000 000 ou {{ $json.phone }}",
				Description: "Telefone de contato.",
			},
			{
				DisplayName: "Empresa (Company)",
				Name:        "company",
				Type:        "string",
				Required:    false,
				Placeholder: "Nome da Empresa ou {{ $json.company }}",
				Description: "Nome da empresa associada ao contato.",
			},
			{
				DisplayName: "Propriedades Customizadas (JSON)",
				Name:        "customProperties",
				Type:        "json",
				Required:    false,
				Placeholder: `{"jobtitle": "Diretor", "lifecyclestage": "lead"}`,
				Description: "Propriedades adicionais do HubSpot no formato chave-valor.",
			},
			VariableNameProperty("hubspotCreateContact"),
		},
	}
}

func ExecuteCreateContact(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	emailRaw, _ := params.Data["email"].(string)
	email, _ := template.Render(emailRaw, params.Context)
	email = strings.TrimSpace(email)
	if email == "" {
		return nil, fmt.Errorf("email do contato é obrigatório")
	}

	props := map[string]any{
		"email": email,
	}

	if fnRaw, ok := params.Data["firstname"].(string); ok && fnRaw != "" {
		fn, _ := template.Render(fnRaw, params.Context)
		if fn != "" {
			props["firstname"] = fn
		}
	}
	if lnRaw, ok := params.Data["lastname"].(string); ok && lnRaw != "" {
		ln, _ := template.Render(lnRaw, params.Context)
		if ln != "" {
			props["lastname"] = ln
		}
	}
	if phRaw, ok := params.Data["phone"].(string); ok && phRaw != "" {
		ph, _ := template.Render(phRaw, params.Context)
		if ph != "" {
			props["phone"] = ph
		}
	}
	if cpRaw, ok := params.Data["company"].(string); ok && cpRaw != "" {
		cp, _ := template.Render(cpRaw, params.Context)
		if cp != "" {
			props["company"] = cp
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

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/contacts", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotCreateContact"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. HUBSPOT UPDATE CONTACT ===

func GetUpdateContactDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_UPDATE_CONTACT",
		DisplayName:    "HubSpot - Atualizar Contato",
		Description:    "Atualiza os dados de um contato existente no HubSpot CRM por ID ou Email.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_contacts",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID ou Email do Contato",
				Name:        "contactId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 101 ou email@exemplo.com ou {{ $json.id }}",
				Description: "ID do contato ou email para identificação.",
			},
			{
				DisplayName: "Propriedades JSON para Atualizar",
				Name:        "properties",
				Type:        "json",
				Required:    true,
				Placeholder: `{"firstname": "Novo Nome", "lifecyclestage": "customer"}`,
				Description: "Objeto com campos que serão atualizados.",
			},
			VariableNameProperty("hubspotUpdateContact"),
		},
	}
}

func ExecuteUpdateContact(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	contactIDRaw, _ := params.Data["contactId"].(string)
	contactID, _ := template.Render(contactIDRaw, params.Context)
	contactID = strings.TrimSpace(contactID)
	if contactID == "" {
		return nil, fmt.Errorf("contactId é obrigatório")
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

	respBytes, statusCode, err := hubspotRequest(ctx, token, "PATCH", fmt.Sprintf("/crm/v3/objects/contacts/%s", contactID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotUpdateContact"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. HUBSPOT GET CONTACT ===

func GetGetContactDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_GET_CONTACT",
		DisplayName:    "HubSpot - Obter Contato",
		Description:    "Busca detalhes e propriedades completas de um contato por ID ou Email.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_contacts",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID ou Email do Contato",
				Name:        "contactId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 101 ou email@exemplo.com ou {{ $json.id }}",
				Description: "ID do contato no HubSpot CRM.",
			},
			{
				DisplayName: "Propriedades Adicionais (separadas por vírgula)",
				Name:        "properties",
				Type:        "string",
				Default:     "firstname,lastname,email,phone,company,lifecyclestage",
				Description: "Lista de propriedades que devem ser retornadas.",
			},
			VariableNameProperty("hubspotGetContact"),
		},
	}
}

func ExecuteGetContact(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	contactIDRaw, _ := params.Data["contactId"].(string)
	contactID, _ := template.Render(contactIDRaw, params.Context)
	contactID = strings.TrimSpace(contactID)
	if contactID == "" {
		return nil, fmt.Errorf("contactId é obrigatório")
	}

	props, _ := params.Data["properties"].(string)
	if props == "" {
		props = "firstname,lastname,email,phone,company,lifecyclestage"
	}

	queryParams := url.Values{}
	queryParams.Set("properties", props)

	respBytes, statusCode, err := hubspotRequest(ctx, token, "GET", fmt.Sprintf("/crm/v3/objects/contacts/%s", contactID), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotGetContact"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. HUBSPOT SEARCH CONTACTS ===

func GetSearchContactsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_SEARCH_CONTACTS",
		DisplayName:    "HubSpot - Buscar Contatos",
		Description:    "Filtra contatos no HubSpot por critérios avançados (email, nome, indústria, tag).",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_contacts",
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
				Placeholder: "ex: Silva ou {{ $json.keyword }}",
				Description: "Pesquisa em nome, email e empresa.",
			},
			{
				DisplayName: "Filtros JSON Avançados (Opcional)",
				Name:        "filterGroupsJson",
				Type:        "json",
				Required:    false,
				Placeholder: `[{"filters": [{"propertyName": "email", "operator": "EQ", "value": "teste@exemplo.com"}]}]`,
				Description: "Grupos de filtros da API de busca do HubSpot CRM.",
			},
			{
				DisplayName: "Limite (Max 100)",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Required:    false,
				Description: "Quantidade máxima de contatos retornados.",
			},
			VariableNameProperty("hubspotSearchContacts"),
		},
	}
}

func ExecuteSearchContacts(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	bodyMap := map[string]any{
		"limit": 50,
		"properties": []string{
			"firstname", "lastname", "email", "phone", "company", "lifecyclestage", "createdate", "lastmodifieddate",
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

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/contacts/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotSearchContacts"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 5. HUBSPOT DELETE CONTACT ===

func GetDeleteContactDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_DELETE_CONTACT",
		DisplayName:    "HubSpot - Excluir Contato",
		Description:    "Remove ou arquiva um contato no HubSpot CRM por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_contacts",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "ID do Contato",
				Name:        "contactId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 101 ou {{ $json.id }}",
				Description: "ID único do contato a ser excluído/arquivado.",
			},
			VariableNameProperty("hubspotDeleteContact"),
		},
	}
}

func ExecuteDeleteContact(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	contactIDRaw, _ := params.Data["contactId"].(string)
	contactID, _ := template.Render(contactIDRaw, params.Context)
	contactID = strings.TrimSpace(contactID)
	if contactID == "" {
		return nil, fmt.Errorf("contactId é obrigatório")
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "DELETE", fmt.Sprintf("/crm/v3/objects/contacts/%s", contactID), nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &parsedResp)
	} else {
		parsedResp = map[string]any{"success": true, "deleted_id": contactID}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotDeleteContact"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
