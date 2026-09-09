package ai_agent

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestSubAgentRecursionLimit(t *testing.T) {
	// Setup context with agent depth = 5 (limit is 5)
	params := orchestrator.ExecutorParams{
		WorkflowID: "parent-wf",
		NodeID:     "agent-parent",
		Context: orchestrator.WorkflowContext{
			"__agentDepth": 5,
		},
	}

	toolDef := ToolDefinition{
		Name: "deep_agent",
		Type: "agent",
		NodeData: map[string]any{
			"mode":        "subworkflow",
			"workflowId":  "test-wf-123",
			"description": "Deep sub-agent",
		},
	}

	result, err := executeToolByName(context.Background(), "deep_agent", `{"query": "olá"}`, []ToolDefinition{toolDef}, params)
	if err == nil {
		t.Fatalf("esperava erro de limite de profundidade de agentes recursivos, obtido sucesso: %v", result)
	}
	if !strings.Contains(err.Error(), "limite de recursão") {
		t.Errorf("mensagem de erro inesperada: %v", err)
	}
}

func TestSubAgentCycleDetection(t *testing.T) {
	// Active agents already contains "agent-a"
	activeAgents := map[string]bool{"agent-a": true}
	params := orchestrator.ExecutorParams{
		WorkflowID: "wf-1",
		NodeID:     "node-1",
		Context: orchestrator.WorkflowContext{
			"__activeAgents": activeAgents,
		},
	}

	toolDef := ToolDefinition{
		Name: "agent-a",
		Type: "agent",
		NodeData: map[string]any{
			"name":        "agent-a",
			"mode":        "subworkflow",
			"workflowId":  "wf-a",
			"description": "Agent A",
		},
	}

	result, err := executeToolByName(context.Background(), "agent-a", `{"query": "fazer loop"}`, []ToolDefinition{toolDef}, params)
	if err == nil {
		t.Fatalf("esperava erro de detecção de ciclo entre agentes, obtido sucesso: %v", result)
	}
	if !strings.Contains(err.Error(), "ciclo infinito detectado") {
		t.Errorf("mensagem de erro inesperada: %v", err)
	}
}

func TestSubAgentSubWorkflowExecution(t *testing.T) {
	// Register mock sync runner
	calledWorkflowID := ""
	var capturedContext orchestrator.WorkflowContext

	orchestrator.SetGlobalWorkflowSyncRunner(func(
		ctx context.Context,
		workflowID string,
		initialContext orchestrator.WorkflowContext,
		parentParams orchestrator.ExecutorParams,
	) (orchestrator.WorkflowContext, error) {
		calledWorkflowID = workflowID
		capturedContext = initialContext
		return orchestrator.WorkflowContext{
			"called_by_agent_trigger": map[string]any{
				"query": "qual é a capital de Angola?",
			},
			"final_result": map[string]any{
				"output": "A capital de Angola é Luanda.",
			},
		}, nil
	})

	params := orchestrator.ExecutorParams{
		WorkflowID: "parent-wf-001",
		NodeID:     "supervisor-node",
		Context:    orchestrator.WorkflowContext{},
	}

	toolDef := ToolDefinition{
		Name: "geography_specialist",
		Type: "agent",
		NodeData: map[string]any{
			"mode":        "subworkflow",
			"workflowId":  "sub-wf-geo",
			"description": "Especialista em geografia",
		},
	}

	res, err := executeToolByName(
		context.Background(),
		"geography_specialist",
		`{"query": "qual é a capital de Angola?", "context": "pergunta rápida"}`,
		[]ToolDefinition{toolDef},
		params,
	)
	if err != nil {
		t.Fatalf("falha ao executar sub-agente via sub-workflow: %v", err)
	}

	if calledWorkflowID != "sub-wf-geo" {
		t.Errorf("workflowId esperado 'sub-wf-geo', obtido '%s'", calledWorkflowID)
	}

	if capturedContext["query"] != "qual é a capital de Angola?" {
		t.Errorf("query inesperada no sub-workflow: %v", capturedContext["query"])
	}

	resStr, ok := res.(string)
	if !ok || !strings.Contains(resStr, "Luanda") {
		t.Errorf("output inesperado: %v (tipo %T)", res, res)
	}
}
