package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Dynamic HTTP Tool
// -----------------------------------------------------------------------------

func GetHTTPToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_HTTP",
		DisplayName:    "HTTP Request Tool",
		Description:    "Permite ao AI Agent realizar consultas e chamadas HTTP REST a APIs externas com base em parâmetros gerados pela IA.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "http", "api", "rest", "fetch"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "fetch_api_data",
				Placeholder: "fetch_api_data",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Queries external API endpoint and returns JSON response for the given query parameter.",
			},
			{
				DisplayName: "Base URL / Endpoint Template",
				Name:        "url",
				Type:        "string",
				Required:    true,
				Placeholder: "https://api.example.com/v1/search?q={{ query }}",
				Description: "URL da API. Pode conter variáveis como `{{ query }}` ou `{{ id }}` que o LLM preencherá.",
			},
			{
				DisplayName: "HTTP Method",
				Name:        "method",
				Type:        "options",
				Default:     "GET",
				Options: []node_definition.OptionValue{
					{Name: "GET", Value: "GET"},
					{Name: "POST", Value: "POST"},
					{Name: "PUT", Value: "PUT"},
					{Name: "DELETE", Value: "DELETE"},
					{Name: "PATCH", Value: "PATCH"},
				},
			},
			{
				DisplayName: "Headers (JSON Template)",
				Name:        "headers",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3, "editor": "json"},
				Default:     "{\n  \"Content-Type\": \"application/json\"\n}",
				Description: "Cabeçalhos HTTP opcionais (ex: Authorization). Suporta `{{ variaveis }}`.",
			},
			{
				DisplayName: "Query Parameters (JSON Template)",
				Name:        "queryParams",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2, "editor": "json"},
				Placeholder: "{\n  \"q\": \"{{ query }}\"\n}",
				Description: "Parâmetros de URL adicionais preenchidos dinamicamente pela IA.",
			},
			{
				DisplayName: "Request Body (JSON Template)",
				Name:        "body",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4, "editor": "json"},
				Placeholder: "{\n  \"query\": \"{{ search_query }}\"\n}",
				Description: "Corpo da requisição JSON para métodos POST/PUT/PATCH.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Dynamic HTTP Tool
// -----------------------------------------------------------------------------

func ExecuteHTTPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "fetch_api_data"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	urlTemplate := getString(params.Data, "url", "")
	method := getString(params.Data, "method", "GET")
	headers := getString(params.Data, "headers", "")
	queryParams := getString(params.Data, "queryParams", "")
	body := getString(params.Data, "body", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":      params.NodeID,
			"type":        "http",
			"name":        name,
			"description": desc,
			"url":         urlTemplate,
			"method":      method,
			"headers":     headers,
			"queryParams": queryParams,
			"body":        body,
		},
	}, nil
}
