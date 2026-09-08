package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Sub-Workflow as Tool
// -----------------------------------------------------------------------------

func GetWorkflowToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_WORKFLOW",
		DisplayName:    "Sub-Workflow as Tool",
		Description:    "Permite ao AI Agent disparar outro workflow completo como uma função e receber seu resultado.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "workflow", "subworkflow", "call"},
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
				Placeholder: "execute_approval_flow",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Placeholder: "Executes the internal approval workflow when a purchase exceeds budget...",
			},
			{
				DisplayName: "Workflow ID",
				Name:        "workflowId",
				Type:        "string",
				Required:    true,
				Placeholder: "UUID do workflow alvo",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Sub-Workflow as Tool
// -----------------------------------------------------------------------------

func ExecuteWorkflowTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "execute_workflow"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	wfID := getString(params.Data, "workflowId", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":      params.NodeID,
			"type":        "workflow",
			"name":        name,
			"description": desc,
			"workflowId":  wfID,
		},
	}, nil
}
