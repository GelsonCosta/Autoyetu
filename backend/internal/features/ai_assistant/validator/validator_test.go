package validator

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestValidatorHealsHandlesAndNodes(t *testing.T) {
	v := NewGraphValidator()

	graph := &domain.GeneratedWorkflowGraph{
		Explanation:      "Test graph",
		ArchitectureType: domain.ArchDeterministic,
		Nodes: []domain.GeneratedNode{
			{
				ID:   "n1",
				Type: "IF", // should heal to IF_CONDITION
				Name: "Condition",
			},
			{
				ID:   "n2",
				Type: "GOOGLE_SHEETS_APPEND_ROW",
				Name: "Sheets",
			},
			{
				ID:   "n3",
				Type: "SLACK_SEND_MESSAGE",
				Name: "Slack",
			},
		},
		Edges: []domain.GeneratedEdge{
			{
				Source:       "n1",
				Target:       "n2",
				SourceHandle: "yes",   // should heal to "true"
				TargetHandle: "input", // should heal to "main"
			},
			{
				Source:       "n1",
				Target:       "n3",
				SourceHandle: "false_case", // should heal to "false"
				TargetHandle: "",           // should heal to "main"
			},
			{
				Source: "n1",
				Target: "non_existent", // should be pruned
			},
		},
	}

	err := v.ValidateAndHeal(graph, "ws-123")
	if err != nil {
		t.Fatalf("validation error: %v", err)
	}

	// 1. Check healed node type (in Autoyetu the registered type is "IF")
	if graph.Nodes[0].Type != "IF" {
		t.Errorf("expected IF to heal to IF, got %s", graph.Nodes[0].Type)
	}

	// 2. Check variableName assignment
	if graph.Nodes[0].Data["variableName"] == nil {
		t.Errorf("expected variableName to be generated")
	}

	// 3. Check healed edge handles
	if len(graph.Edges) != 2 {
		t.Fatalf("expected 2 valid edges after pruning non_existent, got %d", len(graph.Edges))
	}

	if graph.Edges[0].SourceHandle != "true" || graph.Edges[0].TargetHandle != "main" {
		t.Errorf("expected edge[0] (true -> main), got (%s -> %s)", graph.Edges[0].SourceHandle, graph.Edges[0].TargetHandle)
	}

	if graph.Edges[1].SourceHandle != "false" || graph.Edges[1].TargetHandle != "main" {
		t.Errorf("expected edge[1] (false -> main), got (%s -> %s)", graph.Edges[1].SourceHandle, graph.Edges[1].TargetHandle)
	}
}

func TestValidatorHealsAIAgentHandles(t *testing.T) {
	v := NewGraphValidator()

	graph := &domain.GeneratedWorkflowGraph{
		Explanation:      "Agent test",
		ArchitectureType: domain.ArchAgentic,
		Nodes: []domain.GeneratedNode{
			{ID: "agent", Type: "AI_AGENT", Name: "Supervisor"},
			{ID: "model", Type: "GEMINI_CHAT_MODEL", Name: "Gemini"},
			{ID: "tool", Type: "AI_AGENT", Name: "SubAgent"},
		},
		Edges: []domain.GeneratedEdge{
			{
				Source:       "model",
				Target:       "agent",
				SourceHandle: "main", // should heal to "model"
				TargetHandle: "main", // should heal to "model"
			},
			{
				Source:       "tool",
				Target:       "agent",
				SourceHandle: "main", // should heal to "tool"
				TargetHandle: "tool", // should heal to "tools"
			},
		},
	}

	if err := v.ValidateAndHeal(graph, "ws-123"); err != nil {
		t.Fatalf("validation error: %v", err)
	}

	if graph.Edges[0].SourceHandle != "model" || graph.Edges[0].TargetHandle != "model" {
		t.Errorf("expected model edge to heal to model -> model, got %s -> %s", graph.Edges[0].SourceHandle, graph.Edges[0].TargetHandle)
	}

	if graph.Edges[1].SourceHandle != "tool" || graph.Edges[1].TargetHandle != "tools" {
		t.Errorf("expected tool edge to heal to tool -> tools, got %s -> %s", graph.Edges[1].SourceHandle, graph.Edges[1].TargetHandle)
	}
}

