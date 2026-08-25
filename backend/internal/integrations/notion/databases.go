package notion

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. NOTION QUERY DATABASE ===

func GetQueryDatabaseDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_QUERY_DATABASE",
		DisplayName:    "Notion - Consultar Banco de Dados",
		Description:    "Executa queries com filtros e ordenações em um banco de dados do Notion.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_databases",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Database ID",
				Name:        "databaseId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID do Database",
				Description: "O banco de dados do Notion que será consultado.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_databases",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Filtro JSON (Opcional)",
				Name:        "filterJson",
				Type:        "json",
				Required:    false,
				Placeholder: `{"property": "Status", "status": {"equals": "Done"}}`,
				Description: "Objeto de filtro da API do Notion.",
			},
			{
				DisplayName: "Ordenação JSON (Opcional)",
				Name:        "sortsJson",
				Type:        "json",
				Required:    false,
				Placeholder: `[{"property": "Created", "direction": "descending"}]`,
				Description: "Array de ordenação no formato Notion API.",
			},
			{
				DisplayName: "Limite de Resultados (Max 100)",
				Name:        "pageSize",
				Type:        "number",
				Default:     50,
				Required:    false,
				Description: "Quantidade máxima de registros retornados por página.",
			},
			VariableNameProperty("notionQueryDatabase"),
		},
	}
}

func ExecuteQueryDatabase(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	bodyMap := make(map[string]any)

	if pageSizeRaw, ok := params.Data["pageSize"].(float64); ok && pageSizeRaw > 0 {
		bodyMap["page_size"] = int(pageSizeRaw)
	} else if pageSizeInt, ok := params.Data["pageSize"].(int); ok && pageSizeInt > 0 {
		bodyMap["page_size"] = pageSizeInt
	}

	if filterRaw, ok := params.Data["filterJson"]; ok && filterRaw != nil {
		switch f := filterRaw.(type) {
		case string:
			if strings.TrimSpace(f) != "" {
				var parsed any
				if err := json.Unmarshal([]byte(f), &parsed); err == nil {
					bodyMap["filter"] = parsed
				}
			}
		case map[string]any:
			if len(f) > 0 {
				bodyMap["filter"] = f
			}
		}
	}

	if sortsRaw, ok := params.Data["sortsJson"]; ok && sortsRaw != nil {
		switch s := sortsRaw.(type) {
		case string:
			if strings.TrimSpace(s) != "" {
				var parsed any
				if err := json.Unmarshal([]byte(s), &parsed); err == nil {
					bodyMap["sorts"] = parsed
				}
			}
		case []any:
			if len(s) > 0 {
				bodyMap["sorts"] = s
			}
		}
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "POST", fmt.Sprintf("/databases/%s/query", databaseID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionQueryDatabase"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. NOTION GET DATABASE ===

func GetGetDatabaseDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_GET_DATABASE",
		DisplayName:    "Notion - Obter Metadados do Banco",
		Description:    "Retorna o schema e propriedades disponíveis no banco de dados do Notion.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_databases",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Database ID",
				Name:        "databaseId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID do Database",
				Description: "O ID do banco de dados a obter.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_databases",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("notionGetDatabase"),
		},
	}
}

func ExecuteGetDatabase(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	respBytes, statusCode, err := notionRequest(ctx, token, "GET", fmt.Sprintf("/databases/%s", databaseID), nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionGetDatabase"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. NOTION CREATE DATABASE ITEM ===

func GetCreateDatabaseItemDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_CREATE_DATABASE_ITEM",
		DisplayName:    "Notion - Criar Registro no Banco",
		Description:    "Cria uma nova linha/página em um banco de dados Notion com propriedades mapeadas.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_databases",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Database ID",
				Name:        "databaseId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID do Database",
				Description: "O banco de dados de destino.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_databases",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Título do Registro",
				Name:        "title",
				Type:        "string",
				Required:    false,
				Placeholder: "Título ou {{ $json.name }}",
				Description: "Título principal da nova página (propriedade Title padrão).",
			},
			{
				DisplayName: "Nome da Propriedade Title",
				Name:        "titlePropertyName",
				Type:        "string",
				Default:     "Name",
				Placeholder: "ex: Name ou Title",
				Description: "Nome exato da coluna Title no banco de dados.",
			},
			{
				DisplayName: "Propriedades JSON (Avançado)",
				Name:        "propertiesJson",
				Type:        "json",
				Required:    false,
				Placeholder: `{"Status": {"status": {"name": "In Progress"}}, "Tags": {"multi_select": [{"name": "Tech"}]}}`,
				Description: "Objeto de propriedades Notion completas no formato API.",
			},
			{
				DisplayName: "Ícone Emoji (Opcional)",
				Name:        "iconEmoji",
				Type:        "string",
				Required:    false,
				Placeholder: "🚀 ou 📝",
				Description: "Emoji para ícone da página.",
			},
			VariableNameProperty("notionCreateDatabaseItem"),
		},
	}
}

