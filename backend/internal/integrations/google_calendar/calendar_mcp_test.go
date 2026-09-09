package google_calendar_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/integrations/google_calendar"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestGoogleCalendarMCPRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	google_calendar.RegisterWithIcon(registry, "cal-icon")

	desc, ok := registry.GetDescriptor("AI_TOOL_MCP_GOOGLE_CALENDAR")
	if !ok {
		t.Fatalf("expected AI_TOOL_MCP_GOOGLE_CALENDAR to be registered in node registry")
	}

	if desc.Type != "AI_TOOL_MCP_GOOGLE_CALENDAR" {
		t.Errorf("expected type AI_TOOL_MCP_GOOGLE_CALENDAR, got %s", desc.Type)
	}
	if len(desc.Inputs) != 0 {
		t.Errorf("expected 0 inputs (exclusive to agent tool port), got %d", len(desc.Inputs))
	}
	if len(desc.Outputs) != 1 || desc.Outputs[0].Type != "ai_tool" {
		t.Errorf("expected 1 output of type ai_tool, got %+v", desc.Outputs)
	}

	// Verify provider is registered in ai_agent
	handler, ok := ai_agent.GetMCPProvider("google_calendar")
	if !ok || handler == nil {
		t.Fatalf("expected google_calendar MCP provider to be registered in ai_agent")
	}

	// Verify tool specs
	specs := google_calendar.GetCalendarMCPToolSpecs()
	if len(specs) != 5 {
		t.Errorf("expected 5 tools in Google Calendar MCP, got %d", len(specs))
	}
}