func TestValidatorInvertsSubNodeEdgeDirection(t *testing.T) {
	v := NewGraphValidator()

	// Inverted case: the model emitted Agent -> Model instead of Model -> Agent
	graph := &domain.GeneratedWorkflowGraph{
		Explanation:      "Agent inverted test",
		ArchitectureType: domain.ArchAgentic,
		Nodes: []domain.GeneratedNode{
			{ID: "agent", Type: "AI_AGENT", Name: "Supervisor"},
			{ID: "model", Type: "OPENAI_CHAT_MODEL", Name: "OpenAI"},
		},
		Edges: []domain.GeneratedEdge{
			{
				Source:       "agent",
				Target:       "model",
				SourceHandle: "model",
				TargetHandle: "model",
			},
		},
	}

	if err := v.ValidateAndHeal(graph, "ws-123"); err != nil {
		t.Fatalf("validation error: %v", err)
	}

	// Inverted edges should be flipped so sub-nodes are Source and Agent is Target
	for _, e := range graph.Edges {
		if e.Target != graph.Nodes[0].ID {
			t.Errorf("expected target to be agent (%s), got %s", graph.Nodes[0].ID, e.Target)
		}
	}
}

// TestValidatorKeepsInlineSpecialistAsTool guards the inline multi-agent topology: a specialist is
// an AI_AGENT feeding another AI_AGENT's tool socket, so the edge must keep its direction — the
// polarity inversion only applies to genuine sub-nodes such as models and memories.
func TestValidatorKeepsInlineSpecialistAsTool(t *testing.T) {
	v := NewGraphValidator()

	graph := &domain.GeneratedWorkflowGraph{
		Explanation:      "Inline multi-agent",
		ArchitectureType: domain.ArchMultiAgent,
		Nodes: []domain.GeneratedNode{
			{ID: "supervisor", Type: "AI_AGENT", Name: "Supervisor"},
			{ID: "specialist", Type: "AI_AGENT", Name: "Especialista"},
		},
		Edges: []domain.GeneratedEdge{
			{
				Source:       "specialist",
				Target:       "supervisor",
				SourceHandle: "tool",
				TargetHandle: "main", // must heal to "tools"
			},
		},
	}

	if err := v.ValidateAndHeal(graph, "ws-123"); err != nil {
		t.Fatalf("validation error: %v", err)
	}

	// The validator rewrites placeholder ids into UUIDs, so the direction is asserted through the
	// node names instead of the ids declared above.
	idsByName := make(map[string]string, len(graph.Nodes))
	for _, node := range graph.Nodes {
		idsByName[node.Name] = node.ID
	}

	edge := graph.Edges[0]
	if edge.Source != idsByName["Especialista"] || edge.Target != idsByName["Supervisor"] {
		t.Fatalf("a ligação do especialista não pode ser invertida: %s -> %s", edge.Source, edge.Target)
	}
	if edge.SourceHandle != "tool" || edge.TargetHandle != "tools" {
		t.Errorf("esperava tool -> tools, obtido %s -> %s", edge.SourceHandle, edge.TargetHandle)
	}
}

func TestValidatorEnsureTrigger(t *testing.T) {
	v := NewGraphValidator()

	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "agent", Type: "AI_AGENT", Name: "Supervisor"},
			{ID: "model", Type: "OPENAI_CHAT_MODEL", Name: "OpenAI"},
		},
		Edges: []domain.GeneratedEdge{},
	}

	v.EnsureTrigger(graph)
	if err := v.ValidateAndHeal(graph, "ws-123"); err != nil {
		t.Fatalf("validation error: %v", err)
	}

	// 1. Should have injected MANUAL_TRIGGER as first node
	if graph.Nodes[0].Type != "MANUAL_TRIGGER" {
		t.Errorf("expected first node to be MANUAL_TRIGGER, got %s", graph.Nodes[0].Type)
	}

	// 2. Should have connected MANUAL_TRIGGER to AI_AGENT
	var triggerToAgentEdge bool
	for _, e := range graph.Edges {
		if e.Source == graph.Nodes[0].ID && e.Target == graph.Nodes[1].ID {
			triggerToAgentEdge = true
			break
		}
	}
	if !triggerToAgentEdge {
		t.Errorf("expected edge from MANUAL_TRIGGER to AI_AGENT")
	}

	// 3. Zero-edge healing should have automatically connected OPENAI_CHAT_MODEL to AI_AGENT
	var modelToAgentEdge bool
	for _, e := range graph.Edges {
		if e.Source == graph.Nodes[2].ID && e.Target == graph.Nodes[1].ID && e.SourceHandle == "model" && e.TargetHandle == "model" {
			modelToAgentEdge = true
			break
		}
	}
	if !modelToAgentEdge {
		t.Errorf("expected zero-edge healing to connect OPENAI_CHAT_MODEL to AI_AGENT")
	}
}

