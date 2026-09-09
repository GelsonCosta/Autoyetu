package google_sheets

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
// Descriptor for Google Sheets MCP
// -----------------------------------------------------------------------------

var SheetsMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_GOOGLE_SHEETS",
	DisplayName:    "Google Sheets MCP",
	Description:    "Disponibiliza ao AI Agent um conjunto completo de ferramentas MCP para ler, adicionar, atualizar e consultar planilhas do Google Sheets.",
	Icon:           sheetsIcon,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_google_tools",
	Tags:           []string{"ai", "tool", "mcp", "sheets", "google", "spreadsheet", "table"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "googleOAuth", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetSheetsMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "sheets_get_spreadsheet",
			"description": "Obtém informações sobre uma planilha do Google Sheets, incluindo título, abas existentes e metadados.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"spreadsheetId": map[string]any{
						"type":        "string",
						"description": "O ID da planilha do Google Sheets (extraído da URL: /d/SPREADSHEET_ID/edit).",
					},
				},
				"required": []string{"spreadsheetId"},
			},
		},
		{
			"name":        "sheets_read_rows",
			"description": "Lê os dados de células ou linhas de uma planilha do Google Sheets a partir de uma aba e intervalo A1 (ex: 'Página1!A1:Z100' ou 'A1:E20').",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"spreadsheetId": map[string]any{
						"type":        "string",
						"description": "O ID da planilha.",
					},
					"range": map[string]any{
						"type":        "string",
						"description": "Intervalo no formato de notação A1 (ex: 'Sheet1!A1:D10' ou apenas 'A1:Z50').",
					},
				},
				"required": []string{"spreadsheetId", "range"},
			},
		},
		{
			"name":        "sheets_append_row",
			"description": "Adiciona uma nova linha com valores no final da tabela indicada no Google Sheets.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"spreadsheetId": map[string]any{
						"type":        "string",
						"description": "O ID da planilha.",
					},
					"range": map[string]any{
						"type":        "string",
						"description": "Aba ou intervalo base para anexar (ex: 'Sheet1' ou 'Vendas').",
					},
					"values": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "string",
						},
						"description": "Lista de valores ordenados para as colunas da nova linha (ex: ['João Silva', 'joao@email.com', '150.00', 'Aprovado']).",
					},
				},
				"required": []string{"spreadsheetId", "range", "values"},
			},
		},
		{
			"name":        "sheets_update_range",
			"description": "Atualiza os valores de um intervalo ou célula específica no Google Sheets.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"spreadsheetId": map[string]any{
						"type":        "string",
						"description": "O ID da planilha.",
					},
					"range": map[string]any{
						"type":        "string",
						"description": "Intervalo específico a atualizar (ex: 'Sheet1!B2:C2' ou 'Sheet1!D5').",
					},
					"values": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type": "string",
							},
						},
						"description": "Matriz bidimensional de valores a escrever no intervalo (ex: [['Valor 1', 'Valor 2']]).",
					},
				},
				"required": []string{"spreadsheetId", "range", "values"},
			},
		},
		{
			"name":        "sheets_clear_range",
			"description": "Limpa todos os dados contidos em um intervalo específico sem deletar a estrutura da aba.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"spreadsheetId": map[string]any{
						"type":        "string",
						"description": "O ID da planilha.",
					},
					"range": map[string]any{
						"type":        "string",
						"description": "Intervalo a limpar (ex: 'Sheet1!A2:E50').",
					},
				},
				"required": []string{"spreadsheetId", "range"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteSheetsMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "google_sheets",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetSheetsMCPToolSpecs(),
		},
	}, nil
}