func ExecuteCreateDatabaseItem(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	titleRaw, _ := params.Data["title"].(string)
	title, _ := template.Render(titleRaw, params.Context)

	titlePropName, _ := params.Data["titlePropertyName"].(string)
	if strings.TrimSpace(titlePropName) == "" {
		titlePropName = "Name"
	}

	propertiesMap := make(map[string]any)

	// Merge propertiesJson if present
	if propsRaw, ok := params.Data["propertiesJson"]; ok && propsRaw != nil {
		switch p := propsRaw.(type) {
		case string:
			if strings.TrimSpace(p) != "" {
				renderedJSON, _ := template.Render(p, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					for k, v := range parsed {
						propertiesMap[k] = v
					}
				}
			}
		case map[string]any:
			for k, v := range p {
				propertiesMap[k] = v
			}
		}
	}

	// If title provided, set standard title property
	if title != "" {
		propertiesMap[titlePropName] = map[string]any{
			"title": []map[string]any{
				{
					"type": "text",
					"text": map[string]any{
						"content": title,
					},
				},
			},
		}
	}

	bodyMap := map[string]any{
		"parent": map[string]any{
			"database_id": databaseID,
		},
		"properties": propertiesMap,
	}

	if iconEmojiRaw, ok := params.Data["iconEmoji"].(string); ok && strings.TrimSpace(iconEmojiRaw) != "" {
		renderedEmoji, _ := template.Render(iconEmojiRaw, params.Context)
		if renderedEmoji != "" {
			bodyMap["icon"] = map[string]any{
				"type":  "emoji",
				"emoji": strings.TrimSpace(renderedEmoji),
			}
		}
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "POST", "/pages", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionCreateDatabaseItem"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. NOTION UPDATE DATABASE ITEM ===

func GetUpdateDatabaseItemDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_UPDATE_DATABASE_ITEM",
		DisplayName:    "Notion - Atualizar Registro",
		Description:    "Atualiza as propriedades de uma página ou registro de banco de dados por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_databases",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Page / Item ID",
				Name:        "pageId",
				Type:        "string",
				Required:    true,
				Placeholder: "ID da página ou {{ $json.id }}",
				Description: "ID único da página ou registro a ser atualizado.",
			},
			{
				DisplayName: "Propriedades JSON",
				Name:        "propertiesJson",
				Type:        "json",
				Required:    true,
				Placeholder: `{"Status": {"status": {"name": "Done"}}}`,
				Description: "Propriedades a serem atualizadas no formato Notion API.",
			},
			{
				DisplayName: "Arquivar / Desarquivar",
				Name:        "archived",
				Type:        "boolean",
				Default:     false,
				Required:    false,
				Description: "Se verdadeiro, move a página para a lixeira/arquivo.",
			},
			VariableNameProperty("notionUpdateDatabaseItem"),
		},
	}
}

func ExecuteUpdateDatabaseItem(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	pageIDRaw, _ := params.Data["pageId"].(string)
	pageID, _ := template.Render(pageIDRaw, params.Context)
	pageID = strings.TrimSpace(pageID)
	if pageID == "" {
		return nil, fmt.Errorf("pageId é obrigatório")
	}

	bodyMap := make(map[string]any)

	if propsRaw, ok := params.Data["propertiesJson"]; ok && propsRaw != nil {
		switch p := propsRaw.(type) {
		case string:
			if strings.TrimSpace(p) != "" {
				renderedJSON, _ := template.Render(p, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					bodyMap["properties"] = parsed
				}
			}
		case map[string]any:
			bodyMap["properties"] = p
		}
	}

	if archived, ok := params.Data["archived"].(bool); ok {
		bodyMap["archived"] = archived
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "PATCH", fmt.Sprintf("/pages/%s", pageID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionUpdateDatabaseItem"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
