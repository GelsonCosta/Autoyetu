package notion

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. NOTION APPEND BLOCK CHILDREN ===

func GetAppendBlockChildrenDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_APPEND_BLOCK_CHILDREN",
		DisplayName:    "Notion - Adicionar Blocos",
		Description:    "Insere blocos de conteúdo (títulos, parágrafos, to-dos, code blocks, callouts) dentro de uma página ou bloco.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_blocks",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Block or Page ID",
				Name:        "blockId",
				Type:        "string",
				Required:    true,
				Placeholder: "ID da página/bloco ou {{ $json.id }}",
				Description: "ID do bloco ou página onde os novos blocos serão anexados.",
			},
			{
				DisplayName: "Tipo de Bloco Rápido",
				Name:        "blockType",
				Type:        "select",
				Default:     "paragraph",
				Options: []node_definition.OptionValue{
					{Name: "Parágrafo (paragraph)", Value: "paragraph"},
					{Name: "Título 1 (heading_1)", Value: "heading_1"},
					{Name: "Título 2 (heading_2)", Value: "heading_2"},
					{Name: "Título 3 (heading_3)", Value: "heading_3"},
					{Name: "Lista com Marcadores (bulleted_list_item)", Value: "bulleted_list_item"},
					{Name: "Lista Numerada (numbered_list_item)", Value: "numbered_list_item"},
					{Name: "Tarefa / To-Do (to_do)", Value: "to_do"},
					{Name: "Callout / Destaque (callout)", Value: "callout"},
					{Name: "Código (code)", Value: "code"},
					{Name: "Personalizado (Blocos JSON)", Value: "custom_json"},
				},
				Description: "Formato do bloco a ser adicionado de forma simplificada.",
			},
			{
				DisplayName: "Texto do Bloco",
				Name:        "text",
				Type:        "string",
				Required:    false,
				Placeholder: "Texto do bloco ou {{ $json.text }}",
				Description: "Conteúdo textual do bloco (usado quando não for custom_json).",
			},
			{
				DisplayName: "Blocos JSON Customizados",
				Name:        "childrenJson",
				Type:        "json",
				Required:    false,
				Placeholder: `[{"object": "block", "type": "paragraph", "paragraph": {"rich_text": [{"type": "text", "text": {"content": "Olá"}}]}}]`,
				Description: "Array de blocos Notion no formato da API (utilizado se Tipo for custom_json ou adicional).",
			},
			VariableNameProperty("notionAppendBlocks"),
		},
	}
}

func ExecuteAppendBlockChildren(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	blockIDRaw, _ := params.Data["blockId"].(string)
	blockID, _ := template.Render(blockIDRaw, params.Context)
	blockID = strings.TrimSpace(blockID)
	if blockID == "" {
		return nil, fmt.Errorf("blockId é obrigatório")
	}

	blockType, _ := params.Data["blockType"].(string)
	if blockType == "" {
		blockType = "paragraph"
	}

	textRaw, _ := params.Data["text"].(string)
	text, _ := template.Render(textRaw, params.Context)

	var children []map[string]any

	if blockType == "custom_json" {
		if childrenRaw, ok := params.Data["childrenJson"]; ok && childrenRaw != nil {
			switch c := childrenRaw.(type) {
			case string:
				if strings.TrimSpace(c) != "" {
					renderedJSON, _ := template.Render(c, params.Context)
					var parsed []map[string]any
					if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
						children = parsed
					}
				}
			case []any:
				for _, item := range c {
					if m, ok := item.(map[string]any); ok {
						children = append(children, m)
					}
				}
			}
		}
	} else {
		richText := []map[string]any{
			{
				"type": "text",
				"text": map[string]any{
					"content": text,
				},
			},
		}

		switch blockType {
		case "heading_1", "heading_2", "heading_3", "bulleted_list_item", "numbered_list_item", "to_do":
			children = []map[string]any{
				{
					"object": "block",
					"type":   blockType,
					blockType: map[string]any{
						"rich_text": richText,
					},
				},
			}
		case "callout":
			children = []map[string]any{
				{
					"object": "block",
					"type":   "callout",
					"callout": map[string]any{
						"rich_text": richText,
						"icon": map[string]any{
							"type":  "emoji",
							"emoji": "💡",
						},
					},
				},
			}
		case "code":
			children = []map[string]any{
				{
					"object": "block",
					"type":   "code",
					"code": map[string]any{
						"rich_text": richText,
						"language":  "javascript",
					},
				},
			}
		default: // paragraph
			children = []map[string]any{
				{
					"object": "block",
					"type":   "paragraph",
					"paragraph": map[string]any{
						"rich_text": richText,
					},
				},
			}
		}
	}

	bodyMap := map[string]any{
		"children": children,
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "PATCH", fmt.Sprintf("/blocks/%s/children", blockID), nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionAppendBlocks"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. NOTION GET BLOCK CHILDREN ===

func GetGetBlockChildrenDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NOTION_GET_BLOCK_CHILDREN",
		DisplayName:    "Notion - Ler Conteúdo da Página",
		Description:    "Retorna os blocos de texto e estrutura filhos de uma página ou bloco.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "notion",
		GroupID:        "notion_blocks",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Block or Page ID",
				Name:        "blockId",
				Type:        "string",
				Required:    true,
				Placeholder: "ID da página/bloco ou {{ $json.id }}",
				Description: "ID do bloco ou página cujos blocos filhos serão lidos.",
			},
			{
				DisplayName: "Limite de Blocos (Max 100)",
				Name:        "pageSize",
				Type:        "number",
				Default:     100,
				Required:    false,
				Description: "Quantidade máxima de blocos a retornar por requisição.",
			},
			VariableNameProperty("notionGetBlockChildren"),
		},
	}
}

func ExecuteGetBlockChildren(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getNotionToken(params)
	if err != nil {
		return nil, err
	}

	blockIDRaw, _ := params.Data["blockId"].(string)
	blockID, _ := template.Render(blockIDRaw, params.Context)
	blockID = strings.TrimSpace(blockID)
	if blockID == "" {
		return nil, fmt.Errorf("blockId é obrigatório")
	}

	query := url.Values{}
	if pageSizeRaw, ok := params.Data["pageSize"].(float64); ok && pageSizeRaw > 0 {
		query.Set("page_size", strconv.Itoa(int(pageSizeRaw)))
	} else if pageSizeInt, ok := params.Data["pageSize"].(int); ok && pageSizeInt > 0 {
		query.Set("page_size", strconv.Itoa(pageSizeInt))
	} else {
		query.Set("page_size", "100")
	}

	respBytes, statusCode, err := notionRequest(ctx, token, "GET", fmt.Sprintf("/blocks/%s/children", blockID), query, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "notionGetBlockChildren"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
