package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Code / Calculator Tool
// -----------------------------------------------------------------------------

func GetCodeToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_CODE",
		DisplayName:    "Code Tool (JavaScript)",
		Description:    "Permite ao AI Agent executar scripts e transformações personalizadas em JavaScript sob demanda.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "code", "javascript", "script"},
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
				Default:     "execute_code",
				Placeholder: "execute_code",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Executes a calculation or JavaScript code snippet with the given input arguments.",
			},
			{
				DisplayName: "JavaScript Code",
				Name:        "code",
				Type:        "javascript",
				Required:    true,
				Default:     "// args is provided by the AI Agent\nconst { a, b, operation } = args;\nif (operation === 'add') return a + b;\nif (operation === 'multiply') return a * b;\nreturn { result: a + b };",
				Description: "Script JavaScript executado em sandbox rápida (recebe `args` como parâmetros do LLM).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Code Tool
// -----------------------------------------------------------------------------

func ExecuteCodeTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "execute_code"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	code := getString(params.Data, "code", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":      params.NodeID,
			"type":        "code",
			"name":        name,
			"description": desc,
			"code":        code,
		},
	}, nil
}
