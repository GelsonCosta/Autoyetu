package plan

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func setupPlanRegistry() {
	reg := node_definition.NewNodeRegistry()
	integrations.RegisterAll(reg)
}

func TestResolveCapabilityPrefersIntentVocabulary(t *testing.T) {
	setupPlanRegistry()

	cases := map[string]string{
		"NOTIFY_SLACK":       "SLACK_SEND_MESSAGE",
		"NOTIFY_SLACK_NOW":   "", // unknown intents must not silently resolve
		"LOGIC_IF":           "IF",
		"DATA_SHEETS_APPEND": "GOOGLE_SHEETS_APPEND_ROW",
		"TRIGGER_WEBHOOK":    "WEBHOOK_TRIGGER",
		"HTTP_REQUEST":       "HTTP_REQUEST",
		"slack_send_message": "SLACK_SEND_MESSAGE",
	}

	for capability, expected := range cases {
		got, ok := ResolveCapability(capability, "")
		if expected == "" {
			if ok {
				t.Errorf("ResolveCapability(%q) = %q, want no resolution", capability, got)
			}
			continue
		}
		if !ok {
			t.Errorf("ResolveCapability(%q) failed, want %q", capability, expected)
			continue
		}
		if got != expected {
			t.Errorf("ResolveCapability(%q) = %q, want %q", capability, got, expected)
		}
	}
}

func TestCapabilityCatalogIsDeterministic(t *testing.T) {
	setupPlanRegistry()

	first := CapabilityCatalog("")
	if len(first) == 0 {
		t.Fatal("expected a non-empty capability catalog")
	}

	for i := 1; i < len(first); i++ {
		if first[i-1].ID >= first[i].ID {
			t.Fatalf("catalog must be sorted by id, got %s before %s", first[i-1].ID, first[i].ID)
		}
	}

	for _, capability := range first {
		if !node_definition.IsTypeAllowed(capability.NodeType, "") {
			t.Errorf("capability %s resolves to unregistered type %s", capability.ID, capability.NodeType)
		}
	}
}

func TestBuilderMaterializesStepsDeterministically(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Explanation: "test",
		Steps: []Step{
			{ID: "s1", Capability: "TRIGGER_WEBHOOK", Purpose: "Receber dados"},
			{
				ID:           "s2",
				Capability:   "LOGIC_IF",
				Purpose:      "Validar",
				VariableName: "checkDados",
				Params: map[string]any{
					"condition": "webhook.body.ok == true",
				},
			},
			{ID: "s3", Capability: "NOTIFY_SLACK", Purpose: "Notificar", Params: map[string]any{"text": "olá"}},
		},
		Connections: []Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s2", To: "s3", Branch: "true"},
		},
	}

	graph, issues := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if graph == nil {
		t.Fatal("expected a graph")
	}
	for _, issue := range issues {
		if issue.IsBlocking() {
			t.Fatalf("unexpected blocking issue: %s", issue.Message)
		}
	}

	if graph.Nodes[0].Type != "WEBHOOK_TRIGGER" {
		t.Errorf("capability not resolved, got %s", graph.Nodes[0].Type)
	}
	if graph.Nodes[2].Type != "SLACK_SEND_MESSAGE" {
		t.Errorf("capability not resolved, got %s", graph.Nodes[2].Type)
	}

	// The IF keeps its declared variableName; missing ones are generated from the type.
	if graph.Nodes[1].Data["variableName"] != "checkDados" {
		t.Errorf("declared variableName must be preserved, got %v", graph.Nodes[1].Data["variableName"])
	}
	generated, _ := graph.Nodes[0].Data["variableName"].(string)
	if generated == "" {
		t.Error("expected a generated variableName for the trigger")
	}

	seen := map[string]bool{}
	for _, node := range graph.Nodes {
		name, _ := node.Data["variableName"].(string)
		if name == "" {
			t.Fatalf("node %s has no variableName", node.ID)
		}
		if seen[name] {
			t.Fatalf("duplicate variableName %s", name)
		}
		seen[name] = true

		if _, ok := node.Data["status"]; !ok {
			t.Errorf("node %s missing status", node.ID)
		}
		if _, ok := node.Data["label"]; !ok {
			t.Errorf("node %s missing label", node.ID)
		}
	}

	if len(graph.Edges) != 2 {
		t.Fatalf("expected 2 edges, got %d", len(graph.Edges))
	}
	if graph.Edges[1].SourceHandle != "true" {
		t.Errorf("branch must map to the source handle, got %s", graph.Edges[1].SourceHandle)
	}
}

func TestBuilderAppliesDescriptorDefaults(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Steps: []Step{
			{ID: "s1", Capability: "AI_AGENT", Purpose: "Agente"},
		},
	}

	graph, _ := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if graph == nil || len(graph.Nodes) != 1 {
		t.Fatal("expected a single node")
	}

	// systemMessage and userPrompt declare defaults and must be filled without an LLM round-trip.
	if value, _ := graph.Nodes[0].Data["userPrompt"].(string); value == "" {
		t.Error("expected userPrompt default to be applied")
	}
	if value, _ := graph.Nodes[0].Data["systemMessage"].(string); value == "" {
		t.Error("expected systemMessage default to be applied")
	}
}

