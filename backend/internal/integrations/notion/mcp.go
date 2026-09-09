package notion

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Notion MCP
// -----------------------------------------------------------------------------

var NotionMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_NOTION",
	DisplayName:    "Notion MCP",
	Description:    "Disponibiliza ao AI Agent ferramentas completas do Notion para pesquisar, ler e criar páginas, consultar bases de dados e gerir blocos.",
	Icon:           notionIconDefault,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_notion_tools",
	Tags:           []string{"ai", "tool", "mcp", "notion", "workspace", "docs", "database"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "notion", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetNotionMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "notion_search",
			"description": "Pesquisa páginas e bases de dados no Notion correspondentes ao texto fornecido.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Texto ou termo a pesquisar no Notion.",
					},
					"filter": map[string]any{
						"type":        "string",
						"description": "Filtrar apenas por tipo de objeto: 'page' ou 'database'.",
					},
					"pageSize": map[string]any{
						"type":        "integer",
						"description": "Número máximo de resultados (padrão 10, máx 50).",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "notion_get_page",
			"description": "Obtém os metadados e propriedades de uma página do Notion a partir do seu ID.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"pageId": map[string]any{
						"type":        "string",
						"description": "ID da página do Notion (ex: 'a1b2c3d4e5f6...').",
					},
				},
				"required": []string{"pageId"},
			},
		},
		{
			"name":        "notion_create_page",
			"description": "Cria uma nova página dentro de uma base de dados ou sob uma página-mãe no Notion.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"parentId": map[string]any{
						"type":        "string",
						"description": "ID da base de dados (database_id) ou da página-mãe (page_id).",
					},
					"parentType": map[string]any{
						"type":        "string",
						"description": "Tipo do pai: 'database' ou 'page' (padrão: 'database').",
					},
					"title": map[string]any{
						"type":        "string",
						"description": "Título da nova página.",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Conteúdo textual inicial a ser inserido como parágrafo no corpo da página.",
					},
				},
				"required": []string{"parentId", "title"},
			},
		},
		{
			"name":        "notion_update_page",
			"description": "Atualiza propriedades de uma página ou arquiva/desarquiva uma página existente no Notion.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"pageId": map[string]any{
						"type":        "string",
						"description": "ID da página a ser atualizada.",
					},
					"archived": map[string]any{
						"type":        "boolean",
						"description": "Defina como true para arquivar (deletar) a página, ou false para restaurar.",
					},
				},
				"required": []string{"pageId"},
			},
		},
		{
			"name":        "notion_query_database",
			"description": "Consulta os registros e páginas contidos em uma base de dados do Notion.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"databaseId": map[string]any{
						"type":        "string",
						"description": "ID da base de dados do Notion.",
					},
					"pageSize": map[string]any{
						"type":        "integer",
						"description": "Número máximo de páginas a retornar (padrão 10, máx 50).",
					},
				},
				"required": []string{"databaseId"},
			},
		},
		{
			"name":        "notion_append_blocks",
			"description": "Adiciona blocos de texto (parágrafos) no final de uma página ou bloco no Notion.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"blockId": map[string]any{
						"type":        "string",
						"description": "ID da página ou bloco pai onde o conteúdo será adicionado.",
					},
					"paragraphs": map[string]any{
						"type":        "array",
						"description": "Lista de textos a serem inseridos como parágrafos.",
						"items": map[string]any{
							"type": "string",
						},
					},
				},
				"required": []string{"blockId", "paragraphs"},
			},
		},
		{
			"name":        "notion_get_block_children",
			"description": "Lê os blocos filhos e o conteúdo textual contido dentro de uma página ou bloco do Notion.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"blockId": map[string]any{
						"type":        "string",
						"description": "ID da página ou bloco pai cujos filhos serão lidos.",
					},
					"pageSize": map[string]any{
						"type":        "integer",
						"description": "Número máximo de blocos a retornar (padrão 20, máx 100).",
					},
				},
				"required": []string{"blockId"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteNotionMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "notion",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetNotionMCPToolSpecs(),
		},
	}, nil
}

