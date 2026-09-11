package ai_assistant

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestServiceProcessChatStreamDeterministic(t *testing.T) {
	// Initialize global registry with builtins
	reg := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(reg)

	service := NewService(nil)

	req := domain.AssistantChatRequest{
		Prompt:      "Criar automação que recebe webhook, valida no IF e salva no Google Sheets",
		WorkspaceID: "ws-test",
		AutoApply:   true,
	}

	eventChan := make(chan domain.StreamEvent, 100)
	err := service.ProcessChatStream(context.Background(), 1, req, eventChan)
	if err != nil {
		t.Fatalf("process chat stream error: %v", err)
	}

	events := make([]domain.StreamEvent, 0)
	for ev := range eventChan {
		events = append(events, ev)
	}

	if len(events) == 0 {
		t.Fatalf("expected stream events to be emitted, got 0")
	}

	// Verify that thinking, plan_ready, node_added, edge_added, and completed events were emitted
	hasThinking := false
	hasPlanReady := false
	hasNodeAdded := false
	hasEdgeAdded := false
	hasCompleted := false

	for _, ev := range events {
		switch ev.Type {
		case domain.EventThinking:
			hasThinking = true
		case domain.EventPlanReady:
			hasPlanReady = true
		case domain.EventNodeAdded:
			hasNodeAdded = true
		case domain.EventEdgeAdded:
			hasEdgeAdded = true
		case domain.EventCompleted:
			hasCompleted = true
		}
	}

	if !hasThinking || !hasPlanReady || !hasNodeAdded || !hasEdgeAdded || !hasCompleted {
		t.Errorf("missing event types: thinking=%v, planReady=%v, nodeAdded=%v, edgeAdded=%v, completed=%v",
			hasThinking, hasPlanReady, hasNodeAdded, hasEdgeAdded, hasCompleted)
	}

	// Verify all nodes have unique, valid variable names
	varNameMap := make(map[string]bool)
	for _, ev := range events {
		if ev.Type == domain.EventNodeAdded {
			node := ev.Payload.(domain.GeneratedNode)
			vName, ok := node.Data["variableName"].(string)
			if !ok || vName == "" {
				t.Errorf("node %s has empty variableName", node.Name)
			}
			if varNameMap[vName] {
				t.Errorf("duplicate variableName detected: %s", vName)
			}
			varNameMap[vName] = true
		}
	}
}

func TestServiceProcessChatStreamMultiAgent(t *testing.T) {
	reg := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(reg)

	service := NewService(nil)

	req := domain.AssistantChatRequest{
		Prompt:      "Criar sistema multi-agente com supervisor e sub-agente especialista inline",
		WorkspaceID: "ws-test",
	}

	eventChan := make(chan domain.StreamEvent, 100)
	err := service.ProcessChatStream(context.Background(), 1, req, eventChan)
	if err != nil {
		t.Fatalf("process multi-agent chat stream error: %v", err)
	}

	var completedGraph *domain.GeneratedWorkflowGraph
	for ev := range eventChan {
		if ev.Type == domain.EventCompleted {
			if g, ok := ev.Payload.(domain.GeneratedWorkflowGraph); ok {
				completedGraph = &g
			}
		}
	}

	if completedGraph == nil {
		t.Fatalf("expected EventCompleted with GeneratedWorkflowGraph")
	}

	if completedGraph.ArchitectureType != domain.ArchMultiAgentInline && completedGraph.ArchitectureType != domain.ArchMultiAgentSubWorkflow {
		t.Errorf("expected multi-agent architecture, got %s", completedGraph.ArchitectureType)
	}
}
