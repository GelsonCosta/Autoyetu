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

// === 1. NOTION CREATE PAGE ===

func GetCreatePageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_CREATE_PAGE",
		DisplayName:    "Notion - Criar Página",
		Description:    "Cria uma nova subpágina independente dentro de uma página pai ou database.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_pages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Parent Page ID",
				Name:        "parentPageId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID da página mãe",
				Description: "A página pai onde esta nova página será aninhada.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_pages",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Título da Página",
				Name:        "title",
				Type:        "string",
				Required:    true,
				Placeholder: "Título da Página ou {{ $json.title }}",
				Description: "O título da nova página.",
			},
			{
				DisplayName: "Conteúdo do Primeiro Bloco (Texto Simples)",
				Name:        "content",
				Type:        "string",
				Required:    false,
				Placeholder: "Conteúdo inicial do parágrafo...",
				Description: "Texto opcional para inicializar o corpo da página.",
			},
			{
				DisplayName: "Ícone Emoji (Opcional)",
				Name:        "iconEmoji",
				Type:        "string",
				Required:    false,
				Placeholder: "📄 ou 💡",
				Description: "Emoji para o ícone da página.",
			},
			VariableNameProperty("notionCreatePage"),
		},
	}
}

func ExecuteCreatePage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	parentPageIDRaw, _ := params.Data["parentPageId"].(string)
	parentPageID, _ := template.Render(parentPageIDRaw, params.Context)
	parentPageID = strings.TrimSpace(parentPageID)
	if parentPageID == "" {
		return nil, fmt.Errorf("parentPageId é obrigatório")
	}

	titleRaw, _ := params.Data["title"].(string)
	title, _ := template.Render(titleRaw, params.Context)
	if strings.TrimSpace(title) == "" {
		title = "Sem Título"
	}

	bodyMap := map[string]any{
		"parent": map[string]any{
			"page_id": parentPageID,
		},
		"properties": map[string]any{
			"title": []map[string]any{
				{
					"type": "text",
					"text": map[string]any{
						"content": title,
					},
				},
			},
		},
	}

	contentRaw, _ := params.Data["content"].(string)
	content, _ := template.Render(contentRaw, params.Context)
	if strings.TrimSpace(content) != "" {
		bodyMap["children"] = []map[string]any{
			{
				"object": "block",
				"type":   "paragraph",
				"paragraph": map[string]any{
					"rich_text": []map[string]any{
						{
							"type": "text",
							"text": map[string]any{
								"content": content,
							},
						},
					},
				},
			},
		}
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
		varName = "notionCreatePage"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. NOTION GET PAGE ===

func GetGetPageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_GET_PAGE",
		DisplayName:    "Notion - Obter Página",
		Description:    "Obtém informações e propriedades de uma página pelo ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_pages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Page ID",
				Name:        "pageId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Selecione ou insira o ID da página",
				Description: "O ID da página a obter.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "notion_pages",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("notionGetPage"),
		},
	}
}

func ExecuteGetPage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	respBytes, statusCode, err := notionRequest(ctx, token, "GET", fmt.Sprintf("/pages/%s", pageID), nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionGetPage"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. NOTION ARCHIVE PAGE ===

func GetArchivePageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_ARCHIVE_PAGE",
		DisplayName:    "Notion - Arquivar / Excluir Página",
		Description:    "Move uma página ou registro para o lixo/arquivo ou a restaura.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_pages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Page ID",
				Name:        "pageId",
				Type:        "string",
				Required:    true,
				Placeholder: "ID da página ou {{ $json.id }}",
				Description: "ID da página a ser arquivada/excluída.",
			},
			{
				DisplayName: "Arquivar? (false para restaurar)",
				Name:        "archived",
				Type:        "boolean",
				Default:     true,
				Required:    false,
				Description: "Define se o documento deve ser arquivado (true) ou restaurado (false).",
			},
			VariableNameProperty("notionArchivePage"),
		},
	}
}

func ExecuteArchivePage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	archived := true
	if a, ok := params.Data["archived"].(bool); ok {
		archived = a
	}

	bodyMap := map[string]any{
		"archived": archived,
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
		varName = "notionArchivePage"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. NOTION SEARCH ===

func GetSearchDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_SEARCH",
		DisplayName:    "Notion - Busca Global",
		Description:    "Pesquisa páginas e bancos de dados em todo o workspace do Notion.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_pages",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Termo de Busca (Query)",
				Name:        "query",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: Contrato ou {{ $json.keyword }}",
				Description: "Termo para pesquisar nos títulos das páginas e bancos.",
			},
			{
				DisplayName: "Filtrar por Tipo de Objeto",
				Name:        "filterValue",
				Type:        "select",
				Default:     "all",
				Options: []node_definition.OptionValue{
					{Name: "Todos (Páginas e Databases)", Value: "all"},
					{Name: "Apenas Páginas (page)", Value: "page"},
					{Name: "Apenas Databases (database)", Value: "database"},
				},
				Description: "Filtrar resultados por tipo de objeto Notion.",
			},
			{
				DisplayName: "Limite de Resultados (Max 100)",
				Name:        "pageSize",
				Type:        "number",
				Default:     50,
				Required:    false,
				Description: "Quantidade máxima de registros retornados.",
			},
			VariableNameProperty("notionSearch"),
		},
	}
}

func ExecuteSearch(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	queryRaw, _ := params.Data["query"].(string)
	queryText, _ := template.Render(queryRaw, params.Context)

	bodyMap := make(map[string]any)
	if strings.TrimSpace(queryText) != "" {
		bodyMap["query"] = strings.TrimSpace(queryText)
	}

	if pageSizeRaw, ok := params.Data["pageSize"].(float64); ok && pageSizeRaw > 0 {
		bodyMap["page_size"] = int(pageSizeRaw)
	} else if pageSizeInt, ok := params.Data["pageSize"].(int); ok && pageSizeInt > 0 {
		bodyMap["page_size"] = pageSizeInt
	}

	filterVal, _ := params.Data["filterValue"].(string)
	if filterVal == "page" || filterVal == "database" {
		bodyMap["filter"] = map[string]any{
			"value":    filterVal,
			"property": "object",
		}
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "POST", "/search", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionSearch"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
