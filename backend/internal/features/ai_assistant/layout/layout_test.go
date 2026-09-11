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
		{ID: "subagent", Type: "AI_TOOL_AGENT", Name: "SubAgent"},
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
