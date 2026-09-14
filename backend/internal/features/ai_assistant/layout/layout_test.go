package layout

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

func TestLayoutEnginePositionsNodes(t *testing.T) {
	le := NewLayoutEngine()

	nodes := []domain.GeneratedNode{
		{ID: "trig", Type: "WEBHOOK_TRIGGER", Name: "Webhook"},
		{ID: "agent", Type: "AI_AGENT", Name: "Supervisor"},
		{ID: "model", Type: "GEMINI_CHAT_MODEL", Name: "Gemini"},
		{ID: "subagent", Type: "AI_AGENT", Name: "SubAgent"},
	}

	edges := []domain.GeneratedEdge{
		{Source: "trig", Target: "agent", SourceHandle: "main", TargetHandle: "main"},
		{Source: "model", Target: "agent", SourceHandle: "model", TargetHandle: "model"},
		{Source: "subagent", Target: "agent", SourceHandle: "tool", TargetHandle: "tools"},
	}

	layouted, err := le.ApplyLayout(nodes, edges)
	if err != nil {
		t.Fatalf("layout error: %v", err)
	}

	nodeMap := make(map[string]domain.GeneratedNode)
	for _, n := range layouted {
		nodeMap[n.ID] = n
	}

	// 1. Trigger should be to the left of the agent
	if nodeMap["trig"].Position.X >= nodeMap["agent"].Position.X {
		t.Errorf("trigger X (%f) should be less than agent X (%f)", nodeMap["trig"].Position.X, nodeMap["agent"].Position.X)
	}

	// 2. Sub-nodes (model, subagent) should be located below the agent (Y > agentY)
	agentY := nodeMap["agent"].Position.Y
	if nodeMap["model"].Position.Y <= agentY {
		t.Errorf("model Y (%f) should be below agent Y (%f)", nodeMap["model"].Position.Y, agentY)
	}
	if nodeMap["subagent"].Position.Y <= agentY {
		t.Errorf("subagent Y (%f) should be below agent Y (%f)", nodeMap["subagent"].Position.Y, agentY)
	}
}

// TestLayoutEnginePlacesNestedSpecialistSatellites locks the fix for a specialist's own sub-nodes.
//
// An inline specialist is itself a sub-node of the supervisor, so its model and memory can only be
// placed once the specialist has been positioned. Resolving the groups in map order used to read
// the specialist's default position and drop its model at the origin — left of everything.
func TestLayoutEnginePlacesNestedSpecialistSatellites(t *testing.T) {
	le := NewLayoutEngine()

	// Run several times: the bug depended on Go's randomised map iteration order.
	for attempt := 0; attempt < 20; attempt++ {
		nodes := []domain.GeneratedNode{
			{ID: "trig", Type: "MANUAL_TRIGGER", Name: "Trigger"},
			{ID: "agent", Type: "AI_AGENT", Name: "Supervisor"},
			{ID: "subagent", Type: "AI_AGENT", Name: "Especialista"},
			{ID: "submodel", Type: "DEEPSEEK_CHAT_MODEL", Name: "Modelo do especialista"},
			{ID: "submemory", Type: "AI_MEMORY_WINDOW_BUFFER", Name: "Memória do especialista"},
		}

		edges := []domain.GeneratedEdge{
			{Source: "trig", Target: "agent", SourceHandle: "main", TargetHandle: "main"},
			{Source: "subagent", Target: "agent", SourceHandle: "tool", TargetHandle: "tools"},
			{Source: "submodel", Target: "subagent", SourceHandle: "model", TargetHandle: "model"},
			{Source: "submemory", Target: "subagent", SourceHandle: "memory", TargetHandle: "memory"},
		}

		layouted, err := le.ApplyLayout(nodes, edges)
		if err != nil {
			t.Fatalf("layout error: %v", err)
		}

		nodeMap := make(map[string]domain.GeneratedNode)
		for _, n := range layouted {
			nodeMap[n.ID] = n
		}

		agent := nodeMap["agent"].Position
		specialist := nodeMap["subagent"].Position

		if specialist.Y <= agent.Y {
			t.Fatalf("o especialista (%v) tem de ficar abaixo do supervisor (%v)", specialist, agent)
		}

		for _, id := range []string{"submodel", "submemory"} {
			sub := nodeMap[id].Position
			if sub.Y <= specialist.Y {
				t.Fatalf("%s (%v) tem de ficar abaixo do especialista (%v)", id, sub, specialist)
			}
			// Centred under the specialist, not stranded at the canvas origin.
			if offset := sub.X - specialist.X; offset < -150 || offset > 150 {
				t.Fatalf("%s X (%f) está longe do especialista X (%f)", id, sub.X, specialist.X)
			}
		}
	}
}