// -----------------------------------------------------------------------------
// MCP Tool Call Dispatcher (Executes calls made by the LLM)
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

	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, fmt.Errorf("autenticação Google Sheets MCP falhou: %w", err)
	}

	switch toolName {
	case "sheets_get_spreadsheet":
		sheetID, _ := args["spreadsheetId"].(string)
		if strings.TrimSpace(sheetID) == "" {
			return nil, fmt.Errorf("spreadsheetId é obrigatório")
		}

		fullURL := fmt.Sprintf("%s/%s", sheetsAPIBaseURL, url.PathEscape(sheetID))
		respBytes, _, err := googleHTTPRequest(ctx, token, "GET", fullURL, nil)
		if err != nil {
			return nil, err
		}

		var sheetMeta struct {
			SpreadsheetID string `json:"spreadsheetId"`
			Properties    struct {
				Title string `json:"title"`
			} `json:"properties"`
			Sheets []struct {
				Properties struct {
					SheetID int    `json:"sheetId"`
					Title   string `json:"title"`
					Index   int    `json:"index"`
					Grid    struct {
						RowCount    int `json:"rowCount"`
						ColumnCount int `json:"columnCount"`
					} `json:"gridProperties"`
				} `json:"properties"`
			} `json:"sheets"`
		}
		_ = json.Unmarshal(respBytes, &sheetMeta)

		sheetsList := make([]map[string]any, len(sheetMeta.Sheets))
		for i, s := range sheetMeta.Sheets {
			sheetsList[i] = map[string]any{
				"sheetId": s.Properties.SheetID,
				"title":   s.Properties.Title,
				"rows":    s.Properties.Grid.RowCount,
				"columns": s.Properties.Grid.ColumnCount,
			}
		}

		return map[string]any{
			"spreadsheetId": sheetMeta.SpreadsheetID,
			"title":         sheetMeta.Properties.Title,
			"sheets":        sheetsList,
		}, nil

	case "sheets_read_rows":
		sheetID, _ := args["spreadsheetId"].(string)
		rng, _ := args["range"].(string)
		if sheetID == "" || rng == "" {
			return nil, fmt.Errorf("spreadsheetId e range são obrigatórios")
		}

		fullURL := fmt.Sprintf("%s/%s/values/%s", sheetsAPIBaseURL, url.PathEscape(sheetID), url.PathEscape(rng))
		respBytes, _, err := googleHTTPRequest(ctx, token, "GET", fullURL, nil)
		if err != nil {
			return nil, err
		}

		var valResp struct {
			Range          string  `json:"range"`
			MajorDimension string  `json:"majorDimension"`
			Values         [][]any `json:"values"`
		}
		_ = json.Unmarshal(respBytes, &valResp)

		return map[string]any{
			"range":      valResp.Range,
			"rowCount":   len(valResp.Values),
			"values":     valResp.Values,
		}, nil

	case "sheets_append_row":
		sheetID, _ := args["spreadsheetId"].(string)
		rng, _ := args["range"].(string)
		if sheetID == "" || rng == "" {
			return nil, fmt.Errorf("spreadsheetId e range são obrigatórios")
		}

		var rowValues []any
		if rawVals, ok := args["values"].([]any); ok {
			rowValues = rawVals
		} else if strVals, ok := args["values"].([]string); ok {
			for _, s := range strVals {
				rowValues = append(rowValues, s)
			}
		}

		if len(rowValues) == 0 {
			return nil, fmt.Errorf("values não pode estar vazio")
		}

		payload := map[string]any{
			"values": [][]any{rowValues},
		}

		fullURL := fmt.Sprintf("%s/%s/values/%s:append?valueInputOption=USER_ENTERED", sheetsAPIBaseURL, url.PathEscape(sheetID), url.PathEscape(rng))
		respBytes, _, err := googleHTTPRequest(ctx, token, "POST", fullURL, payload)
		if err != nil {
			return nil, err
		}

		var appendResp map[string]any
		_ = json.Unmarshal(respBytes, &appendResp)

		return map[string]any{
			"status":   "row_appended",
			"response": appendResp,
		}, nil

	case "sheets_update_range":
		sheetID, _ := args["spreadsheetId"].(string)
		rng, _ := args["range"].(string)
		if sheetID == "" || rng == "" {
			return nil, fmt.Errorf("spreadsheetId e range são obrigatórios")
		}

		var matrix [][]any
		if rawMatrix, ok := args["values"].([]any); ok {
			for _, rowItem := range rawMatrix {
				if rowArr, ok := rowItem.([]any); ok {
					matrix = append(matrix, rowArr)
				} else {
					matrix = append(matrix, []any{rowItem})
				}
			}
		}

		payload := map[string]any{
			"values": matrix,
		}

		fullURL := fmt.Sprintf("%s/%s/values/%s?valueInputOption=USER_ENTERED", sheetsAPIBaseURL, url.PathEscape(sheetID), url.PathEscape(rng))
		respBytes, _, err := googleHTTPRequest(ctx, token, "PUT", fullURL, payload)
		if err != nil {
			return nil, err
		}

		var updateResp map[string]any
		_ = json.Unmarshal(respBytes, &updateResp)

		return map[string]any{
			"status":   "updated",
			"response": updateResp,
		}, nil

	case "sheets_clear_range":
		sheetID, _ := args["spreadsheetId"].(string)
		rng, _ := args["range"].(string)
		if sheetID == "" || rng == "" {
			return nil, fmt.Errorf("spreadsheetId e range são obrigatórios")
		}

		fullURL := fmt.Sprintf("%s/%s/values/%s:clear", sheetsAPIBaseURL, url.PathEscape(sheetID), url.PathEscape(rng))
		respBytes, _, err := googleHTTPRequest(ctx, token, "POST", fullURL, map[string]any{})
		if err != nil {
			return nil, err
		}

		var clearResp map[string]any
		_ = json.Unmarshal(respBytes, &clearResp)

		return map[string]any{
			"status":  "cleared",
			"range":   rng,
			"cleared": true,
		}, nil

	default:
		return nil, fmt.Errorf("ferramenta Google Sheets MCP desconhecida: '%s'", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("google_sheets", ExecuteMCPToolCall)
}
