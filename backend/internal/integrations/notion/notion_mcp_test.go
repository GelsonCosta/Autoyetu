package notion_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/integrations/notion"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestNotionMCPRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	notion.RegisterWithIcon(registry, "icon-url")

	desc, ok := registry.GetDescriptor("AI_TOOL_MCP_NOTION")
	if !ok {
		t.Fatalf("expected AI_TOOL_MCP_NOTION to be registered in node registry")
	}

	if desc.Type != "AI_TOOL_MCP_NOTION" {
		t.Errorf("expected type AI_TOOL_MCP_NOTION, got %s", desc.Type)
	}
	if len(desc.Inputs) != 0 {
		t.Errorf("expected 0 inputs (exclusive to agent tool port), got %d", len(desc.Inputs))
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0].Type != "ai_tool" {
		t.Errorf("expected 1 output of type ai_tool, got %+v", desc.Outputs)
	}

	// Verify provider is registered in ai_agent
	handler, ok := ai_agent.GetMCPProvider("notion")
	if !ok || handler == nil {
		t.Fatalf("expected notion MCP provider to be registered in ai_agent")
	}

	// Verify tool specs
	specs := notion.GetNotionMCPToolSpecs()
	if len(specs) != 7 {
		t.Errorf("expected 7 tools in Notion MCP, got %d", len(specs))
	}
}
