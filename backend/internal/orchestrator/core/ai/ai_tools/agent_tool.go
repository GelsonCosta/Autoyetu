package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for AI Agent as Tool (Multi-Agent Sub-Agent)
// -----------------------------------------------------------------------------

func GetAgentToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_AGENT",
		DisplayName:    "AI Agent Tool",
		Description:    "Permite ao AI Agent delegar tarefas complexas para um Sub-Agente especialista com workflow ou modelo e ferramentas próprias (estilo n8n).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_agent",
		GroupID:        "agents",
		Tags:           []string{"ai", "agent", "subagent", "multi-agent", "supervisor", "tool"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
			{Name: "tools", Type: "ai_tool"},
			{Name: "memory", Type: "ai_memory"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name (Function Name)",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "specialist_agent",
				Placeholder: "e.g. pesquisador_drive, analista_financeiro",
				Description: "Nome técnico da ferramenta exposta ao modelo supervisor (sem espaços ou caracteres especiais).",
			},
			{
				DisplayName: "Tool Description (When to Call)",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Descreva com clareza o que este sub-agente faz e em quais situações o agente principal deve chamá-lo...",
				Description: "Explicação crucial para o raciocínio do modelo de linguagem supervisor decidir quando delegar a este sub-agente.",
			},
			{
				DisplayName: "Modo do Sub-Agente",
				Name:        "mode",
				Type:        "options",
				Default:     "subworkflow",
				Options: []node_definition.OptionValue{
					{Name: "Sub-Workflow Isolado (Clean UI)", Value: "subworkflow"},
				},
				Description: "Sub-agentes correm sempre num sub-workflow isolado, mantendo o canvas principal limpo e modular.",
			},
			{
				DisplayName: "Sub-Workflow do Especialista",
				Name:        "workflowId",
				Type:        "string",
				Placeholder: "Selecione um workflow iniciado por 'Called by Agent'",
				Description: "ID do workflow iniciado pelo trigger 'Called by Agent'. A lista mostra apenas workflows elegíveis.",
				// Consumed by the editor: restricts the workflow picker to workflows that start with
				// CALLED_BY_AGENT_TRIGGER, so a supervisor cannot delegate to a workflow that is not
				// callable by an agent.
				TypeOptions: map[string]any{"onlyAgentCallable": true},
			},
			{
				DisplayName: "System Instructions / Persona (Fallback)",
				Name:        "systemMessage",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Default:     "Você é um agente especialista autônomo e altamente preciso. Resolva a solicitação com excelência.",
				Description: "Instruções específicas para o sub-agente, usadas quando o sub-workflow não define a sua própria persona.",
			},
			{
				DisplayName: "Max Iterations",
				Name:        "maxIterations",
				Type:        "number",
				Default:     8,
				Description: "Número máximo de passos de raciocínio deste sub-agente por chamada.",
			},
			{
				DisplayName: "Timeout (Segundos)",
				Name:        "timeout",
				Type:        "number",
				Default:     180,
				Description: "Tempo limite máximo para a execução deste sub-agente.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for AI Agent Tool
// -----------------------------------------------------------------------------

func ExecuteAgentTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(maputil.GetString(params.Data, "name", "specialist_agent"), params.Context)
	desc, _ := template.Render(maputil.GetString(params.Data, "description", "Agente especialista autônomo."), params.Context)
	mode := maputil.GetString(params.Data, "mode", "subworkflow")
	wfID := maputil.GetString(params.Data, "workflowId", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":         params.NodeID,
			"type":           "agent",
			"name":           name,
			"description":    desc,
			"mode":           mode,
			"workflowId":     wfID,
			"nodeData":       params.Data,
			"targetNodeType": "AI_TOOL_AGENT",
		},
	}, nil
}