// -----------------------------------------------------------------------------
// MCP Tool Call Dispatcher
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

	token, err := getNotionToken(params)
	if err != nil {
		return nil, fmt.Errorf("autenticação Notion MCP falhou: %w", err)
	}

	cleanID := func(id string) string {
		return strings.ReplaceAll(strings.TrimSpace(id), "-", "")
	}

	switch toolName {
	case "notion_search":
		qStr, _ := args["query"].(string)
		pageSize := 10
		if ps, ok := args["pageSize"].(float64); ok && ps > 0 {
			pageSize = int(ps)
		}
		reqBody := map[string]any{
			"query":     qStr,
			"page_size": pageSize,
		}
		if filt, ok := args["filter"].(string); ok && (filt == "page" || filt == "database") {
			reqBody["filter"] = map[string]any{
				"value":    filt,
				"property": "object",
			}
		}
		respBytes, code, err := notionRequest(ctx, token, "POST", "/search", nil, reqBody)
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "notion_get_page":
		pageID, _ := args["pageId"].(string)
		if pageID == "" {
			return nil, fmt.Errorf("pageId é obrigatório")
		}
		endpoint := fmt.Sprintf("/pages/%s", cleanID(pageID))
		respBytes, code, err := notionRequest(ctx, token, "GET", endpoint, nil, nil)
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "notion_create_page":
		parentID, _ := args["parentId"].(string)
		parentType, _ := args["parentType"].(string)
		title, _ := args["title"].(string)
		content, _ := args["content"].(string)

		if parentID == "" || title == "" {
			return nil, fmt.Errorf("parentId e title são obrigatórios")
		}
		if parentType == "" {
			parentType = "database"
		}

		parentObj := make(map[string]any)
		propertiesObj := make(map[string]any)

		if parentType == "database" {
			parentObj["database_id"] = cleanID(parentID)
			propertiesObj["Name"] = map[string]any{
				"title": []any{
					map[string]any{
						"type": "text",
						"text": map[string]any{"content": title},
					},
				},
			}
		} else {
			parentObj["page_id"] = cleanID(parentID)
			propertiesObj["title"] = []any{
				map[string]any{
					"type": "text",
					"text": map[string]any{"content": title},
				},
			}
		}

		reqBody := map[string]any{
			"parent":     parentObj,
			"properties": propertiesObj,
		}

		if content != "" {
			reqBody["children"] = []any{
				map[string]any{
					"object": "block",
					"type":   "paragraph",
					"paragraph": map[string]any{
						"rich_text": []any{
							map[string]any{
								"type": "text",
								"text": map[string]any{"content": content},
							},
						},
					},
				},
			}
		}

		respBytes, code, err := notionRequest(ctx, token, "POST", "/pages", nil, reqBody)
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "notion_update_page":
		pageID, _ := args["pageId"].(string)
		if pageID == "" {
			return nil, fmt.Errorf("pageId é obrigatório")
		}
		reqBody := make(map[string]any)
		if arch, ok := args["archived"].(bool); ok {
			reqBody["archived"] = arch
		}
		endpoint := fmt.Sprintf("/pages/%s", cleanID(pageID))
		respBytes, code, err := notionRequest(ctx, token, "PATCH", endpoint, nil, reqBody)
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "notion_query_database":
		databaseID, _ := args["databaseId"].(string)
		if databaseID == "" {
			return nil, fmt.Errorf("databaseId é obrigatório")
		}
		pageSize := 10
		if ps, ok := args["pageSize"].(float64); ok && ps > 0 {
			pageSize = int(ps)
		}
		endpoint := fmt.Sprintf("/databases/%s/query", cleanID(databaseID))
		respBytes, code, err := notionRequest(ctx, token, "POST", endpoint, nil, map[string]any{
			"page_size": pageSize,
		})
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "notion_append_blocks":
		blockID, _ := args["blockId"].(string)
		if blockID == "" {
			return nil, fmt.Errorf("blockId é obrigatório")
		}
		paragraphsRaw, ok := args["paragraphs"].([]any)
		if !ok || len(paragraphsRaw) == 0 {
			return nil, fmt.Errorf("paragraphs deve ser uma lista com pelo menos um texto")
		}

		var children []any
		for _, p := range paragraphsRaw {
			textStr := fmt.Sprint(p)
			children = append(children, map[string]any{
				"object": "block",
				"type":   "paragraph",
				"paragraph": map[string]any{
					"rich_text": []any{
						map[string]any{
							"type": "text",
							"text": map[string]any{"content": textStr},
						},
					},
				},
			})
		}

		endpoint := fmt.Sprintf("/blocks/%s/children", cleanID(blockID))
		respBytes, code, err := notionRequest(ctx, token, "PATCH", endpoint, nil, map[string]any{
			"children": children,
		})
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "notion_get_block_children":
		blockID, _ := args["blockId"].(string)
		if blockID == "" {
			return nil, fmt.Errorf("blockId é obrigatório")
		}
		pageSize := 20
		if ps, ok := args["pageSize"].(float64); ok && ps > 0 {
			pageSize = int(ps)
		}
		q := url.Values{}
		q.Set("page_size", fmt.Sprintf("%d", pageSize))

		endpoint := fmt.Sprintf("/blocks/%s/children", cleanID(blockID))
		respBytes, code, err := notionRequest(ctx, token, "GET", endpoint, q, nil)
		if err != nil {
			return nil, err
		}
		if code < 200 || code >= 300 {
			return nil, fmt.Errorf("Notion API retornou HTTP %d: %s", code, string(respBytes))
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	default:
		return nil, fmt.Errorf("ferramenta Notion MCP '%s' não suportada", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("notion", ExecuteMCPToolCall)
}
