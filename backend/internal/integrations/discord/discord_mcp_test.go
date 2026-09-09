package discord_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/integrations/discord"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestDiscordMCPRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	discord.RegisterWithIcon(registry, "icon-url")

	desc, ok := registry.GetDescriptor("AI_TOOL_MCP_DISCORD")
	if !ok {
		t.Fatalf("expected AI_TOOL_MCP_DISCORD to be registered in node registry")
	}

	if desc.Type != "AI_TOOL_MCP_DISCORD" {
		t.Errorf("expected type AI_TOOL_MCP_DISCORD, got %s", desc.Type)
	}
	if len(desc.Inputs) != 0 {
		t.Errorf("expected 0 inputs (exclusive to agent tool port), got %d", len(desc.Inputs))
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0].Type != "ai_tool" {
		t.Errorf("expected 1 output of type ai_tool, got %+v", desc.Outputs)
	}

	// Verify provider is registered in ai_agent
	handler, ok := ai_agent.GetMCPProvider("discord")
	if !ok || handler == nil {
		t.Fatalf("expected discord MCP provider to be registered in ai_agent")
	}

	// Verify tool specs
	specs := discord.GetDiscordMCPToolSpecs()
	if len(specs) != 6 {
		t.Errorf("expected 6 tools in Discord MCP, got %d", len(specs))
	}
}
