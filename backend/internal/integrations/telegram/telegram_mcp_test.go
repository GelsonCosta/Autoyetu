package telegram_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/integrations/telegram"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestTelegramMCPRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	telegram.RegisterWithIcon(registry, "icon-url")

	desc, ok := registry.GetDescriptor("AI_TOOL_MCP_TELEGRAM")
	if !ok {
		t.Fatalf("expected AI_TOOL_MCP_TELEGRAM to be registered in node registry")
	}

	if desc.Type != "AI_TOOL_MCP_TELEGRAM" {
		t.Errorf("expected type AI_TOOL_MCP_TELEGRAM, got %s", desc.Type)
	}
	if len(desc.Inputs) != 0 {
		t.Errorf("expected 0 inputs (exclusive to agent tool port), got %d", len(desc.Inputs))
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0].Type != "ai_tool" {
		t.Errorf("expected 1 output of type ai_tool, got %+v", desc.Outputs)
	}

	// Verify provider is registered in ai_agent
	handler, ok := ai_agent.GetMCPProvider("telegram")
	if !ok || handler == nil {
		t.Fatalf("expected telegram MCP provider to be registered in ai_agent")
	}

	// Verify tool specs
	specs := telegram.GetTelegramMCPToolSpecs()
	if len(specs) != 6 {
		t.Errorf("expected 6 tools in Telegram MCP, got %d", len(specs))
	}
}
