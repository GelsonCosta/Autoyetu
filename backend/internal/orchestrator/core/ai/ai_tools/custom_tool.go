package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Custom Node as Tool
// -----------------------------------------------------------------------------

func GetCustomToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_CUSTOM",
		DisplayName:    "Custom Tool (Node as Tool)",
		Description:    "Disponibiliza qualquer ação ou nó existente do Autoyetu como uma ferramenta acionável pelo AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "custom", "action", "function"},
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
				Placeholder: "e.g. send_telegram_alert ou fetch_sales_data",
				Description: "Identificador da ferramenta para o modelo de IA (apenas letras, números e underlines).",
			},
			{
				DisplayName: "Tool Description / Instructions",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Descreva com clareza o que esta ferramenta faz e quando o agente deve usá-la...",
				Description: "Instruções que o LLM lerá para decidir se e quando acionar esta ferramenta.",
			},
			{
				DisplayName: "Target Action Node Type",
				Name:        "targetNodeType",
				Type:        "string",
				Placeholder: "e.g. TELEGRAM_SEND_MESSAGE ou GOOGLE_SHEETS_APPEND_ROW",
				Description: "Tipo do nó do Autoyetu que será executado quando o agente chamar esta ferramenta.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom Tool
// -----------------------------------------------------------------------------

func ExecuteCustomTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "custom_tool"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	targetType := getString(params.Data, "targetNodeType", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":         params.NodeID,
			"type":           "custom",
			"name":           name,
			"description":    desc,
			"targetNodeType": targetType,
			"nodeData":       params.Data,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}