func TestValidatorHealsMergeTargetHandles(t *testing.T) {
	reg := node_definition.NewNodeRegistry()
	reg.Register(node_definition.MergeNodeDescriptor, nil)
	node_definition.SetGlobalRegistry(reg)

	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "trigger", Type: "MANUAL_TRIGGER"},
			{ID: "branch_a", Type: "CODE"},
			{ID: "branch_b", Type: "CODE"},
			{ID: "merge", Type: "MERGE"},
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "trigger", Target: "branch_a", SourceHandle: "main", TargetHandle: "main"},
			{ID: "e2", Source: "trigger", Target: "branch_b", SourceHandle: "main", TargetHandle: "main"},
			// Both edges arrive with "main" which does not exist on MERGE
			{ID: "e3", Source: "branch_a", Target: "merge", SourceHandle: "main", TargetHandle: "main"},
			{ID: "e4", Source: "branch_b", Target: "merge", SourceHandle: "main", TargetHandle: "main"},
		},
	}

	validator := NewGraphValidator()
	if err := validator.ValidateAndHeal(graph, "ws-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var mergeID string
	for _, n := range graph.Nodes {
		if n.Type == "MERGE" {
			mergeID = n.ID
			break
		}
	}

	var mergeEdges []domain.GeneratedEdge
	for _, e := range graph.Edges {
		if e.Target == mergeID {
			mergeEdges = append(mergeEdges, e)
		}
	}

	if len(mergeEdges) != 2 {
		t.Fatalf("expected 2 edges targeting merge, got %d", len(mergeEdges))
	}

	if mergeEdges[0].TargetHandle != "input_0" {
		t.Errorf("expected first edge to have targetHandle 'input_0', got %q", mergeEdges[0].TargetHandle)
	}
	if mergeEdges[1].TargetHandle != "input_1" {
		t.Errorf("expected second edge to have targetHandle 'input_1', got %q", mergeEdges[1].TargetHandle)
	}

	// Validate should report 0 issues on targetHandle
	issues := validator.Validate(graph, "ws-1")
	for _, issue := range issues {
		if issue.Field == "targetHandle" {
			t.Errorf("did not expect targetHandle issue after healing, got: %v", issue)
		}
	}
}

func TestValidateEdgesRejectsInvalidTargetHandle(t *testing.T) {
	reg := node_definition.NewNodeRegistry()
	reg.Register(node_definition.MergeNodeDescriptor, nil)
	node_definition.SetGlobalRegistry(reg)

	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "trigger", Type: "MANUAL_TRIGGER"},
			{ID: "merge", Type: "MERGE"},
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "trigger", Target: "merge", SourceHandle: "main", TargetHandle: "invalid_socket"},
		},
	}

	validator := NewGraphValidator()
	issues := validator.Validate(graph, "ws-1")

	var found bool
	for _, issue := range issues {
		if issue.Field == "targetHandle" && issue.NodeID == "merge" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected validation issue for invalid targetHandle on MERGE node, got %v", issues)
	}
}

func TestValidateMergeDeadlocksCatchesExclusiveSwitchBranches(t *testing.T) {
	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "trigger", Type: "MANUAL_TRIGGER"},
			{ID: "switch", Type: "SWITCH", Data: map[string]any{
				"cases": []any{map[string]any{"name": "case_0", "value": "A"}, map[string]any{"name": "case_1", "value": "B"}},
			}},
			{ID: "branch_a", Type: "CODE"},
			{ID: "branch_b", Type: "CODE"},
			{ID: "merge", Type: "MERGE"},
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "trigger", Target: "switch", SourceHandle: "main", TargetHandle: "main"},
			{ID: "e2", Source: "switch", Target: "branch_a", SourceHandle: "case_0", TargetHandle: "main"},
			{ID: "e3", Source: "switch", Target: "branch_b", SourceHandle: "case_1", TargetHandle: "main"},
			{ID: "e4", Source: "branch_a", Target: "merge", SourceHandle: "main", TargetHandle: "input_0"},
			{ID: "e5", Source: "branch_b", Target: "merge", SourceHandle: "main", TargetHandle: "input_1"},
		},
	}

	validator := NewGraphValidator()
	issues := validator.Validate(graph, "ws-1")

	var deadlockFound bool
	for _, issue := range issues {
		if issue.Code == "MERGE_EXCLUSIVE_BRANCH_DEADLOCK" && issue.NodeID == "merge" {
			deadlockFound = true
			break
		}
	}
	if !deadlockFound {
		t.Fatalf("expected MERGE_EXCLUSIVE_BRANCH_DEADLOCK error, got: %v", issues)
	}
}