func TestBuilderInfersLinearConnectionsWhenMissing(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Steps: []Step{
			{ID: "s1", Capability: "TRIGGER_MANUAL"},
			{ID: "s2", Capability: "HTTP_REQUEST", Params: map[string]any{"url": "https://x.pt"}},
			{ID: "s3", Capability: "NOTIFY_SLACK"},
		},
	}

	graph, issues := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if len(graph.Edges) != 2 {
		t.Fatalf("expected an inferred linear chain of 2 edges, got %d", len(graph.Edges))
	}

	found := false
	for _, issue := range issues {
		if !issue.IsBlocking() {
			found = true
		}
	}
	if !found {
		t.Error("expected a warning explaining that connections were inferred")
	}
}

func TestBuilderReportsUnknownCapability(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Steps: []Step{
			{ID: "s1", Capability: "TRIGGER_MANUAL"},
			{ID: "s2", Capability: "ENVIAR_WHATSAPP_PARA_CLIENTE"},
		},
	}

	graph, issues := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if graph == nil {
		t.Fatal("expected the builder to keep going with the remaining steps")
	}

	var blocking int
	for _, issue := range issues {
		if issue.IsBlocking() {
			blocking++
		}
	}
	if blocking == 0 {
		t.Fatal("expected a blocking issue for the unknown capability")
	}
}

func TestBuilderSupportsLegacyNodes(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Nodes: []Node{
			{ID: "n1", Type: "MANUAL_TRIGGER", Name: "Início", Data: map[string]any{"variableName": "manualTrigger1"}},
		},
	}

	graph, issues := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if graph == nil || len(graph.Nodes) != 1 {
		t.Fatal("expected the legacy contract to be materialized")
	}
	if len(issues) != 0 {
		t.Errorf("legacy drafts must not produce builder issues, got %v", issues)
	}
	if graph.Nodes[0].Type != "MANUAL_TRIGGER" {
		t.Errorf("legacy type must be preserved, got %s", graph.Nodes[0].Type)
	}
}

func TestBuilderDistributesMultiInputsForMerge(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Steps: []Step{
			{ID: "s1", Capability: "TRIGGER_MANUAL"},
			{ID: "s2", Capability: "CODE", Purpose: "Rota A"},
			{ID: "s3", Capability: "CODE", Purpose: "Rota B"},
			{ID: "s4", Capability: "MERGE", Purpose: "Juntar rotas"},
		},
		Connections: []Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s1", To: "s3", Branch: "main"},
			{From: "s2", To: "s4", Branch: "main"},
			{From: "s3", To: "s4", Branch: "main"},
		},
	}

	graph, issues := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if graph == nil {
		t.Fatalf("expected graph to build, issues: %v", issues)
	}

	// Filter edges entering the MERGE node s4
	mergeEdges := make([]domain.GeneratedEdge, 0)
	for _, edge := range graph.Edges {
		if edge.Target == "s4" {
			mergeEdges = append(mergeEdges, edge)
		}
	}

	if len(mergeEdges) != 2 {
		t.Fatalf("expected 2 edges entering MERGE, got %d", len(mergeEdges))
	}

	if mergeEdges[0].TargetHandle != "input_0" {
		t.Errorf("expected first edge into MERGE to have targetHandle 'input_0', got %q", mergeEdges[0].TargetHandle)
	}
	if mergeEdges[1].TargetHandle != "input_1" {
		t.Errorf("expected second edge into MERGE to have targetHandle 'input_1', got %q", mergeEdges[1].TargetHandle)
	}
}

func TestBuilderRespectsExplicitTargetPort(t *testing.T) {
	setupPlanRegistry()

	draft := &Draft{
		Steps: []Step{
			{ID: "s1", Capability: "TRIGGER_MANUAL"},
			{ID: "s2", Capability: "CODE", Purpose: "Rota A"},
			{ID: "s3", Capability: "CODE", Purpose: "Rota B"},
			{ID: "s4", Capability: "MERGE", Purpose: "Juntar rotas"},
		},
		Connections: []Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s1", To: "s3", Branch: "main"},
			{From: "s2", To: "s4", Branch: "main", TargetPort: "input_1"},
			{From: "s3", To: "s4", Branch: "main", TargetHandle: "input_0"},
		},
	}

	graph, issues := (&Builder{WorkspaceID: "ws-1"}).Build(draft)
	if graph == nil {
		t.Fatalf("expected graph to build, issues: %v", issues)
	}

	for _, edge := range graph.Edges {
		if edge.Source == "s2" && edge.Target == "s4" {
			if edge.TargetHandle != "input_1" {
				t.Errorf("expected s2 -> s4 to have targetHandle 'input_1', got %q", edge.TargetHandle)
			}
		}
		if edge.Source == "s3" && edge.Target == "s4" {
			if edge.TargetHandle != "input_0" {
				t.Errorf("expected s3 -> s4 to have targetHandle 'input_0', got %q", edge.TargetHandle)
			}
		}
	}
}


